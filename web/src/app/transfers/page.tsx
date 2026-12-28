"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, CheckCircle2, Clock, Search, Send, XCircle } from "lucide-react";
import { Badge, Card, statusTone } from "@/components/ui";
import { transferFormSchema, type TransferFormInput } from "@/lib/schemas";
import { formatIDR, type AccountSummary, type TraceResponse } from "@/lib/types";

export default function TransfersPage() {
  const adaAccounts = useQuery({
    queryKey: ["accounts", "ada"],
    queryFn: async () => {
      const res = await fetch("/api/accounts?bank=ada");
      if (!res.ok) throw new Error("Failed to load Ada accounts");
      return (await res.json()) as { accounts: AccountSummary[] };
    },
  });
  const bimaAccounts = useQuery({
    queryKey: ["accounts", "bima"],
    queryFn: async () => {
      const res = await fetch("/api/accounts?bank=bima");
      if (!res.ok) throw new Error("Failed to load Bima accounts");
      return (await res.json()) as { accounts: AccountSummary[] };
    },
  });

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<TransferFormInput>({
    resolver: zodResolver(transferFormSchema),
    defaultValues: {
      sender: "rani",
      beneficiary: "dimas",
      amount_rp: 100000,
    },
  });

  const [draft, setDraft] = useState<{ id: string; key: string } | null>(null);
  const [notice, setNotice] = useState<string>("");

  const [lookupInput, setLookupInput] = useState("");
  const [activeID, setActiveID] = useState("");

  const traceQuery = useQuery({
    queryKey: ["trace", activeID],
    enabled: Boolean(activeID),
    refetchInterval: (query) => {
      const status = query.state.data?.transfer.status;
      return status === "pending" ? 1500 : false;
    },
    queryFn: async () => {
      const res = await fetch(`/api/transfers/${encodeURIComponent(activeID)}/trace`);
      if (!res.ok) {
        throw new Error(res.status === 404 ? "Transfer not found" : `Trace error (HTTP ${res.status})`);
      }
      return (await res.json()) as TraceResponse;
    },
  });

  async function onSubmit(values: TransferFormInput) {
    const signature = JSON.stringify(values);
    if (draft && draft.key !== signature) {
      setNotice("A previous submission may still be pending. Inspect its reference or retry the exact same payload.");
      return;
    }
    const current = draft ?? { id: crypto.randomUUID(), key: signature };
    setDraft(current);
    setNotice("Submitting transfer…");
    try {
      const res = await fetch("/api/transfers", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": current.id,
        },
        body: JSON.stringify({
          transfer_id: current.id,
          ...values,
        }),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        if ([400, 409, 422].includes(res.status)) {
          setDraft(null);
          setNotice(err.message || `Rejected at submission (HTTP ${res.status}).`);
          return;
        }
        throw new Error("Unknown outcome");
      }
      setDraft(null);
      setLookupInput(current.id);
      setActiveID(current.id);
      setNotice(`Accepted (${current.id}). Watching live trace…`);
    } catch {
      setNotice(`Result unknown for ${current.id}. Retry with identical details or look up its trace.`);
    }
  }

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-white">Transfers & Operator Trace</h1>
        <p className="mt-1 text-sm text-slate-400">
          Submit idempotent interbank transfers and trace settlement state across Ada Bank, Rail, and Bima Bank.
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-5">
        <Card className="lg:col-span-2">
          <h2 className="text-base font-semibold text-white">Send Interbank Transfer</h2>
          <form onSubmit={handleSubmit(onSubmit)} className="mt-4 space-y-4" noValidate>
            <div>
              <label htmlFor="sender" className="mb-1 block text-xs font-medium text-slate-300">
                Sender (Ada Bank)
              </label>
              <select
                id="sender"
                {...register("sender")}
                className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-white"
              >
                {(adaAccounts.data?.accounts ?? [{ id: "rani" }, { id: "sari" }]).map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.id}
                  </option>
                ))}
              </select>
              {errors.sender && <p className="mt-1 text-xs text-rose-400">{errors.sender.message}</p>}
            </div>
            <div>
              <label htmlFor="beneficiary" className="mb-1 block text-xs font-medium text-slate-300">
                Beneficiary (Bima Bank)
              </label>
              <select
                id="beneficiary"
                {...register("beneficiary")}
                className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-white"
              >
                {(bimaAccounts.data?.accounts ?? [{ id: "dimas" }, { id: "tono" }]).map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.id}
                  </option>
                ))}
              </select>
              {errors.beneficiary && <p className="mt-1 text-xs text-rose-400">{errors.beneficiary.message}</p>}
            </div>
            <div>
              <label htmlFor="amount_rp" className="mb-1 block text-xs font-medium text-slate-300">
                Amount (IDR)
              </label>
              <input
                id="amount_rp"
                type="number"
                {...register("amount_rp", { valueAsNumber: true })}
                className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-white"
              />
              {errors.amount_rp && <p className="mt-1 text-xs text-rose-400">{errors.amount_rp.message}</p>}
            </div>
            <button
              type="submit"
              disabled={isSubmitting}
              className="flex w-full items-center justify-center gap-2 rounded-lg bg-emerald-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
            >
              <Send className="h-4 w-4" />
              {isSubmitting ? "Submitting…" : "Submit Transfer"}
            </button>
            {notice && <p className="text-xs leading-relaxed text-slate-300">{notice}</p>}
          </form>
        </Card>

        <Card className="lg:col-span-3">
          <h2 className="text-base font-semibold text-white">Operator Trace Timeline</h2>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              setActiveID(lookupInput.trim());
            }}
            className="mt-4 flex gap-2"
          >
            <input
              value={lookupInput}
              onChange={(e) => setLookupInput(e.target.value)}
              placeholder="Enter transfer_id (e.g. transfer-001)"
              className="min-w-0 flex-1 rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 font-mono text-sm text-white"
              required
            />
            <button
              type="submit"
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-800 px-4 py-2 text-sm font-medium text-white hover:bg-slate-700"
            >
              <Search className="h-4 w-4" />
              Trace
            </button>
          </form>

          {traceQuery.isError && <p className="mt-4 text-sm text-rose-400">{(traceQuery.error as Error).message}</p>}

          {traceQuery.data && (
            <div className="mt-5 space-y-5">
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-800 bg-slate-950/60 p-4">
                <div>
                  <div className="font-mono text-sm font-medium text-white">{traceQuery.data.transfer.transfer_id}</div>
                  <div className="mt-1 flex items-center gap-2 text-xs text-slate-400">
                    <span>{traceQuery.data.transfer.sender}</span>
                    <ArrowRight className="h-3 w-3" />
                    <span>{traceQuery.data.transfer.beneficiary}</span>
                    <span>·</span>
                    <span className="text-slate-200">{formatIDR(traceQuery.data.transfer.amount_rp)}</span>
                  </div>
                </div>
                <Badge tone={statusTone(traceQuery.data.transfer.status)}>{traceQuery.data.transfer.status}</Badge>
              </div>

              <div className="grid gap-3 sm:grid-cols-3">
                {[
                  { name: "Ada Bank", data: traceQuery.data.ada },
                  { name: "Settlement Rail", data: traceQuery.data.rail },
                  { name: "Bima Bank", data: traceQuery.data.bima },
                ].map((node) => (
                  <div key={node.name} className="rounded-lg border border-slate-800 bg-slate-950/60 p-4">
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-medium uppercase tracking-wide text-slate-400">{node.name}</span>
                      <StatusIcon status={node.data.status} />
                    </div>
                    <div className="mt-2">
                      <Badge tone={statusTone(node.data.status)}>{node.data.status}</Badge>
                    </div>
                    <dl className="mt-3 space-y-1 text-xs text-slate-400">
                      <div className="flex justify-between">
                        <dt>Attempts</dt>
                        <dd className="font-mono text-slate-200">{node.data.attempts ?? "—"}</dd>
                      </div>
                      <div className="flex justify-between gap-2">
                        <dt>Journal</dt>
                        <dd className="truncate font-mono text-slate-200">{node.data.journal_reference ?? "—"}</dd>
                      </div>
                    </dl>
                  </div>
                ))}
              </div>
              {traceQuery.data.transfer.settlement_reference && (
                <div className="text-xs text-slate-400">
                  Settlement reference:{" "}
                  <span className="font-mono text-emerald-300">{traceQuery.data.transfer.settlement_reference}</span>
                </div>
              )}
              {traceQuery.data.transfer.rejection_reason && (
                <div className="text-xs text-rose-300">
                  Rejection reason: <span className="font-mono">{traceQuery.data.transfer.rejection_reason}</span>
                </div>
              )}
            </div>
          )}
        </Card>
      </div>
    </div>
  );
}

function StatusIcon({ status }: { status: string }) {
  if (["debited", "settled", "credited"].includes(status)) {
    return <CheckCircle2 className="h-4 w-4 text-emerald-400" />;
  }
  if (["rejected", "unavailable"].includes(status)) {
    return <XCircle className="h-4 w-4 text-rose-400" />;
  }
  return <Clock className="h-4 w-4 text-amber-400" />;
}
