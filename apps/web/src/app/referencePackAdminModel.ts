import {
  commonJobDoesNotRegress,
  terminalCommonJob,
} from "../services/commonJobContract";
import type {
  ReferencePackAction,
  ReferencePackAttempt,
  ReferencePackCommand,
  ReferencePackJobResource,
  ReferencePackPaging,
  ReferencePackProblem,
  ReferencePackQuery,
  ReferencePackReason,
  ReferencePackValidationSummary,
  ReferencePackVersion,
} from "../services/referencePacks";
import { countNoun } from "../shared/countNoun";
import {
  isTemporaryUnavailability,
  temporaryUnavailabilityText,
} from "../shared/publicError";
import { resolvePublicErrorPresentation } from "../shared/publicErrorPresentation";

export type ReferencePackAuthority = {
  readonly lifetime: string;
  readonly actorId: string;
};
export function referencePackJobPurpose(command: ReferencePackCommand) {
  if (command.kind === "import") return "reference_pack_import";
  if (command.kind === "reverify") return "reference_pack_reverify";
  if (command.kind === "refresh_all" || command.kind === "refresh_selected")
    return "reference_pack_refresh";
  return null;
}
export const defaultReferencePackPaging: ReferencePackPaging = {
  limit: 100,
  has_more: false,
  next_cursor: null,
};
export const emptyReferencePackQuery: ReferencePackQuery = {
  active: "",
  packVersionState: "",
  search: "",
};
export function normalizeReferencePackQuery(
  input: ReferencePackQuery,
): ReferencePackQuery {
  return {
    ...input,
    search: input.search
      .normalize("NFC")
      .replace(/^\p{White_Space}+|\p{White_Space}+$/gu, ""),
  };
}
export function sameReferencePackQuery(
  a: ReferencePackQuery,
  b: ReferencePackQuery,
) {
  return (
    a.search === b.search &&
    a.active === b.active &&
    a.packVersionState === b.packVersionState
  );
}
export function referencePackIdentity(pack: {
  readonly pack_key: string;
  readonly pack_version: string;
}) {
  return JSON.stringify([pack.pack_key, pack.pack_version]);
}
/**
 * The cancellation a job shows. An acknowledged request says that the
 * operation may still finish, which is true only until the operation ends.
 */
export function referencePackCancellationShown(
  job: ReferencePackKnownJob,
): ReferencePackKnownJob["cancellation"] {
  return job.cancellation?.phase === "acknowledged" &&
    terminalCommonJob(job.snapshot)
    ? null
    : job.cancellation;
}
export function referencePackEligible(
  pack: ReferencePackVersion,
  action: ReferencePackAction,
) {
  if (pack.removed || pack.pending_work) return false;
  if (action === "activate")
    return pack.health === "verified_available" && !pack.active;
  if (pack.distribution_kind === "packaged_builtin") return false;
  if (action === "remove") return !pack.active && !pack.reproducibility_pinned;
  if (action === "disable")
    return (
      pack.health === "verified_available" && !pack.administratively_disabled
    );
  return pack.last_verified_at !== null;
}
export type ReferencePackOperation = {
  readonly id: string;
  readonly command: ReferencePackCommand;
  readonly attempt: ReferencePackAttempt | null;
  readonly phase:
    | "checking"
    | "submitting"
    | "replaying"
    | "accepted"
    | "committed"
    | "rejected"
    | "uncertain"
    | "failed"
    | "canceled";
  readonly jobId: string | null;
  readonly problem: ReferencePackProblem | null;
};
export type ReferencePackKnownJob = {
  readonly operationId: string;
  readonly command: ReferencePackCommand;
  readonly snapshot: ReferencePackJobResource;
  readonly observation:
    | "idle"
    | "reading"
    | "paused"
    | "failed"
    | "unavailable";
  readonly problem: ReferencePackProblem | null;
  readonly cancellation: {
    readonly request: Readonly<{ client_txn_id: string }>;
    readonly phase:
      | "checking"
      | "submitting"
      | "uncertain"
      | "rejected"
      | "acknowledged";
    readonly problem: ReferencePackProblem | null;
  } | null;
};
export type ReferencePackCatalog = {
  readonly rows: readonly ReferencePackVersion[];
  readonly paging: ReferencePackPaging;
  readonly acceptedQuery: ReferencePackQuery | null;
  readonly generation: number;
  readonly invalidation: number;
  readonly pending: {
    readonly generation: number;
    readonly query: ReferencePackQuery;
    readonly append: boolean;
    readonly invalidation: number;
  } | null;
  readonly problem: ReferencePackProblem | null;
  readonly dirty: boolean;
};
export type ReferencePackDiagnostics =
  | { readonly reference: string; readonly phase: "loading" | "paused" }
  | {
      readonly reference: string;
      readonly phase: "failed";
      readonly problem: ReferencePackProblem;
    }
  | {
      readonly reference: string;
      readonly phase: "ready";
      readonly summary: ReferencePackValidationSummary;
    };
