import {
  type CartularyHistoryPredicateId,
  cartularyLargeGridFixture,
  cartularyHistoryPerformanceContract as contract,
} from "@cartulary/ui-contracts";
import type { Page, TestInfo } from "@playwright/test";
import { ac043FixtureDigest, resetWorkbookClientTiming } from "./timingSupport";

export type EnvelopeWorkload = Exclude<
  (typeof contract.predicates)[number]["workload"],
  "timeline_history"
>;
// One record of the reversed change set: the row version its rollback
// commits, and the pasted members its rendered cells must stop showing.
export type EnvelopeRowTarget = {
  recordId: string;
  restoredVersion: number;
  cells: Array<{ selector: string; fieldKey: string; member: string }>;
};
export type EnvelopePaintInput = {
  recordId: string;
  actorId: string;
  priorVersion: number;
  priorHistoryRefs: string[];
  priorChangeSetIds: string[];
  viewSchemaId: string;
  gridSelector: string;
  historySelector: string;
  rows: EnvelopeRowTarget[];
  // Whether the History target's cells must be rendered: the pasted
  // collection columns are hidden in the default Timeline view.
  targetCellsRequired: boolean;
  startMark: string;
  timeoutMs: number;
};
export type EnvelopePaintCompletion = {
  elapsed: number;
  rowVersion: number;
  historyRef: string;
  changeSetId: string;
  committedAt: string;
  visibleChangedRows: number;
};

