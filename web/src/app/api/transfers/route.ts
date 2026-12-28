import { NextRequest } from "next/server";
import { bankBaseURL, proxyJSON } from "@/lib/upstream";

export async function POST(req: NextRequest) {
  const body = await req.text();
  const idempotencyKey = req.headers.get("idempotency-key") || "";
  return proxyJSON(`${bankBaseURL("ada")}/transfers`, {
    method: "POST",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
      "Idempotency-Key": idempotencyKey,
    },
    body,
  });
}
