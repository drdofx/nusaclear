import { NextRequest } from "next/server";
import { bankBaseURL, operatorHeaders, proxyJSON } from "@/lib/upstream";

export async function GET(req: NextRequest) {
  const role = req.nextUrl.searchParams.get("bank") === "bima" ? "bima" : "ada";
  return proxyJSON(`${bankBaseURL(role)}/reconciliation/eod`, {
    method: "GET",
    headers: operatorHeaders(),
  });
}
