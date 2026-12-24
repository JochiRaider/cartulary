import type { HTTPOperationErrorStatus } from "@cartulary/protocol-ts/http";
import { scrollGridCellIntoView } from "@cartulary/test-utils/grid";
import {
  authTestId,
  cellPresenceMarkerTestId,
  conflictMarkerTestId,
  currentIncidentRoleTestId,
  gridCellPrimaryStateAttribute,
  gridRowTestId,
  gridRowVersionAttribute,
  gridShellTestId,
  pendingReplayCountAttribute,
  rowCellTestId,
  rowPresenceMarkerTestId,
  saveStateTestId,
  surfaceTabTestId,
  timelineScalarEditorTestId,
  workbookConflictControlTestId,
  workbookConflictLocalValueTestId,
  workbookConflictResolverTestId,
  workbookConflictSavedValueTestId,
  workbookFocusAnchorTestId,
} from "@cartulary/ui-contracts";
import {
  notesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page, Route } from "@playwright/test";
import { expect } from "@playwright/test";
import { createIncident } from "../incidents/fixtures";
import { createIncidentMemberUser } from "../incidents/memberships";
import {
  browserScopeFor,
  type OwnedBarrier,
  type OwnedBrowserScope,
} from "../runtime/cleanup";
import {
  uniqueEmail,
  uniqueIncidentKey,
  uniqueTxn,
} from "../runtime/fixtureIdentity";
import {
  installIncidentSocketMonitor,
  type SocketMessage,
} from "../transport/incidentSocket";
import {
  awaitResponseBarrier,
  checkedOperationErrorEnvelope,
  installOwnedRoute,
  type OperationFixtureErrorCode,
} from "../transport/requestInterception";
import {
  createViewRow,
  patchRecord,
  queryViewRows,
  readWorkbookMutation,
} from "../workbook/query";
import { waitForTimelinePatch } from "../workbook/rowMutations";

async function expectCurrentIncidentRole(page: Page, roleText: string) {
  const accountMenuTrigger = page.getByRole("button", {
    name: "Account and application navigation",
    exact: true,
  });
  await accountMenuTrigger.click();
  await expect(page.getByTestId(currentIncidentRoleTestId())).toHaveText(
    roleText,
  );
  await accountMenuTrigger.click();
}

type PatchCall = {
  body: Record<string, unknown>;
  recordId: string;
  status: number;
};

type PatchBehavior =
  | {
      hold: OwnedBarrier;
      hit: OwnedBarrier;
      completion: OwnedBarrier;
      call: PatchCall | null;
      recordId?: string;
      replacementConflictToken: { current: string | null };
      type: "hold";
    }
  | {
      code: PatchErrorCode;
      recordId?: string;
      status: PatchErrorStatus;
      type: "error";
    };

type PatchErrorStatus = HTTPOperationErrorStatus<"patchRecord">;
type PatchErrorCode = OperationFixtureErrorCode<
  "patchRecord",
  PatchErrorStatus
>;

type PatchBehaviorOptions = {
  recordId?: string;
};

type SessionTracker = {
  loginTrackedUser: (
    page: Page,
    details: {
      createdBy: string;
      email: string;
      password: string;
      purpose: string;
      userId: string;
    },
  ) => Promise<void>;
};

export async function openIncidentAsTrackedUserReady(
  browserScope: OwnedBrowserScope,
  sessionTracker: SessionTracker,
  options: {
    preparePage?: (page: Page) => Promise<void>;
    createdBy: string;
    email: string;
    incidentId: string;
    password: string;
    purpose: string;
    readyRecordId: string;
    userId: string;
  },
) {
  const context = await browserScope.newContext();
  const page = await context.newPage();
  await options.preparePage?.(page);
  await sessionTracker.loginTrackedUser(page, {
    createdBy: options.createdBy,
    email: options.email,
    password: options.password,
    purpose: options.purpose,
    userId: options.userId,
  });
  const socketMonitor = installIncidentSocketMonitor(page, options.incidentId);
  await page.goto(`/?incident_id=${options.incidentId}`);
  const acceptedSocket = await socketMonitor.waitForAcceptedSocket();
  await scrollGridCellIntoView({
    cellKey: "timeline.activity_synopsis_text",
    page,
    recordId: options.readyRecordId,
    surface: timelineViewSchemaId,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(options.readyRecordId, "timeline.activity_synopsis_text"),
    ),
  ).toBeVisible();
  return { acceptedSocket, page, socketMonitor };
}

