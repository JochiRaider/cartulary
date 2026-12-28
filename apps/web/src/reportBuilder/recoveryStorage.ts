// The tab's sessionStorage records of unsaved deck work (REQ-RC-141), named
// apart from the deck model so the app can remove them on sign-out without
// loading the builder. The deck model reads and writes the records; this
// module only names where they live.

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

const holders = new Set<() => void>();

/**
 * Registers decks open in the page: the unsaved work they hold goes when the
 * records go. Returns the removal.
 */
export function onRecoveryCleared(drop: () => void): () => void {
  holders.add(drop);
  return () => {
    holders.delete(drop);
  };
}

/**
 * Removes every builder record, on sign-out or a change of account (Core 03
 * REQ-03-100). A lost session keeps them: they are keyed by account, so only
 * the same account can restore them after signing in again.
 */
export function clearBuilderRecovery(storage: RecoveryStorage | null) {
  // Open decks first, so none writes its record again.
  for (const drop of [...holders]) drop();
  if (storage === null) return;
  try {
    const keys: string[] = [];
    for (let index = 0; index < storage.length; index += 1) {
      const key = storage.key(index);
      if (key?.startsWith(recoveryPrefix)) keys.push(key);
    }
    for (const key of keys) storage.removeItem(key);
  } catch {
    // Nothing more can be done; the tab's storage ends with the tab.
  }
}
