import type { Dispatch, SetStateAction } from "react";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookClipboardPastePort } from "../../adapters/WorkbookClipboardPastePort";
import type { WorkbookCollaborationCoordinator } from "../../collaboration/WorkbookCollaborationCoordinator";
import type { WorkbookConflictActivation } from "../../components/WorkbookStatusStrip";
import type { WorkbookViewBarWorkingSetBinding } from "../../components/WorkbookViewBar";
import type { WorkbookEvidenceMetadataPort } from "../../evidence/WorkbookEvidenceMetadataPort";
import type { WorkbookSurfaceLayoutOwner } from "../../layout/useWorkbookLayoutFacade";
import type { WorkbookGridEntryFocusOwner } from "../../models/workbookGridEntryFocus";
import type { WorkbookQueryState } from "../../models/workbookQuery";
import type { WorkbookAuthorityReporter } from "../../mutations/workbookMutationAuthority";
import type {
  EvidenceCapabilityPort,
  TimelineMutationCommandPorts,
} from "../../mutations/workbookMutationCommandPorts";
import type { WorkbookIncidentPort } from "../../ports/WorkbookIncidentPort";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import type { WorkbookViewQueryPort } from "../../query/WorkbookViewQueryPort";
import type { WorkbookMutationRuntime } from "../../runtime/WorkbookMutationRuntime";

export type TimelineWorkbookIncidentRole =
  | "viewer"
  | "editor"
  | "reviewer"
  | "admin"
  | "";

export type TimelineWorkbookEntityRow = {
  readonly entityType: "host" | "identity";
  readonly recordId: string;
  readonly rowVersion: number;
  readonly label: string;
  readonly secondaryText: string;
  readonly state: string;
  readonly aliasTexts: string[];
  readonly linkedEventCount: number;
  readonly rawRow: WorkbookQueryRow;
  readonly identifiers: readonly {
    readonly key: string;
    readonly label: string;
    readonly value: string;
  }[];
};

export type TimelineWorkbookSurfaceRuntime = {
  readonly attachCollaborationSession: boolean;
  readonly collaborationProjection: WorkbookCollaborationCoordinator;
  readonly mutationRuntime: WorkbookMutationRuntime;
  readonly clipboardPaste: WorkbookClipboardPastePort;
  readonly mutationCommands: TimelineMutationCommandPorts;
  readonly evidenceAccess: EvidenceCapabilityPort;
  readonly evidenceMetadata: WorkbookEvidenceMetadataPort;
  readonly gridEntryFocus: WorkbookGridEntryFocusOwner;
  readonly incident: {
    readonly id: string;
    readonly apiBase: string | undefined;
    readonly continuityResetKey: string;
    readonly currentUserId: string | null;
    readonly currentRole: TimelineWorkbookIncidentRole | null;
    readonly incidentPort: WorkbookIncidentPort;
    readonly sheetRef: SheetRef;
    readonly inspectorResetKey: string;
    readonly reloadToken: number;
  };
  readonly query: {
    readonly viewQuery: WorkbookViewQueryPort;
    readonly state: WorkbookQueryState;
    readonly setState: Dispatch<SetStateAction<WorkbookQueryState>>;
    readonly viewBarWorkingSet: WorkbookViewBarWorkingSetBinding | null;
  };
  readonly entities: {
    readonly hosts: readonly TimelineWorkbookEntityRow[];
    readonly identities: readonly TimelineWorkbookEntityRow[];
    readonly index: Record<string, TimelineWorkbookEntityRow>;
    readonly refresh: (() => Promise<void> | void) | undefined;
  };
  readonly layout: WorkbookSurfaceLayoutOwner;
  readonly onActivateConflict: WorkbookConflictActivation | undefined;
  /** Receives denied Timeline reads under the revision each read began in. */
  readonly authority: WorkbookAuthorityReporter;
};