type SessionRecoveryScenario = {
  createdBy: string;
  incidentKeyPrefix: string;
  localValues: readonly [string, ...string[]];
  page: Page;
  scenario: string;
  sessionTracker: SessionTracker;
  triggerRevocation: (context: {
    incidentId: string;
    member: {
      email: string;
      initial_password: string;
      user_id: string;
    };
  }) => Promise<void>;
};

export async function createTimelineRow(
  page: Page,
  incidentId: string,
  summary: string,
) {
  return createViewRow(page, incidentId, timelineViewSchemaId, {
    client_txn_id: uniqueTxn("collaboration-timeline-row"),
    "timeline.activity_synopsis_text": summary,
  });
}

export async function pendingReplayCount(page: Page): Promise<number> {
  return Number(
    await page
      .getByTestId(saveStateTestId())
      .getAttribute(pendingReplayCountAttribute),
  );
}

/** Explicit surface detachment releases presentation while retaining admitted replay units. */
export async function returnToTimelineWithRetainedWork(page: Page) {
  const retainedCount = await pendingReplayCount(page);
  await page.getByTestId(surfaceTabTestId(notesViewSchemaId)).click();
  await expect(
    page.getByTestId(gridShellTestId(notesViewSchemaId)),
  ).toBeVisible();
  await expect.poll(() => pendingReplayCount(page)).toBe(retainedCount);
  await page.getByTestId(surfaceTabTestId(timelineViewSchemaId)).click();
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();
}

async function timelineAdmissions(page: Page, recordId: string) {
  return page.evaluate(
    ({ mark, recordId }) =>
      performance
        .getEntriesByName(mark)
        .filter(
          (entry) =>
            entry instanceof PerformanceMark &&
            entry.detail?.rowKey === recordId,
        ).length,
    { mark: "cartulary.workbook.pending_unit_admitted", recordId },
  );
}

/**
 * Queue admission is local retention, and it closes the editor: the cell then
 * carries the write. Only `accepted` observes an authoritative response, and
 * `rejected` observes the cell marked with the value that was not saved. A
 * commit `refused` before admission keeps its editor, draft and focus.
 */
export async function editTimelineSummary(
  page: Page,
  recordId: string,
  value: string,
  options: {
    readonly outcome: "accepted" | "queued" | "rejected" | "refused";
    /**
     * What a rejected write leaves on its cell. A failure that names the
     * value marks the cell `invalid`; one that names none, such as a
     * transaction-id conflict, leaves the halted write `pending`.
     */
    readonly rejectedMarker?: "invalid" | "pending";
    readonly expectedQueueCount?: number;
    readonly iteration?: number;
    readonly commit?: "Enter" | "Tab";
  },
) {
  const outcome = options.outcome;
  const admissionCount = await timelineAdmissions(page, recordId);
  try {
    await scrollGridCellIntoView({
      cellKey: "timeline.activity_synopsis_text",
      page,
      recordId,
      surface: timelineViewSchemaId,
    });
    const display = page.getByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    );
    await display.click();
    const input = page.getByTestId(
      timelineScalarEditorTestId({
        fieldKey: "timeline.activity_synopsis_text",
        recordId,
        surface: "grid",
      }),
    );
    await expect(input).toBeFocused();
    const response =
      outcome === "accepted" ? waitForTimelinePatch(page, recordId) : null;
    await input.fill(value);
    await input.press(options.commit ?? "Enter");
    if (outcome === "accepted" && response !== null) {
      const envelope = await readWorkbookMutation(
        await response,
        "patchRecord",
      );
      await expect(
        page.getByTestId(gridRowTestId(timelineViewSchemaId, recordId)),
      ).toHaveAttribute(
        gridRowVersionAttribute,
        String(envelope.data.row.row_version),
      );
      await expect
        .poll(() => currentTimelineSummary(page, recordId), { timeout: 25_000 })
        .toBe(value);
    } else if (outcome === "queued") {
      await expect
        .poll(() => timelineAdmissions(page, recordId), { timeout: 25_000 })
        .toBe(admissionCount + 1);
      await expect(input).toHaveCount(0);
    } else if (outcome === "refused") {
      await expect(input).toHaveValue(value);
      await expect(input).toBeFocused();
    } else {
      await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
      await expect(input).toHaveCount(0);
      await expect(
        display.locator("xpath=ancestor::*[@role='gridcell'][1]"),
      ).toHaveAttribute(
        gridCellPrimaryStateAttribute,
        options.rejectedMarker ?? "invalid",
      );
      await expect(display).toHaveText(value);
    }
    if (options.expectedQueueCount !== undefined) {
      await expect
        .poll(() => pendingReplayCount(page))
        .toBe(options.expectedQueueCount);
    }
  } catch (cause) {
    const diagnostics = {
      iteration: options.iteration,
      recordId,
      fieldKey: "timeline.activity_synopsis_text",
      outcome,
      mountedIdentities: await mountedTimelineRecordIDs(page).catch(() => []),
      anchor: await page
        .getByTestId(workbookFocusAnchorTestId())
        .textContent()
        .catch(() => null),
      queueCount: await pendingReplayCount(page).catch(() => null),
      saveState: await page
        .getByTestId(saveStateTestId())
        .textContent()
        .catch(() => null),
      admissions: await timelineAdmissions(page, recordId).catch(() => null),
    };
    throw new Error(
      `Timeline editor outcome failed: ${JSON.stringify(diagnostics)}`,
      { cause },
    );
  }
}

