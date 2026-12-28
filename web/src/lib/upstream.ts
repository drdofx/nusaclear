import { NextResponse } from "next/server";

export type BankRole = "ada" | "bima";

export function bankBaseURL(role: BankRole): string {
  if (role === "bima") {
    return (process.env.BIMA_API_URL || "http://127.0.0.1:8163").replace(/\/$/, "");
  }
  return (process.env.ADA_API_URL || "http://127.0.0.1:8161").replace(/\/$/, "");
}

export function operatorHeaders(extra: Record<string, string> = {}): Record<string, string> {
  const headers: Record<string, string> = {
    Accept: "application/json",
    ...extra,
  };
  const token = process.env.OPERATOR_TOKEN || "";
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  return headers;
}

export async function proxyJSON(url: string, init: RequestInit): Promise<NextResponse> {
  try {
    const res = await fetch(url, {
      ...init,
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    const text = await res.text();
    return new NextResponse(text || "{}", {
      status: res.status,
      headers: {
        "Content-Type": res.headers.get("content-type") || "application/json",
        "Cache-Control": "no-store",
      },
    });
  } catch (err) {
    const message = err instanceof Error ? err.message : "Upstream bank API unavailable";
    return NextResponse.json({ message }, { status: 502 });
  }
}
