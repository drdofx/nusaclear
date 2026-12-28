"""Verify Phase 3 against disposable PostgreSQL and actual Laravel Go HTTP + queue processes."""

import base64
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack
from http.client import IncompleteRead
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import threading
import time
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[1]
TOKEN = "banking-local-test-token"


def run(*args):
    return subprocess.check_output(args, cwd=ROOT, text=True, timeout=120).strip()


def eventually(probe):
    deadline = time.monotonic() + 20
    while time.monotonic() < deadline:
        try:
            result = probe()
            if result:
                return result
        except (OSError, subprocess.CalledProcessError):
            pass
        time.sleep(0.1)
    raise AssertionError("condition did not become true")


def port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def request(base, path, data=None, key=None, trusted=False):
    headers = {"Accept": "application/json"}
    if trusted:
        headers["Authorization"] = "Bearer " + TOKEN
    if key:
        headers["Idempotency-Key"] = key
    if data is not None:
        headers["Content-Type"] = "application/json"
    try:
        with urlopen(Request(base + path, None if data is None else json.dumps(data).encode(), headers), timeout=2) as res:
            raw = res.read()
            return res.status, raw
    except HTTPError as error:
        return error.code, error.read()


def verify(temp, cleanup):
    binary = str(Path(temp) / "banking")
    run("go", "build", "-o", binary, ".")
    container = run("docker", "run", "--rm", "-d", "-e", "POSTGRES_PASSWORD=verify_dev",
                    "-p", "127.0.0.1::5432", "-v", f"{ROOT}/db/init.sql:/docker-entrypoint-initdb.d/01-owners.sql:ro",
                    "docker.io/library/postgres:17")
    cleanup.callback(run, "docker", "stop", container)
    eventually(lambda: run("docker", "exec", container, "pg_isready", "-h", "127.0.0.1", "-U", "postgres", "-d", "ada"))
    eventually(lambda: run("docker", "exec", container, "psql", "-U", "postgres", "-d", "ada", "-Atc", "SELECT 1") == "1")
    db_port = run("docker", "port", container, "5432/tcp").splitlines()[0].rsplit(":", 1)[-1]
    ports = {role: port() for role in ("ada", "rail", "bima")}
    assert len(set(ports.values())) == len(ports), "could not allocate distinct HTTP ports"
    urls = {role: f"http://127.0.0.1:{p}" for role, p in ports.items()}

    app_key = "base64:" + base64.b64encode(os.urandom(32)).decode()

    def env(role, **extra):
        return dict(os.environ, APP_ENV="local", APP_KEY=app_key, APP_URL=urls[role], BANKING_ROLE=role,
            DATABASE_URL=f"postgres://{role}:{role}_dev@127.0.0.1:{db_port}/{role}?sslmode=disable",
            RAIL_TOKEN=TOKEN, RAIL_URL=urls["rail"], BIMA_URL=urls["bima"], **extra)

    def start(role, mode, label="", extra_args=(), **extra):
        path = Path(temp) / f"{role}-{mode}-{label}.log"
        args = [binary, mode, *extra_args]
        if mode == "serve":
            args.extend(["--port", str(ports[role])])
        elif mode == "queue:work":
            args.extend(["--concurrency", "4", "--sleep", "1"])
        overrides = env(role)
        overrides.update(extra)
        with path.open("w") as log:
            child = subprocess.Popen(args, cwd=ROOT, env=overrides, stdout=log, stderr=log)

        def stop():
            if child.poll() is None:
                child.terminate()
                child.wait(timeout=8)

        cleanup.callback(stop)
        if mode == "serve":
            eventually(lambda: request(urls[role], "/up")[0] == 200)
        return stop, path

    def sql(owner, query):
        return run("docker", "exec", container, "psql", "-v", "ON_ERROR_STOP=1", "-U", "postgres", "-d", owner, "-Atc", query)

    def submit(id, amount, sender="rani", beneficiary="dimas"):
        return request(urls["ada"], "/transfers",
            dict(transfer_id=id, amount_rp=amount, sender=sender, beneficiary=beneficiary), key=id)[0]

    def status(id, expected):
        code, raw = request(urls["ada"], "/transfers/" + id)
        if code == 200 and json.loads(raw)["status"] == expected:
            return json.loads(raw)
        return None

    for role in ports:
        subprocess.run([binary, "migrate", "--force"], cwd=ROOT, env=env(role), check=True)
        subprocess.run([binary, "db:seed", "--force"], cwd=ROOT, env=env(role), check=True)
        # Re-running db:seed must remain idempotent.
        subprocess.run([binary, "db:seed", "--force"], cwd=ROOT, env=env(role), check=True)

    start("ada", "serve")
    stop_rail, _ = start("rail", "serve")
    stop_bima, _ = start("bima", "serve")
    stop_ada_worker, _ = start("ada", "queue:work")
    start("rail", "queue:work")

    assert b"Operator trace" in request(urls["ada"], "/")[1]
    assert submit("invalid id!", 100_000) == 422
    with ThreadPoolExecutor(max_workers=2) as pool:
        assert list(pool.map(lambda _: submit("normal", 100_000), range(2))) == [202, 202]
    assert submit("normal", 100_000, sender="sari") == 409
    eventually(lambda: status("normal", "debited"))
    eventually(lambda: sql("bima", "SELECT count(*) FROM journals WHERE transfer_id='normal'") == "1")

    stop_ada_worker()
    stop_bima()
    stop_rail()
    _, rail_log = start("rail", "serve", "fault", DROP_RAIL_RESPONSE="1")
    posted = threading.Event()

    class RecoveryPause(BaseHTTPRequestHandler):
        def do_GET(self):
            if posted.is_set():
                self.send_error(503)
            else:
                self.forward()

        def do_POST(self):
            posted.set()
            self.forward()

        def forward(self):
            body = self.rfile.read(int(self.headers.get("Content-Length", 0))) or None
            req = Request(urls["rail"] + self.path, body, dict(self.headers), method=self.command)
            try:
                with urlopen(req, timeout=2) as response:
                    code, raw = response.status, response.read()
            except HTTPError as error:
                code, raw = error.code, error.read()
            except (OSError, URLError, IncompleteRead):
                self.send_error(502)
                return
            self.send_response(code)
            self.end_headers()
            self.wfile.write(raw)

        def log_message(self, *_args):
            pass

    proxy = ThreadingHTTPServer(("127.0.0.1", 0), RecoveryPause)
    cleanup.callback(proxy.server_close)
    cleanup.callback(proxy.shutdown)
    threading.Thread(target=proxy.serve_forever, daemon=True).start()
    stop_fault_worker, _ = start("ada", "queue:work", "paused", RAIL_URL=f"http://127.0.0.1:{proxy.server_port}")
    assert submit("lost-response", 100_000, "sari", "tono") == 202
    eventually(lambda: "simulated lost response" in rail_log.read_text())
    # Wait until the rail worker has actually attempted and failed delivery while Bima is down.
    eventually(lambda: int(sql("rail", "SELECT attempts FROM settlements WHERE transfer_id='lost-response'") or 0) >= 1)
    assert status("lost-response", "pending")
    assert sql("ada", "SELECT amount FROM holds WHERE transfer_id='lost-response'") == "100000"
    assert sql("bima", "SELECT count(*) FROM journals WHERE transfer_id='lost-response'") == "0"
    stop_fault_worker()
    start("bima", "serve", "restarted")
    eventually(lambda: sql("bima", "SELECT count(*) FROM journals WHERE transfer_id='lost-response'") == "1")
    assert status("lost-response", "pending")
    start("ada", "queue:work", "restarted")
    eventually(lambda: status("lost-response", "debited"))
    code, raw = request(urls["ada"], "/operations/transfers/lost-response")
    trace = json.loads(raw)
    assert code == 200 and trace["rail"]["attempts"] >= 2
    assert trace["ada"]["journal_reference"] == trace["bima"]["journal_reference"] == "lost-response"
    code, raw = request(urls["rail"], "/settlements/lost-response", trusted=True)
    assert code == 200
    assert request(urls["bima"], "/credits", json.loads(raw), trusted=True)[0] == 204
    assert sql("bima", "SELECT count(*) FROM journals WHERE transfer_id='lost-response'") == "1"
    assert sql("rail", "SELECT balance FROM positions ORDER BY bank") == "300000\n400000"

    sql("rail", "UPDATE positions SET balance = 50000 WHERE bank='Ada'")
    assert submit("rejected", 100_000) == 202
    rejected = eventually(lambda: status("rejected", "rejected"))
    assert rejected["rejection_reason"] == "insufficient_rail_liquidity"
    assert submit("rejected", 100_000) == 202
    assert sql("ada", "SELECT balance FROM accounts WHERE id='rani'") == "200000"
    assert sql("ada", "SELECT count(*) FROM holds") == "0"
    assert sql("ada", "SELECT count(*) FROM journals") == "2"
    assert sql("bima", "SELECT count(*) FROM journals") == "2"
    assert sql("rail", "SELECT count(*) FROM settlements") == "2"
    assert sql("rail", "SELECT balance FROM positions ORDER BY bank") == "50000\n400000"

    # Verify Phase 4 EOD catches the out-of-band Rail position mutation on Ada.
    code, raw = request(urls["ada"], "/reconciliation/eod")
    assert code == 200
    tampered = json.loads(raw)
    assert tampered["trial_balance_ok"] is True
    assert tampered["subledger_reconciled"] is True
    assert tampered["settlement_reconciled"] is False
    assert tampered["clean"] is False

    # Restore Ada's rail position to match committed settlements and verify clean EOD close on both banks.
    sql("rail", "UPDATE positions SET balance = 300000 WHERE bank='Ada'")
    for role in ("ada", "bima"):
        code, raw = request(urls[role], "/reconciliation/eod")
        assert code == 200, f"{role} EOD returned HTTP {code}: {raw}"
        eod = json.loads(raw)
        assert eod["clean"] is True, f"{role} EOD not clean: {eod}"
        assert eod["trial_balance_ok"] is True
        assert eod["subledger_reconciled"] is True
        assert eod["settlement_reconciled"] is True
        assert eod["matched_count"] == 2
        assert eod["exceptions"] == []

    print("PASS: normal, validation, duplicate submission, dropped rail response, Ada restart, beneficiary retry and replay, definitive rejection, EOD GL reconciliation.")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as temp, ExitStack() as cleanup:
        try:
            verify(temp, cleanup)
        except Exception:
            for log in sorted(Path(temp).glob("*.log")):
                print(log.name, log.read_text()[-4000:])
            raise