export type ReferencePackAdminState = {
  readonly authority: ReferencePackAuthority | null;
  readonly active: boolean;
  readonly access: "ready" | "checking" | "unavailable" | "denied";
  readonly reconciling: boolean;
  readonly input: ReferencePackQuery;
  readonly query: ReferencePackQuery;
  readonly catalog: ReferencePackCatalog;
  readonly selectedKeys: readonly string[];
  readonly file: File | null;
  readonly operation: ReferencePackOperation | null;
  readonly jobs: Readonly<Record<string, ReferencePackKnownJob>>;
  readonly diagnostics: Readonly<Record<string, ReferencePackDiagnostics>>;
  readonly scrollTop: number;
  readonly announcement: { readonly serial: number; readonly text: string };
};
export function initialReferencePackState(): ReferencePackAdminState {
  return {
    authority: null,
    active: false,
    access: "denied",
    reconciling: false,
    input: { ...emptyReferencePackQuery },
    query: { ...emptyReferencePackQuery },
    catalog: {
      rows: [],
      paging: defaultReferencePackPaging,
      acceptedQuery: null,
      generation: 0,
      invalidation: 0,
      pending: null,
      problem: null,
      dirty: true,
    },
    selectedKeys: [],
    file: null,
    operation: null,
    jobs: {},
    diagnostics: {},
    scrollTop: 0,
    announcement: { serial: 0, text: "" },
  };
}
export function referencePackBusy(state: ReferencePackAdminState) {
  return (
    (state.operation !== null &&
      ["checking", "submitting", "replaying", "uncertain", "accepted"].includes(
        state.operation.phase,
      )) ||
    Object.values(state.jobs).some((job) => !terminalCommonJob(job.snapshot))
  );
}
export function referencePackListStatus(state: ReferencePackAdminState) {
  const catalog = state.catalog;
  if (catalog.pending) return "Searching reference packs";
  if (catalog.problem)
    return catalog.acceptedQuery === null
      ? "Reference packs unavailable"
      : "The reference packs shown may be out of date";
  if (catalog.acceptedQuery === null) return "Reference packs not loaded";
  if (!catalog.rows.length)
    return sameReferencePackQuery(
      catalog.acceptedQuery,
      emptyReferencePackQuery,
    )
      ? "No reference packs imported"
      : "No reference packs match these filters";
  return catalog.dirty ? "Reference pack catalog needs reloading" : "";
}
/** The catalog read's state, for the list's status element. */
export function referencePackCatalogState(state: ReferencePackAdminState) {
  const catalog = state.catalog;
  if (catalog.pending) return "loading";
  if (catalog.problem) return "unavailable";
  if (catalog.acceptedQuery === null) return "unloaded";
  return catalog.dirty ? "stale" : "ready";
}
export function referencePackCommandLabel(command: ReferencePackCommand) {
  switch (command.kind) {
    case "import":
      return `Import ${command.filename}`;
    case "refresh_all":
      return "Refresh all reference packs";
    case "refresh_selected":
      return `Refresh ${countNoun(command.packKeys.length, "selected pack key", "selected pack keys")}`;
    default:
      return `${{ activate: "Activate", disable: "Disable", reverify: "Reverify", remove: "Remove" }[command.kind]} ${command.target.pack_key}@${command.target.pack_version}`;
  }
}
const verificationFailed =
  "Pack verification failed. Review the bundle and its integrity before another import or verification.";
const sizeLimitExceeded = "The bundle exceeds a size limit of this deployment.";
const manifestInvalid = "The bundle manifest is malformed.";
const contentInvalid =
  "The bundle content failed validation. Review the validation details.";
const signedMetadataInvalid =
  "The bundle's signed metadata could not be verified.";
const dependencyUnsatisfied =
  "A pack that this version depends on is missing from the resulting pack set. Import or activate the dependency first.";
const dependencyCycle =
  "The resulting pack set would contain a dependency cycle. Review the dependencies of the selected versions.";
const packConflict =
  "This version conflicts with another pack in the resulting pack set. Disable the conflicting pack or choose another version.";
const typeRegistryIncompatible =
  "The replacement registry is incompatible with kept records or required Base entries.";

/**
 * One text for every reason the error registry declares for an operation
 * rejection. The key type is the registry's, so a reason the registry drops
 * or adds is a type error here.
 */
const operationRejectedText: Readonly<
  Record<ReferencePackReason<"reference_pack_operation_rejected">, string>
