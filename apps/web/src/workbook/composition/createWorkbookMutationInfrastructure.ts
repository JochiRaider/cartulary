import type { AuthorizationRecoveryPort } from "../../shared/workbookShellContracts";
import { createAnchoredEvidenceTransport } from "../adapters/createAnchoredEvidenceTransport";
import { createContextualCreateTransport } from "../adapters/createContextualCreateTransport";
import { createCoordinationCreateTransport } from "../adapters/createCoordinationCreateTransport";
import { createEvidenceFileTransport } from "../adapters/createEvidenceFileTransport";
import { createIndicatorCreateTransport } from "../adapters/createIndicatorCreateTransport";
import { createIndicatorLifecycleAdapter } from "../adapters/createIndicatorLifecycleAdapter";
import { createNoteAssociationReader } from "../adapters/createNoteAssociationReader";
import { createNoteAssociationTransport } from "../adapters/createNoteAssociationTransport";
import { createNoteCreateReader } from "../adapters/createNoteCreateReader";
import { createNoteCreateTransport } from "../adapters/createNoteCreateTransport";
import { createObservationReader } from "../adapters/createObservationReader";
import { createObservationTransport } from "../adapters/createObservationTransport";
import { createOrdinaryCreateTransport } from "../adapters/createOrdinaryCreateTransport";
import { createPartyCreationTransport } from "../adapters/createPartyCreationTransport";
import { createPartyLinkReader } from "../adapters/createPartyLinkReader";
import { createTimelineFileLinkTransport } from "../adapters/createTimelineFileLinkTransport";
import { createWorkbookAuthoringReader } from "../adapters/createWorkbookAuthoringReader";
import { createWorkbookBatchTransport } from "../adapters/createWorkbookBatchTransport";
import { createWorkbookDecisionSupersessionAdapter } from "../adapters/createWorkbookDecisionSupersessionAdapter";
import { createWorkbookEntityMergeAdapter } from "../adapters/createWorkbookEntityMergeAdapter";
import { createWorkbookPendingMutationAdapter } from "../adapters/createWorkbookPendingMutationAdapter";
import { readWorkbookAuthoringRecord } from "../adapters/readWorkbookAuthoringRecord";
import { createWorkbookOperationExecutor } from "../adapters/workbookOperationExecutor";
import { createRecordPatchTransport } from "../adapters/workbookRecordPatchTransport";
import { createWorkbookMutationCommandPorts } from "../mutations/createWorkbookMutationCommandPorts";
import { createBrowserSecureTransactionIdPort } from "../mutations/secureTransactionId";
import { createWorkbookMutationRuntime } from "../runtime/createWorkbookMutationRuntime";
import type { WorkbookMutationRuntime } from "../runtime/WorkbookMutationRuntime";
import { browserWorkbookRuntimeDependencies } from "../runtime/workbookRuntimePorts";
import { timelineCaptureOwnerFor } from "../timeline/actions/timelineCaptureOwnerFor";
import { timelineMentionOwnerFor } from "../timeline/actions/timelineMentionOwnerFor";
import { createTimelineCandidateReader } from "../timeline/adapters/createTimelineCandidateReader";
import { createTimelineMentionEntityCreationAdapter } from "../timeline/adapters/createTimelineMentionEntityCreationAdapter";
import { createTimelineMentionResolutionAdapter } from "../timeline/adapters/createTimelineMentionResolutionAdapter";
import { createTimelineMentionSourceReader } from "../timeline/adapters/createTimelineMentionSourceReader";
import { createTimelineRecordActionAdapter } from "../timeline/adapters/createTimelineRecordActionAdapter";
import {
  normalizeTimelineFullRow,
  rowFromApi,
} from "../timeline/models/timelineRowModel";
import { timelineMutationOwnerFor } from "../timeline/mutations/WorkbookTimelineMutationOwner";

