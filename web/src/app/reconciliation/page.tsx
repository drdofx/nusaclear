"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { AlertTriangle, CheckCircle2, RefreshCw } from "lucide-react";
import { Badge, Card, statusTone } from "@/components/ui";
import { formatIDR, type EODReport } from "@/lib/types";

export default function ReconciliationPage() {
  const [bank, setBank] = useState<"ada" | "bima">("ada");
  const report = useQuery({
    queryKey: ["eod", bank],
    queryFn: async () => {
      const res = await fetch(`/api/reconciliation?bank=${bank}`);
      if (!res.ok) throw new Error(`Reconciliation unavailable (HTTP ${res.status})`);
      return (await res.json()) as EODReport;
    },
    refetchInterval: 10000,
  });

  const data = report.data;

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-white">Reconciliation & EOD Close</h1>
          <p className="mt-1 text-sm text-slate-400">
            Double-entry trial balance, subledger-to-GL rollup, rail settlement tie-out, and exception workbench.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <div className="inline-flex rounded-lg border border-slate-700 bg-slate-900 p-1">
            {(["ada", "bima"] as const).map((item) => (
              <button
                key={item}
                onClick={() => setBank(item)}
                className={`rounded-md px-3 py-1.5 text-xs font-medium uppercase ${
                  bank === item ? "bg-emerald-600 text-white" : "text-slate-400 hover:text-white"
                }`}
              >
                {item}
              </button>
            ))}
          </div>
          <button
            onClick={() => report.refetch()}
            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-900 px-3 py-2 text-sm text-slate-200 hover:bg-slate-800"
          >
            <RefreshCw className="h-4 w-4" />
            Run
          </button>
        </div>
      </div>

      {report.isError && (
        <Card className="border-rose-500/40 bg-rose-950/20 text-sm text-rose-200">
          {(report.error as Error).message}
        </Card>
      )}

      {data && (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <CheckCard
              title="Trial Balance"
              ok={data.trial_balance_ok}
              detail={`${formatIDR(data.total_debits_rp)} Dr / ${formatIDR(data.total_credits_rp)} Cr`}
            />
            <CheckCard
              title="Subledger vs GL 2100"
              ok={data.subledger_reconciled}
              detail={`${formatIDR(data.subledger_total_rp)} vs ${formatIDR(data.gl_deposit_control_rp)}`}
            />
            <CheckCard
              title="GL 1100 vs Rail"
              ok={data.settlement_reconciled}
              detail={`${formatIDR(data.gl_settlement_asset_rp)} vs ${formatIDR(data.rail_position_closing_rp)}`}
            />
            <Card>
              <div className="text-xs font-medium uppercase tracking-wide text-slate-400">Overall Close</div>
              <div className="mt-2">
                <Badge tone={data.clean ? "ok" : "error"}>
                  {data.clean ? "CLEAN" : `${data.exceptions.length} EXCEPTION(S)`}
                </Badge>
              </div>
              <div className="mt-2 text-xs text-slate-400">
                Date: {data.business_date} · Matched: {data.matched_count}
              </div>
            </Card>
          </div>

          <Card>
            <h2 className="mb-3 text-base font-semibold text-white">General Ledger Control Accounts</h2>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="border-b border-slate-800 text-xs uppercase text-slate-400">
                  <tr>
                    <th className="py-2 pr-3">Code</th>
                    <th className="py-2 pr-3">Account</th>
                    <th className="py-2 pr-3">Type</th>
                    <th className="py-2 pr-3 text-right">Debits</th>
                    <th className="py-2 pr-3 text-right">Credits</th>
                    <th className="py-2 text-right">Balance</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {data.gl_accounts.map((gl) => (
                    <tr key={gl.code}>
                      <td className="py-2.5 pr-3 font-mono text-emerald-300">{gl.code}</td>
                      <td className="py-2.5 pr-3 text-slate-200">{gl.name}</td>
                      <td className="py-2.5 pr-3 capitalize text-slate-400">{gl.type}</td>
                      <td className="py-2.5 pr-3 text-right text-slate-300">{formatIDR(gl.debits_rp)}</td>
                      <td className="py-2.5 pr-3 text-right text-slate-300">{formatIDR(gl.credits_rp)}</td>
                      <td className="py-2.5 text-right font-medium text-white">{formatIDR(gl.balance_rp)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Card>

          <Card>
            <h2 className="mb-3 text-base font-semibold text-white">Rail Position Tie-Out</h2>
            <div className="grid gap-4 text-sm sm:grid-cols-3">
              <div className="rounded-lg border border-slate-800 bg-slate-950/60 p-3">
                <div className="text-xs text-slate-400">Opening Position</div>
                <div className="mt-1 text-lg font-semibold text-white">
                  {formatIDR(data.rail_position_opening_rp)}
                </div>
              </div>
              <div className="rounded-lg border border-slate-800 bg-slate-950/60 p-3">
                <div className="text-xs text-slate-400">Net Movement</div>
                <div className="mt-1 text-lg font-semibold text-sky-300">
                  {formatIDR(data.rail_position_movement_rp)}
                </div>
              </div>
              <div className="rounded-lg border border-slate-800 bg-slate-950/60 p-3">
                <div className="text-xs text-slate-400">Closing Position</div>
                <div className="mt-1 text-lg font-semibold text-emerald-300">
                  {formatIDR(data.rail_position_closing_rp)}
                </div>
              </div>
            </div>
          </Card>

          <Card>
            <h2 className="mb-3 text-base font-semibold text-white">Exception Workbench</h2>
            {data.exceptions.length === 0 ? (
              <div className="flex items-center gap-2 text-sm text-emerald-300">
                <CheckCircle2 className="h-4 w-4" />
                Zero reconciliation breaks detected.
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="border-b border-slate-800 text-xs uppercase text-slate-400">
                    <tr>
                      <th className="py-2 pr-3">Reference</th>
                      <th className="py-2 pr-3">Category</th>
                      <th className="py-2 pr-3 text-right">Bank</th>
                      <th className="py-2 pr-3 text-right">Rail</th>
                      <th className="py-2 pr-3">Owner</th>
                      <th className="py-2">Recommended Action</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-800/60">
                    {data.exceptions.map((ex) => (
                      <tr key={ex.settlement_reference}>
                        <td className="py-2.5 pr-3 font-mono text-slate-200">{ex.settlement_reference}</td>
                        <td className="py-2.5 pr-3">
                          <Badge tone={statusTone(ex.category)}>{ex.category}</Badge>
                        </td>
                        <td className="py-2.5 pr-3 text-right text-slate-300">
                          {ex.bank_amount_rp ? formatIDR(ex.bank_amount_rp) : "—"}
                        </td>
                        <td className="py-2.5 pr-3 text-right text-slate-300">
                          {ex.rail_amount_rp ? formatIDR(ex.rail_amount_rp) : "—"}
                        </td>
                        <td className="py-2.5 pr-3 font-mono text-xs text-slate-300">{ex.owner}</td>
                        <td className="py-2.5 text-xs text-slate-300">{ex.recommended_action}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Card>
        </>
      )}
    </div>
  );
}

function CheckCard({ title, ok, detail }: { title: string; ok: boolean; detail: string }) {
  return (
    <Card>
      <div className="text-xs font-medium uppercase tracking-wide text-slate-400">{title}</div>
      <div className="mt-2 flex items-center gap-1.5">
        {ok ? (
          <Badge tone="ok">
            <CheckCircle2 className="mr-1 h-3.5 w-3.5" /> Reconciled
          </Badge>
        ) : (
          <Badge tone="error">
            <AlertTriangle className="mr-1 h-3.5 w-3.5" /> Break
          </Badge>
        )}
      </div>
      <div className="mt-2 text-xs text-slate-400">{detail}</div>
    </Card>
  );
}
