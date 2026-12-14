import type {
  QueryWorkbookViewResponse,
  ViewRow,
} from "@cartulary/protocol-ts/http";
import { scrollGridTargetIntoView } from "@cartulary/test-utils/grid";
import {
  cartularyHistoryPerformanceContract as contract,
  dataTestIdSelector,
  entityInspectButtonTestId,
  gridShellTestId,
  rowCellTestId,
  rowHistoryActionTestId,
  rowHistoryItemTestId,
  rowHistoryOpenButtonTestId,
  rowHistoryPanelTestId,
  rowHistoryRollbackConfirmButtonTestId,
  timelineMutationSubstrateReadyTestId,
  workbookPresenceSummaryTestId,
} from "@cartulary/ui-contracts";
import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, TestInfo } from "@playwright/test";
import { csrfHeaders } from "../support/auth/browserSession";
import type { FixtureActorCredentials } from "../support/auth/sessions";
import { readCurrentSession } from "../support/auth/sessions";
import { collectionItems } from "../support/entities/mentions";
import {
  type Ac043TrafficDriver,
  prepareAc043Snapshot,
  startAc043SnapshotTraffic,
} from "../support/performance/ac043Snapshot";
import type { OwnedBrowserScope } from "../support/runtime/cleanup";
import { apiBase } from "../support/runtime/configuration";
import { uniqueTxn } from "../support/runtime/fixtureIdentity";
import { publicHttpOperation } from "../support/transport/publicHttpOperationClient";
import {
  atJsonOrigin,
  type JsonRequestContextLike,
} from "../support/transport/publicJsonClient";
import { fetchFullRecordHistory } from "../support/workbook/history";
import { clickTimelineRowAction } from "../support/workbook/rowMutations";
import {
  attachEnvelopeObservation,
  type EnvelopeRowTarget,
  type EnvelopeWorkload,
  measureEnvelopeRollback,
} from "./envelopeRollbackTimingSupport";
import { expect, test } from "./fixtures";

test.use({
  viewport: { width: 1920, height: 1080 },
  deviceScaleFactor: 1,
  actionTimeout: 10_000,
  navigationTimeout: 30_000,
});
test.describe.configure({ mode: "serial", timeout: 15 * 60 * 1_000 });

const envelope = contract.envelope;

// Preparation writes up to the envelope limits through ordinary routes; they
// are untimed, so they wait longer than the measured actions' action timeout.
const preparationRequestTimeoutMs = 180_000;

function preparationRequest(page: Page): JsonRequestContextLike {
  return atJsonOrigin(
    {
      fetch: (url, options) =>
        page.request.fetch(url, {
          ...options,
          timeout: preparationRequestTimeoutMs,
        }),
    },
    apiBase,
  );
}
type EnvelopePredicate = Extract<
  (typeof contract.predicates)[number],
  { workload: EnvelopeWorkload }
>;

// ordinal is the workload's one-based three-digit NNN.
function ordinal(index: number) {
  return String(index + 1).padStart(3, "0");
}

// cellShows reports whether a query cell holds the exact member string.
function cellShows(row: ViewRow, fieldKey: string, member: string) {
  return JSON.stringify(row.cells[fieldKey] ?? null).includes(
    JSON.stringify(member),
  );
}

function textCell(row: ViewRow, fieldKey: string) {
  const value = row.cells[fieldKey]?.value;
  if (typeof value !== "string" || value === "")
    throw new Error(`Envelope row ${row.record_id} has no ${fieldKey}`);
  return value;
}

// matchedRows checks that a create-or-upsert paste updated exactly the given
// records, matched by their identifier, and returns the committed rows.
function matchedRows(
  sources: readonly ViewRow[],
  committed: readonly ViewRow[],
  matchFieldKey: string,
) {
  const byRecord = rowsById(committed);
  expect(committed.map((row) => row.record_id).sort()).toEqual(
    sources.map((row) => row.record_id).sort(),
  );
  return sources.map((source) => {
    const row = byRecord.get(source.record_id);
    if (
      !row ||
      textCell(row, matchFieldKey) !== textCell(source, matchFieldKey)
    )
      throw new Error("Envelope paste did not match its record");
    return row;
  });
}