async function mountedTimelineRecordIDs(page: Page) {
  return page
    .getByTestId(gridShellTestId(timelineViewSchemaId))
    .locator('[role="row"][data-grid-record-id]')
    .evaluateAll((rows) =>
      rows.map(
        (candidate) => candidate.getAttribute("data-grid-record-id") ?? "",
      ),
    );
}

/**
 * One sample of the requested row's summary for expect.poll: the value of its
 * open editor, otherwise its display text. The sample decides no step; a row
 * that shows neither (unmounted, or between presentations) throws so the poll
 * samples again.
 */
export async function currentTimelineSummary(page: Page, recordId: string) {
  const row = page.getByTestId(gridRowTestId(timelineViewSchemaId, recordId));
  const editor = row.getByTestId(
    timelineScalarEditorTestId({
      fieldKey: "timeline.activity_synopsis_text",
      recordId,
      surface: "grid",
    }),
  );
  const display = row.getByTestId(
    rowCellTestId(recordId, "timeline.activity_synopsis_text"),
  );
  const [summary] = [
    ...(await editor.evaluateAll((elements) =>
      elements.map((element) =>
        element instanceof HTMLInputElement ||
        element instanceof HTMLTextAreaElement
          ? element.value
          : (element.textContent?.trim() ?? ""),
      ),
    )),
    ...(await display.evaluateAll((elements) =>
      elements.map((element) => element.textContent?.trim() ?? ""),
    )),
  ];
  if (summary === undefined) {
    const mountedRecordIDs = await mountedTimelineRecordIDs(page);
    throw new Error(
      `timeline row ${recordId} shows no summary editor or display; mounted record IDs: ${mountedRecordIDs.join(",")}`,
    );
  }
  return summary;
}

export async function patchTimelineField(
  page: Page,
  recordId: string,
  baseRowVersion: number,
  fieldKey: string,
  value: string,
  txnPrefix: string,
) {
  await patchRecord(page, recordId, {
    view_schema_id: timelineViewSchemaId,
    base_row_version: baseRowVersion,
    client_txn_id: uniqueTxn(txnPrefix),
    changes: [
      {
        field_key: fieldKey,
        value,
      },
    ],
  });
}

export async function driveRealTimelineSummaryConflict({
  afterLocalPatchHeld,
  baseRowVersion,
  expectConflictMarker = true,
  conflictTokenOverride,
  localValue,
  page,
  patchController,
  recordId,
  remotePatchPage,
  remoteValue,
  txnPrefix,
}: {
  afterLocalPatchHeld?: () => Promise<void>;
  baseRowVersion: number;
  /** False when the conflicted row is outside the rendered window. */
  expectConflictMarker?: boolean;
  conflictTokenOverride?: string;
  localValue: string;
  page: Page;
  patchController: Awaited<ReturnType<typeof installPatchController>>;
  recordId: string;
  remotePatchPage?: Page;
  remoteValue: string;
  txnPrefix: string;
}) {
  const heldPrimaryPatch = patchController.holdNextPatch({ recordId });
  await editTimelineSummary(page, recordId, localValue, { outcome: "queued" });
  await heldPrimaryPatch.waitForHit;
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");

  await afterLocalPatchHeld?.();

  await patchTimelineField(
    remotePatchPage ?? page,
    recordId,
    baseRowVersion,
    "timeline.activity_synopsis_text",
    remoteValue,
    txnPrefix,
  );

  if (conflictTokenOverride !== undefined) {
    heldPrimaryPatch.replaceConflictToken(conflictTokenOverride);
  }
  heldPrimaryPatch.release();
  const primaryPatch = await heldPrimaryPatch.waitForCompletion;
  if (!primaryPatch) throw new Error("Patch completion was cancelled");
  expect(primaryPatch.status).toBe(409);
  await expect(page.getByTestId(saveStateTestId())).toHaveText("Conflict");
  // The editor closed when the queue took the write, so the conflict shows on
  // the cell and its value in the resolver.
  if (expectConflictMarker) {
    await expect(
      page.getByTestId(
        conflictMarkerTestId(recordId, "timeline.activity_synopsis_text"),
      ),
    ).toBeVisible();
    await expect(
      page.getByTestId(
        timelineScalarEditorTestId({
          fieldKey: "timeline.activity_synopsis_text",
          recordId,
          surface: "grid",
        }),
      ),
    ).toHaveCount(0);
  }
  await page
    .getByRole("button", { name: "Open conflict recovery", exact: true })
    .click();
  await expect(
    page.getByTestId(workbookConflictResolverTestId()),
  ).toBeVisible();
  await expect(
    page.getByTestId(workbookConflictSavedValueTestId()),
  ).toHaveValue(remoteValue);
  await expect(
    page.getByTestId(workbookConflictLocalValueTestId()),
  ).toHaveValue(localValue);
}