> = {
  verification_pending:
    "A verification operation is pending for this pack key. Wait for its outcome before another action.",
  no_successful_verification:
    "This version has never passed verification. Import its container again explicitly.",
  stale_admission_state:
    "A relevant dependency changed during this operation. Review current state and submit a new request.",
  clock_untrusted:
    "The deployment has not asserted a trusted clock. Ask the deployment operator to configure it before verification or activation.",
  pinned:
    "A snapshot, report or imported incident still uses this version. It cannot be removed while one does.",
  active:
    "This version is active. Disable it or activate a replacement before removal.",
  packaged_builtin:
    "Release-provided Base registries cannot be disabled or removed.",
  removed:
    "This version has been removed. An explicit import is required to restore it.",
  not_disableable:
    "This version is not available or is already disabled, so it cannot be disabled.",
  dependency_unsatisfied: dependencyUnsatisfied,
  dependency_cycle: dependencyCycle,
  pack_conflict: packConflict,
  required_registry_gap:
    "The pack set would lack a required Base registry. Ask the deployment operator to restore the Base registries.",
  contract_incompatible:
    "This version's pack contract is not supported by this deployment.",
  type_registry_incompatible: typeRegistryIncompatible,
};

/**
 * One text for every reason the error registry declares for a verification
 * failure. A reason with nothing more specific to say takes the general
 * text; the validation details name the failed check.
 */
const verificationFailedText: Readonly<
  Record<ReferencePackReason<"reference_pack_verification_failed">, string>
> = {
  archive_compression_ratio_exceeded: sizeLimitExceeded,
  archive_extracted_bytes_exceeded: sizeLimitExceeded,
  archive_member_count_exceeded: sizeLimitExceeded,
  archive_structure_invalid: verificationFailed,
  bundle_hint_invalid: verificationFailed,
  bundle_hint_noncanonical: verificationFailed,
  checksum_mismatch: "The bundle checksum did not match its contents.",
  container_bytes_exceeded: sizeLimitExceeded,
  content_schema_invalid: contentInvalid,
  content_semantic_invalid: contentInvalid,
  contract_incompatible:
    "The bundle contract version is not supported by this deployment.",
  dependency_cycle: dependencyCycle,
  dependency_unsatisfied: dependencyUnsatisfied,
  disallowed_content: "The bundle contains unsupported content.",
  disallowed_member_type: verificationFailed,
  duplicate_object_member: verificationFailed,
  manifest_encoding_invalid: manifestInvalid,
  manifest_json_invalid: manifestInvalid,
  manifest_noncanonical: manifestInvalid,
  manifest_schema_invalid: manifestInvalid,
  metadata_expired:
    "The bundle's signed metadata has expired. Obtain a current release.",
  metadata_expiry_policy_invalid: signedMetadataInvalid,
  metadata_mix_and_match_detected: signedMetadataInvalid,
  metadata_noncanonical: signedMetadataInvalid,
  metadata_rollback_detected: signedMetadataInvalid,
  missing_integrity_metadata: signedMetadataInvalid,
  pack_conflict: packConflict,
  pack_release_sequence_collision: verificationFailed,
  pack_release_sequence_rollback: verificationFailed,
  pack_version_collision: verificationFailed,
  path_collision: verificationFailed,
  path_traversal: "The bundle contains an unsafe archive path.",
  payload_missing: "A required bundle payload is missing.",
  required_member_missing: verificationFailed,
  signature_threshold_not_met: "The bundle signature could not be verified.",
  target_length_mismatch: signedMetadataInvalid,
  target_not_declared: signedMetadataInvalid,
  tuf_metadata_invalid: signedMetadataInvalid,
  tuf_root_rotation_invalid: signedMetadataInvalid,
  tuf_root_untrusted: signedMetadataInvalid,
  type_registry_incompatible: typeRegistryIncompatible,
  undeclared_member: verificationFailed,
  unexpected_target: signedMetadataInvalid,
  unsupported_container_format: verificationFailed,
  verification_timeout:
    "Verification did not finish within the deployment's time limit.",
};

/** Whether a closed reason map has a text for the reason. */
function hasReasonText<Reason extends string>(
  texts: Readonly<Record<Reason, string>>,
  reason: string | undefined,
): reason is Reason {
  return reason !== undefined && Object.hasOwn(texts, reason);
}