function resolvedTo(row: ViewRow, fieldKey: string, rawText: string) {
  return collectionItems(row, fieldKey).find(
    (item) => item.raw_text === rawText,
  )?.resolved_record_id;
}

// leadingRows reads the first rows of a sheet in its default order, or all of
// them when count is null.
async function leadingRows(
  page: Page,
  incidentId: string,
  viewSchemaId: string,
  count: number | null,
) {
  const rows: ViewRow[] = [];
  let cursor: string | null = null;
  do {
    const response = await publicHttpOperation({
      body: {
        limit: envelope.max_paste_rows,
        ...(cursor === null ? {} : { cursor_token: cursor }),
      },
      operationID: "queryWorkbookView",
      pathParameters: { incident_id: incidentId, view_schema_id: viewSchemaId },
      request: preparationRequest(page),
    });
    if (!response.ok)
      throw new Error(
        `Envelope ${viewSchemaId} query failed with HTTP ${response.status}`,
      );
    const payload: QueryWorkbookViewResponse = response.payload;
    rows.push(...payload.data.rows);
    cursor = payload.meta.paging?.has_more
      ? (payload.meta.paging.next_cursor ?? null)
      : null;
  } while (cursor !== null && (count === null || rows.length < count));
  if (count === null) return rows;
  if (rows.length < count)
    throw new Error(`Envelope ${viewSchemaId} has fewer than ${count} rows`);
  return rows.slice(0, count);
}

// paste sends one ordinary clipboard paste and returns its committed rows.
type PasteViewSchemaId =
  | typeof timelineViewSchemaId
  | typeof hostsViewSchemaId
  | typeof identitiesViewSchemaId;

type PasteTarget =
  | { kind: "create" }
  | { kind: "record"; record_id: string; base_row_version: number };

function nonEmpty<T>(values: readonly T[]): [T, ...T[]] {
  const [first, ...rest] = values;
  if (first === undefined) throw new Error("Envelope paste is empty");
  return [first, ...rest];
}

async function paste(
  page: Page,
  incidentId: string,
  viewSchemaId: PasteViewSchemaId,
  columns: readonly string[],
  lines: readonly string[],
  targets: ViewRow[] | "create",
) {
  const response = await publicHttpOperation({
    body: {
      view_schema_id: viewSchemaId,
      client_txn_id: uniqueTxn("envelope-paste"),
      clipboard_text: lines.join("\n"),
      format: "tsv",
      header_mode: "none",
      start_field_key: nonEmpty(columns)[0],
      columns: nonEmpty(columns),
      targets: nonEmpty<PasteTarget>(
        targets === "create"
          ? lines.map(() => ({ kind: "create" }))
          : targets.map((row) => ({
              kind: "record",
              record_id: row.record_id,
              base_row_version: row.row_version,
            })),
      ),
    },
    headers: await csrfHeaders(page),
    operationID: "pasteWorkbookClipboard",
    pathParameters: { incident_id: incidentId, view_schema_id: viewSchemaId },
    request: preparationRequest(page),
  });
  if (!response.ok)
    throw new Error(
      `Envelope ${viewSchemaId} paste failed with HTTP ${response.status}`,
    );
  const data = response.payload.data;
  expect(data.conflicts ?? []).toHaveLength(0);
  expect(data.rows).toHaveLength(lines.length);
  if (!data.change_set_id)
    throw new Error(`Envelope ${viewSchemaId} paste committed no change set`);
  return { changeSetId: data.change_set_id, rows: data.rows };
}