export async function exerciseSameFieldResolver({
  action,
  expectedPrimary,
  incidentId,
  localValue,
  mergedValue,
  page,
  patchController,
  recordId,
  remotePage,
  remoteValue,
}: {
  action: "keep_saved" | "merged_value" | "use_unsaved";
  expectedPrimary: string;
  incidentId: string;
  localValue: string;
  mergedValue?: string;
  page: Page;
  patchController: Awaited<ReturnType<typeof installPatchController>>;
  recordId: string;
  remotePage: Page;
  remoteValue: string;
}) {
  await driveRealTimelineSummaryConflict({
    baseRowVersion: 1,
    localValue,
    page,
    patchController,
    recordId,
    remoteValue,
    remotePatchPage: remotePage,
    txnPrefix: `e602-remote-${recordId}`,
  });
  await expect(
    remotePage.getByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    ),
  ).toHaveText(remoteValue);
  await expect(
    page.getByTestId(gridShellTestId(timelineViewSchemaId)),
  ).toBeVisible();

  const grid = page.getByRole("grid");
  const viewport = await grid.evaluate((element) => ({
    top: element.scrollTop,
    left: element.scrollLeft,
  }));
  if (action === "keep_saved") {
    await page.getByTestId(workbookConflictControlTestId("keep-saved")).click();
  } else if (action === "use_unsaved") {
    await page
      .getByTestId(workbookConflictControlTestId("use-unsaved"))
      .click();
  } else {
    await page
      .getByTestId(workbookConflictControlTestId("merged-value"))
      .fill(mergedValue ?? "");
    await page.getByTestId(workbookConflictControlTestId("use-merged")).click();
  }

  await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
  await expect(page.getByTestId(workbookConflictResolverTestId())).toHaveCount(
    0,
  );
  await expectServerTimelineCells(page, incidentId, recordId, {
    "timeline.activity_synopsis_text": expectedPrimary,
  });
  await expect(
    page.getByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    ),
  ).toHaveText(expectedPrimary);
  await expect(
    remotePage.getByTestId(
      rowCellTestId(recordId, "timeline.activity_synopsis_text"),
    ),
  ).toHaveText(expectedPrimary);
  await expect(
    page
      .getByTestId(rowCellTestId(recordId, "timeline.activity_synopsis_text"))
      .locator("xpath=ancestor::*[@role='gridcell'][1]"),
  ).toBeFocused();
  expect(
    await grid.evaluate((element) => ({
      top: element.scrollTop,
      left: element.scrollLeft,
    })),
  ).toEqual(viewport);
}

