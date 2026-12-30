import { timezoneNameRegistry } from "@cartulary/protocol-ts/http";
import { describe, expect, it } from "vitest";

import { stringContractCases } from "./generated/string-contracts-corpus.js";
import {
  normalizeContractText,
  normalizeLineText,
  requiredContractText,
  stringContractBounds,
  trimScalarInput,
} from "./stringContracts";

const timezoneNames: ReadonlySet<string> = new Set(
  timezoneNameRegistry.identifiers.map((item) => item.name),
);

const expanded = (
  segments: readonly Readonly<{ text: string; repeat: number }>[] | null,
) => (segments ?? []).map(({ text, repeat }) => text.repeat(repeat)).join("");

describe("string contracts", () => {
  it("gives every shared case the server's result", () => {
    expect(stringContractCases.length).toBeGreaterThan(300);
    for (const current of stringContractCases) {
      const result = normalizeContractText(
        current.contractId,
        expanded(current.input),
        timezoneNames,
      );
      expect(result, current.caseId).toEqual({
        outcome: current.outcome,
        value: expanded(current.value),
      });
      // A normalized value is a fixed point of its contract.
      if (result.outcome === "value")
        expect(
          normalizeContractText(
            current.contractId,
            result.value,
            timezoneNames,
          ),
          current.caseId,
        ).toEqual(result);
    }
  });

  it("admits no text without a registered contract or its packaged names", () => {
    for (const contractId of ["", "single_line_title_v2", "constructor"]) {
      expect(normalizeContractText(contractId, "text")).toEqual({
        outcome: "unregistered",
        value: "",
      });
      expect(stringContractBounds(contractId).maxScalars).toBe(0);
    }
    expect(normalizeContractText("timezone_name_v1", "Etc/UTC").outcome).toBe(
      "form",
    );
    for (const current of stringContractCases)
      expect(
        normalizeContractText(current.contractId, "a long \ud800 text").outcome,
      ).toBe("control");
  });

  it("answers required text and unbound lines by the same rules", () => {
    expect(requiredContractText("reason_note_v1", " why\r\n\there ")).toBe(
      "why\n\there",
    );
    for (const raw of ["", " \n ", "why\u0085", "x".repeat(4097)])
      expect(requiredContractText("reason_note_v1", raw)).toBeNull();
    expect(stringContractBounds("reason_note_v1")).toEqual({
      minScalars: 0,
      maxScalars: 4096,
    });
    const long = "\ufeff".repeat(40_000);
    expect(normalizeLineText(` ${long}\u2003`)).toEqual({
      outcome: "value",
      value: long,
    });
    expect(normalizeLineText(" \u3000 ").outcome).toBe("empty");
    expect(trimScalarInput("\t\u0085 2026-04-18 \u3000\r\n")).toBe(
      "2026-04-18",
    );
    expect(trimScalarInput("\ufeff42")).toBe("\ufeff42");
    for (const raw of ["\tvalue", "value\u0085", "\n", "\ud800"])
      expect(normalizeLineText(raw).outcome, raw).toBe("control");
  });
});
