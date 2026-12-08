import { renderHook } from "@testing-library/react";
import { expect, it } from "vitest";
import { timelineRow } from "../../testing/workbookFixtureData";
import { entityRowFromApi } from "../models/entityWorkbookModel";
import { acceptWorkbookRowObservation } from "../query/acceptWorkbookRowObservation";
import type {
  WorkbookQueryRow,
  WorkbookReadScope,
} from "../query/WorkbookQueryRow";
import {
  normalizeTimelineFullRow,
  rowFromApi,
} from "../timeline/models/timelineRowModel";
import { useRetainedInspectorRow } from "./useRetainedInspectorRow";

const originalScope: WorkbookReadScope = {
  actorId: "account-one",
  sessionIdentity: "session-one",
  incidentId: "incident",
  epoch: 0,
};
const accepted = (recordId: string, version: number, scope = originalScope) =>
  acceptWorkbookRowObservation(
    { record_id: recordId, row_version: version, cells: {} },
    scope,
  );

type RetentionProps = {
  rows: readonly WorkbookQueryRow[];
  recordId: string | null;
  scope: WorkbookReadScope | null;
  readable: boolean;
  suspended: boolean;
};

function renderRetention(initial: Partial<RetentionProps>) {
  const base: RetentionProps = {
    rows: [],
    recordId: "original",
    scope: originalScope,
    readable: true,
    suspended: false,
  };
  const hook = renderHook(
    (props: RetentionProps) =>
      useRetainedInspectorRow({ ...props, sourceRow: (row) => row }),
    { initialProps: { ...base, ...initial } },
  );
  return {
    hook,
    update: (values: Partial<RetentionProps>) =>
      hook.rerender({ ...base, ...values }),
  };
}

it("retains one inspector source across window eviction without treating absence as deletion", () => {
  const row = accepted("original", 4);
  const { hook, update } = renderRetention({ rows: [row] });
  const exposed = (expected: WorkbookQueryRow) =>
    expect(hook.result.current).toEqual({ row: expected, concealed: false });
  const none = () =>
    expect(hook.result.current).toEqual({ row: null, concealed: false });
  update({});
  exposed(row);
  update({ rows: [accepted("original", 2), accepted("wrong-record", 999)] });
  exposed(row);
  update({ recordId: "different", rows: [row] });
  none();
  update({ rows: [row] });
  // Interaction permissions and presentation resets do not change source authority.
  update({ scope: { ...originalScope } });
  exposed(row);
  const replacement = {
    ...originalScope,
    actorId: "account-two",
    sessionIdentity: "session-two",
  };
  update({ scope: replacement, rows: [{ ...row }, structuredClone(row)] });
  none();
  const fresh = accepted("original", 5, replacement);
  update({ scope: replacement, rows: [accepted("original", 99), fresh] });
  exposed(fresh);
  const revoked = { ...replacement, epoch: replacement.epoch + 1 };
  update({ scope: revoked, readable: false, rows: [fresh] });
  none();
  update({ scope: revoked, rows: [structuredClone(fresh)] });
  none();
  // Same-account reauthentication keeps independent drafts/receipts, but requires new read evidence.
  const resumed = {
    ...replacement,
    sessionIdentity: "session-three",
    epoch: 2,
  };
  update({ scope: resumed, rows: [fresh] });
  none();
  const resumedRow = accepted("original", 6, resumed);
  update({ scope: resumed, rows: [resumedRow, { ...row, row_version: 999 }] });
  exposed(resumedRow);
  update({
    scope: { ...resumed, incidentId: "other-incident" },
    rows: [resumedRow],
  });
  none();
  update({ scope: null, readable: false });
  none();
  hook.unmount();
});

it("conceals a held observation through suspension until its source accepts the record under the restored lifetime", () => {
  const row = accepted("original", 4);
  const { hook, update } = renderRetention({ rows: [row] });
  const held = (expected: WorkbookQueryRow) =>
    expect(hook.result.current).toEqual({ row: expected, concealed: true });
  expect(hook.result.current).toEqual({ row, concealed: false });
  // Suspension revokes the read scope; the subject stays, concealed.
  update({ scope: null, suspended: true });
  held(row);
  update({ scope: null, suspended: true, rows: [structuredClone(row)] });
  held(row);
  // Restoration opens a new lifetime of the same account and incident. The
  // older observation is not admitted under it, whatever the window holds.
  const restored = { ...originalScope, epoch: 1 };
  update({ scope: restored, rows: [row, accepted("original", 9)] });
  held(row);
  const reauthenticated = {
    ...originalScope,
    sessionIdentity: "session-two",
    epoch: 2,
  };
  update({ scope: reauthenticated });
  held(row);
  // The source's acceptance under the new lifetime exposes the record.
  const fresh = accepted("original", 4, reauthenticated);
  update({ scope: reauthenticated, rows: [fresh] });
  expect(hook.result.current).toEqual({ row: fresh, concealed: false });
  // A selection change settles a held subject.
  update({ scope: null, suspended: true });
  held(fresh);
  update({ scope: null, suspended: true, recordId: "different" });
  expect(hook.result.current).toEqual({ row: null, concealed: false });
  update({ scope: reauthenticated, rows: [fresh] });
  expect(hook.result.current).toEqual({ row: fresh, concealed: false });
  // Withdrawal without suspension, access loss and another account do not hold.
  update({ scope: null });
  expect(hook.result.current).toEqual({ row: null, concealed: false });
  update({ scope: reauthenticated, rows: [fresh] });
  update({ scope: null, suspended: true, readable: false });
  expect(hook.result.current).toEqual({ row: null, concealed: false });
  update({ scope: reauthenticated, rows: [fresh] });
  update({ scope: { ...reauthenticated, actorId: "account-two", epoch: 3 } });
  expect(hook.result.current).toEqual({ row: null, concealed: false });
  hook.unmount();
});

it("preserves accepted provenance through cloning and source conversions without relabeling authority", () => {
  const raw = acceptWorkbookRowObservation(
    timelineRow({
      recordId: "record",
      rowVersion: 4,
      captureState: "rough",
      summary: "Accepted",
    }),
    originalScope,
  );
  const normalized = normalizeTimelineFullRow(
    structuredClone(raw),
    "test source conversion",
  );
  expect(rowFromApi(normalized).rawRow?.observation).toEqual(raw.observation);
  const host = accepted("host", 7);
  expect(
    entityRowFromApi(structuredClone(host), "host").rawRow.observation,
  ).toEqual(host.observation);
  const reconstructed = normalizeTimelineFullRow(
    { ...raw, row_version: 99 },
    "changed source version",
  );
  expect(reconstructed.observation).toBeUndefined();
});