export async function exerciseRevokedPendingReplay({
  createdBy,
  incidentKeyPrefix,
  localValues,
  page,
  scenario,
  sessionTracker,
  triggerRevocation,
}: SessionRecoveryScenario) {
  const replayValues = localValues;
  if (replayValues.length < 1) {
    throw new Error("revoked pending replay requires a local value");
  }
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey(incidentKeyPrefix),
    `Collaboration ${createdBy} ${scenario} revocation recovery`,
  );
  const member = await createIncidentMemberUser(page, incidentId, {
    display_name: `Collaboration ${createdBy} ${scenario} Analyst`,
    email: uniqueEmail(`collaboration-${createdBy.toLowerCase()}-${scenario}`),
    initial_password: `Collaboration${createdBy.replaceAll("-", "")}${scenario}Pass!`,
    role: "editor",
    is_deployment_admin: false,
    mfa_required: false,
  });
  const recordIds: string[] = [];
  for (const [index] of replayValues.entries()) {
    recordIds.push(
      requireRecordId(
        await createTimelineRow(
          page,
          incidentId,
          `Collaboration ${createdBy} ${scenario} ${index + 1} base`,
        ),
      ),
    );
  }
  const replayItems = requireReplayItems(recordIds, replayValues);
  const firstReplayItem = replayItems[0];
  if (!firstReplayItem) {
    throw new Error("revoked pending replay did not create a first row");
  }
  const patchController = await installPatchController(page);

  try {
    await sessionTracker.loginTrackedUser(page, {
      createdBy,
      email: member.email,
      password: member.initial_password,
      purpose: `Collaboration ${createdBy} ${scenario} analyst runtime`,
      userId: member.user_id,
    });

    const socketMonitor = installIncidentSocketMonitor(page, incidentId);
    await page.goto(`/?incident_id=${incidentId}`);
    await socketMonitor.waitForAcceptedSocket();
    const clientInstanceId = socketMonitor
      .sentMessages()
      .find((message) => message.type === "hello")?.payload.client_instance_id;
    expect(clientInstanceId).toEqual(expect.any(String));
    expect(clientInstanceId).not.toBe("");
    const runtimeOrigin = await page.evaluate(() => performance.timeOrigin);
    await scrollGridCellIntoView({
      cellKey: "timeline.activity_synopsis_text",
      page,
      recordId: firstReplayItem.recordId,
      surface: timelineViewSchemaId,
    });
    await expect(
      page.getByTestId(
        rowCellTestId(
          firstReplayItem.recordId,
          "timeline.activity_synopsis_text",
        ),
      ),
    ).toHaveText(`Collaboration ${createdBy} ${scenario} 1 base`);
    await expectCurrentIncidentRole(page, "Current incident role: editor");

    await expect
      .poll(async () =>
        (await mountedTimelineRecordIDs(page)).filter((id) =>
          recordIds.includes(id),
        ),
      )
      .toHaveLength(replayItems.length);
    const visibleIds = (await mountedTimelineRecordIDs(page)).filter((id) =>
      recordIds.includes(id),
    );
    // Rotate the observed display order so FIFO cannot pass by sorting rows.
    const enqueueIds = [...visibleIds.slice(1), ...visibleIds.slice(0, 1)];
    const queuedReplayItems = enqueueIds.map((recordId) => {
      const item = replayItems.find(
        (candidate) => candidate.recordId === recordId,
      );
      if (!item) throw new Error(`missing replay item for ${recordId}`);
      return item;
    });
    if (replayItems.length > 1) expect(enqueueIds).not.toEqual(visibleIds);
    const firstQueuedItem = queuedReplayItems[0];
    if (!firstQueuedItem) throw new Error("missing first queued replay item");
    const heldPatch = patchController.holdNextPatch({
      recordId: firstQueuedItem.recordId,
    });
    for (const [index, item] of queuedReplayItems.entries()) {
      if (index > 0) await returnToTimelineWithRetainedWork(page);
      await editTimelineSummary(page, item.recordId, item.value, {
        outcome: "queued",
        expectedQueueCount: index + 1,
      });
    }
    const firstAttempt = await heldPatch.waitForHit;
    if (!firstAttempt) throw new Error("first replay attempt was cancelled");
    await expect(page.getByTestId(saveStateTestId())).toHaveText("Syncing");
    await expect.poll(() => pendingReplayCount(page)).toBe(replayValues.length);

    const establishedSocket = socketMonitor.latestEstablishedSocket();
    if (!establishedSocket) {
      throw new Error("revoked pending replay had no established socket");
    }
    await triggerRevocation({ incidentId, member });
    const revocation = await socketMonitor.waitForMessage("session_revoked", {
      timeoutMs: 25_000,
    });
    await socketMonitor.waitForClose(revocation.socketIndex, 25_000);

    heldPatch.release();
    const rejectedAttempt = await heldPatch.waitForCompletion;
    expect(rejectedAttempt?.status).toBe(401);
    expect(successfulPatchCalls(patchController.calls)).toHaveLength(0);
    await expect(page.getByTestId(authTestId("shell"))).toHaveAttribute(
      "data-bootstrap-state",
      "revoked",
    );

    for (const item of replayItems) {
      await expect(
        page.getByTestId(
          rowCellTestId(item.recordId, "timeline.activity_synopsis_text"),
        ),
      ).toHaveCount(0);
    }

    const messageStart = socketMonitor.messageCount();
    const replayStart = patchController.attempts.length;
    await sessionTracker.loginTrackedUser(page, {
      createdBy,
      email: member.email,
      password: member.initial_password,
      purpose: `Collaboration ${createdBy} ${scenario} analyst re-authentication`,
      userId: member.user_id,
    });
    await socketMonitor.waitForAcceptedSocket({
      startAt: messageStart,
    });

    await expect(page.getByTestId(saveStateTestId())).toHaveText("Saved");
    await expect.poll(() => pendingReplayCount(page)).toBe(0);
    await expectServerSummaries(
      page,
      incidentId,
      Object.fromEntries(
        queuedReplayItems.map((item) => [item.recordId, item.value]),
      ),
    );
    for (const item of queuedReplayItems) {
      await scrollGridCellIntoView({
        cellKey: "timeline.activity_synopsis_text",
        page,
        recordId: item.recordId,
        surface: timelineViewSchemaId,
      });
      await expect(
        page.getByTestId(gridRowTestId(timelineViewSchemaId, item.recordId)),
      ).toBeVisible();
      await expect(
        page.getByTestId(
          rowCellTestId(item.recordId, "timeline.activity_synopsis_text"),
        ),
      ).toHaveText(item.value);
    }
    await expect.poll(() => pendingReplayCount(page)).toBe(0);
    // Close the recovery observation window after persistence and rendering.
    expect(await page.evaluate(() => performance.timeOrigin)).toBe(
      runtimeOrigin,
    );
    for (const message of socketMonitor.sentMessages()) {
      if (message.type === "hello" || message.type === "resume") {
        expect(message.payload.client_instance_id).toBe(clientInstanceId);
      }
    }
    const replayed = patchController.attempts.slice(replayStart);
    expect(replayed).toHaveLength(queuedReplayItems.length);
    expect(successfulPatchCalls(patchController.calls)).toEqual(replayed);
    expect(replayed.map((call) => call.recordId)).toEqual(enqueueIds);
    expect(replayed.map((call) => summaryPatchValue(call.body))).toEqual(
      queuedReplayItems.map((item) => item.value),
    );
    expect(replayed[0]?.body).toEqual(firstAttempt.body);
  } finally {
    await patchController.dispose();
  }
}

