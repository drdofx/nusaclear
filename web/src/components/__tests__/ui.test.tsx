import React from "react";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Badge, statusTone } from "@/components/ui";

describe("statusTone", () => {
  it("maps terminal success, pending, and exception states accurately", () => {
    expect(statusTone("debited")).toBe("ok");
    expect(statusTone("settled")).toBe("ok");
    expect(statusTone("credited")).toBe("ok");
    expect(statusTone("matched")).toBe("ok");
    expect(statusTone("pending")).toBe("warn");
    expect(statusTone("rejected")).toBe("error");
    expect(statusTone("amount_mismatch")).toBe("error");
    expect(statusTone("missing_at_bank")).toBe("error");
    expect(statusTone("missing_at_rail")).toBe("error");
    expect(statusTone("something_else")).toBe("neutral");
  });
});

describe("Badge", () => {
  it("renders status label text with tone styling", () => {
    render(<Badge tone="ok">CLEAN</Badge>);
    const el = screen.getByText("CLEAN");
    expect(el).toBeInTheDocument();
    expect(el.className).toContain("emerald");
  });
});
