import {
  getViewContract,
  type InspectorConfig,
  type InspectorDisabledCondition,
  type InspectorFeatureGroup,
} from "@cartulary/view-contracts";
import {
  useContext,
  useEffect,
  useId,
  useMemo,
  useRef,
  useSyncExternalStore,
} from "react";
import { Button } from "../../shared/controls/controls";
import { ListAppend } from "../../shared/ListAppend";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import {
  workbookFormFieldsStyle,
  workbookFormMessageStyle,
} from "../components/workbookFormStyles";
import type { WorkbookRecordReference } from "../ports/WorkbookRecordReferencePort";
import { admitCanonicalInspectorFeature } from "./canonicalInspectorAdmission";
import { inspectorCommandRowStyle } from "./presentation/WorkbookInspectorActions";
import {
  workbookInspectorDisabledReason,
  workbookInspectorDisabledReasonText,
} from "./presentation/workbookInspectorPresentationModel";
import { WorkbookInspectorRelatedRecordOpen } from "./WorkbookInspectorRelatedRecordOpen";
import {
  WorkbookRecordReferenceContext,
  type WorkbookRecordReferenceRuntime,
} from "./WorkbookRecordReferenceContext";
import {
  type WorkbookRecordReferenceListing,
  WorkbookRecordReferenceReadController,
} from "./WorkbookRecordReferenceReadController";

/** The admitted group whose binding reads `listRecordReferences`, if any. */
export function inspectorRecordReferenceFeature(
  config: InspectorConfig,
): InspectorFeatureGroup | null {
  for (const candidate of config.featureGroups) {
    if (candidate.routeBinding.kind !== "record_references") continue;
    const feature = admitCanonicalInspectorFeature(
      config,
      candidate.featureGroupKey,
    );
    if (feature?.routeBinding.owner === "record_references_route")
      return feature;
  }
  return null;
}

/**
 * The scope sentence: the list holds direct links only, and the surface's
 * Show related commands reach what it omits (Core 03 REQ-03-325).
 */
export function recordReferenceScopeSentence(config: InspectorConfig): string {
  const labels = config.featureGroups.flatMap((candidate) => {
    if (candidate.routeBinding.kind !== "surface_pivot") return [];
    const feature = admitCanonicalInspectorFeature(
      config,
      candidate.featureGroupKey,
    );
    return feature === null ? [] : [feature.label];
  });
  const lead = "This list shows direct links only, not every relationship.";
  if (labels.length === 0) return lead;
  const named =
    labels.length === 1
      ? labels[0]
      : `${labels.slice(0, -1).join(", ")} or ${labels.at(-1)}`;
  return `${lead} To find other related records, use ${named}.`;
}

/**
 * Referenced by, at the end of Relationships (Core 03 REQ-03-325, Design
 * §12.7A): one disclosure row, collapsed by default, with no count. Only an
 * expanded region for a live record reads. Results never take focus.
 */
export function WorkbookInspectorReferencedByRegion(props: {
  readonly config: InspectorConfig;
  readonly feature: InspectorFeatureGroup;
  readonly subjectId: string;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
}) {
  const runtime = useContext(WorkbookRecordReferenceContext);
  return runtime === null ? null : (
    <ReferencedByRegion {...props} runtime={runtime} />
  );
}

function ReferencedByRegion({
  runtime,
  config,
  feature,
  subjectId,
  currentIncidentRole,
  disabledTokens,
}: {
  readonly runtime: WorkbookRecordReferenceRuntime;
  readonly config: InspectorConfig;
  readonly feature: InspectorFeatureGroup;
  readonly subjectId: string;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
}) {
  const expanded = useSyncExternalStore(
    runtime.expansion.subscribe,
    runtime.expansion.getSnapshot,
  );
  const reason = workbookInspectorDisabledReason({
    currentIncidentRole,
    featureGroup: feature,
    stateTokens: disabledTokens,
  });
  const open = expanded && reason === null;
  const controller = useMemo(
    () =>
      new WorkbookRecordReferenceReadController(
        runtime.reader,
        runtime.changes,
      ),
    [runtime.reader, runtime.changes],
  );
  const snapshot = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const target = open ? subjectId : null;
  useEffect(() => {
    controller.setTarget(target);
  }, [controller, target]);
  useEffect(() => () => controller.setTarget(null), [controller]);
  const regionId = useId();
  const disclosure = useRef<HTMLButtonElement | null>(null);
  // A control that leaves with its state hands focus back to the disclosure
  // row, so focus never falls to the document or to a result.
  const keepFocus = (action: () => void) => () => {
    action();
    disclosure.current?.focus();
  };
  const listing = snapshot?.subjectId === subjectId ? snapshot : null;
  return (
    <div
      data-inspector-feature={feature.featureGroupKey}
      style={workbookFormFieldsStyle}
    >
      <Button
        ref={disclosure}
        tone="quiet"
        style={inspectorCommandRowStyle}
        aria-expanded={open}
        aria-controls={open ? regionId : undefined}
        disabled={reason !== null}
        data-record-references-disclosure="true"
        onClick={() => {
          runtime.expansion.set(!expanded);
        }}
      >
        {feature.label}
      </Button>
      {reason === null ? null : (
        <p style={workbookFormMessageStyle}>
          {workbookInspectorDisabledReasonText(reason)}
        </p>
      )}
      {open ? (
        <div id={regionId} data-record-references-state={listing?.phase}>
          <ListingContent
            config={config}
            listing={listing}
            onRetry={keepFocus(() => controller.retry())}
            onRetryMore={() => controller.retry()}
            onRefresh={keepFocus(() => controller.refresh())}
            onShowMore={() => controller.showMore()}
          />
        </div>
      ) : null}
    </div>
  );
}

