import { describe, expect, it } from "vitest";
import { storedTextAfterEdit, textAreaText } from "./workbookLineEndings";

describe("A text area edit", () => {
  it("keeps every line ending outside the span the analyst changed", () => {
    const stored = "one\r\ntwo\rthree\nfour";
    expect(textAreaText(stored)).toBe("one\ntwo\nthree\nfour");
    expect(storedTextAfterEdit(stored, textAreaText(stored))).toBe(stored);
    // Typing at the end, inside a line and at the start.
    expect(storedTextAfterEdit(stored, "one\ntwo\nthree\nfour!")).toBe(
      "one\r\ntwo\rthree\nfour!",
    );
    expect(storedTextAfterEdit(stored, "one\ntw-o\nthree\nfour")).toBe(
      "one\r\ntw-o\rthree\nfour",
    );
    expect(storedTextAfterEdit(stored, ">one\ntwo\nthree\nfour")).toBe(
      ">one\r\ntwo\rthree\nfour",
    );
    // A line break the analyst types is a line feed; its neighbours stay.
    expect(storedTextAfterEdit(stored, "one\n\ntwo\nthree\nfour")).toBe(
      "one\r\n\ntwo\rthree\nfour",
    );
    // Removing a line break removes that one only.
    expect(storedTextAfterEdit(stored, "onetwo\nthree\nfour")).toBe(
      "onetwo\rthree\nfour",
    );
    // Replacing everything leaves nothing of the stored value to keep.
    expect(storedTextAfterEdit(stored, "new\ntext")).toBe("new\ntext");
    expect(storedTextAfterEdit(stored, "")).toBe("");
    // Undoing an edit gives the stored value back exactly.
    const typed = storedTextAfterEdit(stored, "one\ntwo\nthree\nfour!");
    expect(storedTextAfterEdit(typed, textAreaText(stored))).toBe(stored);
    // A value without carriage returns is the text area's text.
    expect(storedTextAfterEdit("a\nb", "a\nb!")).toBe("a\nb!");
  });

  it("always reads back as the text the analyst sees", () => {
    const units = ["a", "\r", "\n"];
    const values = [""];
    for (let length = 0, from = 0; length < 5; length++) {
      const until = values.length;
      for (let index = from; index < until; index++)
        for (const unit of units) values.push(`${values[index]}${unit}`);
      from = until;
    }
    let checked = 0;
    for (const stored of values) {
      const shown = textAreaText(stored);
      for (let start = 0; start <= shown.length; start++)
        for (let end = start; end <= shown.length; end++)
          for (const typed of ["", "x", "\n", "a"]) {
            const edited = shown.slice(0, start) + typed + shown.slice(end);
            const next = storedTextAfterEdit(stored, edited);
            const label = JSON.stringify({ stored, edited });
            expect(textAreaText(next), label).toBe(edited);
            // No carriage return appears that the stored value did not hold.
            expect(
              next.split("\r").length <= stored.split("\r").length,
              label,
            ).toBe(true);
            checked++;
          }
    }
    expect(values).toHaveLength(364);
    expect(checked).toBeGreaterThan(10_000);
  });
});
