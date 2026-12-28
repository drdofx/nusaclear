"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowUpRight, CheckCircle2, AlertTriangle, RefreshCw } from "lucide-react";
import { Badge, Card } from "@/components/ui";
import { formatIDR, type AccountSummary, type EODReport } from "@/lib/types";

async function fetchJSON<T>(url: string): Promise<T> {
  const res = await fetch(url);
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`);
  }
  return res.json();
}

export default function OverviewPage() {
  const adaEOD = useQuery({
    queryKey: ["eod", "ada"],
    queryFn: () => fetchJSON<EODReport>("/api/reconciliation?bank=ada"),
    refetchInterval: 5000,
  });
  const bimaEOD = useQuery({
    queryKey: ["eod", "bima"],
    queryFn: () => fetchJSON<EODReport>("/api/reconciliation?bank=bima"),
    refetchInterval: 5000,
  });
  const adaAccounts = useQuery({
    queryKey: ["accounts", "ada"],
    queryFn: () => fetchJSON<{ accounts: AccountSummary[] }>("/api/accounts?bank=ada"),
    refetchInterval: 5000,
  });
  const bimaAccounts = useQuery({
    queryKey: ["accounts", "bima"],
    queryFn: () => fetchJSON<{ accounts: AccountSummary[] }>("/api/accounts?bank=bima"),
    refetchInterval: 5000,
  });

  const refreshAll = () => {
    adaEOD.refetch();
    bimaEOD.refetch();
    adaAccounts.refetch();
    bimaAccounts.refetch();
  };

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-white">Operations Overview</h1>
          <p className="mt-1 text-sm text-slate-400">
            Real-time subledger, GL control accounts, and rail settlement posture across Ada Bank and Bima Bank.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={refreshAll}
            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-900 px-3 py-2 text-sm text-slate-200 hover:bg-slate-800"
          >
            <RefreshCw className="h-4 w-4" />
            Refresh
          </button>
          <Link
            href="/transfers"
            className="inline-flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3.5 py-2 text-sm font-medium text-white hover:bg-emerald-500"
          >
            New Transfer
            <ArrowUpRight className="h-4 w-4" />
          </Link>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <div className="text-xs font-medium uppercase tracking-wide text-slate-400">Ada Deposit Subledger</div>
          <div className="mt-2 text-2xl font-semibold text-white">
            {adaEOD.data ? formatIDR(adaEOD.data.subledger_total_rp) : "—"}
          </div>
          <div className="mt-2 text-xs text-slate-400">
            GL 2100: {adaEOD.data ? formatIDR(adaEOD.data.gl_deposit_control_rp) : "—"}
          </div>
        </Card>
        <Card>
          <div className="text-xs font-medium uppercase tracking-wide text-slate-400">Open Holds (Ada)</div>
          <div className="mt-2 text-2xl font-semibold text-white">
            {adaEOD.data ? formatIDR(adaEOD.data.open_holds_total_rp) : "—"}
          </div>
          <div className="mt-2 text-xs text-slate-400">Pending rail confirmation</div>
        </Card>
        <Card>
          <div className="text-xs font-medium uppercase tracking-wide text-slate-400">Ada Rail Position</div>
          <div className="mt-2 text-2xl font-semibold text-white">
            {adaEOD.data ? formatIDR(adaEOD.data.rail_position_closing_rp) : "—"}
          </div>
          <div className="mt-2 text-xs text-slate-400">
            GL 1100: {adaEOD.data ? formatIDR(adaEOD.data.gl_settlement_asset_rp) : "—"}
          </div>
        </Card>
        <Card>
          <div className="text-xs font-medium uppercase tracking-wide text-slate-400">EOD Status</div>
          <div className="mt-2 flex items-center gap-2">
            {adaEOD.data && bimaEOD.data ? (
              adaEOD.data.clean && bimaEOD.data.clean ? (
                <Badge tone="ok">
                  <CheckCircle2 className="mr-1 h-3.5 w-3.5" /> Clean
                </Badge>
              ) : (
                <Badge tone="error">
                  <AlertTriangle className="mr-1 h-3.5 w-3.5" /> Exceptions
                </Badge>
              )
            ) : (
              <Badge tone="neutral">Waiting for API</Badge>
            )}
          </div>
          <div className="mt-2 text-xs text-slate-400">
            Matched: {adaEOD.data ? adaEOD.data.matched_count : 0} settlement(s)
          </div>
        </Card>
      </div>

      {(adaEOD.isError || bimaEOD.isError) && (
        <Card className="border-amber-500/40 bg-amber-950/20 text-sm text-amber-200">
          Upstream bank APIs are unreachable. Start the NusaClear stack (
          <code className="text-amber-100">compose.stack.yaml</code>) and verify{" "}
          <code className="text-amber-100">ADA_API_URL</code> / <code className="text-amber-100">BIMA_API_URL</code>.
        </Card>
      )}

      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <div className="mb-3 flex items-center justify-between">
            <h2 className="text-base font-semibold text-white">Ada Bank Accounts</h2>
            <Link href="/accounts" className="text-xs text-emerald-400 hover:underline">
              Manage
            </Link>
          </div>
          <AccountTable rows={adaAccounts.data?.accounts ?? []} showHolds />
        </Card>
        <Card>
          <div className="mb-3 flex items-center justify-between">
            <h2 className="text-base font-semibold text-white">Bima Bank Accounts</h2>
            <Link href="/accounts" className="text-xs text-emerald-400 hover:underline">
              Manage
            </Link>
          </div>
          <AccountTable rows={bimaAccounts.data?.accounts ?? []} />
        </Card>
      </div>
    </div>
  );
}

function AccountTable({ rows, showHolds = false }: { rows: AccountSummary[]; showHolds?: boolean }) {
  if (rows.length === 0) {
    return <p className="text-sm text-slate-500">No account data loaded.</p>;
  }
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead className="border-b border-slate-800 text-xs uppercase text-slate-400">
          <tr>
            <th className="py-2 pr-3">Account</th>
            <th className="py-2 pr-3 text-right">Posted</th>
            {showHolds && <th className="py-2 pr-3 text-right">Held</th>}
            <th className="py-2 text-right">Available</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-800/60">
          {rows.map((acc) => (
            <tr key={acc.id}>
              <td className="py-2.5 pr-3 font-mono text-slate-200">{acc.id}</td>
              <td className="py-2.5 pr-3 text-right text-slate-300">{formatIDR(acc.posted_rp)}</td>
              {showHolds && <td className="py-2.5 pr-3 text-right text-amber-300">{formatIDR(acc.held_rp)}</td>}
              <td className="py-2.5 text-right font-medium text-emerald-300">{formatIDR(acc.available_rp)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
