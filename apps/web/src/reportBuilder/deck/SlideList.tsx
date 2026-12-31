// The slide rail in presentation order (Design §13.2; tracker BW-6.10): each
// slide shows as a numbered thumbnail drawn by the slide kit. Editors reorder
// by dragging a thumbnail, or from the keyboard with Control and an arrow. A
// thumbnail's context menu (right-click, Shift+F10 or the menu key) adds a
// slide after it and holds the ribbon's Slide menu: duplicate, move and
// delete. Up and Down move between slides, as in a presentation editor.

import type { Slide } from "@cartulary/slide-kit";
import {
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  type DragEvent,
  type KeyboardEvent,
  type MouseEvent,
  memo,
  useEffect,
  useRef,
  useState,
} from "react";

import { PicturePart } from "../../shared/controls/controls";
import {
  type MenuEntry,
  useContextMenu,
} from "../../shared/controls/MenuButton";
import { useBuilder } from "../builderContext";
import { changedName } from "../editor/ChangedMenu";
import { focusKey, focusTarget } from "../focusTargets";
import type { StarterName } from "../model/starters";
import { SlideView } from "../view/SlideView";
import type { SlideEntry } from "./deckNavigation";

export interface SlideListActions {
  readonly select: (slideId: string) => void;
  readonly add: () => void;
  readonly addStarter: (name: StarterName) => void;
  readonly copy: (slideId: string) => void;
  /**
   * Copies a slide right after it with every block but the selected one
   * dimmed (Design §13.2).
   */
  readonly copyDimmed: (slideId: string) => void;
  readonly remove: (slideId: string) => void;
  /** Moves a slide so that it ends at index `to` of the deck. */
  readonly move: (slideId: string, to: number) => void;
}

export interface SlideListProps {
  readonly entries: readonly SlideEntry[];
  readonly selectedId: string | null;
  /** The number of slides in the deck. */
  readonly total: number;
  readonly writable: boolean;
  /** Stable across renders, so unchanged thumbnails do not draw again. */
  readonly actions: SlideListActions;
  /**
   * Slides holding a block whose copied text changed in the incident since
   * the deck opened (Report Composition REQ-RC-106).
   */
  readonly changed?: ReadonlySet<string>;
}

/** The selected slide's actions, shared by the ribbon and the rail. */
export function slideMenuItems(
  actions: SlideListActions,
  slideId: string,
  index: number,
  total: number,
): MenuEntry[] {
  return [
    {
      key: "copy",
      label: "Duplicate slide",
      testId: reportBuilderSlideTestId(slideId, "copy"),
      onSelect: () => actions.copy(slideId),
    },
    {
      key: "copy-dim",
      label: "Copy slide and dim the rest",
      testId: reportBuilderSlideTestId(slideId, "copy-dim"),
      onSelect: () => actions.copyDimmed(slideId),
    },
    {
      key: "move-earlier",
      label: "Move earlier",
      enabled: index > 0,
      testId: reportBuilderSlideTestId(slideId, "move-earlier"),
      onSelect: () => actions.move(slideId, index - 1),
    },
    {
      key: "move-later",
      label: "Move later",
      enabled: index < total - 1,
      testId: reportBuilderSlideTestId(slideId, "move-later"),
      onSelect: () => actions.move(slideId, index + 1),
    },
    {
      key: "delete",
      label: "Delete slide",
      testId: reportBuilderSlideTestId(slideId, "delete"),
      onSelect: () => actions.remove(slideId),
    },
  ];
}

const noSlides: ReadonlySet<string> = new Set();

type Thumbnail = (
  slideId: string,
  index: number,
  at: { readonly x: number; readonly y: number },
  target: HTMLElement,
) => void;