function requireReplayItems(
  recordIds: readonly string[],
  values: readonly string[],
) {
  return recordIds.map((recordId, index) => {
    const value = values[index];
    if (value === undefined) {
      throw new Error(`missing replay value for record ${recordId}`);
    }
    return { recordId, value };
  });
}

export function presenceDeltaMatches(
  message: SocketMessage,
  options: {
    fieldKey: string;
    mode: string;
    recordId: string;
  },
) {
  return presenceMessageMatches(message, options);
}

function presenceMessageMatches(
  message: SocketMessage,
  options: {
    fieldKey: string;
    mode: string;
    recordId: string;
  },
) {
  if (message.type === "presence_delta") {
    return presenceRecordMatches(message.payload.presence, options);
  }
  if (message.type !== "presence_snapshot") {
    return false;
  }
  const presences = message.payload.presences;
  if (!Array.isArray(presences)) {
    return false;
  }
  return presences.some((presence) => presenceRecordMatches(presence, options));
}

function presenceRecordMatches(
  presence: unknown,
  options: {
    fieldKey: string;
    mode: string;
    recordId: string;
  },
) {
  return (
    presence !== null &&
    typeof presence === "object" &&
    !Array.isArray(presence) &&
    "record_id" in presence &&
    presence.record_id === options.recordId &&
    "field_key" in presence &&
    presence.field_key === options.fieldKey &&
    "mode" in presence &&
    presence.mode === options.mode
  );
}

