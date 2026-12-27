// A stand-in open deck for the block drawer's tests: it holds a deck, applies
// the drawer's edits as DeckController.change does, hands the drawer the
// selected slide again and, when asked, closes it on Escape as the open deck's
// drawer does. Test files mock view/SlideView themselves.

import type {
  DeckDocument,
  DiagramBlock,
  ImageBlock,
  Slide,
} from "@cartulary/slide-kit";
import { act, render } from "@testing-library/react";
import { type KeyboardEvent, useState } from "react";
import { vi } from "vitest";

import type {
  EvidencePreviewClient,
  EvidencePreviewIssue,
  EvidencePreviewRead,
} from "../../services/evidencePreviewClient";
import type { ReportCompositionClient } from "../../services/reportCompositionClient";
import { BuilderContext, type BuilderServices } from "../builderContext";
import type { RecordChange } from "../deck/recordChecks";
import type { DeckEdit } from "../model/DeckController";
import type { EditRefusal } from "../model/deckEdits";
import {
  accountId,
  counterIds,
  incidentId,
} from "../model/deckModelTestSupport";
import { sha256Hex } from "../model/sha256";
import { createSlideImageStore } from "../view/slideImageStore";
import type {
  DiagramViewState,
  ImageViewState,
  SlideViewReport,
} from "../view/slideViewController";
import { BlockDrawer } from "./BlockDrawer";
import type { RecordChoice } from "./ChangedMenu";

export const recordId = "20000000-0000-4000-8000-000000000002";

/** A PNG's structure with the given grid: enough for the grid to be read. */
export function pngFile(width: number, height: number): Uint8Array {
  const u32 = (value: number) => [
    value >>> 24,
    (value >>> 16) & 255,
    (value >>> 8) & 255,
    value & 255,
  ];
  const chunk = (type: string, data: number[]) => [
    ...u32(data.length),
    ...[...type].map((character) => character.charCodeAt(0)),
    ...data,
    0,
    0,
    0,
    0,
  ];
  return Uint8Array.from([
    0x89,
    0x50,
    0x4e,
    0x47,
    0x0d,
    0x0a,
    0x1a,
    0x0a,
    ...chunk("IHDR", [...u32(width), ...u32(height), 8, 6, 0, 0, 0]),
    ...chunk("IEND", []),
  ]);
}

/** Evidence's preview of one image of the deck's incident, or a refusal. */
export function previewClient(
  file: { readonly width: number; readonly height: number } | null,
  digest?: string,
): EvidencePreviewClient {
  return {
    issue: vi.fn(
      async (record: string): Promise<EvidencePreviewIssue> =>
        file === null
          ? { kind: "refused", reason: "evidence_quarantined" }
          : {
              kind: "issued",
              handle: {
                recordId: record,
                incidentId,
                previewKind: "image_inline",
                sha256:
                  digest ?? (await sha256Hex(pngFile(file.width, file.height))),
                href: "/api/v1/evidence-handles/preview-token",
              },
            },
    ),
    read: vi.fn(
      async (): Promise<EvidencePreviewRead> => ({
        kind: "read",
        bytes: pngFile(file?.width ?? 1, file?.height ?? 1),
      }),
    ),
  };
}

function fakeServices(previews: EvidencePreviewClient = previewClient(null)) {
  const announce = vi.fn<BuilderServices["announce"]>();
  const services: BuilderServices = {
    incidentId,
    accountId,
    writable: true,
    accessSuspended: false,
    client: {} as ReportCompositionClient,
    previews,
    evidence: { page: vi.fn(), read: vi.fn() },
    records: { search: vi.fn(), read: vi.fn() },
    slideView: {
      incidentId,
      frame: {
        draw: () => new Promise(() => {}),
        refused: () => false,
        onRefusal: () => () => {},
        close: () => {},
      },
      previews,
      images: createSlideImageStore({ previews, incidentId }),
      fonts: Promise.resolve(),
    },
    announce,
    onDeckChange: () => () => {},
    onAuthorizationDenied: vi.fn(),
  };
  return { services, announce };
}

export function viewReport(parts: {
  readonly diagrams?: Record<string, Partial<DiagramViewState>>;
  readonly images?: Record<string, ImageViewState>;
  readonly smallText?: Record<string, number>;
}): SlideViewReport {
  return {
    fonts: "ready",
    diagrams: new Map(
      Object.entries(parts.diagrams ?? {}).map(([id, state]) => [
        id,
        {
          drawn: true,
          pending: false,
          fault: null,
          drawnKey: null,
          places: null,
          misreadLine: null,
          ...state,
        },
      ]),
    ),
    images: new Map(Object.entries(parts.images ?? {})),
    smallText: new Map(Object.entries(parts.smallText ?? {})),
  };
}

