import type { WorkbookMutationRuntime } from "../workbook/runtime/WorkbookMutationRuntime";
import {
  type TimelineCaptureReview,
  timelineCaptureSubject,
} from "../workbook/timeline/actions/timelineCaptureActionModel";
import { timelineCaptureOwnerFor } from "../workbook/timeline/actions/timelineCaptureOwnerFor";
import type { MentionReview } from "../workbook/timeline/actions/timelineMentionOperationModel";
import { timelineMentionOwnerFor } from "../workbook/timeline/actions/timelineMentionOwnerFor";
import { normalizeTimelineFullRow } from "../workbook/timeline/models/timelineRowModel";
import { timelineMutationOwnerFor } from "../workbook/timeline/mutations/WorkbookTimelineMutationOwner";
import type { LifecycleConformanceProbes } from "./lifecycleConformanceTestSupport";
import {
  mentionReceipt,
  mentionReview,
  mentionWorkbookRow,
} from "./timelineMentionTestSupport";
import {
  errorEnvelope,
  successEnvelope,
  timelineRow,
} from "./workbookFixtureData";

const captureRecordId = "20000000-0000-4000-8000-000000000072";
const mentionSourceRecordId = "20000000-0000-4000-8000-000000000071";
const mentionId = "60000000-0000-4000-8000-000000000071";
const bulkTagDraft = "lifecycle-follow-up";

type Owners = {
  capture?: ReturnType<typeof timelineCaptureOwnerFor>;
  mentions?: ReturnType<typeof timelineMentionOwnerFor>;
  bulkTags?: ReturnType<
    ReturnType<typeof timelineMutationOwnerFor>["bulkTagAuthoring"]["bind"]
  >;
};
const retained = new WeakMap<WorkbookMutationRuntime, Owners>();
function owners(runtime: WorkbookMutationRuntime): Owners {
  let found = retained.get(runtime);
  if (!found) {
    found = {};
    retained.set(runtime, found);
  }
  return found;
}
function required<T>(value: T | undefined, what: string): T {
  if (value === undefined) throw new Error(`${what} was not seeded`);
  return value;
}

/** The three Timeline contributions: actions, mentions and mutations. */
export const timelineLifecycleProbes: LifecycleConformanceProbes = {
  // A mark-reviewed attempt whose send ended uncertain: retained, replayable.
  "timeline.actions": {
    seed: async ({ runtime, incidentId, route, settle }) => {
      const owner = timelineCaptureOwnerFor(runtime);
      owners(runtime).capture = owner;
      const target = timelineCaptureSubject(
        normalizeTimelineFullRow(
          timelineRow({
            activitySynopsisText: "Lifecycle capture",
            captureState: "enriched",
            recordId: captureRecordId,
            rowVersion: 3,
          }),
          "lifecycle capture source",
        ),
        incidentId,
      );
      const { authority, generation } = owner.getSnapshot();
      if (!authority) throw new Error("Timeline capture has no authority");
      const review: TimelineCaptureReview = {
        action: "mark-reviewed",
        target,
        replacement: null,
        reason: null,
        authority,
        authorityGeneration: generation,
        originKey: `lifecycle-conformance:${captureRecordId}:true`,
      };
      route(({ url, method }) =>
        method === "POST" &&
        url.includes(`/records/${captureRecordId}/mark-reviewed`)
          ? errorEnvelope("internal_error", 500)
          : undefined,
      );
      if (
        !owner.submit(review, {
          isCurrent: () => true,
          matchesReview: () => true,
          prepare: async () => target,
        })
      )
        throw new Error("The mark-reviewed attempt was not admitted");
      await settle(() => {
        const entry = owner.getSnapshot().entries[0];
        return entry?.phase === "uncertain" && !entry.transportPending;
      }, "The mark-reviewed attempt");
    },
    view: ({ runtime }) => {
      const owner = required(owners(runtime).capture, "Timeline capture");
      const { entries } = owner.getSnapshot();
      return {
        exposed: entries.some(
          (entry) => entry.review.target.recordId === captureRecordId,
        ),
        value: entries,
        writable: owner.canSubmit(),
      };
    },
  },
  // A dismissed mention whose receipt is retained until its source refresh.
  "timeline.mentions": {
    seed: async ({ runtime, incidentId, route, settle }) => {
      const owner = timelineMentionOwnerFor(runtime);
      owners(runtime).mentions = owner;
      const fixture = mentionReview();
      owner.observeSource(
        mentionWorkbookRow({
          ...fixture,
          subject: {
            ...fixture.subject,
            incidentId,
            sourceRecordId: mentionSourceRecordId,
            mentionId,
          },
        }),
      );
      const subject = owner.latestMention(mentionId);
      const authority = owner.getSnapshot().authority;
      if (!subject || !authority)
        throw new Error("The mention source was not observed");
      const review: MentionReview = {
        subject,
        intent: { action: "dismiss_item" },
        authority,
      };
      route(({ url, method }) =>
        method === "POST" && url.includes(`/entity-mentions/${mentionId}/`)
          ? successEnvelope(mentionReceipt(review))
          : undefined,
      );
      if (
        !owner.submit(review, {
          isCurrent: () => true,
          prepare: async () => owner.latestMention(mentionId),
        })
      )
        throw new Error("The mention dismissal was not admitted");
      await settle(() => {
        const entry = owner.getSnapshot().entries[0];
        return (
          entry?.phase === "accepted" &&
          !entry.transportPending &&
          (entry.refresh === "required" || entry.refresh === "complete")
        );
      }, "The mention dismissal");
    },
    view: ({ runtime }) => {
      const owner = required(owners(runtime).mentions, "Timeline mentions");
      const { entries, mentions } = owner.getSnapshot();
      return {
        exposed: entries.some(
          (entry) => entry.attempt.review.subject.mentionId === mentionId,
        ),
        value: { entries, mentions },
        writable: owner.canSubmit("dismiss_item"),
      };
    },
  },
  // Raw bulk-tag authoring held by an attached Timeline presentation.
  "timeline.mutations": {
    seed: ({ runtime }) => {
      const authoring = timelineMutationOwnerFor(runtime).bulkTagAuthoring;
      const port = authoring.bind();
      port.attach();
      const generation = port.getSnapshot()?.generation;
      if (generation === undefined || !port.update(bulkTagDraft, generation))
        throw new Error("The bulk-tag draft was not admitted");
      owners(runtime).bulkTags = port;
    },
    view: ({ runtime }) => {
      const port = required(owners(runtime).bulkTags, "Timeline bulk tags");
      const snapshot = port.getSnapshot();
      return {
        exposed: snapshot !== null,
        value: snapshot?.raw,
        writable: snapshot?.canEdit ?? null,
        attachment: port.isCurrent(snapshot?.generation) ? port : null,
      };
    },
  },
};
