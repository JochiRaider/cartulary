import { describe, expect, it, vi } from "vitest";
import { WorkbookWorkspaceSeedHandOff } from "./WorkbookWorkspaceSeedHandOff";

const workspace = {
  kind: "extension_workspace",
  extension_profile_id: "profile_a",
  workspace_key: "workspace_a",
} as const;
const otherWorkspace = { ...workspace, workspace_key: "workspace_b" } as const;
const seed = { entry_target: "target.a", value: "192.0.2.1" };

describe("workspace seed hand-off", () => {
  it("binds an offer to its incident and workspace and hands it over once", () => {
    const handOff = new WorkbookWorkspaceSeedHandOff();
    const port = handOff.port("incident-1", workspace);
    expect(handOff.port("incident-1", workspace)).toBe(port);
    handOff.offerSeed("incident-1", workspace, seed);
    expect(handOff.port("incident-2", workspace).take()).toBeNull();
    expect(handOff.port("incident-1", otherWorkspace).take()).toBeNull();
    const pending = port.pending();
    expect(pending).toEqual(seed);
    // The snapshot keeps its identity until the offer changes.
    expect(port.pending()).toBe(pending);
    expect(port.take()).toEqual(seed);
    expect(port.take()).toBeNull();
    expect(port.pending()).toBeNull();
  });

  it("copies exactly the entry target and value", () => {
    const handOff = new WorkbookWorkspaceSeedHandOff();
    const extended = { ...seed, record_id: "record-A", label: "Record A" };
    handOff.offerSeed("incident-1", workspace, extended);
    expect(handOff.port("incident-1", workspace).take()).toStrictEqual(seed);
  });

  it("replaces an earlier offer and discards only the offer a token names", () => {
    const handOff = new WorkbookWorkspaceSeedHandOff();
    const port = handOff.port("incident-1", workspace);
    const first = handOff.offerSeed("incident-1", workspace, seed);
    const second = handOff.offerSeed("incident-1", workspace, {
      ...seed,
      value: "192.0.2.2",
    });
    handOff.discard(first);
    expect(port.pending()?.value).toBe("192.0.2.2");
    handOff.discard(second);
    expect(port.take()).toBeNull();
    handOff.offerSeed("incident-1", workspace, seed);
    handOff.discard();
    expect(port.take()).toBeNull();
  });

  it("reports every change of the pending seed to subscribers", () => {
    const handOff = new WorkbookWorkspaceSeedHandOff();
    const port = handOff.port("incident-1", workspace);
    const listener = vi.fn();
    const unsubscribe = port.subscribe(listener);
    const token = handOff.offerSeed("incident-1", workspace, seed);
    expect(listener).toHaveBeenCalledTimes(1);
    port.take();
    expect(listener).toHaveBeenCalledTimes(2);
    handOff.discard(token);
    expect(listener).toHaveBeenCalledTimes(2);
    handOff.offerSeed("incident-1", workspace, seed);
    handOff.discard();
    expect(listener).toHaveBeenCalledTimes(4);
    unsubscribe();
    handOff.offerSeed("incident-1", workspace, seed);
    expect(listener).toHaveBeenCalledTimes(4);
  });
});