const SlideThumbnail = memo(function SlideThumbnail({
  slideId,
  slide,
  index,
  conflicted,
  changed,
  selected,
  total,
  writable,
  actions,
  dragging,
  onMenu,
}: {
  readonly slideId: string;
  readonly slide: Slide;
  /** Index in the deck, or `null` for a slide the saved deck deleted. */
  readonly index: number | null;
  readonly conflicted: boolean;
  /** The slide holds a block whose copied text changed in the incident. */
  readonly changed: boolean;
  readonly selected: boolean;
  readonly total: number;
  readonly writable: boolean;
  readonly actions: SlideListActions;
  readonly dragging: { current: string | null };
  readonly onMenu: Thumbnail;
}) {
  const { slideView } = useBuilder();
  const buttonRef = useRef<HTMLButtonElement>(null);
  // The selected slide's thumbnail stays in view, wherever it was chosen.
  useEffect(() => {
    if (selected) buttonRef.current?.scrollIntoView?.({ block: "nearest" });
  }, [selected]);
  const title = slide.title === "" ? "Untitled slide" : slide.title;
  const draggable = writable && index !== null;
  const onDragStart = (event: DragEvent<HTMLLIElement>) => {
    dragging.current = slideId;
    event.dataTransfer?.setData("text/plain", slideId);
    if (event.dataTransfer) event.dataTransfer.effectAllowed = "move";
  };
  const onDragOver = (event: DragEvent<HTMLLIElement>) => {
    if (dragging.current === null) return;
    event.preventDefault();
    if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
  };
  const onDrop = (event: DragEvent<HTMLLIElement>) => {
    const moving = dragging.current;
    dragging.current = null;
    if (moving === null || index === null) return;
    event.preventDefault();
    if (moving !== slideId) actions.move(moving, index);
  };
  const openMenu = (event: MouseEvent<HTMLButtonElement>) => {
    if (!writable || index === null) return;
    event.preventDefault();
    actions.select(slideId);
    onMenu(
      slideId,
      index,
      { x: event.clientX, y: event.clientY },
      event.currentTarget,
    );
  };
  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.defaultPrevented || event.altKey || event.metaKey) return;
    const button = event.currentTarget;
    const key = event.key;
    // A keyboard context menu opens under the thumbnail.
    if (
      writable &&
      index !== null &&
      (key === "ContextMenu" || (key === "F10" && event.shiftKey))
    ) {
      event.preventDefault();
      actions.select(slideId);
      const box = button.getBoundingClientRect();
      onMenu(slideId, index, { x: box.left, y: box.bottom }, button);
      return;
    }
    if (key !== "ArrowUp" && key !== "ArrowDown") return;
    const later = key === "ArrowDown";
    event.preventDefault();
    if (event.ctrlKey) {
      if (!writable || index === null) return;
      const to = later ? index + 1 : index - 1;
      if (to >= 0 && to < total) actions.move(slideId, to);
      return;
    }
    // The neighbouring thumbnail takes focus and the canvas.
    const item = button.closest("li");
    const next = (
      later ? item?.nextElementSibling : item?.previousElementSibling
    )?.querySelector<HTMLButtonElement>(".rb-slide-select");
    next?.focus();
    next?.click();
  };
  return (
    <li
      className={conflicted ? "rb-conflict" : undefined}
      data-selected={selected ? "true" : undefined}
      data-testid={reportBuilderSlideTestId(slideId)}
      draggable={draggable || undefined}
      onDragEnd={() => {
        dragging.current = null;
      }}
      onDragOver={draggable ? onDragOver : undefined}
      onDragStart={draggable ? onDragStart : undefined}
      onDrop={draggable ? onDrop : undefined}
    >
      <PicturePart
        kind="thumbnail"
        ref={buttonRef}
        aria-current={selected ? "true" : undefined}
        aria-haspopup={writable && index !== null ? "menu" : undefined}
        className="rb-slide-select"
        data-testid={reportBuilderSlideTestId(slideId, "select")}
        {...focusTarget(focusKey.slide(slideId))}
        onClick={() => actions.select(slideId)}
        onContextMenu={openMenu}
        onKeyDown={onKeyDown}
      >
        <span className="rb-slide-number">
          {index === null ? "" : index + 1}
        </span>
        {changed ? (
          <span
            aria-label={changedName}
            className="rb-slide-changed"
            data-testid={reportBuilderSlideTestId(slideId, "changed")}
            role="img"
          >
            !
          </span>
        ) : null}
        <span aria-hidden="true" className="rb-slide-thumb">
          <SlideView
            context={slideView}
            mode="thumbnail"
            slide={slide}
            step={1}
          />
        </span>
        <span className="rb-visually-hidden">{title}</span>
        {conflicted ? <span className="rb-slide-state">Conflict</span> : null}
      </PicturePart>
    </li>
  );
});

export function SlideList({
  entries,
  selectedId,
  total,
  writable,
  actions,
  changed = noSlides,
}: SlideListProps) {
  const dragging = useRef<string | null>(null);
  const [target, setTarget] = useState<{
    readonly slideId: string;
    readonly index: number;
  } | null>(null);
  const items: MenuEntry[] =
    target === null
      ? []
      : [
          { key: "add", label: "New slide", onSelect: actions.add },
          ...slideMenuItems(actions, target.slideId, target.index, total),
        ];
  const contextMenu = useContextMenu(
    "Slide",
    items,
    reportBuilderTestId("slide-context-menu"),
  );
  const onMenu = useRef<Thumbnail>(() => {});
  onMenu.current = (slideId, index, at, returnFocus) => {
    setTarget({ slideId, index });
    contextMenu.open(at, returnFocus);
  };
  // Stable, so a thumbnail draws again only when its own slide changes.
  const openMenu = useRef<Thumbnail>((...args) => onMenu.current(...args));
  return (
    <nav aria-label="Slides" className="rb-deck-slides">
      <ol
        aria-label="Slides in presentation order"
        className="rb-list rb-slide-list"
        data-testid={reportBuilderTestId("slide-list")}
      >
        {entries.map((entry) => (
          <SlideThumbnail
            key={entry.slideId}
            actions={actions}
            changed={writable && changed.has(entry.slideId)}
            conflicted={entry.conflict !== null}
            dragging={dragging}
            index={entry.kind === "slide" ? entry.index : null}
            selected={entry.slideId === selectedId}
            slide={entry.kind === "slide" ? entry.slide : entry.mine}
            slideId={entry.slideId}
            total={total}
            writable={writable}
            onMenu={openMenu.current}
          />
        ))}
      </ol>
      {contextMenu.menu}
    </nav>
  );
}
