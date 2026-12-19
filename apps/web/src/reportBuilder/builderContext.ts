// What every region of an open Report builder shares (Design §13.2). The
// workspace provides it once; regions read it with useBuilder() and never
// construct clients, frames or subscriptions of their own.

import {
  createContext,
  useCallback,
  useContext,
  useInsertionEffect,
  useLayoutEffect,
  useRef,
} from "react";

import type { EvidenceImageCatalog } from "../services/evidenceImageCatalog";
import type { EvidencePreviewClient } from "../services/evidencePreviewClient";
import type { IncidentRecordCatalog } from "../services/incidentRecordCatalog";
import type { ReportCompositionClient } from "../services/reportCompositionClient";
import type { DeckResourceChange } from "./model/remoteChange";
import type { SlideViewContext } from "./view/slideViewContext";

export type Announcement = "polite" | "assertive";

/**
 * A deck change announced by the server (REQ-RC-140). `resourceId` is a
 * deck's `composition_id`, or `*` when the incident's session was reset and
 * every deck must be read again.
 */
export type BuilderDeckChange = DeckResourceChange;
export const everyDeck = "*";

export interface BuilderServices {
  readonly incidentId: string;
  /** The signed-in account; unsaved work is kept under it. */
  readonly accountId: string;
  /** Editor, reviewer or admin on the incident (Design §13.2 viewers). */
  readonly writable: boolean;
  /**
   * The shell is confirming the incident's authority (Core 03 REQ-03-100): it
   * conceals the workspace, and open decks stop saving until this is false.
   */
  readonly accessSuspended: boolean;
  readonly client: ReportCompositionClient;
  readonly previews: EvidencePreviewClient;
  /** The incident's evidence as the screenshot picker lists it. */
  readonly evidence: EvidenceImageCatalog;
  /** The incident's records as the Incident panel finds them. */
  readonly records: IncidentRecordCatalog;
  /** The diagram frame, deck fonts and previews every slide view shares. */
  readonly slideView: SlideViewContext;
  /** Announces through the workspace's live regions (Design §14.2). */
  readonly announce: (message: string, urgency?: Announcement) => void;
  /** Subscribes to announced deck changes; returns the unsubscribe. */
  readonly onDeckChange: (
    listener: (change: BuilderDeckChange) => void,
  ) => () => void;
  /**
   * A request was refused for authentication or authorization. The shell
   * confirms access and renders the workspace again with the current role.
   */
  readonly onAuthorizationDenied: () => void;
}

export const BuilderContext = createContext<BuilderServices | null>(null);

/**
 * The services' denial report. The shell hands the workspace a new report on
 * each of its renders (each carries that render's authority revision), and a
 * shell render must not make the services new: regions key their reads on
 * them, and a picker or export list read again mid-click loses the click.
 * The returned report keeps one identity and reaches the shell's latest.
 */
export function useLatestDenialReport(report: () => void): () => void {
  const latest = useRef(report);
  useLayoutEffect(() => {
    latest.current = report;
  });
  return useCallback(() => latest.current(), []);
}

/** Never attribute an old preview denial to a later authority revision.
 * Both transitions discard prior bytes. During suspension the invalidated
 * views cannot fetch. Recovery asks Evidence again for every visible image.
 */
export function usePreviewAuthority<T extends () => void>(
  report: T,
  suspended: boolean,
  images: Pick<SlideViewContext["images"], "forget"> | undefined,
) {
  const current = useRef<T | null>(null);
  const wasSuspended = useRef(suspended);
  // Publish only the committed authority before any descendant paints.
  // A slide can start its request in a child layout effect in this commit.
  useInsertionEffect(() => {
    current.current = suspended ? null : report;
    return () => {
      current.current = null;
    };
  }, [report, suspended]);
  useLayoutEffect(() => {
    if (wasSuspended.current !== suspended) {
      wasSuspended.current = suspended;
      images?.forget("every");
    }
  }, [images, suspended]);
  return useCallback(() => current.current, []);
}

export function useBuilder(): BuilderServices {
  const services = useContext(BuilderContext);
  if (services === null)
    throw new Error("Report builder regions render inside the workspace");
  return services;
}
