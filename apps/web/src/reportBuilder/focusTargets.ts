/**
 * The Report builder's controls that take focus after a change. A change asks
 * for a target by key before the render that shows it, so a control carries
 * its key in an attribute of its own and is found once it exists.
 */
const attribute = "data-rb-focus";

type DeckFocusPart = "open" | "rename" | "copy" | "retire";

export const focusKey = {
  block: (blockId: string) => `block:${blockId}`,
  deck: (deckId: string, part: DeckFocusPart) => `deck:${deckId}:${part}`,
  deckCreate: "deck-create",
  deckList: "deck-list",
  slide: (slideId: string) => `slide:${slideId}`,
  slideAdd: "slide-add",
  title: "title",
} as const;

/** Props that make an element the focus target of `key`. */
export function focusTarget(key: string): { readonly [attribute]: string } {
  return { [attribute]: key };
}

/** The target of `key` in `root`, which may be `root` itself. */
export function findFocusTarget(
  root: HTMLElement | null,
  key: string,
): HTMLElement | null {
  if (root === null) return null;
  if (root.getAttribute(attribute) === key) return root;
  for (const element of root.querySelectorAll<HTMLElement>(`[${attribute}]`))
    if (element.getAttribute(attribute) === key) return element;
  return null;
}
