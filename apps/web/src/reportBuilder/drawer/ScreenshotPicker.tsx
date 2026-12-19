import { temporaryUnavailabilityText } from "../../shared/publicError";
// The screenshot picker (Design §13.2), which is also the Incident panel's
// Screenshots view: the incident's evidence that Evidence previews as an
// image, each with its title and a small preview read only once it scrolls
// into view, matching a search when the panel gives one. Screenshots the
// panel names first (those attached to the slide's events) are listed first,
// under a heading. Evidence that is not eligible shows Evidence's reason and
// cannot be inserted; evidence of other preview kinds stays hidden unless the
// analyst shows it, and is never insertable.

import {
  reportBuilderEvidenceTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { useCallback, useEffect, useRef, useState } from "react";

import type { EvidenceCatalogItem } from "../../services/evidenceImageCatalog";
import { useBuilder } from "../builderContext";
import { withheldImageMessages } from "../view/slideViewController";
import { DrawerStyles } from "./drawerStyles";
import { recordDragType } from "./recordInsertion";
import { LinkedReadFailure, useLinkedRecords } from "./useLinkedRecords";

export interface ScreenshotPickerProps {
  readonly onPick: (evidenceRecordId: string) => void;
  /** Words every listed screenshot matches; none lists them all. */
  readonly search?: string;
  /** Evidence to list first, under `firstHeading`, in this order. */
  readonly first?: readonly string[];
  readonly firstHeading?: string;
  /** An insertable screenshot's drag starts, or ends with null. */
  readonly onDragItem?: (item: EvidenceCatalogItem | null) => void;
}

// Pages read on their own while none of them adds an image to the list.
const quietPageLimit = 5;

type Listing =
  | { readonly kind: "loading" }
  | { readonly kind: "temporary" }
  | { readonly kind: "failed" }
  | { readonly kind: "refused" }
  | {
      readonly kind: "listed";
      readonly items: readonly EvidenceCatalogItem[];
      readonly nextCursor: string | null;
      readonly more: "idle" | "loading" | "failed" | "temporary";
    };

const isImage = (item: EvidenceCatalogItem) =>
  item.previewKind === "image_inline";
const titleOf = (item: EvidenceCatalogItem) =>
  item.title?.trim() ? item.title : "Untitled evidence";

const none: readonly string[] = [];

export function ScreenshotPicker({
  onPick,
  search = "",
  first = none,
  firstHeading = "",
  onDragItem,
}: ScreenshotPickerProps) {
  const {
    incidentId,
    evidence,
    accessSuspended,
    slideView: { images },
  } = useBuilder();
  // Membership determines order. Both queries contribute metadata even
  // while another batch or search is pending. Equal revisions fail closed.
  const observed = useRef(new Map<string, EvidenceCatalogItem>());
  const [metadata, setMetadata] = useState<
    ReadonlyMap<string, EvidenceCatalogItem>
  >(new Map());
  useEffect(() => {
    if (accessSuspended) {
      observed.current.clear();
      setMetadata(new Map());
    }
  }, [accessSuspended]);
  const observe = useCallback(
    (items: readonly EvidenceCatalogItem[]) => {
      for (const item of items) {
        const prior = observed.current.get(item.recordId);
        if (
          prior &&
          (prior.rowVersion > item.rowVersion ||
            (prior.rowVersion === item.rowVersion &&
              (prior.ineligible || !isImage(prior))))
        )
          continue;
        observed.current.set(item.recordId, item);
        if (item.ineligible) images.withhold(item.recordId, item.ineligible);
        else if (!isImage(item))
          images.withhold(item.recordId, "unsupported_preview");
      }
      setMetadata(new Map(observed.current));
    },
    [images],
  );
  const [listing, setListing] = useState<Listing>({ kind: "loading" });
  const readLinked = useCallback(
    async (batch: string[], signal: AbortSignal) => {
      const page = await evidence.read(incidentId, batch, signal);
      if (!signal.aborted && page.kind === "page") observe(page.items);
      return page;
    },
    [evidence, incidentId, observe],
  );
  const linked = useLinkedRecords(first, readLinked);
  const currentItem = (item: EvidenceCatalogItem) =>
    metadata.get(item.recordId) ?? item;
  const firstItems = linked.items.map(currentItem).filter(isImage);
  const [showHidden, setShowHidden] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const pending = useRef<AbortController | null>(null);
  const listRef = useRef<HTMLUListElement>(null);
  // Show more disappears with the last page: focus moves to its first item.
  const [focusRecord, setFocusRecord] = useState<string | null>(null);

  useEffect(() => {
    if (focusRecord === null) return;
    listRef.current
      ?.querySelector<HTMLElement>(
        `[data-picker-item="${CSS.escape(focusRecord)}"]`,
      )
      ?.focus();
    setFocusRecord(null);
  }, [focusRecord]);

  // Reads pages from `cursor` until one adds an image, the evidence ends or
  // the quiet-page limit is reached.
  const read = useCallback(
    async (
      cursor: string | null,
      signal: AbortSignal,
    ): Promise<
      | {
          kind: "page";
          items: readonly EvidenceCatalogItem[];
          nextCursor: string | null;
        }
      | { kind: "temporary" }
      | { kind: "failed" }
      | { kind: "refused" }
    > => {
      const items: EvidenceCatalogItem[] = [];
      let next = cursor;
      for (let pages = 0; pages < quietPageLimit; pages += 1) {
        const page = await evidence.page(incidentId, next, signal, search);
        if (page.kind !== "page") return page;
        if (signal.aborted) return { kind: "failed" };
        observe(page.items);
        items.push(...page.items);
        next = page.nextCursor;
        if (next === null || page.items.some(isImage)) break;
      }
      return { kind: "page", items, nextCursor: next };
    },
    [evidence, incidentId, search, observe],
  );

  // biome-ignore lint/correctness/useExhaustiveDependencies: attempt asks for the first page again.
  useEffect(() => {
    pending.current?.abort();
    if (accessSuspended) return;
    const controller = new AbortController();
    pending.current = controller;
    setListing({ kind: "loading" });
    void read(null, controller.signal).then((result) => {
      if (controller.signal.aborted) return;
      setListing(
        result.kind === "page"
          ? {
              kind: "listed",
              items: result.items,
              nextCursor: result.nextCursor,
              more: "idle",
            }
          : result,
      );
    });
    return () => controller.abort();
  }, [read, attempt, accessSuspended]);

  const showMore = () => {
    if (listing.kind !== "listed" || listing.nextCursor === null) return;
    const controller = new AbortController();
    pending.current?.abort();
    pending.current = controller;
    setListing({ ...listing, more: "loading" });
    void read(listing.nextCursor, controller.signal).then((result) => {
      if (controller.signal.aborted) return;
      if (result.kind === "refused") {
        setListing(result);
        return;
      }
      setListing((current) =>
        current.kind !== "listed"
          ? current
          : result.kind === "failed" || result.kind === "temporary"
            ? { ...current, more: result.kind }
            : {
                kind: "listed",
                items: [...current.items, ...result.items],
                nextCursor: result.nextCursor,
                more: "idle",
              },
      );
      if (result.kind === "page" && result.nextCursor === null)
        setFocusRecord(
          result.items.find((item) => showHidden || isImage(item))?.recordId ??
            null,
        );
    });
  };

  useEffect(() => () => pending.current?.abort(), []);

  if (accessSuspended || listing.kind === "refused")
    return (
      <div className="rb-picker" data-testid={reportBuilderTestId("picker")}>
        <DrawerStyles />
        {accessSuspended ? (
          <p className="rb-muted" role="status">
            Loading evidence
          </p>
        ) : (
          <p className="rb-muted">
            You no longer have access to this evidence.
          </p>
        )}
      </div>
    );

  const listedFirst = new Set(firstItems.map((item) => item.recordId));
  const rest = (listing.kind === "listed" ? listing.items : [])
    .filter((item) => {
      if (listedFirst.has(item.recordId)) return false;
      listedFirst.add(item.recordId);
      return true;
    })
    .map(currentItem);
  const hiddenCount = rest.filter((item) => !isImage(item)).length;
  const shown = rest.filter((item) => showHidden || isImage(item));
  return (
    <div className="rb-picker" data-testid={reportBuilderTestId("picker")}>
      <DrawerStyles />
      <LinkedReadFailure temporary={linked.temporary} retry={linked.retry} />
      {firstItems.length > 0 ? (
        <section
          aria-label={firstHeading}
          data-testid={reportBuilderTestId("incident-attached")}
        >
          <h3 className="rb-picker-heading">{firstHeading}</h3>
          <ul className="rb-list">
            {firstItems.map((item) => (
              <li key={item.recordId}>
                <PickerItem
                  key={item.rowVersion}
                  item={item}
                  onDragItem={onDragItem}
                  onPick={onPick}
                />
              </li>
            ))}
          </ul>
        </section>
      ) : null}
      {listing.kind === "loading" ? (
        <p className="rb-muted" role="status">
          Loading evidence
        </p>
      ) : listing.kind === "failed" || listing.kind === "temporary" ? (
        <>
          <p className="rb-error">
            {listing.kind === "temporary" ? (
              temporaryUnavailabilityText()
            ) : (
              <>Evidence could not be loaded.</>
            )}
          </p>
          <div className="rb-toolbar">
            <button
              type="button"
              className="rb-button"
              onClick={() => setAttempt((value) => value + 1)}
            >
              Retry
            </button>
          </div>
        </>
      ) : (
        <>
          {hiddenCount > 0 || showHidden ? (
            <label>
              <input
                type="checkbox"
                checked={showHidden}
                onChange={(event) => setShowHidden(event.currentTarget.checked)}
                data-testid={reportBuilderTestId("picker-show-hidden")}
              />{" "}
              Show evidence that is not an image
            </label>
          ) : null}
          {shown.length === 0 ? (
            <p className="rb-muted" role="status">
              {listing.nextCursor !== null
                ? "No screenshots found yet."
                : search.trim() !== ""
                  ? "No screenshots match the search."
                  : firstItems.length > 0
                    ? "The incident has no other screenshots."
                    : "This incident has no screenshots in its evidence."}
            </p>
          ) : (
            <ul className="rb-list" ref={listRef}>
              {shown.map((item) => (
                <li key={item.recordId}>
                  <PickerItem
                    key={item.rowVersion}
                    item={item}
                    onDragItem={onDragItem}
                    onPick={onPick}
                  />
                </li>
              ))}
            </ul>
          )}
          {listing.more === "failed" || listing.more === "temporary" ? (
            <p className="rb-error">
              {listing.more === "temporary" ? (
                temporaryUnavailabilityText()
              ) : (
                <>More evidence could not be loaded.</>
              )}
            </p>
          ) : null}
          {listing.nextCursor !== null ? (
            <div className="rb-toolbar">
              <button
                type="button"
                className="rb-button"
                disabled={listing.more === "loading"}
                onClick={showMore}
                data-testid={reportBuilderTestId("picker-more")}
              >
                {listing.more === "loading" ? "Loading…" : "Show more"}
              </button>
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}

function PickerItem({
  item,
  onPick,
  onDragItem,
}: {
  readonly item: EvidenceCatalogItem;
  readonly onPick: (recordId: string) => void;
  readonly onDragItem: ((item: EvidenceCatalogItem | null) => void) | undefined;
}) {
  const title = titleOf(item);
  const { slideView } = useBuilder();
  const [retry, setRetry] = useState(false);
  const testId = reportBuilderEvidenceTestId(item.recordId);
  if (!isImage(item))
    return (
      <div
        className="rb-picker-item"
        data-picker-item={item.recordId}
        tabIndex={-1}
      >
        <span className="rb-picker-preview rb-muted">
          {withheldImageMessages.unsupported_preview}
        </span>
        <span className="rb-picker-title rb-muted" data-testid={testId}>
          {title}
        </span>
      </div>
    );
  if (item.ineligible !== null)
    return (
      <div
        className="rb-picker-item"
        data-picker-item={item.recordId}
        tabIndex={-1}
      >
        <span className="rb-picker-preview rb-muted">
          {withheldImageMessages[item.ineligible]}
        </span>
        <span className="rb-picker-title" data-testid={testId}>
          {title}
        </span>
      </div>
    );
  return (
    <>
      <button
        type="button"
        className="rb-picker-item"
        data-picker-item={item.recordId}
        aria-label={`Insert ${title}`}
        onClick={() => onPick(item.recordId)}
        data-testid={testId}
        draggable={onDragItem !== undefined}
        onDragEnd={onDragItem ? () => onDragItem(null) : undefined}
        onDragStart={
          onDragItem
            ? (event) => {
                event.dataTransfer.effectAllowed = "copy";
                event.dataTransfer.setData(recordDragType, item.recordId);
                event.dataTransfer.setData("text/plain", title);
                onDragItem(item);
              }
            : undefined
        }
      >
        <EvidencePreview recordId={item.recordId} setRetry={setRetry} />
        <span className="rb-picker-title">{title}</span>
      </button>
      {retry ? (
        <button
          type="button"
          className="rb-button"
          onClick={() => slideView.images.forget(new Set([item.recordId]))}
        >
          Retry preview of {title}
        </button>
      ) : null}
    </>
  );
}

type Preview =
  | { readonly kind: "waiting" }
  | { readonly kind: "shown"; readonly url: string }
  | { readonly kind: "withheld"; readonly message: string };

/** A small preview, read through Evidence once it scrolls into view. */
function EvidencePreview({
  recordId,
  setRetry,
}: {
  readonly recordId: string;
  readonly setRetry: (value: boolean) => void;
}) {
  const {
    slideView: { images },
  } = useBuilder();
  const box = useRef<HTMLSpanElement>(null);
  const [visible, setVisible] = useState(false);
  const [preview, setPreview] = useState<Preview>({ kind: "waiting" });

  useEffect(() => {
    const element = box.current;
    if (!element || visible) return;
    if (typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        observer.disconnect();
        setVisible(true);
      }
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, [visible]);

  useEffect(() => {
    if (!visible) return;
    let controller: AbortController | undefined;
    let digest = "";
    let url: string | null = null;
    function discard() {
      controller?.abort();
      if (url !== null) URL.revokeObjectURL(url);
      url = null;
      digest = "";
    }
    async function load() {
      setRetry(false);
      setPreview({ kind: "waiting" });
      const next = new AbortController();
      controller = next;
      const read = await images.preview(recordId, next.signal, (approved) => {
        digest = approved;
      });
      if (next.signal.aborted) return;
      if (read.kind === "withheld") {
        if (read.reason === "temporary") setRetry(true);
        setPreview({
          kind: "withheld",
          message: withheldImageMessages[read.reason],
        });
        return;
      }
      url = URL.createObjectURL(
        new Blob([read.image.bytes as Uint8Array<ArrayBuffer>], {
          type: `image/${read.image.type}`,
        }),
      );
      setPreview({ kind: "shown", url });
    }
    void load();
    const stop = images.onInvalidate((affected, reason, refusal) => {
      // An outstanding read has no verified digest yet.
      if (!affected(recordId, digest, controller?.signal)) return;
      discard();
      setRetry(false);
      if (refusal && refusal !== "file_changed") {
        setPreview({
          kind: "withheld",
          message: withheldImageMessages[refusal],
        });
        return;
      }
      setPreview({ kind: "waiting" });
      if (reason !== "close") void load();
    });
    return () => {
      stop();
      discard();
    };
  }, [visible, recordId, images, setRetry]);

  return (
    <span className="rb-picker-preview" ref={box}>
      {preview.kind === "shown" ? (
        <img src={preview.url} alt="" />
      ) : preview.kind === "withheld" ? (
        <span className="rb-muted">{preview.message}</span>
      ) : (
        <span className="rb-muted">Loading preview</span>
      )}
    </span>
  );
}
