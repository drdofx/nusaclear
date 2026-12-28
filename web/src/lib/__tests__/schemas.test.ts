import { describe, expect, it } from "vitest";
import { createAccountSchema, transferFormSchema, transferRequestSchema } from "@/lib/schemas";
import { formatIDR } from "@/lib/types";

describe("transfer schemas", () => {
  it("accepts valid transfer input with whole rupiah integer", () => {
    const result = transferFormSchema.safeParse({
      sender: "rani",
      beneficiary: "dimas",
      amount_rp: 100000,
    });
    expect(result.success).toBe(true);
    if (result.success) {
      expect(result.data.amount_rp).toBe(100000);
    }
  });

  it("rejects string amounts instead of coercing silently", () => {
    const result = transferFormSchema.safeParse({
      sender: "rani",
      beneficiary: "dimas",
      amount_rp: "100000",
    });
    expect(result.success).toBe(false);
  });

  it("rejects non-integer, zero, negative, or oversized amounts", () => {
    for (const amount of [0, -50, 100.5, 10_000_001]) {
      const result = transferFormSchema.safeParse({
        sender: "rani",
        beneficiary: "dimas",
        amount_rp: amount,
      });
      expect(result.success).toBe(false);
    }
  });

  it("rejects invalid transfer ID characters", () => {
    const result = transferRequestSchema.safeParse({
      transfer_id: "bad id!",
      sender: "rani",
      beneficiary: "dimas",
      amount_rp: 1000,
    });
    expect(result.success).toBe(false);
  });
});

describe("createAccountSchema", () => {
  it("allows zero opening balance for beneficiary accounts", () => {
    const result = createAccountSchema.safeParse({ id: "budi_01", opening_balance_rp: 0 });
    expect(result.success).toBe(true);
  });

  it("rejects negative opening balance and blank ID", () => {
    expect(createAccountSchema.safeParse({ id: "", opening_balance_rp: 100 }).success).toBe(false);
    expect(createAccountSchema.safeParse({ id: "budi", opening_balance_rp: -1 }).success).toBe(false);
  });
});

describe("formatIDR", () => {
  it("formats rupiah amounts with Indonesian thousands separators", () => {
    expect(formatIDR(100000)).toBe("Rp100.000");
    expect(formatIDR(0)).toBe("Rp0");
  });
});
