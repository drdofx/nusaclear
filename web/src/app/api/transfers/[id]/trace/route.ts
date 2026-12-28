import { NextRequest } from "next/server";
import { bankBaseURL, operatorHeaders, proxyJSON } from "@/lib/upstream";

export async function GET(
  _req: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const { id } = await context.params;
  return proxyJSON(`${bankBaseURL("ada")}/operations/transfers/${encodeURIComponent(id)}`, {
    method: "GET",
    headers: operatorHeaders(),
  });
}
