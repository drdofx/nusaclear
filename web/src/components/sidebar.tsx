"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ArrowLeftRight, LayoutDashboard, Scale, Users } from "lucide-react";
import { cn } from "@/lib/utils";

const NAV_ITEMS = [
  { href: "/", label: "Overview", icon: LayoutDashboard },
  { href: "/transfers", label: "Transfers & Trace", icon: ArrowLeftRight },
  { href: "/reconciliation", label: "Reconciliation & EOD", icon: Scale },
  { href: "/accounts", label: "Accounts", icon: Users },
];

export function Sidebar() {
  const pathname = usePathname();
  return (
    <aside className="flex w-full shrink-0 flex-col border-b border-slate-800/80 bg-slate-950/90 md:w-64 md:border-r md:border-b-0">
      <div className="flex items-center gap-3 px-5 py-5">
        <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-emerald-500/20 text-emerald-400 ring-1 ring-emerald-500/40">
          <ArrowLeftRight className="h-5 w-5" />
        </div>
        <div>
          <div className="text-base font-semibold tracking-tight text-white">NusaClear</div>
          <div className="text-xs text-slate-400">Operations Console</div>
        </div>
      </div>

      <nav className="flex flex-1 gap-1 overflow-x-auto px-3 pb-3 md:flex-col md:space-y-1 md:pb-0">
        {NAV_ITEMS.map(({ href, label, icon: Icon }) => {
          const active = href === "/" ? pathname === "/" : pathname.startsWith(href);
          return (
            <Link
              key={href}
              href={href}
              className={cn(
                "flex shrink-0 items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                active
                  ? "bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-500/30"
                  : "text-slate-400 hover:bg-slate-900 hover:text-slate-100",
              )}
            >
              <Icon className="h-4 w-4" />
              {label}
            </Link>
          );
        })}
      </nav>

      <div className="hidden border-t border-slate-800/80 px-5 py-4 text-xs text-slate-500 md:block">
        <div>Ada Bank · Rail · Bima Bank</div>
        <div className="mt-1">Server-side BFF Proxy</div>
      </div>
    </aside>
  );
}
