import { NextRequest, NextResponse } from "next/server";
import { transferRequestSchema } from "@/lib/schemas";
import { bankBaseURL, proxyJSON } from "@/lib/upstream";

export async function POST(req: NextRequest) {
  let raw: unknown;
  try {
    raw = await req.json();
  } catch {
    return NextResponse.json({ message: "Invalid JSON body" }, { status: 400 });
  }

  const parsed = transferRequestSchema.safeParse(raw);
  if (!parsed.success) {
    return NextResponse.json(
      {
        message: "Validation failed",
        errors: parsed.error.flatten().fieldErrors,
      },
      { status: 422 },
    );
  }

  const idempotencyKey = req.headers.get("idempotency-key") || "";
  if (!idempotencyKey || idempotencyKey !== parsed.data.transfer_id) {
    return NextResponse.json({ message: "Idempotency-Key header must match transfer_id" }, { status: 400 });
  }

  return proxyJSON(`${bankBaseURL("ada")}/transfers`, {
    method: "POST",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
      "Idempotency-Key": idempotencyKey,
    },
    body: JSON.stringify(parsed.data),
  });
}
