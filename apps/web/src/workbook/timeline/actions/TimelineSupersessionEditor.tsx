import { timelineCaptureActionTestId } from "@cartulary/ui-contracts";
import {
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { Button, FieldLabelText } from "../../../shared/controls/controls";
import { ListPaging } from "../../../shared/ListPaging";
import { listenForWorkbookUserIntent } from "../../components/workbookUserIntent";
import { WorkbookInspectorFeatureCommandFocus } from "../../inspector/presentation/WorkbookInspectorCommandSubject";
import type { TimelineCandidatePort } from "./TimelineCandidatePort";
import {
  normalizeTimelineReason,
  type TimelineCaptureAuthority,
  type TimelineCaptureReview,
  type TimelineCaptureSubject,
  timelineCaptureIneligibility,
  timelineReplacementIneligibility,
  timelineSupersessionConsequence,
} from "./timelineCaptureActionModel";
import { useTimelineCandidates } from "./useTimelineCandidates";

type PreparationIntent = {
  readonly controller: AbortController;
  readonly key: string;
  readonly trigger: HTMLButtonElement;
  readonly focusAtStart: Element | null;
  interacted: boolean;
};

export function TimelineSupersessionEditor({
  target,
  authority,
  generation,
  originKey,
  port,
  latestVersion,
  blocked,
  onPrepare,
  onConfirm,
  onCancel,
}: {
  readonly target: TimelineCaptureSubject;
  readonly authority: TimelineCaptureAuthority;
  readonly generation: number;
  readonly originKey: string;
  readonly port: TimelineCandidatePort;
  readonly latestVersion: (id: string) => number | null;
  readonly blocked: boolean;
  readonly onPrepare: (
    review: TimelineCaptureReview,
    signal: AbortSignal,
  ) => Promise<boolean>;
  readonly onConfirm: (
    review: TimelineCaptureReview,
    isCurrent: () => boolean,
  ) => boolean;
  readonly onCancel: () => void;
}) {
  const candidates = useTimelineCandidates(port, `${originKey}:${generation}`);
  const returnToCommand = useContext(WorkbookInspectorFeatureCommandFocus);
  const [reason, setReason] = useState("");
  const [replacement, setReplacement] = useState<TimelineCaptureSubject | null>(
    null,
  );
  const [preparing, setPreparing] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [, renderReview] = useState(0);
  const reviewRef = useRef<{
    value: TimelineCaptureReview;
    key: string;
  } | null>(null);
  const preparation = useRef<PreparationIntent | null>(null);
  const alive = useRef(true);
  const reasonInput = useRef<HTMLTextAreaElement>(null);
  const confirmButton = useRef<HTMLButtonElement>(null);
  const reviewButton = useRef<HTMLButtonElement>(null);
  const replacementSelect = useRef<HTMLSelectElement>(null);
  const focusConfirm = useRef<PreparationIntent | null>(null);
  const focusBack = useRef(false);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
      preparation.current?.controller.abort();
      preparation.current = null;
    };
  }, []);
  useEffect(() => {
    const retire = (event: Event) => {
      const current = preparation.current;
      if (!current) return;
      if (
        event.target === current.trigger &&
        ((event instanceof KeyboardEvent &&
          ["Enter", " "].includes(event.key)) ||
          event.type === "pointerdown")
      )
        return;
      current.interacted = true;
    };
    return listenForWorkbookUserIntent(retire);
  }, []);
  const selected =
    replacement === null
      ? null
      : (candidates.rows.find((row) => row.recordId === replacement.recordId) ??
        replacement);
  const normalized = normalizeTimelineReason(reason);
  const problem =
    timelineCaptureIneligibility(target, "supersede") ??
    (selected && timelineReplacementIneligibility(selected, target));
  const key = JSON.stringify([
    target,
    selected,
    reason,
    authority,
    generation,
    originKey,
    latestVersion(target.recordId),
    selected && latestVersion(selected.recordId),
  ]);
  const keyRef = useRef(key);
  keyRef.current = key;
  useLayoutEffect(() => {
    const current = preparation.current;
    if (!current || current.key === key) return;
    current.controller.abort();
    preparation.current = null;
    setPreparing(false);
    setMessage(
      "The row or reviewed inputs changed. Review the current row again. No supersession was sent.",
    );
  }, [key]);
  if (reviewRef.current && reviewRef.current.key !== key) {
    focusBack.current = document.activeElement === confirmButton.current;
    reviewRef.current = null;
  }
  const review = reviewRef.current?.value ?? null;
  const eligible =
    !blocked &&
    !preparing &&
    !authority.closed &&
    ["reviewer", "admin"].includes(authority.role) &&
    !!authority.actorId &&
    !!authority.sessionIdentity &&
    !problem &&
    normalized !== null &&
    (latestVersion(target.recordId) ?? target.rowVersion) <=
      target.rowVersion &&
    (selected === null ||
      (latestVersion(selected.recordId) ?? selected.rowVersion) <=
        selected.rowVersion);
  useLayoutEffect(() => {
    const intent = focusConfirm.current;
    if (intent) {
      focusConfirm.current = null;
      if (
        !intent.interacted &&
        !intent.controller.signal.aborted &&
        keyRef.current === intent.key &&
        reviewRef.current?.key === intent.key &&
        (document.activeElement === document.body ||
          document.activeElement === intent.focusAtStart)
      )
        confirmButton.current?.focus({ preventScroll: true });
      else {
        reviewRef.current = null;
        renderReview((value) => value + 1);
      }
    }
    if (focusBack.current) {
      focusBack.current = false;
      if (document.activeElement === document.body)
        reasonInput.current?.focus({ preventScroll: true });
    }
  });
  async function prepare() {
    const trigger = reviewButton.current;
    if (!eligible || preparation.current || normalized === null || !trigger)
      return;
    const intent: PreparationIntent = {
      controller: new AbortController(),
      key: keyRef.current,
      trigger,
      focusAtStart: document.activeElement,
      interacted: false,
    };
    preparation.current = intent;
    const capturedKey = keyRef.current;
    const value: TimelineCaptureReview = Object.freeze({
      action: "supersede",
      target,
      replacement: selected,
      reason: normalized,
      authority: Object.freeze({ ...authority }),
      authorityGeneration: generation,
      originKey,
    });
    setPreparing(true);
    setMessage(null);
    try {
      const ready = await onPrepare(value, intent.controller.signal);
      if (
        !alive.current ||
        intent.controller.signal.aborted ||
        preparation.current !== intent
      )
        return;
      if (!ready || keyRef.current !== capturedKey) {
        setMessage(
          "The row or replacement could not be prepared, or reviewed inputs changed. Check the current values and select Review again. No supersession was sent.",
        );
        return;
      }
      if (
        intent.interacted ||
        !intent.trigger.isConnected ||
        (document.activeElement !== intent.trigger &&
          document.activeElement !== intent.focusAtStart)
      ) {
        setMessage(
          "Review was not opened after newer navigation. Select Review again when ready. No supersession was sent.",
        );
        return;
      }
      reviewRef.current = { value, key: capturedKey };
      focusConfirm.current = intent;
      renderReview((value) => value + 1);
    } catch {
      if (
        alive.current &&
        !intent.controller.signal.aborted &&
        preparation.current === intent
      )
        setMessage(
          "Supersession review could not be prepared. Check the current row and replacement, then select Review again. No supersession was sent.",
        );
    } finally {
      if (preparation.current === intent) {
        preparation.current = null;
        if (alive.current) setPreparing(false);
      }
    }
  }
  function confirm() {
    const captured = reviewRef.current;
    if (!captured || !eligible || captured.key !== keyRef.current) return;
    const isCurrent = () =>
      alive.current &&
      reviewRef.current === captured &&
      captured.key === keyRef.current;
    if (!onConfirm(captured.value, isCurrent))
      setMessage(
        "This action is unavailable. Check current access and earlier edits, then review again.",
      );
  }
  const selectedOnPage =
    selected &&
    candidates.rows.some((row) => row.recordId === selected.recordId);
  return (
    <section
      aria-label="Timeline supersession"
      data-testid={timelineCaptureActionTestId("editor", target.recordId)}
      style={{
        display: "grid",
        gap: "var(--ct-spacing-sm)",
        paddingBlock: "var(--ct-spacing-sm)",
        overflowWrap: "anywhere",
      }}
    >
      <strong>Supersede Timeline row</strong>
      <p>
        Target: {target.label} (
        <span data-generated-metadata="supersession-record-reference">
          {target.recordId}
        </span>
        ), version {target.rowVersion}
      </p>
      <p>{timelineSupersessionConsequence}</p>
      {review ? (
        <>
          <section aria-label="Review Timeline supersession">
            <p>
              Supersede {review.target.label} (
              <span data-generated-metadata="supersession-record-reference">
                {review.target.recordId}
              </span>
              ), version {review.target.rowVersion}.
            </p>
            <p style={{ whiteSpace: "pre-wrap" }}>Reason: {review.reason}</p>
            <p>
              {review.replacement ? (
                <>
                  Replacement: {review.replacement.label} (
                  <span data-generated-metadata="supersession-record-reference">
                    {review.replacement.recordId}
                  </span>
                  )
                </>
              ) : (
                "No replacement will be linked."
              )}
            </p>
            <p>
              The change and reason will be attributed to your account in
              History.
            </p>
          </section>
          <Button
            ref={confirmButton}
            tone="danger"
            disabled={!eligible}
            data-testid={timelineCaptureActionTestId(
              "confirm",
              target.recordId,
            )}
            onClick={confirm}
          >
            Confirm supersede
          </Button>
          <Button
            tone="secondary"
            onClick={() => {
              reviewRef.current = null;
              focusBack.current = true;
              renderReview((value) => value + 1);
            }}
          >
            Back
          </Button>
        </>
      ) : (
        <>
          <label>
            <FieldLabelText>Reason for supersession</FieldLabelText>
            <textarea
              ref={reasonInput}
              value={reason}
              aria-invalid={reason !== "" && normalized === null}
              data-testid={timelineCaptureActionTestId(
                "reason",
                target.recordId,
              )}
              style={{
                display: "block",
                boxSizing: "border-box",
                width: "100%",
                font: "inherit",
                color: "inherit",
                background: "var(--ct-colors-surface-1)",
              }}
              onChange={(event) => {
                if (preparation.current) preparation.current.interacted = true;
                setReason(event.target.value);
                setMessage(null);
              }}
            />
          </label>
          {reason !== "" && normalized === null ? (
            <p role="alert">
              Enter a non-empty reason of at most 4096 characters, without
              unsupported control characters.
            </p>
          ) : null}
          <label>
            <FieldLabelText>Replacement Timeline row (optional)</FieldLabelText>
            <select
              ref={replacementSelect}
              value={selected?.recordId ?? ""}
              data-testid={timelineCaptureActionTestId(
                "replacement",
                target.recordId,
              )}
              style={{
                display: "block",
                width: "100%",
                font: "inherit",
                color: "inherit",
                background: "var(--ct-colors-surface-1)",
              }}
              onChange={(event) => {
                if (preparation.current) preparation.current.interacted = true;
                setReplacement(
                  candidates.rows.find(
                    (row) => row.recordId === event.target.value,
                  ) ?? null,
                );
                setMessage(null);
              }}
            >
              <option value="">No replacement</option>
              {selected && !selectedOnPage ? (
                <option value={selected.recordId}>
                  {selected.label} · {selected.recordId}
                </option>
              ) : null}
              {candidates.rows
                .filter((row) => row.recordId !== target.recordId)
                .map((row) => (
                  <option
                    key={row.recordId}
                    value={row.recordId}
                    disabled={
                      timelineReplacementIneligibility(row, target) !== null
                    }
                  >
                    {row.label} · {row.context} · {row.recordId}
                    {row.captureState === "superseded" ? " (superseded)" : ""}
                  </option>
                ))}
            </select>
          </label>
          <p role="status">
            {candidates.state === "loading"
              ? "Loading Timeline replacements…"
              : candidates.state === "failed"
                ? candidates.error
                : candidates.rows.some(
                      (row) =>
                        timelineReplacementIneligibility(row, target) === null,
                    )
                  ? "Choose a replacement or leave No replacement selected."
                  : "No eligible replacements on this page."}
          </p>
          <ListPaging
            focusList={() => replacementSelect.current?.focus()}
            label="Replacement pages"
            next={{
              available:
                candidates.state === "ready" && !!candidates.nextCursor,
              go: candidates.next,
            }}
            paged={candidates.paged}
            position={`Page ${candidates.pageNumber}`}
            previous={{
              available:
                candidates.state !== "loading" && candidates.canPrevious,
              go: candidates.previous,
            }}
          >
            {candidates.state === "failed" ? (
              <Button tone="secondary" onClick={candidates.retry}>
                Retry replacements
              </Button>
            ) : null}
          </ListPaging>
          <Button
            tone="secondary"
            ref={reviewButton}
            disabled={!eligible}
            pending={preparing}
            onClick={() => void prepare()}
            data-testid={timelineCaptureActionTestId("review", target.recordId)}
          >
            Review supersession
          </Button>
        </>
      )}
      {problem ? <p>{problem}</p> : null}
      {preparing ? <p role="status">Preparing supersession review…</p> : null}
      {message ? <p role="status">{message}</p> : null}
      <Button
        tone="secondary"
        onClick={() => {
          preparation.current?.controller.abort();
          preparation.current = null;
          focusConfirm.current = null;
          // This control leaves with the editor, so focus first returns to
          // the Supersede command, however the editor was opened.
          returnToCommand?.();
          onCancel();
        }}
      >
        Cancel supersession
      </Button>
    </section>
  );
}
