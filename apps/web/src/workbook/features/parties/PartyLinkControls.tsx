import {
  coordinationWorkflowTestId,
  genericCreateFieldTestId,
} from "@cartulary/ui-contracts";
import { requireViewContract } from "@cartulary/view-contracts";
import { useContext, useId, useLayoutEffect, useRef, useState } from "react";
import { GenericMutationControl } from "../../components/GenericMutationControl";
import { useSelectedReferenceRemovalFocus } from "../../components/useSelectedReferenceRemovalFocus";
import { WorkbookRecordCandidatePicker } from "../../components/WorkbookRecordCandidatePicker";
import { workbookReferenceIdentityStyle } from "../../components/workbookFormStyles";
import { WorkbookCandidateAuthorityContext } from "../../hooks/useWorkbookCandidateDiscovery";
import { WorkbookInspectorActionButton } from "../../inspector/presentation/WorkbookInspectorActions";
import { WorkbookInspectorConfirmation } from "../../inspector/presentation/WorkbookInspectorFeedback";
import { extractEmailFromPartyText } from "../../models/genericWorkbookModel";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import { buildGenericCreateRequest } from "../generic/genericCreateRequestBuilder";
import {
  offeredPartyModes,
  type PartyAction,
  type PartyLinkReadPort,
  type PartyMode,
  type PartyPair,
  partyCreateDraft,
  partyState,
  partyValues,
  partyViewId,
} from "./partyLinkModel";
import {
  partyInputStyle,
  partyStackStyle as stackStyle,
} from "./partyLinkStyles";
import { usePartyCandidates } from "./usePartyCandidates";
import {
  type PartyControlFocusHandoff,
  usePartyControlFocus,
} from "./usePartyControlFocus";

const modeControls: Readonly<
  Record<
    PartyMode,
    readonly [Parameters<typeof coordinationWorkflowTestId>[0], string]
  >
> = {
  create_from_text: ["party-create-from-text", "Create party from text"],
  link_existing: ["party-link-existing", "Link existing party"],
  clear_link: ["party-clear-link", "Clear party link"],
  clear_text: ["party-clear-text", "Clear party text"],
  clear_both: ["party-clear-both", "Clear both"],
};

