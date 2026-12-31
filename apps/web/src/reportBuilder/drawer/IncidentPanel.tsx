import {
  Button,
  Checkbox,
  FieldLabel,
  Select,
  TextField,
} from "../../shared/controls/controls";
import { countNoun } from "../../shared/countNoun";
import { ListAppend } from "../../shared/ListAppend";
import { temporaryUnavailabilityText } from "../../shared/publicError";
// The Incident panel (Design §13.2): finds the incident's events, hosts,
// accounts, findings, notes and screenshots by search, one kind at a time.
// Each result is a compact row the analyst drags onto the canvas, or inserts
// from its Insert menu, which lists the insertions the current selection
// allows. The Screenshots view is the screenshot picker, with the
// screenshots attached to the slide's events first. In the Events view the
// analyst also selects events, across searches, and drafts a map of them on
// a new slide.

import {
  reportBuilderRecordTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";

import {
  type IncidentRecord,
  type IncidentRecordKind,
  offeredRecordKinds,
} from "../../services/incidentRecordCatalog";
import { MenuButton, type MenuEntry } from "../../shared/controls/MenuButton";
import { useBuilder } from "../builderContext";
import { DrawerStyles } from "./drawerStyles";
import { eventMapLimits } from "./eventMap";
import {
  type PanelKind,
  panelKindNames,
  recordDragType,
  recordName,
} from "./recordInsertion";
import { ScreenshotPicker } from "./ScreenshotPicker";
import { LinkedReadFailure, useLinkedRecords } from "./useLinkedRecords";

/** What a drag from the panel carries; the canvas reads it on drop. */
export type RecordDrag =
  | { readonly kind: "record"; readonly record: IncidentRecord }
  | {
      readonly kind: "screenshot";
      readonly recordId: string;
      readonly title: string;
    };

export interface IncidentPanelProps {
  readonly initialKind?: PanelKind;
  /** The insertions the current selection allows for a record. */
  readonly recordInsertions: (record: IncidentRecord) => readonly MenuEntry[];
  /** Inserts a screenshot as an image where the canvas adds a block. */
  readonly onInsertScreenshot: (recordId: string) => void;
  /** A drag from the panel starts, or ends with null. */
  readonly onDragRecord: (drag: RecordDrag | null) => void;
  /** The event records the selected slide's content came from. */
  readonly slideEvents: readonly string[];
  readonly slideId: string | null;
  /** Whether the deck can change, so that a map can be drafted. */
  readonly writable: boolean;
  /** Drafts a map of the events on a new slide; true once it is drafted. */
  readonly onDraftMap: (eventIds: readonly string[]) => Promise<boolean>;
}

/** The events selected for a map, kept across searches and kinds. */
interface MapSelection {
  readonly chosen: readonly string[];
  readonly writable: boolean;
  readonly drafting: boolean;
  readonly toggle: (recordId: string) => void;
  readonly selectShown: (recordIds: readonly string[]) => void;
  readonly draft: () => void;
}

// Typing settles before a search is sent.
const searchDelay = 250;

const singular: Readonly<Record<PanelKind, string>> = {
  event: "event",
  host: "host",
  account: "account",
  finding: "finding",
  note: "note",
  screenshot: "screenshot",
};

/** The polite announcement of settled results: their number and kind. */
export function resultsMessage(
  kind: PanelKind,
  count: number,
  more: boolean,
): string {
  const noun =
    count === 1 && !more ? singular[kind] : panelKindNames[kind].toLowerCase();
  if (count === 0) return `No ${panelKindNames[kind].toLowerCase()} found`;
  return more ? `${count} or more ${noun} found` : `${count} ${noun} found`;
}

export function IncidentPanel({
  initialKind = "event",
  recordInsertions,
  onInsertScreenshot,
  onDragRecord,
  slideEvents,
  slideId,
  writable,
  onDraftMap,
}: IncidentPanelProps) {
  const { announce } = useBuilder();
  const kinds = useMemo<readonly PanelKind[]>(
    () => [...offeredRecordKinds(), "screenshot"],
    [],
  );
  const [kind, setKind] = useState<PanelKind>(
    kinds.includes(initialKind) ? initialKind : "event",
  );
  const [typed, setTyped] = useState("");
  const [search, setSearch] = useState("");
  const kindId = useId();
  const searchId = useId();
  const [chosen, setChosen] = useState<readonly string[]>([]);
  const [drafting, setDrafting] = useState(false);
  const chosenNow = useRef(chosen);
  chosenNow.current = chosen;
  const mapLimit = `A map holds at most ${eventMapLimits.events} events.`;
  const selection: MapSelection = {
    chosen,
    writable,
    drafting,
    toggle: (recordId) => {
      const current = chosenNow.current;
      if (current.includes(recordId)) {
        setChosen(current.filter((id) => id !== recordId));
        return;
      }
      if (current.length >= eventMapLimits.events) {
        announce(`Event not selected. ${mapLimit}`, "polite");
        return;
      }
      setChosen([...current, recordId]);
    },
    selectShown: (recordIds) => {
      const current = chosenNow.current;
      const added = recordIds.filter((id) => !current.includes(id));
      const room = eventMapLimits.events - current.length;
      const next = [...current, ...added.slice(0, Math.max(room, 0))];
      setChosen(next);
      announce(
        added.length > room
          ? `${next.length} events selected. ${mapLimit}`
          : `${countNoun(next.length, "event", "events")} selected`,
        "polite",
      );
    },
    draft: () => {
      const current = chosenNow.current;
      if (!writable || drafting || current.length === 0) return;
      setDrafting(true);
      void onDraftMap(current).then((drafted) => {
        setDrafting(false);
        if (drafted) setChosen([]);
      });
    },
  };

  useEffect(() => {
    const timer = setTimeout(() => setSearch(typed), searchDelay);
    return () => clearTimeout(timer);
  }, [typed]);

  return (
    <div
      className="rb-incident"
      data-testid={reportBuilderTestId("incident-panel")}
    >
      <DrawerStyles />
      <div className="rb-incident-find">
        <span className="rb-canvas-field">
          <FieldLabel htmlFor={kindId} row="command">
            Find
          </FieldLabel>
          <Select
            data-testid={reportBuilderTestId("incident-kind")}
            id={kindId}
            value={kind}
            onChange={(event) =>
              setKind(event.currentTarget.value as PanelKind)
            }
          >
            {kinds.map((each) => (
              <option key={each} value={each}>
                {panelKindNames[each]}
              </option>
            ))}
          </Select>
        </span>
        <TextField
          aria-label={`Search ${panelKindNames[kind].toLowerCase()}`}
          className="rb-incident-search"
          data-testid={reportBuilderTestId("incident-search")}
          id={searchId}
          placeholder="Search"
          type="search"
          value={typed}
          onChange={(event) => setTyped(event.currentTarget.value)}
          onKeyDown={(event) => {
            // Enter searches at once.
            if (event.key === "Enter") setSearch(typed);
          }}
        />
      </div>
      {kind === "screenshot" ? (
        <SlideScreenshots
          search={search}
          slideEvents={slideEvents}
          slideId={slideId}
          onDragRecord={onDragRecord}
          onInsertScreenshot={onInsertScreenshot}
        />
      ) : (
        <RecordResults
          key={kind}
          kind={kind}
          recordInsertions={recordInsertions}
          search={search}
          selection={kind === "event" ? selection : null}
          onDragRecord={onDragRecord}
        />
      )}
    </div>
  );
}

/**
 * The Screenshots view: the screenshots attached to the slide's events, read
 * through those events, then the picker's list.
 */
function SlideScreenshots({
  search,
  slideEvents,
  slideId,
  onDragRecord,
  onInsertScreenshot,
}: {
  readonly search: string;
  readonly slideEvents: readonly string[];
  readonly slideId: string | null;
  readonly onDragRecord: (drag: RecordDrag | null) => void;
  readonly onInsertScreenshot: (recordId: string) => void;
}) {
  const { incidentId, records } = useBuilder();
  const read = useCallback(
    (batch: string[], signal: AbortSignal) =>
      records.read(incidentId, "event", batch, signal),
    [incidentId, records],
  );
  const events = useLinkedRecords(slideEvents, read, slideId);
  return (
    <>
      <LinkedReadFailure temporary={events.temporary} retry={events.retry} />
      <ScreenshotPicker
        first={events.items.flatMap((event) => event.attachedEvidence)}
        firstHeading="Attached to this slide's events"
        search={search}
        onDragItem={(item) =>
          onDragRecord(
            item === null
              ? null
              : {
                  kind: "screenshot",
                  recordId: item.recordId,
                  title: item.title ?? "",
                },
          )
        }
        onPick={onInsertScreenshot}
      />
    </>
  );
}

type Listing =
  | { readonly kind: "loading" }
  | { readonly kind: "temporary" }
  | { readonly kind: "failed" }
  | { readonly kind: "refused" }
  | {
      readonly kind: "listed";
      readonly items: readonly IncidentRecord[];
      readonly nextCursor: string | null;
      readonly more: "idle" | "loading" | "failed" | "temporary";
    };

function RecordResults({
  kind,
  search,
  recordInsertions,
  selection,
  onDragRecord,
}: {
  readonly kind: IncidentRecordKind;
  readonly search: string;
  readonly recordInsertions: (record: IncidentRecord) => readonly MenuEntry[];
  /** The Events view's map selection; null in other views. */
  readonly selection: MapSelection | null;
  readonly onDragRecord: (drag: RecordDrag | null) => void;
}) {
  const { incidentId, records, announce } = useBuilder();
  const [listing, setListing] = useState<Listing>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const pending = useRef<AbortController | null>(null);

  // biome-ignore lint/correctness/useExhaustiveDependencies: attempt asks again.
  useEffect(() => {
    const controller = new AbortController();
    pending.current?.abort();
    pending.current = controller;
    setListing({ kind: "loading" });
    void records
      .search(incidentId, kind, search, null, controller.signal)
      .then((page) => {
        if (controller.signal.aborted) return;
        if (page.kind === "page")
          announce(
            resultsMessage(kind, page.items.length, page.nextCursor !== null),
            "polite",
          );
        setListing(
          page.kind === "page"
            ? {
                kind: "listed",
                items: page.items,
                nextCursor: page.nextCursor,
                more: "idle",
              }
            : page,
        );
      });
    return () => controller.abort();
  }, [records, incidentId, kind, search, attempt, announce]);

  useEffect(() => () => pending.current?.abort(), []);

  const showMore = () => {
    if (listing.kind !== "listed" || listing.nextCursor === null) return;
    const controller = new AbortController();
    pending.current?.abort();
    pending.current = controller;
    setListing({ ...listing, more: "loading" });
    void records
      .search(incidentId, kind, search, listing.nextCursor, controller.signal)
      .then((page) => {
        if (controller.signal.aborted) return;
        if (page.kind === "refused") {
          setListing(page);
          return;
        }
        setListing((current) =>
          current.kind !== "listed"
            ? current
            : page.kind === "failed" || page.kind === "temporary"
              ? { ...current, more: page.kind }
              : {
                  kind: "listed",
                  items: [
                    ...current.items,
                    ...page.items.filter(
                      (item) =>
                        !current.items.some(
                          (seen) => seen.recordId === item.recordId,
                        ),
                    ),
                  ],
                  nextCursor: page.nextCursor,
                  more: "idle",
                },
        );
      });
  };

  const name = panelKindNames[kind].toLowerCase();
  if (listing.kind === "loading")
    return (
      <p className="rb-muted" role="status">
        Searching {name}
      </p>
    );
  if (listing.kind === "refused")
    return (
      <p className="rb-muted">You no longer have access to this incident.</p>
    );
  if (listing.kind === "failed" || listing.kind === "temporary")
    return (
      <>
        <p className="rb-error">
          {listing.kind === "temporary" ? (
            temporaryUnavailabilityText()
          ) : (
            <>The {name} could not be loaded.</>
          )}
        </p>
        <div className="rb-toolbar">
          <Button
            tone="secondary"
            onClick={() => setAttempt((value) => value + 1)}
          >
            Retry
          </Button>
        </div>
      </>
    );
  const shown = listing.items;
  const draftable =
    selection?.writable === true &&
    !selection.drafting &&
    selection.chosen.length > 0;
  return (
    <>
      {selection !== null ? (
        <div className="rb-toolbar">
          <Button
            tone="secondary"
            data-testid={reportBuilderTestId("incident-select-shown")}
            onClick={() =>
              selection.selectShown(shown.map((record) => record.recordId))
            }
          >
            Select all shown
          </Button>
          <Button
            tone="secondary"
            disabled={!draftable}
            data-testid={reportBuilderTestId("incident-draft-map")}
            onClick={selection.draft}
          >
            {selection.drafting
              ? "Drafting…"
              : selection.chosen.length === 0
                ? "Draft map"
                : `Draft map (${selection.chosen.length})`}
          </Button>
        </div>
      ) : null}
      {listing.items.length === 0 ? (
        <p className="rb-muted">
          {search.trim() === ""
            ? `This incident has no ${name}.`
            : `No ${name} match the search.`}
        </p>
      ) : (
        <ul
          aria-label={panelKindNames[kind]}
          className="rb-list rb-incident-results"
          data-testid={reportBuilderTestId("incident-results")}
        >
          {listing.items.map((record) => (
            <li key={record.recordId}>
              <RecordRow
                record={record}
                recordInsertions={recordInsertions}
                selection={selection}
                onDragRecord={onDragRecord}
              />
            </li>
          ))}
        </ul>
      )}
      <ListAppend
        box={{ className: "rb-toolbar" }}
        data-testid={reportBuilderTestId("incident-more")}
        label="Show more"
        more={listing.nextCursor !== null}
        pending={listing.more === "loading"}
        failure={
          listing.more === "failed" || listing.more === "temporary"
            ? {
                text: (
                  <p className="rb-error">
                    {listing.more === "temporary" ? (
                      temporaryUnavailabilityText()
                    ) : (
                      <>More {name} could not be loaded.</>
                    )}
                  </p>
                ),
                retry: showMore,
              }
            : null
        }
        onAppend={showMore}
      />
    </>
  );
}

function RecordRow({
  record,
  recordInsertions,
  selection,
  onDragRecord,
}: {
  readonly record: IncidentRecord;
  readonly recordInsertions: (record: IncidentRecord) => readonly MenuEntry[];
  readonly selection: MapSelection | null;
  readonly onDragRecord: (drag: RecordDrag | null) => void;
}) {
  const name = recordName(record);
  const meta =
    record.kind === "event" ? (record.time?.text ?? null) : record.detail;
  const checked = selection?.chosen.includes(record.recordId) ?? false;
  // Past the limit a checkbox stays listed and says it is unavailable.
  const full =
    selection !== null &&
    !checked &&
    selection.chosen.length >= eventMapLimits.events;
  return (
    <>
      {selection !== null ? (
        <Checkbox
          aria-disabled={full ? true : undefined}
          aria-label={`Select ${name} for a map`}
          checked={checked}
          className="rb-record-check"
          data-testid={reportBuilderRecordTestId(record.recordId, "select")}
          onChange={() => selection.toggle(record.recordId)}
        />
      ) : null}
      {/* biome-ignore lint/a11y/noStaticElementInteractions: the drag has a keyboard path in the Insert menu beside it. */}
      <div
        className="rb-record"
        data-testid={reportBuilderRecordTestId(record.recordId)}
        draggable
        onDragEnd={() => onDragRecord(null)}
        onDragStart={(event) => {
          event.dataTransfer.effectAllowed = "copy";
          event.dataTransfer.setData(recordDragType, record.recordId);
          event.dataTransfer.setData("text/plain", name);
          onDragRecord({ kind: "record", record });
        }}
      >
        <span className="rb-record-name">{name}</span>
        {meta !== null ? (
          <span className="rb-record-meta rb-muted">{meta}</span>
        ) : null}
      </div>
      <MenuButton
        ariaLabel={`Insert ${name}`}
        items={recordInsertions(record)}
        label="Insert"
        menuTestId={reportBuilderTestId("insert-menu")}
        testId={reportBuilderRecordTestId(record.recordId, "insert")}
      />
    </>
  );
}
