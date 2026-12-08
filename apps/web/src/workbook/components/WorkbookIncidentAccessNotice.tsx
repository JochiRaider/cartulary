import { type CSSProperties, type Ref, useEffect, useState } from "react";
import { WorkbookInspectorActionButton as Button } from "../inspector/presentation/WorkbookInspectorActions";
import type {
  WorkbookIncidentAuthority,
  WorkbookIncidentAuthorityPhase,
} from "../runtime/WorkbookIncidentAuthority";
import { visuallyHiddenStyle } from "../utils/workbookStyles";

/** One uncertainty episode as presented: from the first check to a settled observation. */
type AccessCheckEpisode = {
  readonly active: boolean;
  readonly checking: boolean;
  /** Checks of this episode that failed; each is announced once. */
  readonly failedChecks: number;
};

const settled: AccessCheckEpisode = {
  active: false,
  checking: false,
  failedChecks: 0,
};

/**
 * A failed check is a check that ends in `retrying`. Automatic retries that fail
 * again stay in `retrying` and are the same failed check; an explicit `Retry`
 * starts a new check.
 */
function nextEpisode(
  previous: AccessCheckEpisode,
  phase: WorkbookIncidentAuthorityPhase,
): AccessCheckEpisode {
  if (phase === "checking")
    return previous.active && previous.checking
      ? previous
      : {
          ...(previous.active ? previous : settled),
          active: true,
          checking: true,
        };
  if (phase === "retrying")
    return previous.active && !previous.checking
      ? previous
      : {
          active: true,
          checking: false,
          failedChecks: (previous.active ? previous.failedChecks : 0) + 1,
        };
  return previous.active ? settled : previous;
}

/**
 * An episode already in progress when presentation attaches is shown, not
 * announced: its polite text is present from the first render, and the failures
 * it already had stay quiet.
 */
function presentedAt(authority: WorkbookIncidentAuthority) {
  const episode = nextEpisode(settled, authority.getSnapshot().phase);
  return { authority, episode, quietThrough: episode.failedChecks };
}

/**
 * Presents incident authorization uncertainty (Design §10.8 and §14.2): one
 * polite announcement per episode, one assertive announcement per failed
 * check, and a same-surface notice with `Retry` after a failure. A settled
 * observation removes all three silently; restoration moves no focus. The
 * notice is the footer status's activation target after a failed check.
 */
export function WorkbookIncidentAccessNotice({
  authority,
  noticeRef,
}: {
  readonly authority: WorkbookIncidentAuthority;
  readonly noticeRef?: Ref<HTMLElement> | undefined;
}) {
  const [presented, setPresented] = useState(() => presentedAt(authority));
  useEffect(() => {
    const update = () => {
      // Capture the phase now: React may apply several updates in one render,
      // and each published phase is a transition.
      const { phase } = authority.getSnapshot();
      setPresented((previous) => {
        const base =
          previous.authority === authority ? previous : presentedAt(authority);
        const next = nextEpisode(base.episode, phase);
        if (next === base.episode) return base;
        // Quiet failures belong to the episode that was in progress at mount.
        return {
          ...base,
          episode: next,
          quietThrough: next.active ? base.quietThrough : 0,
        };
      });
    };
    update();
    return authority.subscribe(update);
  }, [authority]);
  const { episode, quietThrough } = presented;
  const failed = episode.active && episode.failedChecks > 0;
  const announceFailure =
    failed && !episode.checking && episode.failedChecks > quietThrough;
  return (
    <>
      <div style={visuallyHiddenStyle}>
        <span
          aria-label="Incident access updates"
          aria-live="polite"
          aria-atomic="true"
          role="status"
        >
          {episode.active
            ? "Confirming access. Protected content is hidden and unsaved work is kept."
            : ""}
        </span>
        <span
          aria-label="Incident access alerts"
          aria-live="assertive"
          aria-atomic="true"
          key={episode.failedChecks}
          role="alert"
        >
          {announceFailure
            ? "Access could not be confirmed. Checking continues automatically, and Retry is available."
            : ""}
        </span>
      </div>
      {failed ? (
        <section
          aria-label="Incident access check"
          ref={noticeRef}
          style={noticeStyle}
          tabIndex={-1}
        >
          <p style={eyebrowStyle}>Incident access</p>
          <p style={bodyStyle}>
            {episode.checking
              ? "Checking access again…"
              : "Access could not be confirmed. Protected content stays hidden and unsaved work is kept. Checking continues automatically."}
          </p>
          <Button
            aria-busy={episode.checking}
            aria-disabled={episode.checking}
            tone="secondary"
            type="button"
            onClick={() => {
              if (!episode.checking) void authority.retry();
            }}
          >
            Retry
          </Button>
        </section>
      ) : null}
    </>
  );
}

const noticeStyle = {
  display: "grid",
  gap: "0.5rem",
  justifyItems: "start",
} satisfies CSSProperties;

const eyebrowStyle = {
  margin: 0,
  color: "var(--ct-colors-semantic-conflict)",
  fontSize: "0.78rem",
  fontWeight: 800,
  letterSpacing: "0.08em",
  textTransform: "uppercase",
} satisfies CSSProperties;

const bodyStyle = {
  margin: 0,
  color: "var(--ct-colors-ink-muted)",
  overflowWrap: "anywhere",
} satisfies CSSProperties;
