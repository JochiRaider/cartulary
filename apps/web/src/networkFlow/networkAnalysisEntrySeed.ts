import { networkAnalysisWorkspaceKey } from "../extensions/extensionWorkspaceIdentities";
import { networkFlowWorkspaceEntryTargets } from "../services/networkFlowContractAdapter";

/**
 * The seed a Core record-context entry hands Network Analysis under Core 01
 * REQ-01-711 and NF-REQ-054g: exactly an entry target and a value. The
 * workspace treats both as untrusted input.
 */
export type NetworkAnalysisEntrySeed = {
  readonly entry_target: string;
  readonly value: string;
};

/**
 * The shell's side of the hand-off. `pending` reads the seed offered for this
 * incident and workspace without consuming it; `take` returns it once, then
 * null; `subscribe` reports any change to the pending seed. The seed lives in
 * memory only.
 */
export type NetworkAnalysisEntrySeedPort = {
  readonly pending: () => NetworkAnalysisEntrySeed | null;
  readonly take: () => NetworkAnalysisEntrySeed | null;
  readonly subscribe: (listener: () => void) => () => void;
};

/** One entry target the workspace implements, with its row's outcome. */
export type NetworkAnalysisEntryTarget = {
  readonly entryTarget: string;
  /** The Table 13-D filter field and operator the seed value applies. */
  readonly fieldKey: string;
  readonly op: string;
  /** The outcome description of the record-context row (Design §12.7A). */
  readonly outcome: string;
};

const outcomeDescriptions: Readonly<Record<string, string>> = {
  "network_flow.endpoint_ip": "Flows with this address as either endpoint",
};

/**
 * The declared entry targets of Network Analysis that this client
 * implements. A declared target without an outcome description is not
 * implemented, so an entry naming it is omitted.
 */
export const networkAnalysisEntryTargets: ReadonlyMap<
  string,
  NetworkAnalysisEntryTarget
> = new Map(
  networkFlowWorkspaceEntryTargets.flatMap((target) => {
    const outcome = outcomeDescriptions[target.entryTarget];
    return target.workspaceKey === networkAnalysisWorkspaceKey && outcome
      ? [
          [
            target.entryTarget,
            {
              entryTarget: target.entryTarget,
              fieldKey: target.fieldKey,
              op: target.op,
              outcome,
            },
          ] as const,
        ]
      : [];
  }),
);