function ListingContent({
  config,
  listing,
  onRetry,
  onRetryMore,
  onRefresh,
  onShowMore,
}: {
  readonly config: InspectorConfig;
  readonly listing: WorkbookRecordReferenceListing | null;
  readonly onRetry: () => void;
  /** Reads a failed next page again; its command stays, so focus does too. */
  readonly onRetryMore: () => void;
  readonly onRefresh: () => void;
  readonly onShowMore: () => void;
}) {
  const scope = (
    <p style={workbookFormMessageStyle}>
      {recordReferenceScopeSentence(config)}
    </p>
  );
  if (
    listing === null ||
    listing.phase === "settling" ||
    listing.phase === "loading"
  )
    return <p style={workbookFormMessageStyle}>Loading references.</p>;
  if (listing.phase === "failed")
    return (
      <>
        <p style={workbookFormMessageStyle}>
          {failureText(listing.failure?.publicCode)}
        </p>
        <Button tone="secondary" onClick={onRetry}>
          Retry
        </Button>
      </>
    );
  const incoming = listing.items.filter(
    (item) => item.direction === "incoming",
  );
  const outgoing = listing.items.filter(
    (item) => item.direction === "outgoing",
  );
  return (
    <>
      {listing.stale ? (
        <>
          <p style={workbookFormMessageStyle}>
            These references may have changed.
          </p>
          <Button tone="secondary" onClick={onRefresh}>
            Refresh
          </Button>
        </>
      ) : null}
      {listing.items.length === 0 ? (
        <p style={workbookFormMessageStyle}>No listed references</p>
      ) : (
        <>
          <ReferenceList
            config={config}
            label="Referenced by"
            items={incoming}
          />
          <ReferenceList
            config={config}
            label="Linked from this record"
            items={outgoing}
          />
        </>
      )}
      <ListAppend
        label="Show more"
        more={listing.nextCursor !== null}
        pending={listing.more === "loading"}
        failure={
          listing.more === "failed"
            ? {
                text: (
                  <p style={workbookFormMessageStyle}>
                    {failureText(listing.failure?.publicCode)}
                  </p>
                ),
                retry: onRetryMore,
              }
            : null
        }
        onAppend={onShowMore}
      />
      {scope}
    </>
  );
}

function ReferenceList({
  config,
  label,
  items,
}: {
  readonly config: InspectorConfig;
  readonly label: string;
  readonly items: readonly WorkbookRecordReference[];
}) {
  return (
    <section aria-label={label}>
      <h4 style={workbookFormMessageStyle}>{label}</h4>
      {items.length === 0 ? (
        <p style={workbookFormMessageStyle}>No listed references</p>
      ) : (
        <ul style={{ margin: 0, paddingInlineStart: "var(--ct-spacing-md)" }}>
          {items.map((item) => (
            <li key={item.itemRef} data-record-reference-item={item.itemRef}>
              <WorkbookInspectorRelatedRecordOpen
                config={config}
                target={{
                  recordId: item.recordId,
                  label: item.displayText,
                  viewSchemaId: item.viewSchemaId,
                }}
              />{" "}
              <span style={workbookFormMessageStyle}>{placement(item)}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

/** The counterpart's surface name and, when one cites it, the field label. */
function placement(item: WorkbookRecordReference): string {
  const surface =
    item.viewSchemaId === null ? undefined : getViewContract(item.viewSchemaId);
  if (!surface) return "No workbook surface";
  const field =
    item.fieldKey === null ? undefined : surface.fieldMap[item.fieldKey];
  return field ? `${surface.title}, ${field.label}` : surface.title;
}

function failureText(publicCode: string | undefined): string {
  return publicCode === "incident_not_found"
    ? "References are not available for this record."
    : "References could not be loaded.";
}
