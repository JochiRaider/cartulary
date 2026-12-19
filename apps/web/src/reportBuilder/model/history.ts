// Undo and redo, local to the browser (Design §13.2): the last 100 changes.
// Consecutive typing in one field is one step until another change, an undo
// or redo, a merge, or a pause longer than `typingPause`. A change that
// follows from the typing, made as the analyst leaves the field, joins its
// step after any pause.
//
// A step is undone or redone by slide, as a merge: the slides and the title
// the step changed go back, and everything changed since by someone else
// stays. A step that someone else changed since cannot be undone; it is
// dropped with a reason.

import { admitDocument, type EditRefusal, type IdSource } from "./deckEdits";
import { type Draft, mergeDrafts } from "./deckMerge";

export const historyDepth = 100;
export const typingPause = 2_000;

type Step = {
  readonly before: Draft;
  readonly after: Draft;
  /** The field typed into, while later typing may still join this step. */
  readonly field: string | null;
  readonly at: number;
};
export type History = {
  readonly past: readonly Step[];
  readonly future: readonly Step[];
};
export const emptyHistory: History = { past: [], future: [] };

export function recordChange(
  history: History,
  before: Draft,
  after: Draft,
  field: string | null,
  now: number,
  follows = false,
): History {
  const last = history.past.at(-1);
  if (
    field !== null &&
    last?.field === field &&
    history.future.length === 0 &&
    (follows || now - last.at <= typingPause)
  )
    return {
      past: [...history.past.slice(0, -1), { ...last, after, at: now }],
      future: [],
    };
  return {
    past: [...history.past, { before, after, field, at: now }].slice(
      -historyDepth,
    ),
    future: [],
  };
}

/** Ends the typing step, so the next change starts a new one. */
export function sealHistory(history: History): History {
  const last = history.past.at(-1);
  if (last?.field == null) return history;
  return {
    past: [...history.past.slice(0, -1), { ...last, field: null }],
    future: history.future,
  };
}

export type TravelResult =
  | { readonly ok: true; readonly history: History; readonly draft: Draft }
  | {
      readonly ok: false;
      readonly history: History;
      readonly refusal: EditRefusal;
    };

const changedSince: EditRefusal = {
  kind: "conflicted",
  message:
    "Someone else changed this part of the deck since, so this step cannot be undone or redone.",
};

/** Applies the change from `from` to `to` onto `current`, by slide. */
function travel(
  from: Draft,
  to: Draft,
  current: Draft,
  ids: IdSource,
): EditRefusal | Draft {
  const merge = mergeDrafts(from, to, current, [], ids);
  if (merge.conflicts.length > 0 || merge.titleClash) return changedSince;
  return admitDocument(merge.draft.document) ?? merge.draft;
}

export function undo(
  history: History,
  current: Draft,
  ids: IdSource,
): TravelResult | null {
  const step = history.past.at(-1);
  if (step === undefined) return null;
  const past = history.past.slice(0, -1);
  const result = travel(step.after, step.before, current, ids);
  if ("kind" in result)
    return {
      ok: false,
      history: { past, future: history.future },
      refusal: result,
    };
  return {
    ok: true,
    history: { past, future: [{ ...step, field: null }, ...history.future] },
    draft: result,
  };
}

export function redo(
  history: History,
  current: Draft,
  ids: IdSource,
): TravelResult | null {
  const step = history.future[0];
  if (step === undefined) return null;
  const future = history.future.slice(1);
  const result = travel(step.before, step.after, current, ids);
  if ("kind" in result)
    return {
      ok: false,
      history: { past: history.past, future },
      refusal: result,
    };
  return {
    ok: true,
    history: { past: [...history.past, step], future },
    draft: result,
  };
}
