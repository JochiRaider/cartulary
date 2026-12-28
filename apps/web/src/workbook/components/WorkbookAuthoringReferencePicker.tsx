import {
  getViewContract,
  type ReferencePickerSource,
  type ReferencePickerTarget,
} from "@cartulary/view-contracts";
import {
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { Button, FieldLabelText, Select } from "../../shared/controls/controls";
import { useWorkbookAuthoringInventory } from "../hooks/useWorkbookAuthoringInventory";
import {
  candidatePagePending,
  useWorkbookCandidateDiscovery,
  WorkbookCandidateAuthorityContext,
} from "../hooks/useWorkbookCandidateDiscovery";
import { emptyWorkbookQueryState } from "../models/workbookQuery";
import type {
  WorkbookAuthoringReadPort,
  WorkbookAuthoringSelection,
} from "../ports/WorkbookAuthoringReadPort";
import type { WorkbookCandidateReader } from "../ports/WorkbookCandidateReadPort";
import {
  WorkbookCandidateBrowsing,
  workbookCandidateAuthorizationMessage,
} from "./WorkbookCandidateBrowsing";
import { WorkbookCandidateQueryControl } from "./WorkbookCandidateQueryControl";
import {
  type WorkbookCandidateListFocus,
  WorkbookCandidateSelection,
} from "./WorkbookCandidateSelection";
import { inputStyle } from "./workbookGridControlStyles";

export type WorkbookAuthoringReferencePickerProps = Readonly<{
  label: string;
  targetKey: string;
  testId: string;
  target: ReferencePickerTarget;
  initialView?: string;
  multiple: boolean;
  captureRowVersion?: boolean;
  maximum: number;
  selected: readonly WorkbookAuthoringSelection[];
  reader: Pick<WorkbookAuthoringReadPort, "page" | "availableViews">;
  revision: number;
  disabled: boolean;
  surfaceLabel?: string;
  regionLabel?: string;
  applyLabel?: string;
  cancelLabel?: string;
  onApply: (selected: readonly WorkbookAuthoringSelection[]) => void;
  onCancel: () => void;
}>;

/** Staging is local to the attached control; the parent alone applies or submits. */
export function WorkbookAuthoringReferencePicker(
  props: WorkbookAuthoringReferencePickerProps,
) {
  const authority = useContext(WorkbookCandidateAuthorityContext);
  const freshness = `${authority.identity}:${props.revision}`;
  const [staged, setStaged] = useState({ freshness, items: props.selected });
  let selected = staged.items;
  if (staged.freshness !== freshness) {
    selected = selected.map((item) => ({ ...item, displayText: "" }));
  }
  // Callers may pass a fresh target each render; reads key on its value.
  const targetValue = JSON.stringify(props.target);
  const target = useMemo(
    () => JSON.parse(targetValue) as ReferencePickerTarget,
    [targetValue],
  );
  const surfaces =
    target.identityKind === "incident_member" ? [] : target.viewSchemaIds;
  const [view, setView] = useState<string | null>(
    target.identityKind === "incident_member"
      ? null
      : (props.initialView ??
          props.selected[0]?.viewSchemaId ??
          surfaces[0] ??
          null),
  );
  const [query, setQuery] = useState(emptyWorkbookQueryState);
  const inventory = useWorkbookAuthoringInventory(
    props.reader,
    target,
    props.targetKey,
    props.revision,
  );
  const read = useCallback<WorkbookCandidateReader<WorkbookAuthoringSelection>>(
    async (input) => {
      const source = pickerSource(target, view);
      if (!source) return { kind: "aborted" };
      const result = await props.reader.page({ ...input, source });
      if (result.kind !== "accepted") return result;
      return {
        kind: "accepted",
        value: {
          ...result.value,
          candidates: result.value.candidates.map((item) => ({
            recordId: item.recordId,
            displayText: item.displayText,
            viewSchemaId: item.viewSchemaId,
            ...(props.captureRowVersion && item.row
              ? { rowVersion: item.row.row_version }
              : {}),
          })),
        },
      };
    },
    [props.reader, props.captureRowVersion, target, view],
  );
  const available =
    inventory.membershipOnly ||
    (view !== null && inventory.views.includes(view));
  const page = useWorkbookCandidateDiscovery(
    read,
    query,
    `${props.targetKey}:${view ?? ""}`,
    props.revision,
    available && !props.disabled,
  );
  const concealed =
    !authority.canRead || page.concealed || inventory.discovery.concealed;
  if (
    !props.captureRowVersion &&
    !props.disabled &&
    available &&
    !concealed &&
    !page.pending &&
    !page.failure &&
    page.page
  ) {
    selected = reconcileSelectedLabels(selected, page.page.candidates);
  }
  if (staged.freshness !== freshness || staged.items !== selected) {
    setStaged({ freshness, items: selected });
  }
  const cancel = useRef<HTMLButtonElement>(null);
  const candidateList = useRef<WorkbookCandidateListFocus | null>(null);
  useEffect(() => {
    cancel.current?.focus({ preventScroll: true });
  }, []);
  return (
    <section
      aria-label={props.regionLabel ?? `Choose ${props.label.toLowerCase()}`}
      style={{
        display: "grid",
        gap: "var(--ct-spacing-sm)",
        minWidth: 0,
        border: "var(--ct-border-hairline)",
        padding: "var(--ct-spacing-sm)",
      }}
      onKeyDown={(event) => {
        event.stopPropagation();
        if (event.key === "Escape") {
          event.preventDefault();
          props.onCancel();
        }
      }}
    >
      {surfaces.length > 1 ? (
        <label>
          <FieldLabelText>
            {props.surfaceLabel ?? "Reference surface"}
          </FieldLabelText>
          <Select
            aria-label={props.surfaceLabel ?? "Reference surface"}
            style={inputStyle}
            value={view ?? ""}
            disabled={concealed}
            onChange={(event) => {
              setView(event.currentTarget.value);
              setQuery(emptyWorkbookQueryState());
            }}
          >
            {[
              ...new Set([
                ...(view === null ? [] : [view]),
                ...inventory.views,
              ]),
            ].map((id) => (
              <option key={id} value={id}>
                {getViewContract(id)?.title ?? id}
              </option>
            ))}
          </Select>
        </label>
      ) : null}
      {!inventory.membershipOnly &&
      (!inventory.discovery.page || inventory.discovery.failure) ? (
        <div>
          <p role={inventory.discovery.failure ? "alert" : "status"}>
            {inventory.discovery.concealed
              ? workbookCandidateAuthorizationMessage(
                  inventory.discovery.failure,
                )
              : (inventory.discovery.failure?.message ??
                "Loading reference surfaces…")}
          </p>
          {inventory.discovery.failure && !inventory.discovery.concealed ? (
            <Button
              type="button"
              tone="secondary"
              onClick={() => void inventory.discovery.controller.retry()}
            >
              Retry surfaces
            </Button>
          ) : null}
        </div>
      ) : null}
      {!available && inventory.discovery.page ? (
        <p role="status">
          This reference surface is unavailable. Your selection is retained.
        </p>
      ) : null}
      {view !== null && getViewContract(view) && !concealed ? (
        <WorkbookCandidateQueryControl
          key={view}
          view={view}
          label={props.label}
          query={query}
          onApply={setQuery}
        />
      ) : null}
      <WorkbookCandidateSelection
        candidates={page.page?.candidates ?? []}
        pending={candidatePagePending(page, !props.disabled)}
        selected={selected}
        multiple={props.multiple}
        maximum={props.maximum}
        label={props.label}
        testId={props.testId}
        scopeKey={`${props.targetKey}:${view ?? ""}`}
        disabled={props.disabled || concealed}
        concealed={concealed}
        removalFallback={() => cancel.current}
        listRef={candidateList}
        onChange={(items) => setStaged({ freshness, items })}
      />
      {available ? (
        <WorkbookCandidateBrowsing
          discovery={page}
          focusList={() => candidateList.current?.focus()}
        />
      ) : null}
      <Button
        tone="secondary"
        type="button"
        disabled={
          props.disabled || concealed || selected.length > props.maximum
        }
        onClick={() => props.onApply(selected)}
      >
        {props.applyLabel ?? "Apply references"}
      </Button>
      <Button
        ref={cancel}
        tone="secondary"
        type="button"
        onClick={props.onCancel}
      >
        {props.cancelLabel ?? "Cancel references"}
      </Button>
    </section>
  );
}

/** Current authorized presentation never replaces retained reference metadata. */
function reconcileSelectedLabels(
  selected: readonly WorkbookAuthoringSelection[],
  candidates: readonly WorkbookAuthoringSelection[],
): readonly WorkbookAuthoringSelection[] {
  let changed = false;
  const items = selected.map((item) => {
    const candidate = candidates.find(
      (candidate) =>
        candidate.recordId === item.recordId &&
        (candidate.viewSchemaId === null) === (item.viewSchemaId === null),
    );
    if (!candidate?.displayText || candidate.displayText === item.displayText)
      return item;
    changed = true;
    return { ...item, displayText: candidate.displayText };
  });
  return changed ? items : selected;
}

/** The read for the chosen surface; a member list has exactly one. */
function pickerSource(
  target: ReferencePickerTarget,
  view: string | null,
): ReferencePickerSource | null {
  if (target.identityKind === "incident_member") return target;
  return view === null
    ? null
    : { identityKind: target.identityKind, viewSchemaId: view };
}