export function PartyLinkControls({
  pair,
  row,
  reader,
  scopeKey,
  candidateRevision = 0,
  disabled,
  onCreate,
  onPatch,
  focusHandoff,
}: {
  pair: PartyPair;
  row: WorkbookQueryRow;
  reader: PartyLinkReadPort;
  scopeKey: string;
  candidateRevision?: number;
  disabled: boolean;
  onCreate: (draft: Readonly<Record<string, string>>) => void;
  onPatch: (action: PartyAction, target?: string) => void;
  focusHandoff?: PartyControlFocusHandoff | undefined;
}) {
  const formId = useId();
  const candidates = usePartyCandidates(reader, scopeKey, candidateRevision);
  const [confirmingClearBoth, setConfirmingClearBoth] = useState(false);
  const [selection, setSelection] = useState({
    recordId: "",
    revision: candidateRevision,
  });
  const target =
    selection.revision === candidateRevision ? selection.recordId : "";
  const setTarget = (recordId: string) =>
    setSelection({ recordId, revision: candidateRevision });
  const authority = useContext(WorkbookCandidateAuthorityContext);
  const candidateFocus = useRef<HTMLInputElement>(null);
  const group = useRef<HTMLElement>(null);
  const { text, reference } = partyValues(row, pair);
  const offered = offeredPartyModes({ text, reference });
  const controlFocus = usePartyControlFocus({
    unavailable: disabled,
    candidatesLoading: candidates.phase === "loading",
    concealed: !authority.canRead,
    candidateRef: candidateFocus,
    groupRef: group,
    handoff: focusHandoff,
  });
  const removalFocus = useSelectedReferenceRemovalFocus({
    ids: target ? [target] : [],
    scopeKey: `${scopeKey}:${candidateRevision}:${authority.identity}`,
    disabled: disabled || !authority.canRead || candidates.phase !== "ready",
    fallback: controlFocus.fallback,
    groupRef: group,
  });
  const [filter, setFilter] = useState("");
  const [creating, setCreating] = useState(false);
  useLayoutEffect(() => {
    if (creating)
      controlFocus
        .element("review")
        ?.querySelector<HTMLElement>("input, select")
        ?.focus({ preventScroll: true });
  }, [creating, controlFocus.element]);
  const cancel = () => {
    controlFocus.restore("create_from_text");
    setCreating(false);
  };
  // The trigger stays mounted beside its confirmation, so focus returns to
  // it before the confirmation closes.
  const closeClearBoth = () => {
    controlFocus.focus("clear_both");
    setConfirmingClearBoth(false);
  };
  const [draft, setDraft] = useState(() => partyCreateDraft(text));
  const [includeEmail, setIncludeEmail] = useState(false);
  const proposal = extractEmailFromPartyText(text);
  const contract = requireViewContract(partyViewId);
  const reviewed = {
    ...draft,
    "party.primary_email": includeEmail
      ? (draft["party.primary_email"] ?? "")
      : "",
  };
  // An offered mode is disabled only while transiently unavailable.
  const button = (
    mode: PartyMode,
    unavailable: boolean,
    action: () => void,
  ) => {
    if (!offered.includes(mode)) return null;
    const [id, label] = modeControls[mode];
    return (
      <WorkbookInspectorActionButton
        tone="secondary"
        ref={controlFocus.ref(mode)}
        data-testid={coordinationWorkflowTestId(id)}
        disabled={disabled || unavailable}
        onClick={action}
      >
        {label}
      </WorkbookInspectorActionButton>
    );
  };
  const clear = (mode: PartyMode, action: PartyAction) => {
    controlFocus.activate(mode);
    onPatch(action);
  };
  const save = () => {
    controlFocus.activate("review");
    onCreate(reviewed);
  };
  const field = (key: string) => {
    const entry = contract.fieldMap[key];
    if (!entry?.createWritable) return null;
    return (
      <label key={key} htmlFor={`${formId}-${key}`} style={stackStyle}>
        {entry.label}
        <GenericMutationControl
          id={`${formId}-${key}`}
          ariaLabel={`${entry.label} value`}
          collectionMode="add"
          field={entry}
          testId={genericCreateFieldTestId(key)}
          value={draft[key] ?? ""}
          onChange={(value) =>
            setDraft((previous) => ({ ...previous, [key]: value }))
          }
        />
      </label>
    );
  };
  const linked = candidates.rows.find(
    (candidate) => candidate.record_id === reference,
  );
  const chosen = candidates.rows.find(
    (candidate) => candidate.record_id === target,
  );
  if (!authority.canRead)
    return (
      <section aria-label={`${pair.label} Party`}>
        <p>Party references are unavailable.</p>
      </section>
    );
  return (
    <section ref={group} aria-label={`${pair.label} Party`} style={stackStyle}>
      <p style={{ margin: 0 }}>{partyState(row, pair)}</p>
      <p
        style={{ margin: 0, whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}
      >
        Source wording: {text || "None"}
      </p>
      <p style={{ margin: 0, overflowWrap: "anywhere" }}>
        Party link:{" "}
        {reference
          ? String(
              linked?.cells["party.display_name"]?.value ??
                "Linked Party; label not currently loaded",
            )
          : "None"}
        {reference ? (
          <span style={workbookReferenceIdentityStyle}>{reference}</span>
        ) : null}
      </p>
      {button("create_from_text", creating, () => {
        setDraft(partyCreateDraft(text));
        setIncludeEmail(false);
        setCreating(true);
      })}
      {creating ? (
        <form
          ref={controlFocus.ref("review")}
          aria-label="Review Party creation"
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              event.preventDefault();
              event.stopPropagation();
              cancel();
            }
          }}
          style={stackStyle}
          onSubmit={(event) => {
            event.preventDefault();
            if (
              !disabled &&
              buildGenericCreateRequest(contract, reviewed, "review")
            )
              save();
          }}
        >
          <p style={{ margin: 0 }}>
            Review the Party to save and link. An exact email or external
            reference match may reuse an existing Party without changing it.
            Source wording is preserved.
          </p>
          <fieldset
            disabled={disabled}
            style={{ ...stackStyle, border: 0, padding: 0 }}
          >
            {field("party.display_name")}
            {field("party.party_kind")}
            <label>
              <input
                type="checkbox"
                checked={includeEmail}
                onChange={(event) => {
                  setIncludeEmail(event.target.checked);
                  if (event.target.checked && !draft["party.primary_email"])
                    setDraft((previous) => ({
                      ...previous,
                      "party.primary_email": proposal ?? "",
                    }));
                }}
              />
              Include email{proposal ? ` proposal: ${proposal}` : " (optional)"}
            </label>
            {includeEmail ? field("party.primary_email") : null}
            <details>
              <summary>Optional Party details</summary>
              <div style={stackStyle}>
                {contract.fields
                  .filter(
                    (entry) =>
                      entry.createWritable &&
                      ![
                        "party.display_name",
                        "party.party_kind",
                        "party.primary_email",
                      ].includes(entry.fieldKey),
                  )
                  .map((entry) => field(entry.fieldKey))}
              </div>
            </details>
          </fieldset>
          <WorkbookInspectorActionButton
            tone="secondary"
            disabled={
              disabled ||
              !buildGenericCreateRequest(contract, reviewed, "review")
            }
            onClick={save}
          >
            Save Party and link
          </WorkbookInspectorActionButton>
          <WorkbookInspectorActionButton tone="secondary" onClick={cancel}>
            Cancel Party review
          </WorkbookInspectorActionButton>
        </form>
      ) : null}
      <label style={stackStyle}>
        Filter loaded Parties
        <input
          ref={controlFocus.ref("filter")}
          style={partyInputStyle}
          value={filter}
          onChange={(event) => setFilter(event.target.value)}
        />
      </label>
      <WorkbookRecordCandidatePicker
        label="Existing party"
        testId={coordinationWorkflowTestId("party-existing")}
        disabled={disabled || candidates.phase !== "ready"}
        candidates={candidates.rows
          .map((candidate) => ({
            recordId: candidate.record_id,
            displayText: String(
              candidate.cells["party.display_name"]?.value ??
                candidate.record_id,
            ),
          }))
          .filter(
            (candidate) =>
              candidate.recordId === target ||
              candidate.displayText
                .toLowerCase()
                .includes(filter.toLowerCase()),
          )}
        selectedRecordId={target || null}
        focusTargetRef={candidateFocus}
        onSelect={setTarget}
      />
      {target ? (
        <div
          ref={controlFocus.ref("selection")}
          style={{ minWidth: 0, overflowWrap: "anywhere" }}
        >
          <span>
            Selected party:{" "}
            {String(
              chosen?.cells["party.display_name"]?.value ??
                "Selected reference",
            )}
          </span>
          <span style={workbookReferenceIdentityStyle}>{target}</span>
          <WorkbookInspectorActionButton
            ref={removalFocus.buttonRef(target)}
            type="button"
            tone="secondary"
            disabled={disabled || candidates.phase !== "ready"}
            onClick={(event) =>
              removalFocus.remove(target, event.currentTarget, () =>
                setTarget(""),
              )
            }
          >
            Clear selected party
          </WorkbookInspectorActionButton>
        </div>
      ) : (
        <span>No party selected.</span>
      )}
      <p role="status" style={{ margin: 0 }}>
        {candidates.phase === "loading"
          ? "Loading Parties…"
          : (candidates.error ??
            (candidates.rows.length
              ? `${candidates.rows.length} Parties loaded.${candidates.hasMore ? " More Parties are available." : ""}`
              : "No eligible Parties found."))}
      </p>
      {candidates.phase === "failed" ? (
        <WorkbookInspectorActionButton
          ref={controlFocus.ref("retry")}
          tone="secondary"
          onClick={() => {
            setTarget("");
            void candidates.retry();
          }}
        >
          Retry Party read
        </WorkbookInspectorActionButton>
      ) : null}
      {candidates.hasMore ? (
        <WorkbookInspectorActionButton
          ref={controlFocus.ref("load_more")}
          tone="secondary"
          disabled={candidates.phase !== "ready"}
          onClick={() => void candidates.loadMore()}
        >
          Load more Parties
        </WorkbookInspectorActionButton>
      ) : null}
      <WorkbookInspectorActionButton
        ref={controlFocus.ref("reload")}
        tone="secondary"
        disabled={candidates.phase === "loading"}
        onClick={() => {
          setTarget("");
          void candidates.reload();
        }}
      >
        Reload Parties
      </WorkbookInspectorActionButton>
      {button(
        "link_existing",
        !target ||
          candidates.phase !== "ready" ||
          !candidates.rows.some((row) => row.record_id === target) ||
          target === reference,
        () => {
          controlFocus.activate("link_existing");
          onPatch("link", target);
        },
      )}
      {button("clear_link", false, () => clear("clear_link", "clear_link"))}
      {button("clear_text", false, () => clear("clear_text", "clear_text"))}
      {button("clear_both", false, () => setConfirmingClearBoth(true))}
      {confirmingClearBoth && offered.includes("clear_both") ? (
        // Core 04 AC-623: only this mode asks first; the other four stay
        // one-step. A saved row version remounts these controls and drops
        // an open confirmation, so it never confirms values it did not show.
        // The holder adds no box; it names the confirmation's focus role.
        <div
          ref={controlFocus.ref("confirmation")}
          style={{ display: "contents" }}
        >
          <WorkbookInspectorConfirmation
            operation="Clear both"
            subject={`${pair.label} Party source wording and link`}
            destructive
            confirmLabel="Confirm clear both"
            confirmDisabled={disabled}
            cancelTestId={coordinationWorkflowTestId("party-clear-both-cancel")}
            confirmTestId={coordinationWorkflowTestId(
              "party-clear-both-confirm",
            )}
            onCancel={closeClearBoth}
            onConfirm={() => {
              closeClearBoth();
              clear("clear_both", "clear_both");
            }}
          />
        </div>
      ) : null}
    </section>
  );
}
