import { cn } from "@/lib/utils";
import type { HTMLAttributes } from "react";

export function Card({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn(
        "rounded-xl border border-slate-800/90 bg-slate-900/70 p-5 shadow-sm backdrop-blur",
        className,
      )}
      {...props}
    />
  );
}

export function Badge({
  tone = "neutral",
  children,
  className,
}: {
  tone?: "ok" | "warn" | "error" | "info" | "neutral";
  children: React.ReactNode;
  className?: string;
}) {
  const styles = {
    ok: "border-emerald-500/30 bg-emerald-500/15 text-emerald-300",
    warn: "border-amber-500/30 bg-amber-500/15 text-amber-300",
    error: "border-rose-500/30 bg-rose-500/15 text-rose-300",
    info: "border-sky-500/30 bg-sky-500/15 text-sky-300",
    neutral: "border-slate-700 bg-slate-800 text-slate-300",
  }[tone];
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium",
        styles,
        className,
      )}
    >
      {children}
    </span>
  );
}

export function statusTone(status: string): "ok" | "warn" | "error" | "info" | "neutral" {
  switch (status) {
    case "debited":
    case "settled":
    case "credited":
    case "matched":
      return "ok";
    case "pending":
    case "not recorded":
      return "warn";
    case "rejected":
    case "unavailable":
    case "missing_at_bank":
    case "missing_at_rail":
    case "amount_mismatch":
      return "error";
    default:
      return "neutral";
  }
}
