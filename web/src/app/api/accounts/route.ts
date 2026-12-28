import { NextRequest } from "next/server";
import { bankBaseURL, operatorHeaders, proxyJSON, type BankRole } from "@/lib/upstream";

function parseRole(raw: string | null): BankRole {
  return raw === "bima" ? "bima" : "ada";
}

export async function GET(req: NextRequest) {
  const role = parseRole(req.nextUrl.searchParams.get("bank"));
  return proxyJSON(`${bankBaseURL(role)}/accounts`, {
    method: "GET",
    headers: operatorHeaders(),
  });
}

export async function POST(req: NextRequest) {
  const role = parseRole(req.nextUrl.searchParams.get("bank"));
  const body = await req.text();
  return proxyJSON(`${bankBaseURL(role)}/accounts`, {
    method: "POST",
    headers: operatorHeaders({ "Content-Type": "application/json" }),
    body,
  });
}