export async function focusRemoteTimelineCellAndWaitForPresence({
  actorText,
  fieldKey,
  mode = "editing",
  primaryPage,
  recordId,
  remotePage,
  socketMonitor,
  timeoutMs,
}: {
  actorText?: string;
  fieldKey: string;
  mode?: string;
  primaryPage: Page;
  recordId: string;
  remotePage: Page;
  socketMonitor: ReturnType<typeof installIncidentSocketMonitor>;
  timeoutMs?: number;
}) {
  // A query replacement can reset the virtualized columns after a cell was
  // visible. Position both targets only after the current grids are ready.
  for (const page of [primaryPage, remotePage]) {
    await expect(
      page
        .getByTestId(gridShellTestId(timelineViewSchemaId))
        .locator('[role="grid"], [role="treegrid"]'),
    ).toHaveAttribute("aria-busy", "false");
  }
  for (const page of [primaryPage, remotePage]) {
    await scrollGridCellIntoView({
      cellKey: fieldKey,
      page,
      recordId,
      surface: timelineViewSchemaId,
    });
  }
  const markerStartAt = socketMonitor.messageCount();
  const [presenceMessage] = await Promise.all([
    socketMonitor.waitForMessageWhere(
      `matching presence ${recordId}:${fieldKey}:${mode}`,
      {
        matches: (message) =>
          presenceMessageMatches(message, { fieldKey, mode, recordId }),
        startAt: markerStartAt,
        ...(timeoutMs === undefined ? {} : { timeoutMs }),
      },
    ),
    (async () => {
      await remotePage.getByTestId(rowCellTestId(recordId, fieldKey)).click();
      await expect(
        remotePage.getByTestId(
          timelineScalarEditorTestId({ fieldKey, recordId, surface: "grid" }),
        ),
      ).toBeFocused();
    })(),
  ]);
  const rowMarker = primaryPage.getByTestId(rowPresenceMarkerTestId(recordId));
  const cellMarker = primaryPage.getByTestId(
    cellPresenceMarkerTestId(recordId, fieldKey),
  );
  if (actorText === undefined) {
    await expect(rowMarker).toBeVisible();
    await expect(cellMarker).toBeVisible();
  } else {
    await expect(rowMarker).toContainText(Array.from(actorText)[0] ?? "");
    await expect(cellMarker).toContainText(actorText);
  }
  return presenceMessage;
}

export async function installPatchController(page: Page) {
  const scope = browserScopeFor(page);
  const holds = new Set<Extract<PatchBehavior, { type: "hold" }>>();
  let disposed = false;
  const calls: PatchCall[] = [];
  const attempts: PatchCall[] = [];
  const behaviors: PatchBehavior[] = [];
  const routePattern = "**/api/v1/records/*";
  const takeBehavior = (call: PatchCall) => {
    const behaviorIndex = behaviors.findIndex(
      (behavior) =>
        behavior.recordId === undefined || behavior.recordId === call.recordId,
    );
    if (behaviorIndex === -1) {
      return null;
    }
    const [behavior] = behaviors.splice(behaviorIndex, 1);
    return behavior ?? null;
  };
  const handle = async (route: Route) => {
    const request = route.request();
    if (request.method().toUpperCase() !== "PATCH") {
      await route.fallback();
      return;
    }

    const call: PatchCall = {
      body: parseRequestBody(request.postData()),
      recordId: recordIdFromURL(request.url()),
      status: 0,
    };
    attempts.push(call);
    const behavior = takeBehavior(call);
    if (behavior?.type === "hold") {
      behavior.call = call;
      behavior.hit.release();
      if (!(await awaitResponseBarrier(route, behavior.hold.promise))) return;
    }
    if (behavior?.type === "error") {
      call.status = behavior.status;
      calls.push(call);
      await route.fulfill({
        status: behavior.status,
        json: checkedOperationErrorEnvelope(
          "patchRecord",
          behavior.status,
          behavior.code,
          { requestId: `collaboration-e2e-${behavior.code}` },
        ),
      });
      return;
    }

    const response = await route.fetch();
    call.status = response.status();
    calls.push(call);
    if (
      behavior?.type === "hold" &&
      behavior.replacementConflictToken.current !== null
    ) {
      const envelope = (await response.json()) as {
        error?: { conflict?: { conflict_token?: string } };
      };
      if (envelope.error?.conflict !== undefined) {
        envelope.error.conflict.conflict_token =
          behavior.replacementConflictToken.current;
      }
      await route.fulfill({ json: envelope, response });
    } else {
      await route.fulfill({ response });
    }
    if (behavior?.type === "hold") {
      behavior.completion.release();
    }
  };

  const ownedRoute = await installOwnedRoute(page, routePattern, handle, () => {
    disposed = true;
    for (const behavior of holds) {
      behavior.hold.cancel();
      behavior.hit.cancel();
      behavior.completion.cancel();
    }
  });

  return {
    attempts,
    calls,
    dispose: ownedRoute.dispose,
    /** Reject the next PATCH with an error code patchRecord declares for the status. */
    failNextPatch: <Status extends PatchErrorStatus>(
      status: Status,
      code: OperationFixtureErrorCode<"patchRecord", Status>,
      options: PatchBehaviorOptions = {},
    ) => {
      behaviors.push({
        code,
        status,
        type: "error",
        ...(options.recordId === undefined
          ? {}
          : { recordId: options.recordId }),
      });
    },
    holdNextPatch: (options: PatchBehaviorOptions = {}) => {
      if (disposed) throw new Error("Patch controller disposal has begun");
      const hold = scope.barrier(page.context());
      const hit = scope.barrier(page.context());
      const completion = scope.barrier(page.context());
      const replacementConflictToken = { current: null as string | null };
      const behavior: Extract<PatchBehavior, { type: "hold" }> = {
        hold,
        hit,
        completion,
        call: null,
        replacementConflictToken,
        type: "hold" as const,
        ...(options.recordId === undefined
          ? {}
          : { recordId: options.recordId }),
      };
      behaviors.push(behavior);
      holds.add(behavior);
      const waitForHit = hit.promise.then((outcome) =>
        outcome === "released" ? behavior.call : null,
      );
      const waitForCompletion = completion.promise.then((outcome) =>
        outcome === "released" ? behavior.call : null,
      );
      return {
        release: hold.release,
        cancel: () => {
          hold.cancel();
          hit.cancel();
          completion.cancel();
        },
        waitForHit,
        waitForCompletion,
        replaceConflictToken: (token: string) => {
          replacementConflictToken.current = token;
        },
      };
    },
  };
}

