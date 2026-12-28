import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  type ComponentType,
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  IncidentCollaborationBoundary,
  useIncidentCollaborationSession,
} from "../collaboration/IncidentCollaborationSession";
import {
  reportBuilderSheetRef,
  reportBuilderWorkspaceKey,
  reportingProfileId,
} from "../extensions/extensionWorkspaceIdentities";
import { createEvidenceImageCatalog } from "../services/evidenceImageCatalog";
import { createEvidencePreviewClient } from "../services/evidencePreviewClient";
import { createIncidentRecordCatalog } from "../services/incidentRecordCatalog";
import { createReportCompositionClient } from "../services/reportCompositionClient";
import type { WorkspaceStatusStrip } from "../shared/WorkspaceStatusLine";
import type {
  AuthorizationDenialReport,
  RetainedIncidentAuthority,
  WorkbookIncidentRole,
} from "../shared/workbookShellContracts";
import {
  type Announcement,
  BuilderContext,
  type BuilderDeckChange,
  type BuilderServices,
  useLatestDenialReport,
  usePreviewAuthority,
} from "./builderContext";
import {
  ReportBuilderStyles,
  reportBuilderRootClassName,
} from "./builderStyles";
import { OpenDeck } from "./deck/OpenDeck";
import { applyImageEvent, interpretDeckEvent } from "./deckChanges";
import { ExportRunsProvider } from "./drawer/ExportPanel";
import { DeckList } from "./list/DeckList";
import { openDecksOf, roleEditsDecks } from "./model/openDecks";
import {
  type OpenSlideViewContext,
  openSlideViewContext,
} from "./view/slideViewContext";

export type ReportBuilderWorkspaceProps = {
  /**
   * The workspace's status strip, complete. Workbook composition supplies it;
   * the workspace places it as its last row.
   */
  readonly statusStrip: WorkspaceStatusStrip;
  readonly workAreaFrame: ComponentType<{ readonly children: ReactNode }>;
  readonly workbookNavigation?: ReactNode;
  readonly apiBase: string | undefined;
  readonly currentUserId: string | null;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly incidentId: string;
  /** Reports a denied workspace read to the incident's authority. */
  readonly onAuthorizationDenied: AuthorizationDenialReport;
  /** The shell is confirming the incident's authority (Core 03 REQ-03-100). */
  readonly authoritySuspended: boolean;
  /** Under which open decks save, also after the workspace closes. */
  readonly retainedAuthority: RetainedIncidentAuthority;
};

/** Announced text; a repeated message is cleared first so it is read again. */
function useAnnouncer() {
  const [polite, setPolite] = useState("");
  const [assertive, setAssertive] = useState("");
  const announce = useCallback(
    (message: string, urgency: Announcement = "polite") => {
      const set = urgency === "assertive" ? setAssertive : setPolite;
      set("");
      queueMicrotask(() => set(message));
    },
    [],
  );
  return { polite, assertive, announce };
}

/**
 * Fans announced deck changes out to the open regions, and has the slide
 * views read a changed record's images again.
 */
function useDeckChanges(slideView: OpenSlideViewContext | null) {
  const session = useIncidentCollaborationSession();
  const listeners = useRef(new Set<(change: BuilderDeckChange) => void>());
  useEffect(
    () =>
      session.subscribe((event) => {
        if (slideView) applyImageEvent(event, slideView.images);
        const change = interpretDeckEvent(event);
        if (change !== null)
          for (const listener of [...listeners.current]) listener(change);
        if (event.kind === "reset_required")
          session.completeReset(event.generation);
      }),
    [session, slideView],
  );
  return useCallback((listener: (change: BuilderDeckChange) => void) => {
    listeners.current.add(listener);
    return () => {
      listeners.current.delete(listener);
    };
  }, []);
}

type View =
  | { readonly kind: "list" }
  | { readonly kind: "deck"; readonly compositionId: string };