export function referencePackProblemText(problem: ReferencePackProblem) {
  if (isTemporaryUnavailability(problem)) return temporaryUnavailabilityText();
  switch (problem.kind) {
    case "operation_rejected":
      return hasReasonText(operationRejectedText, problem.reason)
        ? operationRejectedText[problem.reason]
        : "The operation is not eligible in the current pack state. Reload the catalog and review its dependencies.";
    case "state_conflict":
      return "The pack state changed. Review its current state before choosing another action.";
    case "activation_rejected":
      return problem.reason === "already_active"
        ? "This exact version is already active. Reload to review its current state."
        : "This version cannot be activated. Review its verification and availability.";
    case "verification_failed":
      return hasReasonText(verificationFailedText, problem.reason)
        ? verificationFailedText[problem.reason]
        : verificationFailed;
    case "transaction_conflict":
      return "This request conflicts with an earlier one. Review the current state; a request cannot be sent again with different content.";
    case "contract":
      return "The server response could not be validated.";
    case "transport":
      return "The server response was not received.";
    case "unavailable":
      return "This operation's status is unavailable. Its last known state may not be its current one.";
    default:
      return problem.code === "invalid_list_query"
        ? "The search or filters were rejected. Update the query and try again."
        : problem.code === "job_cancel_rejected"
          ? "Cancellation was rejected. Check the operation's current state."
          : resolvePublicErrorPresentation({
                code: problem.code,
                status: problem.status,
                operationFamily: "field_mutation",
                hasAuthorizedMaterialization: false,
              }).family === "local_validation"
            ? "The supplied values were rejected. Review the fields before trying again."
            : "The request was rejected. Review current state before trying again.";
  }
}
export function catalogStarted(
  state: ReferencePackAdminState,
  generation: number,
  append: boolean,
): ReferencePackAdminState {
  return {
    ...state,
    catalog: {
      ...state.catalog,
      generation,
      problem: null,
      paging: append ? state.catalog.paging : defaultReferencePackPaging,
      pending: {
        generation,
        append,
        query: { ...state.query },
        invalidation: state.catalog.invalidation,
      },
    },
  };
}
export function catalogAccepted(
  state: ReferencePackAdminState,
  generation: number,
  rows: readonly ReferencePackVersion[],
  paging: ReferencePackPaging,
): ReferencePackAdminState {
  const pending = state.catalog.pending;
  if (
    !pending ||
    pending.generation !== generation ||
    state.catalog.generation !== generation
  )
    return state;
  const merged = pending.append ? [...state.catalog.rows] : [];
  const positions = new Map(
    merged.map((row, index) => [referencePackIdentity(row), index]),
  );
  for (const row of rows) {
    const key = referencePackIdentity(row);
    const index = positions.get(key);
    if (index !== undefined) merged[index] = row;
    else {
      positions.set(key, merged.length);
      merged.push(row);
    }
  }
  return {
    ...state,
    catalog: {
      ...state.catalog,
      rows: merged,
      paging,
      acceptedQuery: pending.query,
      pending: null,
      problem: null,
      dirty: pending.invalidation !== state.catalog.invalidation,
    },
  };
}
export function catalogFailed(
  state: ReferencePackAdminState,
  generation: number,
  problem: ReferencePackProblem,
): ReferencePackAdminState {
  if (
    state.catalog.pending?.generation !== generation ||
    state.catalog.generation !== generation
  )
    return state;
  return {
    ...state,
    catalog: { ...state.catalog, pending: null, problem, dirty: true },
  };
}
export function catalogInvalidated(
  state: ReferencePackAdminState,
): ReferencePackAdminState {
  return {
    ...state,
    catalog: {
      ...state.catalog,
      dirty: true,
      invalidation: state.catalog.invalidation + 1,
      paging: defaultReferencePackPaging,
    },
  };
}
export function selectionChanged(
  state: ReferencePackAdminState,
  key: string,
  selected: boolean,
): ReferencePackAdminState {
  return {
    ...state,
    selectedKeys: selected
      ? [...new Set([...state.selectedKeys, key])].sort()
      : state.selectedKeys.filter((value) => value !== key),
  };
}
/** Accept one authoritative observation without regressing another job or operation. */
export function jobObserved(
  state: ReferencePackAdminState,
  id: string,
  snapshot: ReferencePackJobResource,
): ReferencePackAdminState {
  const job = state.jobs[id];
  if (!job || !commonJobDoesNotRegress(job.snapshot, snapshot)) return state;
  const terminal = terminalCommonJob(snapshot);
  return {
    ...state,
    jobs: {
      ...state.jobs,
      [id]: {
        ...job,
        snapshot,
        observation: "idle",
        problem: null,
        cancellation:
          terminal && job.cancellation?.phase === "uncertain"
            ? null
            : job.cancellation,
      },
    },
    operation:
      terminal && state.operation?.jobId === id
        ? {
            ...state.operation,
            phase:
              snapshot.status === "succeeded"
                ? "committed"
                : snapshot.status === "canceled"
                  ? "canceled"
                  : "failed",
          }
        : state.operation,
  };
}