function rowsById(rows: readonly ViewRow[]) {
  return new Map(rows.map((row) => [row.record_id, row]));
}

// One prepared envelope workload: its History target, the change set the
// reviewer reverses, and the reads that confirm the reversal afterwards.
type PreparedEnvelope = {
  historyRecordId: string;
  historyRowVersion: number;
  changeSetId: string;
  rows: EnvelopeRowTarget[];
  targetCellsRequired: boolean;
  excludedTimeline: Set<string>;
  restoredLinks: number;
  openHistory: () => Promise<void>;
  confirmRestored: () => Promise<void>;
};

async function prepareTimelinePaste(
  page: Page,
  incidentId: string,
): Promise<PreparedEnvelope> {
  const workload = envelope.timeline_paste;
  const hosts = await leadingRows(
    page,
    incidentId,
    hostsViewSchemaId,
    workload.rows,
  );
  const identities = await leadingRows(
    page,
    incidentId,
    identitiesViewSchemaId,
    workload.rows,
  );
  const hostAlias = (index: number) =>
    `${workload.host_alias_prefix}${ordinal(index)}`;
  const userAlias = (index: number) =>
    `${workload.identity_alias_prefix}${ordinal(index)}`;
  // Hosts and Identities pastes upsert by exact match (Core 02 §8.2), so each
  // row names its record by hostname or UPN.
  const hostPaste = await paste(
    page,
    incidentId,
    hostsViewSchemaId,
    [workload.host_match_field_key, "host.aliases"],
    hosts.map(
      (row, index) =>
        `${textCell(row, workload.host_match_field_key)}\t${hostAlias(index)}`,
    ),
    "create",
  );
  matchedRows(hosts, hostPaste.rows, workload.host_match_field_key);
  const identityPaste = await paste(
    page,
    incidentId,
    identitiesViewSchemaId,
    [workload.identity_match_field_key, "identity.aliases"],
    identities.map(
      (row, index) =>
        `${textCell(row, workload.identity_match_field_key)}\t${userAlias(index)}`,
    ),
    "create",
  );
  matchedRows(
    identities,
    identityPaste.rows,
    workload.identity_match_field_key,
  );
  const timeline = await leadingRows(
    page,
    incidentId,
    timelineViewSchemaId,
    workload.rows,
  );
  const members = timeline.map((_, index) => [
    workload.tag,
    hostAlias(index),
    userAlias(index),
  ]);
  const pasted = await paste(
    page,
    incidentId,
    timelineViewSchemaId,
    workload.field_keys,
    members.map((row) => row.join("\t")),
    timeline,
  );
  const committed = rowsById(pasted.rows);
  const [tags, hostRefs, identityRefs] = workload.field_keys;
  const rows = timeline.map((source, index) => {
    const row = committed.get(source.record_id);
    if (!row) throw new Error("Timeline envelope paste lost a target row");
    expect(cellShows(row, tags, workload.tag)).toBe(true);
    expect(resolvedTo(row, hostRefs, hostAlias(index))).toBe(
      hosts[index]?.record_id,
    );
    expect(resolvedTo(row, identityRefs, userAlias(index))).toBe(
      identities[index]?.record_id,
    );
    return {
      recordId: row.record_id,
      restoredVersion: row.row_version + 1,
      cells: workload.field_keys.map((fieldKey, field) => ({
        fieldKey,
        selector: dataTestIdSelector(rowCellTestId(row.record_id, fieldKey)),
        member: members[index]?.[field] ?? "",
      })),
    };
  });
  const target = committed.get(timeline[0]?.record_id ?? "");
  if (!target) throw new Error("Timeline envelope target is missing");
  return {
    historyRecordId: target.record_id,
    historyRowVersion: target.row_version,
    changeSetId: pasted.changeSetId,
    rows,
    targetCellsRequired: false,
    excludedTimeline: new Set(timeline.map((row) => row.record_id)),
    restoredLinks: 0,
    openHistory: () =>
      clickTimelineRowAction(
        page,
        target.record_id,
        rowHistoryOpenButtonTestId(target.record_id),
      ),
    confirmRestored: async () => {
      const restored = rowsById(
        await leadingRows(
          page,
          incidentId,
          timelineViewSchemaId,
          workload.rows,
        ),
      );
      for (const [index, expected] of rows.entries()) {
        const row = restored.get(expected.recordId);
        expect(row?.row_version).toBe(expected.restoredVersion);
        for (const cell of expected.cells)
          expect(
            row && cellShows(row, cell.fieldKey, cell.member),
            `${ordinal(index)} ${cell.fieldKey}: ${JSON.stringify(row?.cells[cell.fieldKey] ?? null).slice(0, 600)}`,
          ).toBe(false);
      }
    },
  };
}

