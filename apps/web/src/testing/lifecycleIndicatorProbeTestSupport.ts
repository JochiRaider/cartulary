import { emptyLifecycleValues } from "../workbook/features/indicators/indicatorLifecycleModel";
import type { ObservationSource } from "../workbook/features/indicators/observationModel";
import type { IndicatorObservation } from "../workbook/mutations/workbookMutationCommandPorts";
import type {
  LifecycleConformanceContext,
  LifecycleConformanceProbes,
} from "./lifecycleConformanceTestSupport";
import {
  observationCreateIntent,
  observationSource,
  testObservation,
} from "./observationTestSupport";

// Records distinct from the test's queued write; no probe here reads them.
const createSourceRecordId = "20000000-0000-4000-8000-000000000301";
const createObservationId = "30000000-0000-4000-8000-000000000301";
const captureSourceRecordId = "20000000-0000-4000-8000-000000000302";
const lifecycleIndicatorId = "50000000-0000-4000-8000-000000000303";

function createObservation({
  incidentId,
  actorId,
}: LifecycleConformanceContext): IndicatorObservation {
  return {
    ...testObservation,
    observation_id: createObservationId,
    incident_id: incidentId,
    source_record_id: createSourceRecordId,
    origin_locator: `record:${createSourceRecordId}:field:${testObservation.source_field_key}:bytes:2-12`,
    created_by_user_id: actorId,
  };
}

function captureSource({
  incidentId,
}: LifecycleConformanceContext): ObservationSource {
  return {
    ...observationSource,
    incidentId,
    recordId: captureSourceRecordId,
  };
}

// The key the Relationships panel's capture editor keeps its draft under.
const captureKey = `capture:${captureSourceRecordId}:${observationSource.fieldKey}`;

/**
 * Indicator create, observation and lifecycle owners. Each keeps its drafts in
 * a store the owner retains across authority changes; presentation shows them
 * only while the owner's snapshot holds accepted authority, so that snapshot
 * authority is what exposes the seeded work.
 */
export const indicatorLifecycleProbes: LifecycleConformanceProbes = {
  indicatorCreate: {
    // As the canonical create panel does: ensure the observation's draft, then
    // edit a proposal field.
    seed: (context) => {
      const owner = context.runtime.indicatorCreate;
      const observation = createObservation(context);
      owner.drafts.ensure(observation);
      owner.drafts.update(
        observation.observation_id,
        "indicator.display_value",
        "retained-create.example",
      );
    },
    view: ({ runtime }) => {
      const owner = runtime.indicatorCreate;
      const draft = owner.drafts.get(createObservationId);
      return {
        exposed: !!owner.getSnapshot().authority && !!draft,
        value: draft?.values,
        writable: owner.canSubmit(),
      };
    },
  },
  indicatorObservations: {
    // As the capture editor does: select saved source text, then choose a
    // parsed type.
    seed: (context) => {
      const owner = context.runtime.indicatorObservations;
      const draft = owner.drafts.ensure(captureKey);
      owner.drafts.update(draft.key, {
        source: captureSource(context),
        selection: observationCreateIntent.selection,
      });
      owner.drafts.update(draft.key, { parsedType: "domain_name" });
    },
    view: ({ runtime }) => {
      const owner = runtime.indicatorObservations;
      const draft = owner.drafts.get(captureKey);
      return {
        exposed: !!owner.getSnapshot().authority && !!draft,
        value: draft && {
          source: draft.source,
          selection: draft.selection,
          parsedType: draft.parsedType,
          target: draft.target,
        },
        writable: owner.canSubmit(),
      };
    },
  },
  indicatorLifecycle: {
    // As the lifecycle editor does: open the Indicator's transition draft,
    // then fill its fields.
    seed: ({ runtime }) => {
      const owner = runtime.indicatorLifecycle;
      owner.drafts.open(lifecycleIndicatorId, "retained-lifecycle.example", 1);
      owner.drafts.update(lifecycleIndicatorId, {
        ...emptyLifecycleValues,
        state: "benign",
        validFrom: "2026-09-11T12:00",
        confidence: "50",
        rationale: "Retained lifecycle rationale",
        assessor: "Retained assessor",
      });
    },
    view: ({ runtime }) => {
      const owner = runtime.indicatorLifecycle;
      const draft = owner.drafts.get(lifecycleIndicatorId);
      return {
        exposed: !!owner.getSnapshot().authority && !!draft,
        value: draft && { label: draft.label, values: draft.values },
        writable: owner.canSubmit(),
      };
    },
  },
};
