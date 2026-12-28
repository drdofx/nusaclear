"use client";

import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { UserPlus } from "lucide-react";
import { Card } from "@/components/ui";
import { formatIDR, type AccountSummary } from "@/lib/types";

export default function AccountsPage() {
  const queryClient = useQueryClient();
  const [bank, setBank] = useState<"ada" | "bima">("ada");
  const [id, setID] = useState("");
  const [openingBalance, setOpeningBalance] = useState("100000");
  const [notice, setNotice] = useState("");
  const [saving, setSaving] = useState(false);

  const ada = useQuery({
    queryKey: ["accounts", "ada"],
    queryFn: async () => {
      const res = await fetch("/api/accounts?bank=ada");
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      return (await res.json()) as { accounts: AccountSummary[] };
    },
  });
  const bima = useQuery({
    queryKey: ["accounts", "bima"],
    queryFn: async () => {
      const res = await fetch("/api/accounts?bank=bima");
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      return (await res.json()) as { accounts: AccountSummary[] };
    },
  });

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    setSaving(true);
    setNotice("");
    try {
      const res = await fetch(`/api/accounts?bank=${bank}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          id: id.trim(),
          opening_balance_rp: Number(openingBalance),
        }),
      });
      const payload = await res.json().catch(() => ({}));
      if (!res.ok) {
        setNotice(payload.message || `Failed to create account (HTTP ${res.status}).`);
        return;
      }
      setNotice(`Created ${payload.id} at ${bank.toUpperCase()} with balanced GL opening entry.`);
      setID("");
      queryClient.invalidateQueries({ queryKey: ["accounts", bank] });
      queryClient.invalidateQueries({ queryKey: ["eod", bank] });
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-white">Deposit Accounts</h1>
        <p className="mt-1 text-sm text-slate-400">
          Dynamically create customer deposit accounts with balanced GL 2100 / 3100 opening entries.
        </p>
      </div>

      <Card>
        <h2 className="text-base font-semibold text-white">Create Account</h2>
        <form onSubmit={handleCreate} className="mt-4 grid gap-4 sm:grid-cols-4">
          <select
            value={bank}
            onChange={(e) => setBank(e.target.value as "ada" | "bima")}
            className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-white"
          >
            <option value="ada">Ada Bank</option>
            <option value="bima">Bima Bank</option>
          </select>
          <input
            value={id}
            onChange={(e) => setID(e.target.value)}
            placeholder="account id (e.g. budi)"
            pattern="[a-zA-Z0-9_\-]{1,64}"
            required
            className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 font-mono text-sm text-white"
          />
          <input
            type="number"
            min={0}
            value={openingBalance}
            onChange={(e) => setOpeningBalance(e.target.value)}
            required
            className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-white"
          />
          <button
            type="submit"
            disabled={saving}
            className="inline-flex items-center justify-center gap-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
          >
            <UserPlus className="h-4 w-4" />
            {saving ? "Creating…" : "Create"}
          </button>
        </form>
        {notice && <p className="mt-3 text-xs text-slate-300">{notice}</p>}
      </Card>

      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <h2 className="mb-3 text-base font-semibold text-white">Ada Bank</h2>
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-800 text-xs uppercase text-slate-400">
              <tr>
                <th className="py-2">Account</th>
                <th className="py-2 text-right">Posted</th>
                <th className="py-2 text-right">Held</th>
                <th className="py-2 text-right">Available</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {(ada.data?.accounts ?? []).map((acc) => (
                <tr key={acc.id}>
                  <td className="py-2.5 font-mono text-slate-200">{acc.id}</td>
                  <td className="py-2.5 text-right text-slate-300">{formatIDR(acc.posted_rp)}</td>
                  <td className="py-2.5 text-right text-amber-300">{formatIDR(acc.held_rp)}</td>
                  <td className="py-2.5 text-right text-emerald-300">{formatIDR(acc.available_rp)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
        <Card>
          <h2 className="mb-3 text-base font-semibold text-white">Bima Bank</h2>
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-800 text-xs uppercase text-slate-400">
              <tr>
                <th className="py-2">Account</th>
                <th className="py-2 text-right">Posted</th>
                <th className="py-2 text-right">Available</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {(bima.data?.accounts ?? []).map((acc) => (
                <tr key={acc.id}>
                  <td className="py-2.5 font-mono text-slate-200">{acc.id}</td>
                  <td className="py-2.5 text-right text-slate-300">{formatIDR(acc.posted_rp)}</td>
                  <td className="py-2.5 text-right text-emerald-300">{formatIDR(acc.available_rp)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      </div>
    </div>
  );
}