async function openHostHistory(page: Page, recordId: string) {
  const targetTestId = entityInspectButtonTestId("host", recordId);
  await scrollGridTargetIntoView({
    page,
    surface: hostsViewSchemaId,
    targetTestId,
  });
  await page.getByTestId(targetTestId).click();
  await page
    .getByRole("button", { name: "Open history", exact: true })
    .press("Enter");
}

async function prepareHostPaste(
  page: Page,
  incidentId: string,
): Promise<PreparedEnvelope> {
  const workload = envelope.host_paste;
  const hosts = await leadingRows(
    page,
    incidentId,
    hostsViewSchemaId,
    workload.rows,
  );
  const alias = (index: number) => `${workload.alias_prefix}${ordinal(index)}`;
  const pasted = await paste(
    page,
    incidentId,
    hostsViewSchemaId,
    [workload.match_field_key, workload.field_key],
    hosts.map(
      (row, index) =>
        `${textCell(row, workload.match_field_key)}\t${alias(index)}`,
    ),
    "create",
  );
  const committed = rowsById(
    matchedRows(hosts, pasted.rows, workload.match_field_key),
  );
  const rows = hosts.map((source, index) => {
    const row = committed.get(source.record_id);
    if (!row) throw new Error("Host envelope paste lost a target row");
    expect(cellShows(row, workload.field_key, alias(index))).toBe(true);
    return {
      recordId: row.record_id,
      restoredVersion: row.row_version + 1,
      cells: [
        {
          fieldKey: workload.field_key,
          selector: dataTestIdSelector(
            rowCellTestId(row.record_id, workload.field_key),
          ),
          member: alias(index),
        },
      ],
    };
  });
  const target = committed.get(hosts[0]?.record_id ?? "");
  if (!target) throw new Error("Host envelope target is missing");
  return {
    historyRecordId: target.record_id,
    historyRowVersion: target.row_version,
    changeSetId: pasted.changeSetId,
    rows,
    targetCellsRequired: true,
    excludedTimeline: new Set(),
    restoredLinks: 0,
    openHistory: () => openHostHistory(page, target.record_id),
    confirmRestored: async () => {
      const restored = rowsById(
        await leadingRows(page, incidentId, hostsViewSchemaId, workload.rows),
      );
      for (const [index, expected] of rows.entries()) {
        const row = restored.get(expected.recordId);
        expect(row?.row_version).toBe(expected.restoredVersion);
        expect(
          row && cellShows(row, workload.field_key, alias(index)),
          ordinal(index),
        ).toBe(false);
      }
    },
  };
}