function ReportBuilderWorkspaceContent(props: ReportBuilderWorkspaceProps) {
  const {
    apiBase,
    authoritySuspended,
    currentIncidentRole,
    currentUserId,
    incidentId,
    onAuthorizationDenied,
    retainedAuthority,
    workAreaFrame: WorkAreaFrame,
    statusStrip,
  } = props;
  const [slideView, setSlideView] = useState<OpenSlideViewContext | null>(null);
  const beginRead = usePreviewAuthority(
    onAuthorizationDenied,
    authoritySuspended,
    slideView?.images,
  );
  const client = useMemo(
    () => createReportCompositionClient(apiBase, beginRead),
    [apiBase, beginRead],
  );
  const previews = useMemo(
    () => createEvidencePreviewClient(apiBase, beginRead),
    [apiBase, beginRead],
  );
  const evidence = useMemo(
    () => createEvidenceImageCatalog(apiBase, beginRead),
    [apiBase, beginRead],
  );
  const records = useMemo(
    () => createIncidentRecordCatalog(apiBase, beginRead),
    [apiBase, beginRead],
  );
  useEffect(() => {
    const opened = openSlideViewContext({ document, incidentId, previews });
    setSlideView(opened);
    return () => opened.close();
  }, [incidentId, previews]);
  const { polite, assertive, announce } = useAnnouncer();
  const onDeckChange = useDeckChanges(slideView);
  const [view, setView] = useState<View>({ kind: "list" });
  const reportDenial = useLatestDenialReport(onAuthorizationDenied);
  const services = useMemo<BuilderServices | null>(
    () =>
      slideView === null || currentUserId === null
        ? null
        : {
            incidentId,
            accountId: currentUserId,
            writable: roleEditsDecks(currentIncidentRole),
            accessSuspended: authoritySuspended,
            client,
            previews,
            evidence,
            records,
            slideView,
            announce,
            onDeckChange,
            onAuthorizationDenied: reportDenial,
          },
    [
      announce,
      authoritySuspended,
      client,
      currentIncidentRole,
      currentUserId,
      incidentId,
      onDeckChange,
      previews,
      evidence,
      records,
      reportDenial,
      slideView,
    ],
  );
  const decks = useMemo(
    () =>
      currentUserId === null
        ? null
        : openDecksOf({
            authority: retainedAuthority,
            apiBase,
            accountId: currentUserId,
            incidentId,
          }),
    [apiBase, currentUserId, incidentId, retainedAuthority],
  );
  const openDeck = useCallback(
    (compositionId: string) => setView({ kind: "deck", compositionId }),
    [],
  );
  const closeDeck = useCallback(() => setView({ kind: "list" }), []);
  return (
    <section
      aria-label="Report builder"
      className={`${reportBuilderRootClassName} rb-workspace`}
      data-extension-profile-id={reportingProfileId}
      data-testid={reportBuilderTestId("workspace")}
      data-workspace-key={reportBuilderWorkspaceKey}
      tabIndex={-1}
    >
      <ReportBuilderStyles />
      <WorkAreaFrame>
        {services === null || decks === null ? (
          <p data-testid={reportBuilderTestId("status")} role="status">
            Loading the report builder
          </p>
        ) : (
          <BuilderContext.Provider value={services}>
            <ExportRunsProvider>
              {view.kind === "list" ? (
                <DeckList onOpen={openDeck} />
              ) : (
                <OpenDeck
                  compositionId={view.compositionId}
                  decks={decks}
                  key={view.compositionId}
                  onClose={closeDeck}
                />
              )}
            </ExportRunsProvider>
          </BuilderContext.Provider>
        )}
      </WorkAreaFrame>
      {/* The workbook's status strip, with More views, is the last row, as
          on every workbook surface: its menu opens upward from it. */}
      {statusStrip()}
      <div
        aria-atomic="true"
        aria-live="polite"
        className="rb-visually-hidden"
        data-testid={reportBuilderTestId("live-region")}
      >
        {polite}
      </div>
      <div
        aria-atomic="true"
        aria-live="assertive"
        className="rb-visually-hidden"
      >
        {assertive}
      </div>
    </section>
  );
}

export function ReportBuilderWorkspace(props: ReportBuilderWorkspaceProps) {
  return (
    <IncidentCollaborationBoundary
      key={JSON.stringify([props.currentUserId, props.incidentId])}
      apiBase={props.apiBase}
      incidentId={props.incidentId}
      initialPresence={{ sheet_ref: reportBuilderSheetRef(), mode: "viewing" }}
    >
      <ReportBuilderWorkspaceContent {...props} />
    </IncidentCollaborationBoundary>
  );
}