export async function installPatchTransportFailureController(page: Page) {
  const calls: PatchCall[] = [];
  let connected = true;
  const routePattern = "**/api/v1/records/*";
  const handler = async (route: Route) => {
    const request = route.request();
    if (request.method().toUpperCase() !== "PATCH") {
      await route.fallback();
      return;
    }

    const call: PatchCall = {
      body: parseRequestBody(request.postData()),
      recordId: recordIdFromURL(request.url()),
      status: 0,
    };
    if (!connected) {
      calls.push(call);
      await route.abort("internetdisconnected");
      return;
    }

    const response = await route.fetch();
    call.status = response.status();
    calls.push(call);
    await route.fulfill({ response });
  };

  const ownedRoute = await installOwnedRoute(page, routePattern, handler);

  return {
    calls,
    connect: () => {
      connected = true;
    },
    disconnect: () => {
      connected = false;
    },
    dispose: ownedRoute.dispose,
  };
}

export function successfulPatchCalls(calls: PatchCall[]) {
  return calls.filter((call) => call.status >= 200 && call.status < 300);
}

export function summaryPatchValue(body: Record<string, unknown>) {
  const changes = Array.isArray(body.changes) ? body.changes : [];
  const summaryChange = changes.find(
    (change): change is { field_key: string; value: unknown } =>
      typeof change === "object" &&
      change !== null &&
      "field_key" in change &&
      change.field_key === "timeline.activity_synopsis_text",
  );
  return summaryChange?.value;
}

export function requireRecordId(row: Record<string, unknown>) {
  if (typeof row.record_id !== "string") {
    throw new Error(`missing record_id in row ${JSON.stringify(row)}`);
  }
  return row.record_id;
}

export async function expectServerSummaries(
  page: Page,
  incidentId: string,
  expected: Record<string, string>,
) {
  await expect
    .poll(async () => {
      const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
      const summaries: Record<string, string> = {};
      for (const row of rows) {
        const recordId =
          typeof row.record_id === "string" ? row.record_id : undefined;
        if (!recordId || !(recordId in expected)) {
          continue;
        }
        summaries[recordId] = readTimelineSummary(row);
      }
      return summaries;
    })
    .toEqual(expected);
}

export async function expectServerTimelineCells(
  page: Page,
  incidentId: string,
  recordId: string,
  expected: Record<string, string>,
) {
  await expect
    .poll(async () => {
      const rows = await queryViewRows(page, incidentId, timelineViewSchemaId);
      const row = rows.find((candidate) => candidate.record_id === recordId);
      if (!row) {
        return {};
      }
      const values: Record<string, string> = {};
      for (const fieldKey of Object.keys(expected)) {
        values[fieldKey] = readTimelineCell(row, fieldKey);
      }
      return values;
    })
    .toEqual(expected);
}

function parseRequestBody(postData: string | null): Record<string, unknown> {
  if (!postData) {
    return {};
  }
  return JSON.parse(postData) as Record<string, unknown>;
}

function recordIdFromURL(url: string) {
  const parsed = new URL(url);
  const prefix = "/api/v1/records/";
  if (!parsed.pathname.startsWith(prefix)) {
    throw new Error(`unexpected record patch URL: ${url}`);
  }
  return parsed.pathname.slice(prefix.length);
}

function readTimelineSummary(row: Record<string, unknown>) {
  return readTimelineCell(row, "timeline.activity_synopsis_text");
}

function readTimelineCell(row: Record<string, unknown>, fieldKey: string) {
  const cells = row.cells;
  if (!cells || typeof cells !== "object" || Array.isArray(cells)) {
    return "";
  }
  const cell = (cells as Record<string, { value?: unknown }>)[fieldKey];
  return typeof cell?.value === "string" ? cell.value : "";
}