/** Build retained dispatch capabilities once, before exposing the runtime to presentation. */
export function createWorkbookMutationInfrastructure({
  apiBase,
  incidentId,
  clientInstanceId,
  partyAuthorization,
}: {
  readonly apiBase: string | undefined;
  readonly incidentId: string;
  readonly clientInstanceId: string;
  readonly partyAuthorization: AuthorizationRecoveryPort;
}): WorkbookMutationRuntime {
  const transactionIds = createBrowserSecureTransactionIdPort();
  const pendingMutationPort = createWorkbookPendingMutationAdapter({
    apiBase,
    incidentId,
    readScope: () => mutationRuntime.recordReadScope,
    recordTiming: (name, details = {}) => {
      if (typeof performance !== "undefined")
        performance.mark(`cartulary.workbook.${name}`, { detail: details });
    },
  });
  const mutationRuntime = createWorkbookMutationRuntime(
    { clientInstanceId, incidentId },
    transactionIds,
    pendingMutationPort,
    {
      ...browserWorkbookRuntimeDependencies,
      authorization: partyAuthorization,
    },
  );
  // Readers report a denial under the revision their read began in.
  const authority = mutationRuntime.ownerAuthority;
  mutationRuntime.indicatorLifecycle.configure(
    createIndicatorLifecycleAdapter({
      apiBase,
      incidentId,
      readScope: () => mutationRuntime.recordReadScope,
    }),
  );
  mutationRuntime.indicatorObservations.configure(
    createObservationReader({
      apiBase,
      incidentId,
      readScope: () => mutationRuntime.recordReadScope,
    }),
    createObservationTransport({ apiBase, incidentId }),
  );
  mutationRuntime.indicatorCreate.configure(
    createObservationReader({
      apiBase,
      incidentId,
      readScope: () => mutationRuntime.recordReadScope,
    }),
    createIndicatorCreateTransport({
      apiBase,
      incidentId,
      readScope: () => mutationRuntime.recordReadScope,
    }),
  );
  const timelineMentions = timelineMentionOwnerFor(mutationRuntime);
  {
    timelineMentions.configure(
      createTimelineMentionResolutionAdapter({ apiBase }),
    );
    const readMentionSource = createTimelineMentionSourceReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
    });
    timelineMentions.configureSourceReader(async (recordId, signal) =>
      rowFromApi(
        normalizeTimelineFullRow(
          await readMentionSource(recordId, signal),
          "mention disclosure source",
        ),
      ),
    );
    timelineMentions.configureCreation(
      createTimelineMentionEntityCreationAdapter({
        apiBase,
        readScope: () => mutationRuntime.recordReadScope,
      }),
    );
  }
  const timelineCapture = timelineCaptureOwnerFor(mutationRuntime);
  timelineCapture.configure(
    createTimelineRecordActionAdapter({
      apiBase,
      readScope: () => mutationRuntime.recordReadScope,
    }),
    createTimelineCandidateReader({ apiBase, incidentId }),
  );
  mutationRuntime.decisionSupersession.configure(
    createWorkbookDecisionSupersessionAdapter({
      apiBase,
      incidentId,
      readScope: () => mutationRuntime.recordReadScope,
    }),
  );
  mutationRuntime.explicitPatches.configure(
    createRecordPatchTransport(
      createWorkbookOperationExecutor({ apiBase }),
      () => mutationRuntime.recordReadScope,
    ),
    (view, recordId, signal) =>
      readWorkbookAuthoringRecord(
        createWorkbookAuthoringReader({
          readScope: () => mutationRuntime.recordReadScope,
          apiBase,
          incidentId,
          authority,
        }),
        view,
        recordId,
        signal,
      ),
  );
  mutationRuntime.batches.configure(
    createWorkbookBatchTransport({
      apiBase,
      incidentId,
      readScope: () => mutationRuntime.recordReadScope,
    }),
  );
  const mutationCommands = createWorkbookMutationCommandPorts({
    readScope: () => mutationRuntime.recordReadScope,
    batches: mutationRuntime.batches,
    apiBase,
    incidentId,
    transactionIds,
  });
  mutationRuntime.history.configure(mutationCommands.records);
  mutationRuntime.entityMerge.configure(
    createWorkbookEntityMergeAdapter({ apiBase, incidentId }),
  );
  {
    const reader = createWorkbookAuthoringReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    });
    timelineMutationOwnerFor(mutationRuntime).configureReader(
      (recordId, signal) =>
        readWorkbookAuthoringRecord(
          reader,
          "cartulary.view.timeline.v2",
          recordId,
          signal,
        ),
    );
  }
  mutationRuntime.ordinaryCreate.configure(
    createOrdinaryCreateTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    ),
  );
  mutationRuntime.ordinaryCreate.configureReader(
    createWorkbookAuthoringReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    }),
  );
  mutationRuntime.noteAssociations.configure(
    createNoteAssociationReader({
      apiBase,
      incidentId,
      authority,
    }),
    createNoteAssociationTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    ),
  );
  mutationRuntime.noteCreate.configure(
    createNoteCreateReader({
      apiBase,
      incidentId,
      authority,
    }),
    createNoteCreateTransport(apiBase, () => mutationRuntime.recordReadScope),
  );
  mutationRuntime.coordinationCreate.configure(
    createWorkbookAuthoringReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    }),
    createCoordinationCreateTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    ),
  );
  mutationRuntime.contextualCreate.configure(
    createWorkbookAuthoringReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    }),
    createContextualCreateTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    ),
  );
  {
    const reader = createWorkbookAuthoringReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    });
    const transport = createEvidenceFileTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    );
    mutationRuntime.evidenceAttachments.configure(reader, transport);
    mutationRuntime.timelineFiles.configure(
      reader,
      transport,
      createTimelineFileLinkTransport(
        apiBase,
        () => mutationRuntime.recordReadScope,
      ),
    );
  }
  mutationRuntime.anchoredEvidence.configure(
    createWorkbookAuthoringReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    }),
    createAnchoredEvidenceTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    ),
  );
  mutationRuntime.assessmentAuthoring.configure(mutationCommands.assessment);
  mutationRuntime.partyLinks.configure(
    createPartyCreationTransport(
      apiBase,
      () => mutationRuntime.recordReadScope,
    ),
    createPartyLinkReader({
      readScope: () => mutationRuntime.recordReadScope,
      apiBase,
      incidentId,
      authority,
    }),
  );
  return mutationRuntime;
}