export const unparsableAt = (line: number | null) => ({
  drawn: true,
  fault: { reason: "diagram_unparsable" as const, construct: null, line },
});

export function diagramBlock(
  blockId: string,
  mermaid = "flowchart LR\n  A --> B\n",
): DiagramBlock {
  return {
    block_id: blockId,
    kind: "diagram",
    height: null,
    step: 0,
    dimmed: false,
    sources: [],
    text: null,
    diagram: {
      mermaid,
      positions: [],
      reveals: [],
      dimmed_boxes: [],
      marks: [],
    },
    image: null,
  };
}

export function imageBlock(
  blockId: string,
  image: Partial<ImageBlock["image"]> = {},
): ImageBlock {
  return {
    block_id: blockId,
    kind: "image",
    height: null,
    step: 0,
    dimmed: false,
    sources: [],
    text: null,
    diagram: null,
    image: {
      evidence_record_id: recordId,
      file_sha256:
        "f179b79f5034ecc710b7d020087140de04bf49f3d77cc6c08f88a81fcc556f83", // pngFile(800,400)
      crop: null,
      covers: [],
      badge: null,
      alt: "",
      caption: "",
      marks: [],
      ...image,
    },
  };
}

export type DrawerOptions = {
  readonly document: DeckDocument;
  readonly slideId: string;
  readonly blockId: string;
  readonly report?: SlideViewReport | null;
  readonly previews?: EvidencePreviewClient;
  /** Every change is refused with this, as the controller refuses some. */
  readonly refusal?: EditRefusal;
  /** Escape closes the drawer, removing it, as in the open deck. */
  readonly closesOnEscape?: boolean;
  /** The block's changed records, and the receiver of a choice. */
  readonly changes?: readonly RecordChange[];
  readonly onRecordChoice?: (recordId: string, choice: RecordChoice) => void;
};

/** Renders the drawer in a stand-in open deck. */
export function renderDrawer(options: DrawerOptions) {
  const { services, announce } = fakeServices(options.previews);
  const ids = counterIds();
  const state = {
    document: options.document,
    // The typed field of each accepted edit, as the controller's history reads it.
    fields: [] as (string | null)[],
    // Whether each accepted edit follows the typing in its field.
    follows: [] as boolean[],
  };
  const controls: {
    setDocument: (document: DeckDocument) => void;
    setReport: (report: SlideViewReport | null) => void;
  } = { setDocument: () => {}, setReport: () => {} };
  const onReplaceImage = vi.fn<(blockId: string) => void>();
  const change = vi.fn<(edit: DeckEdit) => EditRefusal | null>((edit) => {
    if (options.refusal) return options.refusal;
    const result = edit(state.document, ids);
    if (!result.ok) return result.refusal;
    state.document = result.document;
    state.fields.push(result.field);
    state.follows.push(result.follows === true);
    controls.setDocument(result.document);
    return null;
  });

  function OpenDeckStandIn() {
    const [document, setDocument] = useState(options.document);
    const [report, setReport] = useState(options.report ?? null);
    const [open, setOpen] = useState(true);
    controls.setDocument = setDocument;
    controls.setReport = setReport;
    const slide = document.slides.find(
      (candidate) => candidate.slide_id === options.slideId,
    ) as Slide;
    const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
      if (
        options.closesOnEscape !== true ||
        event.key !== "Escape" ||
        event.defaultPrevented
      )
        return;
      event.preventDefault();
      setOpen(false);
    };
    return (
      <BuilderContext.Provider value={services}>
        <aside onKeyDown={onKeyDown}>
          {open ? (
            <BlockDrawer
              blockId={options.blockId}
              change={change}
              {...(options.changes === undefined ||
              options.onRecordChoice === undefined
                ? {}
                : {
                    changes: options.changes,
                    onRecordChoice: options.onRecordChoice,
                  })}
              onReplaceImage={onReplaceImage}
              report={report}
              slide={slide}
            />
          ) : null}
        </aside>
      </BuilderContext.Provider>
    );
  }

  const view = render(<OpenDeckStandIn />);
  return {
    ...view,
    announce,
    change,
    onReplaceImage,
    services,
    deck: () => state.document,
    fields: () => state.fields,
    follows: () => state.follows,
    setReport: (report: SlideViewReport | null) =>
      act(() => controls.setReport(report)),
  };
}
