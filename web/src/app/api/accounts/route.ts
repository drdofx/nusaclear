import { NextRequest, NextResponse } from "next/server";
import { createAccountSchema } from "@/lib/schemas";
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
  let raw: unknown;
  try {
    raw = await req.json();
  } catch {
    return NextResponse.json({ message: "Invalid JSON body" }, { status: 400 });
  }

  const parsed = createAccountSchema.safeParse(raw);
  if (!parsed.success) {
    return NextResponse.json(
      {
        message: "Validation failed",
        errors: parsed.error.flatten().fieldErrors,
      },
      { status: 422 },
    );
  }

  return proxyJSON(`${bankBaseURL(role)}/accounts`, {
    method: "POST",
    headers: operatorHeaders({ "Content-Type": "application/json" }),
    body: JSON.stringify(parsed.data),
  });
}
