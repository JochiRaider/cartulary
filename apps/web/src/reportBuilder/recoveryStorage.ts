// The tab's sessionStorage records of unsaved deck work (REQ-RC-141), named
// apart from the deck model so the app can remove them on sign-out, and warn
// before the tab closes with work in them, without loading the builder. The
// deck model reads and writes the records; this module only names where they
// live.

export type RecoveryStorage = Pick<
  Storage,
  "getItem" | "setItem" | "removeItem" | "key" | "length"
>;

export const recoveryPrefix = "cartulary.report-builder.v1:";

/** The tab's sessionStorage, or `null` where the browser refuses it. */
export function browserSessionStorage(): RecoveryStorage | null {
  try {
    return window.sessionStorage;
  } catch {
    return null;
  }
}

/** The unsaved work of decks open in the page. */
export type OpenDeckWork = {
  /** Lets the work go, as the records that keep it are being removed. */
  readonly drop: () => void;
  /** Whether some of it has no record, because the tab's storage refused it. */
  readonly onlyInPage: () => boolean;
};

const openWork = new Set<OpenDeckWork>();

/** Registers decks open in the page. Returns the removal. */
export function registerOpenDecks(work: OpenDeckWork): () => void {
  openWork.add(work);
  return () => {
    openWork.delete(work);
  };
}

function recordKeys(storage: RecoveryStorage | null): readonly string[] {
  const keys: string[] = [];
  try {
    for (let index = 0; index < (storage?.length ?? 0); index += 1) {
      const key = storage?.key(index);
      if (key?.startsWith(recoveryPrefix)) keys.push(key);
    }
  } catch {
    // Storage the browser refuses holds no record.
  }
  return keys;
}

/**
 * Whether deck work would be lost with the tab: work not saved yet, or a slide
 * or title that awaits the analyst's pick. A record stands for either from the
 * change until it is saved, also while no view shows the deck.
 */
export function holdsUnsavedDecks(storage: RecoveryStorage | null): boolean {
  return (
    recordKeys(storage).length > 0 ||
    [...openWork].some((work) => work.onlyInPage())
  );
}

/**
 * Removes every builder record, on sign-out or a change of account (Core 03
 * REQ-03-100). A lost session keeps them: they are keyed by account, so only
 * the same account can restore them after signing in again.
 */
export function clearBuilderRecovery(storage: RecoveryStorage | null) {
  // Open decks first, so none writes its record again.
  for (const work of [...openWork]) work.drop();
  try {
    for (const key of recordKeys(storage)) storage?.removeItem(key);
  } catch {
    // Nothing more can be done; the tab's storage ends with the tab.
  }
}