async function prepareEntityMerge(
  page: Page,
  incidentId: string,
): Promise<PreparedEnvelope> {
  const workload = envelope.entity_merge;
  // An explicit empty alias cell refuses a Host create, so the survivor and
  // the loser with its alias are two pastes.
  const [survivor] = (
    await paste(
      page,
      incidentId,
      hostsViewSchemaId,
      ["host.display_name"],
      [workload.survivor_display_name],
      "create",
    )
  ).rows;
  const [loser] = (
    await paste(
      page,
      incidentId,
      hostsViewSchemaId,
      ["host.display_name", "host.aliases"],
      [`${workload.loser_display_name}\t${workload.loser_alias}`],
      "create",
    )
  ).rows;
  if (!survivor || !loser) throw new Error("Envelope merge hosts are missing");
  expect(textCell(survivor, "host.display_name")).toBe(
    workload.survivor_display_name,
  );
  expect(cellShows(loser, "host.aliases", workload.loser_alias)).toBe(true);
  const timeline = await leadingRows(
    page,
    incidentId,
    timelineViewSchemaId,
    workload.links,
  );
  for (
    let first = 0;
    first < timeline.length;
    first += envelope.max_paste_rows
  ) {
    const targets = timeline.slice(first, first + envelope.max_paste_rows);
    const pasted = await paste(
      page,
      incidentId,
      timelineViewSchemaId,
      [workload.link_field_key],
      targets.map(() => workload.loser_alias),
      targets,
    );
    for (const row of pasted.rows)
      expect(
        resolvedTo(row, workload.link_field_key, workload.loser_alias),
      ).toBe(loser.record_id);
  }
  const response = await publicHttpOperation({
    body: {
      loser_record_id: loser.record_id,
      survivor_base_row_version: survivor.row_version,
      loser_base_row_version: loser.row_version,
      client_txn_id: uniqueTxn("envelope-merge"),
    },
    headers: await csrfHeaders(page),
    operationID: "mergeEntityRecord",
    pathParameters: { survivor_record_id: survivor.record_id },
    request: preparationRequest(page),
  });
  if (!response.ok)
    throw new Error(`Envelope merge failed with HTTP ${response.status}`);
  const merged = response.payload.data;
  // The Go row module.revisions.integration.entity_merge_envelope_link_limit
  // proves these links are the most the REQ-02-276 envelope admits.
  expect(merged.merge_summary.repointed_link_count).toBe(workload.links);
  expect(merged.merge_summary.repointed_mention_resolution_count).toBe(
    workload.links,
  );
  const carried = (
    await leadingRows(page, incidentId, hostsViewSchemaId, null)
  ).find((row) => row.record_id === survivor.record_id);
  expect(
    carried && cellShows(carried, "host.aliases", workload.loser_alias),
  ).toBe(true);
  const survivorRow: EnvelopeRowTarget = {
    recordId: survivor.record_id,
    restoredVersion: merged.survivor_row_version + 1,
    cells: [
      {
        fieldKey: "host.aliases",
        selector: dataTestIdSelector(
          rowCellTestId(survivor.record_id, "host.aliases"),
        ),
        member: workload.loser_alias,
      },
    ],
  };
  return {
    historyRecordId: survivor.record_id,
    historyRowVersion: merged.survivor_row_version,
    changeSetId: merged.change_set_id,
    rows: [
      survivorRow,
      {
        recordId: loser.record_id,
        restoredVersion: merged.loser_row_version + 1,
        cells: [],
      },
    ],
    targetCellsRequired: true,
    excludedTimeline: new Set(timeline.map((row) => row.record_id)),
    restoredLinks: workload.links,
    openHistory: () => openHostHistory(page, survivor.record_id),
    confirmRestored: async () => {
      const hosts = rowsById(
        await leadingRows(page, incidentId, hostsViewSchemaId, null),
      );
      const restoredSurvivor = hosts.get(survivor.record_id);
      const restoredLoser = hosts.get(loser.record_id);
      expect(restoredSurvivor?.row_version).toBe(
        merged.survivor_row_version + 1,
      );
      expect(
        restoredSurvivor &&
          cellShows(restoredSurvivor, "host.aliases", workload.loser_alias),
      ).toBe(false);
      expect(restoredLoser?.row_version).toBe(merged.loser_row_version + 1);
      expect(
        restoredLoser &&
          cellShows(restoredLoser, "host.aliases", workload.loser_alias),
      ).toBe(true);
      expect(restoredLoser?.cells["host.linked_event_count"]?.value).toBe(
        workload.links,
      );
      const linked = rowsById(
        await leadingRows(
          page,
          incidentId,
          timelineViewSchemaId,
          workload.links,
        ),
      );
      for (const row of timeline)
        expect(
          resolvedTo(
            linked.get(row.record_id) ?? row,
            workload.link_field_key,
            workload.loser_alias,
          ),
        ).toBe(loser.record_id);
    },
  };
}

