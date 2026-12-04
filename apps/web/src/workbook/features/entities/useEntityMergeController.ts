import type { ViewContract } from "@cartulary/view-contracts";
import {
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import { boundedRead } from "../../../services/asyncObservation";
import { WorkbookCandidateAuthorityContext } from "../../hooks/useWorkbookCandidateDiscovery";
import { useWorkbookEntityCandidates } from "../../hooks/useWorkbookEntityCandidates";
import {
  type WorkbookInspectorFeedback,
  workbookInspectorLocalErrorFeedback,
  workbookInspectorMessageFeedback,
  workbookInspectorOperationFailureFeedback,
} from "../../inspector/workbookInspectorErrorModel";
import {
  buildMergePlan,
  type EntityMergePlan,
} from "../../models/entityMergePlan";
import {
  type EntityRow,
  entityRowFromApi,
} from "../../models/entityWorkbookModel";
import { emptyWorkbookQueryState } from "../../models/workbookQuery";
import type { WorkbookOperationFieldFailure } from "../../mutations/workbookOperationOutcome";
import type { WorkbookEntityCandidatePort } from "../../ports/WorkbookEntityCandidatePort";
import {
  type WorkbookPortResult,
  workbookFailureLifecycle,
} from "../../ports/WorkbookPortResult";
import type {
  WorkbookLocation,
  WorkbookRecordLocatorPort,
} from "../../query/WorkbookRecordLocatorPort";

export type EntityMergePreconditionDetail = {
  readonly key: string;
  readonly label: string;
  readonly value: string;
};

/** The one read of the chosen candidate's current row (Core 03 REQ-03-322). */
export type EntityMergeTargetRead = {
  readonly recordId: string;
  readonly phase: "reading" | "located" | "failed";
  readonly message: string | null;
};

export type EntityMergeController = {
  /** The paged, searchable entity-candidates read, independent of the grid. */
  readonly candidates: ReturnType<typeof useWorkbookEntityCandidates>;
  readonly commands: {
    readonly clearPlan: () => void;
    readonly confirm: () => Promise<void>;
    readonly reset: () => void;
    readonly review: () => void;
    readonly invalidateReview: () => void;
    readonly discardDrafts: () => void;
    readonly retryTarget: () => void;
    readonly selectCandidate: (recordId: string) => void;
    readonly setReason: (reason: string) => void;
    readonly start: () => void;
  };
  readonly snapshot: {
    readonly open: boolean;
    readonly target: EntityMergeTargetRead | null;
    /** Reasons by record identifier for candidates that cannot be chosen. */
    readonly unavailable: Readonly<Record<string, string>>;
    readonly candidateId: string;
    readonly loser: EntityRow | null;
    readonly feedback: WorkbookInspectorFeedback | null;
    readonly plan: EntityMergePlan | null;
    readonly preconditionDetails: readonly EntityMergePreconditionDetail[];
    readonly reason: string;
    readonly reviewed: EntityMergeReview | null;
    readonly hasAffectedDraft: boolean;
  };
};

import type { EntityMergeReview } from "./entityMergeReview";
import type { WorkbookEntityMergeOwner } from "./WorkbookEntityMergeOwner";

const defaultMergeReason = "Merge duplicate entity";
const unavailableTargetReason =
  "Unavailable: deleted, merged or no longer visible.";
const ineligibleTargetReason =
  "Unavailable: only a stub or canonical record can be merged.";

function targetIneligibility(row: EntityRow): string | null {
  return row.state === "stub" || row.state === "canonical"
    ? null
    : ineligibleTargetReason;
}

type TargetState = EntityMergeTargetRead & {
  readonly key: string;
  readonly row: EntityRow | null;
};

const mergeDetailLabels: Readonly<Record<string, string>> = {
  reason_code: "Reason",
  record_type: "Record type",
  identifier_class: "Identifier class",
  normalized_value: "Normalized value",
  blocking_record_id: "Blocking record",
  survivor_record_id: "Survivor record",
  loser_record_id: "Loser record",
  survivor_base_row_version: "Survivor supplied version",
  loser_base_row_version: "Loser supplied version",
  survivor_current_row_version: "Survivor current version",
  loser_current_row_version: "Loser current version",
};

function preconditionDetails(
  fields: readonly WorkbookOperationFieldFailure[] | undefined,
): readonly EntityMergePreconditionDetail[] {
  if (fields === undefined) return [];
  return fields.flatMap((field) => {
    const label = mergeDetailLabels[field.field];
    return label === undefined
      ? []
      : [{ key: field.field, label, value: field.message }];
  });
}

/**
 * The `entity.merge` flow. Candidates come only from the entity-candidates
 * read, never from rows the surface has loaded; the chosen candidate's current
 * row is read once through the locator on its base surface with no filter.
 */
export function useEntityMergeController({
  canMerge,
  candidatePort,
  contract,
  hasAffectedDraft,
  discardAffectedDrafts,
  knownRows,
  lifecycleResetKey,
  loadSurvivorPreview,
  locator,
  originSurface,
  owner,
  selectedEntity,
}: {
  readonly canMerge: boolean;
  readonly candidatePort: WorkbookEntityCandidatePort;
  /** The base surface of the selected record's entity type. */
  readonly contract: ViewContract;
  readonly hasAffectedDraft: (recordIds: readonly string[]) => boolean;
  readonly discardAffectedDrafts: (recordIds: readonly string[]) => void;
  /**
   * Rows the surface has loaded. They only supply a newer known version of
   * the chosen record; they are never a candidate source.
   */
  readonly knownRows: readonly EntityRow[];
  readonly lifecycleResetKey: string;
  readonly loadSurvivorPreview: (recordId: string) => Promise<void>;
  readonly locator: WorkbookRecordLocatorPort;
  readonly originSurface: string;
  readonly owner: WorkbookEntityMergeOwner;
  readonly selectedEntity: EntityRow | null;
}): EntityMergeController {
  const candidateAuthority = useContext(WorkbookCandidateAuthorityContext);
  const [candidateId, setCandidateId] = useState("");
  const [openFor, setOpenFor] = useState<string | null>(null);
  const [target, setTarget] = useState<TargetState | null>(null);
  const [unavailable, setUnavailable] = useState<{
    readonly key: string;
    readonly reasons: Readonly<Record<string, string>>;
  }>({ key: "", reasons: {} });
  const [reason, setReasonState] = useState(defaultMergeReason);
  const [feedback, setFeedback] = useState<WorkbookInspectorFeedback | null>(
    null,
  );
  const [details, setDetails] = useState<
    readonly EntityMergePreconditionDetail[]
  >([]);
  const [, renderReview] = useState(0);
  const authority = useSyncExternalStore(
    owner.subscribe,
    owner.getSnapshot,
    owner.getSnapshot,
  );
  const reviewedRef = useRef<{ review: EntityMergeReview; key: string } | null>(
    null,
  );
  const generationRef = useRef(0);
  const inFlight = useRef(false);
  const targetRead = useRef<AbortController | null>(null);
  const presentationKey = JSON.stringify([
    lifecycleResetKey,
    originSurface,
    authority.generation,
    selectedEntity?.recordId,
  ]);
  const previousPresentationKey = useRef(presentationKey);
  if (previousPresentationKey.current !== presentationKey) {
    previousPresentationKey.current = presentationKey;
    generationRef.current++;
    reviewedRef.current = null;
    targetRead.current?.abort();
    targetRead.current = null;
  }
  const open = openFor === presentationKey && selectedEntity !== null;
  const candidates = useWorkbookEntityCandidates(
    candidatePort,
    selectedEntity?.entityType ?? "host",
    `merge:${presentationKey}`,
    open && canMerge,
    candidateId,
  );
  const located =
    target !== null &&
    target.key === presentationKey &&
    target.recordId === candidateId &&
    target.phase === "located"
      ? target.row
      : null;
  // A loaded row at the same or a later version is the newer known version.
  const observed =
    located === null
      ? null
      : (knownRows.find(
          (row) =>
            row.recordId === located.recordId &&
            row.entityType === located.entityType &&
            row.rowVersion >= located.rowVersion,
        ) ?? located);
  const observedIneligibility =
    observed === null ? null : targetIneligibility(observed);
  const loser = observedIneligibility === null ? observed : null;
  const unavailableReasons: Readonly<Record<string, string>> = {
    ...(unavailable.key === presentationKey ? unavailable.reasons : {}),
    ...(observed !== null && observedIneligibility !== null
      ? { [observed.recordId]: observedIneligibility }
      : {}),
  };
  const plan =
    selectedEntity === null || loser === null
      ? null
      : buildMergePlan(selectedEntity, loser);
  const affectedDraft =
    selectedEntity !== null &&
    loser !== null &&
    hasAffectedDraft([selectedEntity.recordId, loser.recordId]);
  const reviewKey = JSON.stringify([
    presentationKey,
    canMerge,
    candidateId,
    reason,
    affectedDraft,
    selectedEntity?.rawRow,
    loser?.rawRow,
    selectedEntity?.state,
    loser?.state,
    selectedEntity?.rowVersion,
    loser?.rowVersion,
    plan,
  ]);
  if (reviewedRef.current?.key !== reviewKey) reviewedRef.current = null;
  const latestValues = {
    reviewKey,
    presentationKey,
    candidateId,
    pageIds: candidates.candidates.map((candidate) => candidate.recordId),
    selectCandidateOnPage: candidates.select,
    unavailableReasons,
    plan,
    loser,
    selectedEntity,
    affectedDraft,
    reason,
    canMerge,
    contract,
    onAuthorityFailure: candidateAuthority.onAuthorityFailure,
  };
  const latest = useRef(latestValues);
  latest.current = latestValues;

  const invalidateReview = useCallback(() => {
    reviewedRef.current = null;
    renderReview((value) => value + 1);
  }, []);
  const discardDrafts = useCallback(() => {
    invalidateReview();
    const { selectedEntity, loser } = latest.current;
    if (selectedEntity !== null && loser !== null)
      discardAffectedDrafts([selectedEntity.recordId, loser.recordId]);
  }, [discardAffectedDrafts, invalidateReview]);
  const abortTargetRead = useCallback(() => {
    targetRead.current?.abort();
    targetRead.current = null;
  }, []);
  const clearPlan = useCallback(() => {
    generationRef.current++;
    invalidateReview();
    abortTargetRead();
    setTarget(null);
    setCandidateId("");
    setDetails([]);
  }, [abortTargetRead, invalidateReview]);
  const reset = useCallback(() => {
    clearPlan();
    setOpenFor(null);
    setReasonState(defaultMergeReason);
    setFeedback(null);
  }, [clearPlan]);
  useEffect(
    () => () => {
      generationRef.current++;
      reviewedRef.current = null;
      targetRead.current?.abort();
      targetRead.current = null;
    },
    [],
  );
  const readTarget = useCallback(
    async (recordId: string) => {
      const { presentationKey: key, selectedEntity } = latest.current;
      if (selectedEntity === null) return;
      abortTargetRead();
      const controller = new AbortController();
      targetRead.current = controller;
      const entityType = selectedEntity.entityType;
      setTarget({ key, recordId, phase: "reading", message: null, row: null });
      const current = () =>
        !controller.signal.aborted &&
        targetRead.current === controller &&
        latest.current.presentationKey === key;
      let result: WorkbookPortResult<WorkbookLocation>;
      try {
        result = await boundedRead(
          (signal) =>
            locator.locate({
              contract: latest.current.contract,
              recordId,
              queryState: emptyWorkbookQueryState(),
              signal,
            }),
          controller.signal,
        );
      } catch {
        result = controller.signal.aborted
          ? { kind: "aborted" }
          : {
              kind: "rejected",
              failure: {
                kind: "retryable",
                message: "The merge target could not be read. Retry the read.",
              },
            };
      }
      if (!current()) return;
      targetRead.current = null;
      if (result.kind === "aborted") {
        setTarget(null);
        return;
      }
      if (result.kind === "rejected") {
        if (
          workbookFailureLifecycle(result.failure).kind ===
          "authority_unavailable"
        )
          latest.current.onAuthorityFailure(result.failure);
        setTarget({
          key,
          recordId,
          phase: "failed",
          message: result.failure.message,
          row: null,
        });
        return;
      }
      const raw =
        result.value.outcome === "located"
          ? result.value.page.rows[0]
          : undefined;
      const row =
        raw?.record_id === recordId ? entityRowFromApi(raw, entityType) : null;
      const reason =
        row === null ? unavailableTargetReason : targetIneligibility(row);
      if (row === null || reason !== null) {
        setUnavailable((previous) => ({
          key,
          reasons: {
            ...(previous.key === key ? previous.reasons : {}),
            [recordId]: reason ?? unavailableTargetReason,
          },
        }));
        setTarget(null);
        setCandidateId((selected) => (selected === recordId ? "" : selected));
        return;
      }
      setTarget({ key, recordId, phase: "located", message: null, row });
    },
    [abortTargetRead, locator],
  );
  const selectCandidate = useCallback(
    (id: string) => {
      const current = latest.current;
      if (
        current.selectedEntity === null ||
        id === current.selectedEntity.recordId ||
        !current.pageIds.includes(id) ||
        current.unavailableReasons[id] !== undefined
      )
        return;
      generationRef.current++;
      invalidateReview();
      current.selectCandidateOnPage(id);
      setCandidateId(id);
      setFeedback(null);
      setDetails([]);
      void readTarget(id);
    },
    [invalidateReview, readTarget],
  );
  const retryTarget = useCallback(() => {
    const id = latest.current.candidateId;
    if (id !== "" && targetRead.current === null) void readTarget(id);
  }, [readTarget]);
  const setReason = useCallback(
    (value: string) => {
      invalidateReview();
      setReasonState(value);
    },
    [invalidateReview],
  );
  const start = useCallback(() => {
    setFeedback(null);
    setOpenFor(latest.current.presentationKey);
  }, []);
  const review = useCallback(() => {
    const current = latest.current;
    const authority = owner.getSnapshot();
    if (
      inFlight.current ||
      !current.canMerge ||
      !owner.canSubmit() ||
      authority.authority === null ||
      current.selectedEntity === null ||
      current.loser === null ||
      current.plan === null
    )
      return;
    if (current.affectedDraft) {
      setFeedback(
        workbookInspectorLocalErrorFeedback(
          "Finish or explicitly discard changes to both merge participants before reviewing.",
        ),
      );
      return;
    }
    if (!current.plan.valid || current.reason.trim() === "") {
      setFeedback(
        workbookInspectorLocalErrorFeedback(
          current.plan.issues[0] ?? "Provide a merge reason before reviewing.",
        ),
      );
      return;
    }
    const record = (row: EntityRow) =>
      Object.freeze({
        recordId: row.recordId,
        label: row.label,
        baseRowVersion: row.rowVersion,
      });
    const captured: EntityMergeReview = Object.freeze({
      survivor: record(current.selectedEntity),
      loser: record(current.loser),
      entityType: current.selectedEntity.entityType,
      authority: authority.authority,
      authorityGeneration: authority.generation,
      originSurface,
      presentationGeneration: generationRef.current,
      lifecycleKey: lifecycleResetKey,
      reason: current.reason,
      plan: current.plan,
    });
    reviewedRef.current = { key: current.reviewKey, review: captured };
    setFeedback(null);
    renderReview((value) => value + 1);
  }, [lifecycleResetKey, originSurface, owner]);
  const confirm = useCallback(async () => {
    const captured = reviewedRef.current;
    if (
      inFlight.current ||
      captured === null ||
      captured.key !== latest.current.reviewKey ||
      !latest.current.canMerge ||
      latest.current.affectedDraft ||
      !owner.canSubmit() ||
      owner.getSnapshot().generation !== captured.review.authorityGeneration
    ) {
      invalidateReview();
      return;
    }
    inFlight.current = true;
    invalidateReview();
    const reviewed = captured.review;
    const generation = generationRef.current;
    const currentPresentation = () =>
      generationRef.current === generation &&
      owner.getSnapshot().generation === reviewed.authorityGeneration;
    setFeedback(null);
    setDetails([]);
    const attempt = owner.admit(reviewed, {
      isCurrent: currentPresentation,
      matchesReview: () =>
        captured.key === latest.current.reviewKey &&
        !hasAffectedDraft([
          reviewed.survivor.recordId,
          reviewed.loser.recordId,
        ]),
      acknowledged: (receipt) => {
        if (currentPresentation())
          setFeedback(
            workbookInspectorMessageFeedback(
              `Merged ${reviewed.loser.label} (${receipt.loser_record_id}) into ${reviewed.survivor.label} (${receipt.survivor_record_id}). Change set ${receipt.change_set_id}.`,
              "polite",
            ),
          );
      },
      reconcile: async (receipt) => {
        if (!currentPresentation()) return;
        await loadSurvivorPreview(receipt.survivor_record_id);
        if (
          currentPresentation() &&
          latest.current.candidateId === reviewed.loser.recordId &&
          latest.current.reason === reviewed.reason
        ) {
          setCandidateId("");
          setTarget(null);
          setOpenFor(null);
        }
      },
    });
    if (attempt === null) {
      inFlight.current = false;
      setFeedback(
        workbookInspectorLocalErrorFeedback(
          "This merge could not be admitted. Finish pending actions, refresh both records and review again.",
        ),
      );
      return;
    }
    try {
      await owner.execute(attempt);
      if (!currentPresentation()) return;
      const entry = owner
        .getSnapshot()
        .entries.find((entry) => entry.attempt.id === attempt.id);
      if (entry?.failure) {
        setFeedback(workbookInspectorOperationFailureFeedback(entry.failure));
        setDetails(
          entry.failure.kind === "validation"
            ? preconditionDetails(entry.failure.fields)
            : [],
        );
      } else if (entry?.phase === "uncertain") {
        setFeedback(
          workbookInspectorMessageFeedback(
            "The merge outcome is unknown. Open Recovery to replay this exact request. Closing the inspector does not roll it back.",
            "polite",
          ),
        );
      }
    } finally {
      inFlight.current = false;
    }
  }, [hasAffectedDraft, invalidateReview, loadSurvivorPreview, owner]);

  const role = authority.authority?.role;
  return {
    candidates,
    commands: {
      clearPlan,
      confirm,
      reset,
      retryTarget,
      selectCandidate,
      setReason,
      start,
      review,
      invalidateReview,
      discardDrafts,
    },
    snapshot: {
      open: role ? open : false,
      target:
        role && target !== null && target.key === presentationKey
          ? {
              recordId: target.recordId,
              phase: target.phase,
              message: target.message,
            }
          : null,
      unavailable: role ? unavailableReasons : {},
      candidateId: role ? candidateId : "",
      feedback: role ? feedback : null,
      loser: role ? loser : null,
      plan: role ? plan : null,
      preconditionDetails: role ? details : [],
      reason: role ? reason : "",
      reviewed: reviewedRef.current?.review ?? null,
      hasAffectedDraft: affectedDraft,
    },
  };
}
