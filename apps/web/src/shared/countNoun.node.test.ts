import { expect, it } from "vitest";
import { countNoun } from "./countNoun";

it("countNoun gives zero, one and two their noun in the right number", () => {
  expect(countNoun(0, "table", "tables")).toBe("0 tables");
  expect(countNoun(1, "table", "tables")).toBe("1 table");
  expect(countNoun(2, "vertex", "vertices")).toBe("2 vertices");
});
