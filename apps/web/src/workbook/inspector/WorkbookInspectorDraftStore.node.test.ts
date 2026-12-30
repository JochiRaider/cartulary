import {
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import { expect, it } from "vitest";
import { taskAuthority, taskRow } from "../../testing/taskWorkbookTestSupport";
import { ownerAuthorityPortFake } from "../../testing/workbookAuthorizationTestSupport";
import { WorkbookExplicitPatchOwner } from "../runtime/WorkbookExplicitPatchOwner";
import { prepareWorkbookInspectorChange } from "./prepareWorkbookInspectorChange";
import { WorkbookInspectorDraftStore } from "./WorkbookInspectorDraftStore";
import { workbookInspectorOrdinaryAttention } from "./workbookInspectorOrdinaryAttention";

const identity = {
  viewSchemaId: "cartulary.view.task_requests.v1",
  recordId: taskRow().record_id,
  fieldKey: "task.title",
  action: "value",
};
function fixture() {
  const store = new WorkbookInspectorDraftStore();
  store.setAuthority(taskAuthority);
  return store;
}
it("retains original raw intent and review dependencies independently from saved row objects", () => {
  const store = fixture(),
    row = taskRow();
  store.update(identity, row, "  unfinished\n", "first");
  const patches = new WorkbookExplicitPatchOwner(
    taskAuthority.incidentId,
    {
      create: () => {
        throw new Error("Attention must not create an attempt");
      },
    },
    ownerAuthorityPortFake({ read: async () => null }),
    {
      coordinate: async () => ({ kind: "settled", minimumRowVersion: 0 }),
      registerConflict: () => {},
      accepted: () => {},
    },
  );
  const attention = (saved: typeof row, reviewRequiredFor?: () => boolean) =>
    workbookInspectorOrdinaryAttention(
      store,
      patches,
      identity.viewSchemaId,
      saved,
      reviewRequiredFor,
    );
  // An attached editor presents its own draft. The owner lists the draft
  // once the editor detaches with it unsaved.
  expect(attention(row)).toEqual([]);
  store.detach("first");
  expect(attention(row)[0]?.category).toBe("draft");
  const replaced = structuredClone(row);
  replaced.row_version++;
  replaced.cells["task.status"] = { value: "blocked" };
  expect(store.staleFields(identity, replaced, ["task.title"])).toEqual([]);
  expect(
    attention(
      replaced,
      () => store.staleFields(identity, replaced, ["task.status"]).length > 0,
    )[0]?.category,
  ).toBe("review");
  replaced.cells["task.title"] = { value: "Concurrent title" };
  expect(store.staleFields(identity, replaced, ["task.title"])).toEqual([
    "task.title",
  ]);
  expect(attention(replaced)[0]?.category).toBe("review");
  expect(store.read(identity)?.baseline.row_version).toBe(7);
  expect(store.read(identity)?.value).toBe("  unfinished\n");
  store.review(identity, replaced, "task.title", true);
  expect(store.staleFields(identity, replaced, ["task.title"])).toEqual([]);
  expect(store.read(identity)?.value).toBe("  unfinished\n");
  const current = attention(replaced);
  expect(current[0]?.category).toBe("draft");
  store.update(
    { ...identity, recordId: "another-record" },
    { ...row, record_id: "another-record" },
    "unrelated",
    "other",
  );
  expect(current[0]?.isCurrent()).toBe(true);
  // Resuming the draft in an editor retires the entry: the editor presents
  // the draft from then on.
  store.resume(identity, "first");
  expect(current[0]?.isCurrent()).toBe(false);
  expect(attention(replaced)).toEqual([]);
  store.update(identity, replaced, "new selected draft", "first");
  store.detach("first");
  const afterEdit = attention(replaced);
  expect(afterEdit[0]?.category).toBe("draft");
  store.setAuthority(null);
  expect(afterEdit[0]?.isCurrent()).toBe(false);
  expect(attention(replaced)).toEqual([]);
});
it("requires explicit resumption and never lets another record or attachment consume raw work", () => {
  const store = fixture(),
    row = taskRow();
  store.update(identity, row, "first", "first");
  store.detach("first");
  store.update(identity, row, "accidental", "second");
  expect(store.read(identity)?.value).toBe("first");
  store.resume(identity, "second");
  store.update(
    identity,
    { ...row, record_id: "different" },
    "wrong target",
    "second",
  );
  expect(store.read(identity)?.value).toBe("first");
  store.update(identity, row, null, "second");
  expect(store.read(identity)?.value).toBeNull();
});
it("clears only the dispatched authoring revision and preserves later typing", () => {
  const store = fixture(),
    row = taskRow();
  store.update(identity, row, "sent", "form");
  const captured = store.capture(identity);
  store.update(identity, row, "newer", "form");
  store.acknowledge(captured);
  expect(store.read(identity)?.value).toBe("newer");
  store.acknowledge(store.capture(identity));
  expect(store.read(identity)).toBeNull();
  // A draft is an unsaved change: a first value equal to the accepted one
  // makes none, and a draft that returns to it stays until it is retired.
  const accepted = row.cells["task.title"].value;
  store.update(identity, row, accepted, "form");
  expect(store.read(identity)).toBeNull();
  const unset = { ...identity, fieldKey: "task.unset" };
  const unsetRow = {
    ...row,
    cells: { ...row.cells, [unset.fieldKey]: { value: null } },
  };
  store.update(unset, unsetRow, null, "form");
  expect(store.read(unset)).toBeNull();
  store.update(unset, unsetRow, "", "form");
  expect(store.read(unset)?.value).toBe("");
  store.update(identity, row, `${accepted} changed`, "form");
  store.update(identity, row, accepted, "form");
  expect(store.read(identity)?.value).toBe(accepted);
});
it("conceals suspended drafts and retires them across incident or account replacement", () => {
  for (const replacement of [
    { ...taskAuthority, actorId: "other" },
    { ...taskAuthority, incidentId: "other" },
  ]) {
    const store = fixture();
    store.update(identity, taskRow(), "protected", "form");
    store.setAuthority(null);
    expect(store.read(identity)).toBeNull();
    store.setAuthority(taskAuthority);
    expect(store.read(identity)?.value).toBe("protected");
    expect(store.read(identity)?.attachment).toBeNull();
    store.setAuthority({ ...taskAuthority, closed: true });
    expect(store.canAuthor()).toBe(false);
    store.setAuthority(replacement);
    store.setAuthority(taskAuthority);
    expect(store.read(identity)).toBeNull();
  }
});
it("admits only the frozen existing-record capabilities while preserving create-only contracts", () => {
  let refused = 0;
  for (const contract of listViewContracts())
    for (const field of contract.fields)
      if (!field.patchWritable) {
        expect(
          prepareWorkbookInspectorChange(
            field,
            "value",
            "add",
            contract.viewSchemaId,
          ),
          `${contract.viewSchemaId} ${field.fieldKey}`,
        ).toEqual({ error: "This field is unavailable for editing." });
        refused++;
      }
  expect(listViewContracts()).toHaveLength(17);
  // Every non-patchable field is refused above; how many exist is contract data.
  expect(refused).toBeGreaterThan(0);
  const host = requireViewContract("cartulary.view.hosts.v1");
  const fqdn = host.fieldMap["host.fqdn"];
  if (!fqdn) throw new Error("Missing FQDN contract");
  expect(fqdn.createWritable).toBe(true);
  expect(fqdn.patchWritable).toBe(false);
  expect(
    prepareWorkbookInspectorChange(
      fqdn,
      "host.example",
      "add",
      host.viewSchemaId,
    ),
  ).toEqual({ error: "This field is unavailable for editing." });
});
it("validates scalar values and explicit clearing without mutating rough authoring", () => {
  const host = requireViewContract("cartulary.view.hosts.v1"),
    field = host.fieldMap["host.location"];
  if (!field) throw new Error("Missing location contract");
  expect(
    prepareWorkbookInspectorChange(field, null, "add", host.viewSchemaId)
      .change,
  ).toEqual({ field_key: field.fieldKey, value: null });
  expect(
    prepareWorkbookInspectorChange(
      field,
      "  Office  ",
      "add",
      host.viewSchemaId,
    ).change,
  ).toEqual({ field_key: field.fieldKey, value: "Office" });
  const timestamp = requireViewContract("cartulary.view.task_requests.v1")
    .fieldMap["task.completed_at"];
  if (!timestamp) throw new Error("Missing timestamp contract");
  expect(
    prepareWorkbookInspectorChange(
      timestamp,
      "2026-02-31T12:00:00Z",
      "add",
      identity.viewSchemaId,
    ).error,
  ).toBe(
    "Enter a timestamp with a time zone, for example 2026-09-12T14:30:00Z.",
  );
});

it("preserves exact direct reference input and rejects implicit clearing", () => {
  const visited: string[] = [];
  for (const contract of listViewContracts())
    for (const field of contract.fields.filter(
      (field) => field.patchWritable && field.directReferenceContractId,
    )) {
      visited.push(field.fieldKey);
      const id = "00000000-0000-4000-8000-000000000905";
      for (const raw of ["", " ", ` ${id}`, `${id} `, "Display label"])
        expect(
          prepareWorkbookInspectorChange(
            field,
            raw,
            "add",
            contract.viewSchemaId,
          ),
          `${field.fieldKey} ${JSON.stringify(raw)}`,
        ).toEqual({ error: "Enter or select a reference." });
      expect(
        prepareWorkbookInspectorChange(field, id, "add", contract.viewSchemaId)
          .change,
      ).toEqual({ field_key: field.fieldKey, value: id });
      const clear = prepareWorkbookInspectorChange(
        field,
        null,
        "add",
        contract.viewSchemaId,
      );
      if (field.clearable)
        expect(clear.change).toEqual({
          field_key: field.fieldKey,
          value: null,
        });
      else
        expect(clear, field.fieldKey).toEqual({
          error: "This field cannot be cleared.",
        });
    }
  expect([...visited].sort()).toEqual([
    "decision.owner_user_id",
    "evidence.collector_party_id",
    "evidence.owner_user_id",
    "evidence.source_party_id",
    "finding.owner_user_id",
    "handoff.incoming_owner_user_id",
    "handoff.outgoing_owner_user_id",
    "lesson.owner_user_id",
    "status_review.review_owner_user_id",
    "task.decision_record_id",
    "task.owner_user_id",
    "task.requester_party_id",
  ]);
});
