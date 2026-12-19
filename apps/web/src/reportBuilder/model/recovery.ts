// Unsaved deck work kept across a lost connection or a reload (REQ-RC-141),
// in the tab's sessionStorage only: threat-model entry B01-I5 promises no
// storage that outlives the tab. One key per account, incident and deck holds
// what the save scheduler needs to resume. Work of another account is never
// restored, and signing out or changing account removes every builder key
// (Core 03 REQ-03-100).

import {
  checkDeckDocument,
  type DeckDocument,
  deckSchemaID,
  type JSONValue,
  type Slide,
  validLocalID,
} from "@cartulary/slide-kit";
import type { DeckSaveRequest } from "../../services/reportCompositionClient";
import { type RecoveryStorage, recoveryPrefix } from "../recoveryStorage";
import { checkDeckTitle } from "./deckEdits";
import type { Draft, SlideConflict } from "./deckMerge";

export const recoveryKey = (
  accountId: string,
  incidentId: string,
  compositionId: string,
) => `${recoveryPrefix}${accountId}:${incidentId}:${compositionId}`;

/** What a reload needs to resume saving where this page stopped. */
export type RecoveryRecord = {
  /** The draft_version of `base`, the server draft this browser last saw. */
  readonly baseVersion: number;
  readonly base: Draft;
  readonly local: Draft;
  readonly conflicts: readonly SlideConflict[];
  /** This browser's title while it clashes with the saved deck's. */
  readonly titleConflict: string | null;
  /** A save sent but not answered: it is repeated exactly. */
  readonly inFlight: DeckSaveRequest | null;
};

/** Keeps a record; `false` when storage refused it (quota or disabled). */
export function writeRecovery(
  storage: RecoveryStorage | null,
  key: string,
  record: RecoveryRecord,
): boolean {
  if (storage === null) return false;
  try {
    storage.setItem(
      key,
      JSON.stringify({
        base_version: record.baseVersion,
        base: record.base,
        local: record.local,
        conflicts: record.conflicts.map((conflict) => ({
          slide_id: conflict.slideId,
          mine: conflict.mine,
          position: conflict.position,
        })),
        title_conflict: record.titleConflict,
        in_flight: record.inFlight,
      }),
    );
    return true;
  } catch {
    return false;
  }
}

/** Removes one deck's record, once its work is saved. */
export function removeRecovery(storage: RecoveryStorage | null, key: string) {
  try {
    storage?.removeItem(key);
  } catch {
    // Nothing more can be done; the tab's storage ends with the tab.
  }
}

/**
 * Reads a record. Anything that does not hold up as a record this module
 * wrote is removed and ignored.
 */
export function readRecovery(
  storage: RecoveryStorage | null,
  key: string,
): RecoveryRecord | null {
  if (storage === null) return null;
  let text: string | null;
  try {
    text = storage.getItem(key);
  } catch {
    return null;
  }
  if (text === null) return null;
  const record = parseRecord(text);
  if (record === null) removeRecovery(storage, key);
  return record;
}

type Unknown = Record<string, unknown>;
const isObject = (value: unknown): value is Unknown =>
  typeof value === "object" && value !== null && !Array.isArray(value);
const positive = (value: unknown): value is number =>
  Number.isSafeInteger(value) && (value as number) >= 1;

function readDocument(value: unknown): DeckDocument | null {
  const check = checkDeckDocument(value as JSONValue);
  return check.ok ? check.deck : null;
}
function readDraft(value: unknown): Draft | null {
  if (!isObject(value) || typeof value.title !== "string") return null;
  if (checkDeckTitle(value.title) !== null) return null;
  const document = readDocument(value.document);
  return document === null ? null : { title: value.title, document };
}
function readSlide(value: unknown): Slide | null {
  return (
    readDocument({ schema_id: deckSchemaID, slides: [value] })?.slides[0] ??
    null
  );
}
function readConflict(value: unknown): SlideConflict | null {
  if (
    !isObject(value) ||
    typeof value.slide_id !== "string" ||
    !validLocalID(value.slide_id) ||
    !Number.isSafeInteger(value.position) ||
    (value.position as number) < 0
  )
    return null;
  const mine = value.mine === null ? null : readSlide(value.mine);
  if (value.mine !== null && mine === null) return null;
  return {
    slideId: value.slide_id,
    mine,
    position: value.position as number,
  };
}
function readSave(value: unknown): DeckSaveRequest | null {
  if (
    !isObject(value) ||
    typeof value.client_txn_id !== "string" ||
    value.client_txn_id === "" ||
    !positive(value.base_draft_version)
  )
    return null;
  const title = value.title;
  if (
    title !== undefined &&
    (typeof title !== "string" || checkDeckTitle(title) !== null)
  )
    return null;
  const document =
    value.document === undefined ? undefined : readDocument(value.document);
  if (document === null || (title === undefined && document === undefined))
    return null;
  return {
    client_txn_id: value.client_txn_id,
    base_draft_version: value.base_draft_version,
    ...(title === undefined ? {} : { title }),
    ...(document === undefined ? {} : { document }),
  };
}

function parseRecord(text: string): RecoveryRecord | null {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    return null;
  }
  if (!isObject(value) || !positive(value.base_version)) return null;
  const base = readDraft(value.base);
  const local = readDraft(value.local);
  if (base === null || local === null || !Array.isArray(value.conflicts))
    return null;
  const conflicts = value.conflicts.map(readConflict);
  if (conflicts.some((conflict) => conflict === null)) return null;
  const inFlight = value.in_flight === null ? null : readSave(value.in_flight);
  if (value.in_flight !== null && inFlight === null) return null;
  const titleConflict = value.title_conflict;
  if (
    titleConflict !== null &&
    (typeof titleConflict !== "string" ||
      checkDeckTitle(titleConflict) !== null)
  )
    return null;
  return {
    baseVersion: value.base_version,
    base,
    local,
    conflicts: conflicts as SlideConflict[],
    titleConflict,
    inFlight,
  };
}
