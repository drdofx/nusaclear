import { z } from "zod";

const idRegex = /^[a-zA-Z0-9_-]{1,64}$/;

export const identifierSchema = z
  .string()
  .trim()
  .min(1, "Required")
  .max(64, "Max 64 characters")
  .regex(idRegex, "Use letters, numbers, underscores, or hyphens only");

export const transferFormSchema = z.object({
  sender: identifierSchema,
  beneficiary: identifierSchema,
  amount_rp: z
    .number({ message: "Enter a valid number" })
    .int("Amount must be a whole rupiah integer")
    .min(1, "Amount must be at least Rp1")
    .max(10_000_000, "Amount exceeds default limit (Rp10,000,000)"),
});

export type TransferFormInput = z.infer<typeof transferFormSchema>;

export const transferRequestSchema = transferFormSchema.extend({
  transfer_id: identifierSchema,
});

export type TransferRequestInput = z.infer<typeof transferRequestSchema>;

export const createAccountSchema = z.object({
  id: identifierSchema,
  opening_balance_rp: z
    .number({ message: "Enter a valid number" })
    .int("Opening balance must be a whole rupiah integer")
    .min(0, "Opening balance cannot be negative")
    .max(1_000_000_000, "Opening balance exceeds maximum allowed"),
});

export type CreateAccountInput = z.infer<typeof createAccountSchema>;