const preparers: Record<
  EnvelopeWorkload,
  (page: Page, incidentId: string) => Promise<PreparedEnvelope>
> = {
  timeline_paste_envelope: prepareTimelinePaste,
  host_paste_envelope: prepareHostPaste,
  entity_merge_envelope: prepareEntityMerge,
};

async function runEnvelopeMeasurement(
  browserScope: OwnedBrowserScope,
  page: Page,
  testActor: FixtureActorCredentials,
  sessionTracker: Parameters<typeof startAc043SnapshotTraffic>[1],
  info: TestInfo,
  workload: EnvelopeWorkload,
) {
  const predicate = contract.predicates.find(
    (candidate): candidate is EnvelopePredicate =>
      candidate.workload === workload,
  );
  if (predicate === undefined)
    throw new Error("Envelope predicate is not admitted");
  let traffic: Ac043TrafficDriver | null = null;
  let completion:
    | Awaited<ReturnType<typeof measureEnvelopeRollback>>
    | undefined;
  let target: Parameters<typeof attachEnvelopeObservation>[2];
  let attached = false;
  try {
    expect(info.retry).toBe(0);
    const snapshot = await prepareAc043Snapshot(page, testActor, {
      foregroundRole: contract.foreground_role,
    });
    const actor = await readCurrentSession(page);
    const prepared = await preparers[workload](page, snapshot.incidentId);
    expect(prepared.rows.length).toBe(
      {
        timeline_paste_envelope: envelope.timeline_paste.rows,
        host_paste_envelope: envelope.host_paste.rows,
        entity_merge_envelope: envelope.entity_merge.changed_rows,
      }[workload],
    );
    const before = await fetchFullRecordHistory(page, prepared.historyRecordId);
    const selected = before.items.find(
      (item) =>
        item.change_set_id === prepared.changeSetId &&
        item.available_rollback_actions.includes(predicate.action),
    );
    expect(
      selected,
      "prepared history must advertise whole-change-set rollback",
    ).toBeDefined();
    if (!selected) throw new Error("Prepared envelope rollback unavailable");
    const viewSchemaId = predicate.view_schema_id;
    await page.goto(
      viewSchemaId === timelineViewSchemaId
        ? `/?incident_id=${snapshot.incidentId}`
        : `/?incident_id=${snapshot.incidentId}&view_schema_id=${encodeURIComponent(viewSchemaId)}`,
    );
    await expect(page.getByTestId(gridShellTestId(viewSchemaId))).toBeVisible();
    if (viewSchemaId === timelineViewSchemaId)
      await expect(
        page.getByTestId(timelineMutationSubstrateReadyTestId()),
      ).toBeVisible();
    traffic = await startAc043SnapshotTraffic(
      browserScope,
      sessionTracker,
      snapshot.incidentId,
      snapshot.timelineRows.filter(
        (row) => !prepared.excludedTimeline.has(row.record_id),
      ),
      snapshot.runtime.backgroundAccounts,
      predicate.predicate_id,
    );
    expect(traffic.qualifiedBackgroundSessions).toBe(24);
    expect(traffic.sessionCount).toBe(25);
    expect(traffic.updatesPerSecond).toBe(4.8);
    const presence = page.getByTestId(workbookPresenceSummaryTestId());
    if (viewSchemaId === timelineViewSchemaId)
      await expect(presence).toHaveAttribute(
        "aria-label",
        /^24 collaborators present on this sheet/,
      );
    await prepared.openHistory();
    await expect(page.getByTestId(rowHistoryPanelTestId())).toHaveAttribute(
      "data-history-record-id",
      prepared.historyRecordId,
    );
    await page.evaluate((panelTestId) => {
      // Diagnostic only: counts how often background refreshes replace the
      // History panel or the inspector around it before the measured action.
      const probe = {
        panel: 0,
        inspector: 0,
        items: 0,
        mutations: 0,
        toggles: [] as string[],
        clicks: [] as string[],
      };
      document.addEventListener(
        "toggle",
        (event) => {
          const target = event.target;
          if (target instanceof HTMLDetailsElement)
            probe.toggles.push(
              `${target.closest("[data-history-item-ref]") ? "item" : "other"}:${target.open ? "open" : "closed"}`,
            );
        },
        true,
      );
      document.addEventListener(
        "click",
        (event) => {
          const target = event.target;
          if (target instanceof Element)
            probe.clicks.push(
              `${target.tagName}:${target.closest("[data-testid]")?.getAttribute("data-testid") ?? ""}:${(target.textContent ?? "").trim().slice(0, 30)}`,
            );
        },
        true,
      );
      (
        window as unknown as { __envelopeHistoryProbe: typeof probe }
      ).__envelopeHistoryProbe = probe;
      new MutationObserver((records) => {
        for (const record of records)
          for (const node of record.removedNodes) {
            if (!(node instanceof Element)) continue;
            probe.mutations += 1;
            if (
              node.matches(`[data-testid="${panelTestId}"]`) ||
              node.querySelector(`[data-testid="${panelTestId}"]`)
            )
              probe.panel += 1;
            if (
              node.matches("[data-history-item-ref]") ||
              node.querySelector("[data-history-item-ref]")
            )
              probe.items += 1;
            if (
              node.matches('[data-testid$="-inspector"]') ||
              node.querySelector('[data-testid$="-inspector"]')
            )
              probe.inspector += 1;
          }
      }).observe(document.body, { childList: true, subtree: true });
    }, rowHistoryPanelTestId());
    const historyProbe = () =>
      page
        .evaluate(() =>
          JSON.stringify(
            (window as unknown as { __envelopeHistoryProbe?: unknown })
              .__envelopeHistoryProbe ?? null,
          ),
        )
        .catch(() => "unavailable");
    // The untimed steps before the measured confirmation use the keyboard:
    // background refreshes change the height of inspector content above
    // History, so a pointer click can land beside its target.
    const details = page
      .getByTestId(
        rowHistoryItemTestId({ historyItemRef: selected.history_item_ref }),
      )
      .locator(":scope > details");
    // History opened on this page load, so the event's disclosure is
    // collapsed: the step waits for that state and opens it.
    await expect(details).not.toHaveAttribute("open");
    await details.locator(":scope > summary").focus();
    await page.keyboard.press("Enter");
    await expect(
      details,
      `replacements: ${await historyProbe()}`,
    ).toHaveAttribute("open");
    const action = page.getByTestId(
      rowHistoryActionTestId({
        action: predicate.action,
        historyItemRef: selected.history_item_ref,
      }),
    );
    await action.focus();
    await expect(action).toBeFocused();
    await page.keyboard.press("Enter");
    const confirm = page.getByTestId(
      rowHistoryRollbackConfirmButtonTestId({
        action: predicate.action,
        historyItemRef: selected.history_item_ref,
      }),
    );
    await confirm.waitFor({ state: "attached" }).catch(async (error) => {
      const panel = await page
        .getByTestId(rowHistoryPanelTestId())
        .innerText()
        .catch(() => "");
      throw new Error(
        `Envelope rollback preview did not open; replacements: ${await historyProbe()}; History reads: ${panel
          .replace(/\s+/gu, " ")
          .slice(0, 1_500)}`,
        { cause: error },
      );
    });
    await confirm.scrollIntoViewIfNeeded();
    await expect(confirm).toBeVisible();
    await expect(confirm).toBeEnabled();
    if (prepared.targetCellsRequired) {
      const first = prepared.rows[0];
      for (const cell of first?.cells ?? [])
        await expect(
          page.getByTestId(rowCellTestId(first?.recordId ?? "", cell.fieldKey)),
        ).toContainText(cell.member);
    }
    await confirm.focus();
    await expect(confirm).toBeFocused();
    target = {
      recordId: prepared.historyRecordId,
      actorId: actor.user_id,
      priorVersion: prepared.historyRowVersion,
      changedRecords: prepared.rows.length,
      restoredLinks: prepared.restoredLinks,
    };
    completion = await measureEnvelopeRollback(
      page,
      {
        recordId: prepared.historyRecordId,
        actorId: actor.user_id,
        priorVersion: prepared.historyRowVersion,
        priorHistoryRefs: before.items.map((item) => item.history_item_ref),
        priorChangeSetIds: before.items.map((item) => item.change_set_id),
        viewSchemaId,
        gridSelector: dataTestIdSelector(gridShellTestId(viewSchemaId)),
        historySelector: dataTestIdSelector(rowHistoryPanelTestId()),
        rows: prepared.rows,
        targetCellsRequired: prepared.targetCellsRequired,
      },
      () => page.keyboard.press("Enter"),
    );
    const after = await fetchFullRecordHistory(page, prepared.historyRecordId);
    const appended = after.items.filter(
      (item) =>
        !before.items.some(
          (old) => old.history_item_ref === item.history_item_ref,
        ),
    );
    expect(appended.length).toBeGreaterThan(0);
    for (const item of appended)
      expect(item).toMatchObject({
        change_set_id: completion.changeSetId,
        actor_user_id: actor.user_id,
        committed_at: completion.committedAt,
        operation: "rollback",
      });
    expect(
      appended.find((item) => item.history_item_ref === completion?.historyRef),
    ).toMatchObject({
      history_item_ref: completion.historyRef,
      change_set_id: completion.changeSetId,
      actor_user_id: actor.user_id,
      revision_no: completion.rowVersion,
      committed_at: completion.committedAt,
      operation: "rollback",
    });
    await prepared.confirmRestored();
    await traffic.stop();
    traffic = null;
    await attachEnvelopeObservation(info, predicate, target, completion);
    attached = true;
    expect(completion.elapsed).toBeLessThan(contract.threshold_ms);
  } catch (error) {
    if (!attached)
      await attachEnvelopeObservation(
        info,
        predicate,
        target,
        completion,
        "Envelope rollback measurement did not complete",
      );
    throw error;
  } finally {
    await traffic?.stop();
  }
}

test("measures whole-change-set rollback of the Timeline envelope paste within AC-668", async ({
  browserScope,
  page,
  testActor,
  sessionTracker,
}, info) => {
  await runEnvelopeMeasurement(
    browserScope,
    page,
    testActor,
    sessionTracker,
    info,
    "timeline_paste_envelope",
  );
});
test("measures whole-change-set rollback of the Host envelope paste within AC-668", async ({
  browserScope,
  page,
  testActor,
  sessionTracker,
}, info) => {
  await runEnvelopeMeasurement(
    browserScope,
    page,
    testActor,
    sessionTracker,
    info,
    "host_paste_envelope",
  );
});
test("measures whole-change-set rollback of the envelope merge within AC-668", async ({
  browserScope,
  page,
  testActor,
  sessionTracker,
}, info) => {
  await runEnvelopeMeasurement(
    browserScope,
    page,
    testActor,
    sessionTracker,
    info,
    "entity_merge_envelope",
  );
});