// Serialized unchanged into Chromium. It stops when every change-set row that
// intersects the clipped grid viewport renders its rolled-back version without
// its pasted members, and History shows the new attributed entry, on the same
// two consecutive frames (Core 04 REQ-04-158, AC-668 workloads).
export function observeEnvelopeRollbackInBrowser(
  input: EnvelopePaintInput,
): Promise<EnvelopePaintCompletion> {
  const origin = performance.timeOrigin;
  const deadline = performance.now() + input.timeoutMs;
  const fixedGrid = document.querySelector<HTMLElement>(input.gridSelector);
  if (!fixedGrid)
    return Promise.reject(new Error("Envelope measurement grid is missing"));
  const fixedNodes = new Set<HTMLElement>([
    fixedGrid,
    ...fixedGrid.querySelectorAll<HTMLElement>("*"),
  ]);
  for (
    let parent = fixedGrid.parentElement;
    parent;
    parent = parent.parentElement
  )
    fixedNodes.add(parent);
  const scroll = [...fixedNodes]
    .filter(
      (node) =>
        node.scrollHeight > node.clientHeight ||
        node.scrollWidth > node.clientWidth,
    )
    .map((node) => ({ node, left: node.scrollLeft, top: node.scrollTop }));
  const targets = new Map(input.rows.map((row) => [row.recordId, row]));
  return new Promise((resolve, reject) => {
    let prior: Element[] = [],
      priorRef = "",
      frames = 0;
    function visible(node: HTMLElement, viewport: HTMLElement) {
      if (!node.isConnected || !viewport.contains(node)) return false;
      const clip = viewport.getBoundingClientRect();
      let left = Math.max(0, clip.left),
        top = Math.max(0, clip.top),
        right = Math.min(innerWidth, clip.right),
        bottom = Math.min(innerHeight, clip.bottom);
      for (
        let ancestor: HTMLElement | null = node;
        ancestor;
        ancestor = ancestor.parentElement
      ) {
        const style = getComputedStyle(ancestor);
        if (
          ancestor.hidden ||
          ancestor.hasAttribute("inert") ||
          ancestor.getAttribute("aria-hidden") === "true" ||
          style.display === "none" ||
          style.visibility === "hidden" ||
          Number(style.opacity || 1) <= 0
        )
          return false;
        if (
          ancestor !== node &&
          style.display !== "contents" &&
          /auto|scroll|hidden|clip/u.test(
            `${style.overflow} ${style.overflowX} ${style.overflowY}`,
          )
        ) {
          const box = ancestor.getBoundingClientRect();
          left = Math.max(left, box.left);
          top = Math.max(top, box.top);
          right = Math.min(right, box.right);
          bottom = Math.min(bottom, box.bottom);
        }
      }
      const box = node.getBoundingClientRect();
      return (
        box.width > 0 &&
        box.height > 0 &&
        right > left &&
        bottom > top &&
        box.left < right &&
        box.right > left &&
        box.top < bottom &&
        box.bottom > top
      );
    }
    const tick = () => {
      if (
        performance.timeOrigin !== origin ||
        document.querySelector(input.gridSelector) !== fixedGrid ||
        innerWidth !== 1920 ||
        innerHeight !== 1080 ||
        devicePixelRatio !== 1 ||
        scroll.some(
          ({ node, left, top }) =>
            node.isConnected &&
            (node.scrollLeft !== left || node.scrollTop !== top),
        )
      ) {
        reject(
          new Error(
            "Envelope measurement document, geometry or scroll changed",
          ),
        );
        return;
      }
      const marks = performance.getEntriesByName(
        input.startMark,
        "mark",
      ) as PerformanceMark[];
      if (marks.length > 1) {
        reject(new Error("Envelope rollback action was repeated"));
        return;
      }
      const mark = marks[0];
      if (
        mark &&
        (mark.detail?.recordId !== input.recordId ||
          mark.detail.rowVersion !== input.priorVersion ||
          mark.detail.action !== "change_set" ||
          mark.detail.viewSchemaId !== input.viewSchemaId)
      ) {
        reject(new Error("Envelope rollback acceptance target does not match"));
        return;
      }
      const grid = document.querySelector<HTMLElement>(input.gridSelector);
      const history = document.querySelector<HTMLElement>(
        input.historySelector,
      );
      // Every rendered change-set row in the clipped viewport must show the
      // rolled-back revision, and none of its rendered cells a pasted member.
      // A row may lay out as `display: contents`; it intersects the viewport
      // when it or one of its cells does.
      const rendered = [
        ...(grid?.querySelectorAll<HTMLElement>("[data-grid-record-id]") ?? []),
      ].filter(
        (row) =>
          targets.has(row.dataset.gridRecordId ?? "") &&
          !!grid &&
          (visible(row, grid) ||
            [...row.querySelectorAll<HTMLElement>('[role="gridcell"]')].some(
              (cell) => visible(cell, grid),
            )),
      );
      const nodes: HTMLElement[] = [];
      let rowsReady = rendered.length > 0;
      let targetReady = false;
      for (const row of rendered) {
        const target = targets.get(row.dataset.gridRecordId ?? "");
        if (!target || !grid) {
          rowsReady = false;
          break;
        }
        const restored =
          Number(row.dataset.gridRowVersion) === target.restoredVersion;
        const cells = target.cells.map((cell) =>
          row.querySelector<HTMLElement>(cell.selector),
        );
        const cellsReady = cells.every((cell, index) => {
          const expected = target.cells[index];
          if (!cell) return true;
          return (
            !!expected &&
            cell.closest<HTMLElement>("[data-grid-field-key]")?.dataset
              .gridFieldKey === expected.fieldKey &&
            !(cell.textContent ?? "").includes(expected.member)
          );
        });
        rowsReady &&= restored && cellsReady;
        nodes.push(
          row,
          ...cells.filter((cell): cell is HTMLElement => cell != null),
        );
        if (target.recordId === input.recordId) {
          targetReady =
            restored &&
            cellsReady &&
            (!input.targetCellsRequired ||
              cells.every((cell) => !!cell && visible(cell, grid)));
        }
      }
      const version =
        targets.get(input.recordId)?.restoredVersion ?? Number.NaN;
      const entries = [
        ...(history?.querySelectorAll<HTMLElement>("[data-history-item-ref]") ??
          []),
      ].filter(
        (entry) =>
          !input.priorHistoryRefs.includes(
            entry.dataset.historyItemRef ?? "",
          ) &&
          !input.priorChangeSetIds.includes(
            entry.dataset.historyChangeSetId ?? "",
          ) &&
          !!entry.dataset.historyItemRef &&
          !!entry.dataset.historyChangeSetId &&
          entry.dataset.historyActorId === input.actorId &&
          entry.dataset.historyOperation === "rollback" &&
          Number(entry.dataset.historyRevision) === version,
      );
      // A rollback can append several logical items to the target's History,
      // one for each of its entries on that record, all in the one new change
      // set. The predicate needs one of them, with its attribution visible:
      // the newest may sit above the inspector viewport when many are added.
      const attributionOf = (item: HTMLElement) => [
        item.querySelector<HTMLElement>(":scope > strong"),
        item.querySelector<HTMLElement>(
          '[data-generated-metadata="history-actor"]',
        ),
        item.querySelector<HTMLTimeElement>(
          '[data-generated-metadata="history-time"]',
        ),
      ];
      const entry =
        new Set(entries.map((item) => item.dataset.historyChangeSetId)).size ===
        1
          ? (entries.find(
              (item) =>
                !!history &&
                attributionOf(item).every(
                  (node) =>
                    !!node &&
                    !!node.textContent?.trim() &&
                    visible(node, history),
                ),
            ) ?? entries[0])
          : undefined;
      const attribution = entry ? attributionOf(entry) : [];
      const timestamp = attribution[2]?.getAttribute("datetime");
      const ready =
        !!mark &&
        !!grid &&
        !!history &&
        history.dataset.historyRecordId === input.recordId &&
        rowsReady &&
        targetReady &&
        !!entry &&
        Number.isSafeInteger(version) &&
        version === input.priorVersion + 1 &&
        attribution.length === 3 &&
        attribution.every(
          (node) =>
            !!node && !!node.textContent?.trim() && visible(node, history),
        ) &&
        !!timestamp &&
        Number.isFinite(Date.parse(timestamp));
      const stable =
        ready && entry
          ? [
              ...nodes,
              entry,
              ...attribution.filter(
                (node): node is HTMLElement => node != null,
              ),
            ]
          : [];
      const ref = entry?.dataset.historyItemRef ?? "";
      frames = ready
        ? ref === priorRef &&
          stable.length === prior.length &&
          stable.every((node, index) => node === prior[index])
          ? frames + 1
          : 1
        : 0;
      prior = stable;
      priorRef = ready ? ref : "";
      if (frames === 2) {
        if (
          !mark ||
          !entry ||
          !timestamp ||
          !entry.dataset.historyChangeSetId
        ) {
          reject(new Error("Envelope completion lost its observation binding"));
          return;
        }
        const elapsed = performance.now() - mark.startTime;
        if (!Number.isFinite(elapsed) || elapsed < 0) {
          reject(new Error("Envelope elapsed interval is invalid"));
          return;
        }
        resolve({
          elapsed,
          rowVersion: version,
          historyRef: ref,
          changeSetId: entry.dataset.historyChangeSetId,
          committedAt: timestamp,
          visibleChangedRows: rendered.length,
        });
        return;
      }
      if (performance.now() >= deadline) {
        const unrestored = rendered.filter(
          (row) =>
            Number(row.dataset.gridRowVersion) !==
            targets.get(row.dataset.gridRecordId ?? "")?.restoredVersion,
        );
        const candidates = [
          ...(history?.querySelectorAll<HTMLElement>(
            "[data-history-item-ref]",
          ) ?? []),
        ]
          .slice(0, 3)
          .map((item) => ({
            actor: item.dataset.historyActorId === input.actorId,
            operation: item.dataset.historyOperation,
            revision: item.dataset.historyRevision,
            prior: input.priorHistoryRefs.includes(
              item.dataset.historyItemRef ?? "",
            ),
          }));
        reject(
          new Error(
            `Envelope rows and attribution did not qualify across two visible frames: ${JSON.stringify(
              {
                mark: !!mark,
                grid: !!grid,
                history: history?.dataset.historyRecordId === input.recordId,
                rendered: rendered.length,
                unrestored: unrestored.slice(0, 3).map((row) => ({
                  shown: row.dataset.gridRowVersion,
                  want: targets.get(row.dataset.gridRecordId ?? "")
                    ?.restoredVersion,
                })),
                unrestoredCount: unrestored.length,
                rowsReady,
                targetReady,
                entries: entries.length,
                candidates,
                version,
                attribution: attribution.map(
                  (node) =>
                    !!node &&
                    !!node.textContent?.trim() &&
                    !!history &&
                    visible(node, history),
                ),
              },
            )}`,
          ),
        );
        return;
      }
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  });
}

export async function measureEnvelopeRollback(
  page: Page,
  input: Omit<EnvelopePaintInput, "startMark" | "timeoutMs">,
  action: () => Promise<void>,
) {
  await resetWorkbookClientTiming(page);
  const observation = page
    .evaluate(observeEnvelopeRollbackInBrowser, {
      ...input,
      startMark: contract.start_mark,
      timeoutMs: 10_000,
    })
    .then(
      (value) => ({ value }),
      (error) => ({ error }),
    );
  await action();
  const result = await observation;
  if ("error" in result) throw result.error;
  return result.value;
}

export async function attachEnvelopeObservation(
  testInfo: TestInfo,
  predicate: (typeof contract.predicates)[number] & {
    workload: EnvelopeWorkload;
  },
  target?: {
    recordId: string;
    actorId: string;
    priorVersion: number;
    changedRecords: number;
    restoredLinks: number;
  },
  completion?: EnvelopePaintCompletion,
  failureReason?: string,
) {
  const elapsed = completion?.elapsed ?? null;
  const predicateId: CartularyHistoryPredicateId = predicate.predicate_id;
  const observation = {
    schema_id: "cartulary.frontend_measurement_observation.v4",
    fixture_profile_id: "timeline_large_grid_snapshot_v2",
    criterion_id: predicate.criterion_id,
    predicate_id: predicateId,
    fixture_id: cartularyLargeGridFixture.fixtureId,
    fixture_digest: ac043FixtureDigest(),
    measurement_policy_id: contract.measurement_policy_id,
    threshold_ms: contract.threshold_ms,
    warmup_samples: 0,
    measured_samples: completion ? 1 : 0,
    statistics: { kind: "single", elapsed_ms: elapsed },
    outcome:
      process.env.CARTULARY_BROWSER_RESOURCE_PROFILE_ID !==
      "browser_measurement_quiet"
        ? "environment_not_qualified"
        : failureReason || elapsed === null
          ? "incomplete"
          : elapsed < contract.threshold_ms
            ? "passed"
            : "threshold_failed",
    traffic: {
      counts: [
        {
          fact_id: "analyst_sessions",
          value: cartularyLargeGridFixture.analystSessions,
        },
        {
          fact_id: "background_sessions",
          value: cartularyLargeGridFixture.backgroundSessions,
        },
      ],
      rates: [
        {
          fact_id: "background_updates_per_second",
          value: cartularyLargeGridFixture.backgroundUpdatesPerSecond,
        },
      ],
      conditions: [
        { fact_id: "presence_enabled", value: true },
        { fact_id: "target_row_excluded", value: true },
      ],
    },
    samples: completion
      ? [
          {
            sample_index: 0,
            warmup: false,
            total_ms: completion.elapsed,
            stages_ms: [],
          },
        ]
      : [],
    predicate_evidence:
      completion && target
        ? {
            schema_id: "cartulary.envelope_rollback_measurement_proof.v1",
            kind: "envelope_rollback",
            workload: predicate.workload,
            action_kind: predicate.action,
            record_id: target.recordId,
            actor_user_id: target.actorId,
            row_version: completion.rowVersion,
            prior_row_version: target.priorVersion,
            view_schema_id: predicate.view_schema_id,
            changed_records: target.changedRecords,
            visible_changed_rows: completion.visibleChangedRows,
            restored_links: target.restoredLinks,
            consecutive_frames: 2,
            new_history_entry: true,
            attribution_verified: true,
            binding_stable: true,
            geometry_unchanged: true,
            grid_scroll_unchanged: true,
            action_driver: contract.action_driver,
            inspector_scroll_policy: contract.inspector_scroll_policy,
            action_count: 1,
            viewport_width: 1920,
            viewport_height: 1080,
            device_scale_factor: 1,
          }
        : null,
    ...(failureReason ? { failure_reason: failureReason } : {}),
  };
  await testInfo.attach(`${observation.schema_id}.${predicateId}`, {
    body: JSON.stringify(observation),
    contentType: "application/json",
  });
}
