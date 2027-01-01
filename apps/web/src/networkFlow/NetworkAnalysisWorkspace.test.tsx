import { networkFlowDecoders } from "@cartulary/protocol-ts/network-flow";
import {
  networkAnalysisEdgeTestId,
  networkAnalysisEdgeTestIdPattern,
  networkAnalysisSavedGraphEdgeTestIdPattern,
  networkAnalysisSavedGraphVertexTestIdPattern,
  networkAnalysisTableTabTestId,
  networkAnalysisTestId,
  networkAnalysisVertexTestIdPattern,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ComponentProps, useLayoutEffect, useMemo, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { IncidentCollaborationBoundary } from "../collaboration/IncidentCollaborationSession";
import { ExtensionAvailabilityProvider } from "../extensions/ExtensionAvailabilityContext";
import { ImportClient } from "../services/importClient";
import { WorkspaceStatusLine } from "../shared/WorkspaceStatusLine";
import { readyExtensionAvailability } from "../testing/extensionAvailabilityTestSupport";
import { WorkbookRecoveryProvidersFixture } from "../testing/WorkbookRecoveryFixture";
import { WorkbookExtensionWorkArea } from "../workbook/layout/WorkbookSurfaceLayout";
import { NetworkFlowIndicatorLinkSurface } from "./IndicatorLinkDialog";
import { NetworkAnalysisWorkspace as ProductionNetworkAnalysisWorkspace } from "./NetworkAnalysisWorkspace";
import { NetworkFlowImportController } from "./NetworkFlowImportController";
import { NetworkFlowImportSurface } from "./NetworkFlowImportSurface";
import { NetworkFlowTableSurface } from "./NetworkFlowTableLifecycle";
import { networkAnalysisSheetRef } from "./networkFlowClient";
import type { NetworkFlowExtensionResourceChange } from "./networkFlowCollaborationInterpreter";
import { savedGraphJobFixture } from "./savedGraphTestSupport";
import { useNetworkFlowCollaborationController } from "./useNetworkFlowCollaborationController";
import { useNetworkFlowIndicatorLinkOwner } from "./useNetworkFlowIndicatorLinkOwner";
import { useNetworkFlowSavedGraphOwner } from "./useNetworkFlowSavedGraphOwner";
import { useNetworkFlowTableOwner } from "./useNetworkFlowTableOwner";

type WorkspaceHarnessProps = Omit<
  ComponentProps<typeof ProductionNetworkAnalysisWorkspace>,
  | "importController"
  | "savedGraphController"
  | "indicatorLinkController"
  | "statusStrip"
  | "tableController"
  | "workAreaFrame"
> & {
  /** Stands in for the shell's access check (Core 03 REQ-03-100). */
  readonly suspended?: boolean;
};

function NetworkAnalysisWorkspace(props: WorkspaceHarnessProps) {
  return (
    <IncidentCollaborationBoundary
      apiBase={props.apiBase}
      incidentId={props.incidentId}
      initialPresence={{
        sheet_ref: networkAnalysisSheetRef(),
        mode: "viewing",
      }}
    >
      <NetworkAnalysisWorkspaceOwner {...props} />
    </IncidentCollaborationBoundary>
  );
}

function NetworkAnalysisWorkspaceOwner({
  suspended = false,
  ...props
}: WorkspaceHarnessProps) {
  const [controller] = useState(() => new NetworkFlowImportController());
  const availability = useMemo(
    () => readyExtensionAvailability(props.incidentId),
    [props.incidentId],
  );
  const savedGraphController = useNetworkFlowSavedGraphOwner({
    availability,
    apiBase: props.apiBase,
    incidentId: props.incidentId,
    actorId: props.currentUserId ?? importActorId,
    sessionIdentity: "workspace-test",
    role: props.currentIncidentRole,
    open: true,
    suspended,
  });
  const indicatorLinkController = useNetworkFlowIndicatorLinkOwner({
    availability,
    apiBase: props.apiBase,
    incidentId: props.incidentId,
    actorId: props.currentUserId ?? importActorId,
    sessionIdentity: "workspace-test",
    role: props.currentIncidentRole,
    open: true,
    suspended,
  });
  const tableController = useNetworkFlowTableOwner({
    availability,
    apiBase: props.apiBase,
    incidentId: props.incidentId,
    actorId: props.currentUserId ?? importActorId,
    sessionIdentity: "workspace-test",
    role: props.currentIncidentRole,
    open: true,
    suspended,
    onMutationAdmitted: indicatorLinkController.onMutationAdmitted,
    onLocalChange: (change) => {
      if (
        change.resourceKind === "*" &&
        change.reasonCode === "authorization_lost"
      )
        props.onAuthorizationDenied?.();
      void savedGraphController.onResourceChange(change);
      indicatorLinkController.onResourceChange(change);
    },
  });
  const client = useMemo(
    () =>
      new ImportClient({
        availability,
        apiBase: props.apiBase,
        incidentId: props.incidentId,
      }),
    [availability, props.apiBase, props.incidentId],
  );
  useLayoutEffect(() => {
    controller.bind({
      scope: {
        actorId: props.currentUserId ?? importActorId,
        incidentId: props.incidentId,
        lifetime: "workspace-test",
      },
      role: props.currentIncidentRole,
      closed: false,
      available: true,
      current: () => true,
      client,
      accessFailure: () => {},
    });
  }, [
    controller,
    client,
    props.currentUserId,
    props.incidentId,
    props.currentIncidentRole,
  ]);
  useLayoutEffect(() => () => controller.retire(), [controller]);
  return (
    <WorkbookRecoveryProvidersFixture>
      <ExtensionAvailabilityProvider controller={availability}>
        <ProductionNetworkAnalysisWorkspace
          workAreaFrame={WorkbookExtensionWorkArea}
          statusStrip={(workspaceStatus) => (
            <footer>
              {workspaceStatus === undefined ? null : (
                <WorkspaceStatusLine status={workspaceStatus} />
              )}
            </footer>
          )}
          importController={controller}
          tableController={tableController}
          savedGraphController={savedGraphController}
          indicatorLinkController={indicatorLinkController}
          currentUserId={importActorId}
          {...props}
        />
        <NetworkFlowImportSurface controller={controller} />
        <NetworkFlowTableSurface controller={tableController} />
        <NetworkFlowIndicatorLinkSurface controller={indicatorLinkController} />
      </ExtensionAvailabilityProvider>
    </WorkbookRecoveryProvidersFixture>
  );
}

const tableId = "nft_11111111111111111111111111111111";
const rowId =
  "nfr_1111111111111111111111111111111111111111111111111111111111111111";
const edgeId =
  "nff_2222222222222222222222222222222222222222222222222222222222222222";
const temporalEdgeId =
  "nfbe_9999999999999999999999999999999999999999999999999999999999999999";
const srcEndpointId =
  "nfe_4444444444444444444444444444444444444444444444444444444444444444";
const dstEndpointId =
  "nfe_5555555555555555555555555555555555555555555555555555555555555555";
const projectedSrcVertexId =
  "vx_6666666666666666666666666666666666666666666666666666666666666666";
const projectedDstVertexId =
  "vx_7777777777777777777777777777777777777777777777777777777777777777";
const projectedEdgeId =
  "ed_8888888888888888888888888888888888888888888888888888888888888888";
const graphViewId = "nfgv_99999999999999999999999999999999";
const projectionResultId =
  "gpres_0000000000000000000000000000000000000000000000000000000000000000";
const diagnosticId =
  "nfd_3333333333333333333333333333333333333333333333333333333333333333";
const mappingFingerprint =
  "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb";
const graphDigest =
  "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";
const incidentResourceId = "11111111-1111-4111-8111-111111111111";
const importSessionId = "22222222-2222-4222-8222-222222222222";
const importUnitId = "33333333-3333-4333-8333-333333333333";
const importActorId = "44444444-4444-4444-8444-444444444444";
const uploadImportJobId = "55555555-5555-4555-8555-555555555555";
const applyImportJobId = "66666666-6666-4666-8666-666666666666";
const sourceDigest =
  "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc";
const sourceRowDigest =
  "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd";

/**
 * Opens the Graph view's query controls. They are closed to one row until
 * their command opens them (Design §13.1), and an applied query closes them.
 */
const openGraphQueryControls = () =>
  fireEvent.click(screen.getByRole("button", { name: "Query controls" }));

describe("NetworkAnalysisWorkspace", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("Verify production Network Flow grids, read-only behavior, stable references, virtualization, and adapter boundaries compose through semantic identities.", async () => {
    const decodedGraph = networkFlowDecoders.graphQueryResult.decode(
      graphResource(),
    );
    if (!decodedGraph.ok) {
      throw new Error(JSON.stringify(decodedGraph.error));
    }
    const decodedSourceProfiles = networkFlowDecoders.sourceProfileList.decode(
      sourceProfileListResource(),
    );
    if (!decodedSourceProfiles.ok) {
      throw new Error(JSON.stringify(decodedSourceProfiles.error));
    }
    expect(
      networkFlowDecoders.sourceProfileList.decode({
        ...sourceProfileListResource(),
        schema_id: "cartulary.network_flow.source_profile_list.v1",
      }).ok,
    ).toBe(false);
    let releaseContributors = () => {};
    const contributorResponseGate = new Promise<void>((resolve) => {
      releaseContributors = resolve;
    });
    const fetchSpy = installNetworkFlowFetchMock({
      contributorNextCursor: "contributor-cursor-2",
      contributorResponseGate,
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    // The table's tab and the source line name it. The rows panel has no
    // header row of its own.
    expect(await screen.findAllByText("flows.csv")).toHaveLength(2);
    expect(await screen.findByText("192.0.2.10")).toBeTruthy();
    // One row holds the workspace's name, its tables and the commands on
    // the active table; the views' row holds the table's import facts.
    const header = screen.getByTestId(
      networkAnalysisTestId("workspace-header"),
    );
    const parts = (of: Element | undefined) =>
      Array.from(of?.children ?? []).map(
        (part) => part.getAttribute("role") ?? part.tagName.toLowerCase(),
      );
    // The name and the tables are one part, so the commands are what gives
    // way to the tabs.
    expect(parts(header)).toEqual(["div", "div"]);
    expect(parts(header.children[0])).toEqual(["h2", "tablist"]);
    expect(
      within(header).getByRole("tablist", { name: "Network Flow tables" }),
    ).toBe(header.children[0]?.children[1]);
    expect(
      within(header).getByRole("button", { name: "Refresh tables" }),
    ).toBeTruthy();
    expect(
      screen.getByTestId(networkAnalysisTestId("diagnostics-summary"))
        .parentElement,
    ).toBe(
      screen.getByRole("tablist", { name: "Network Analysis views" })
        .parentElement,
    );
    expect(screen.getByTestId(networkAnalysisTestId("filters"))).toBeTruthy();
    expect(
      screen.getByTestId(networkAnalysisTestId("accepted-grid")),
    ).toBeTruthy();
    fireEvent.click(screen.getByText("Columns"));
    fireEvent.click(screen.getByLabelText("Exporter"));
    expect(
      screen.getByRole("columnheader", { name: /Exporter/u }),
    ).toBeTruthy();
    fireEvent.click(screen.getByTestId(networkAnalysisTestId("layout-reset")));
    expect(
      screen.queryByRole("columnheader", { name: /Exporter/u }),
    ).toBeNull();
    fireEvent.click(
      screen.getByRole("gridcell", { name: /Endpoint A IP: 192\.0\.2\.10/u }),
    );
    const inspector = await screen.findByTestId(
      networkAnalysisTestId("inspector"),
    );
    expect(inspector).toBeTruthy();
    await waitFor(() => {
      const currentRowLinkButton = screen.getByRole("button", {
        name: /Link \d+ selected row|Select one IP cell/u,
      });
      expect(currentRowLinkButton.textContent).toContain("Link 1 selected row");
    });
    fireEvent.click(
      screen.getByRole("button", { name: "Link 1 selected row" }),
    );
    await waitFor(() =>
      expect(document.activeElement).toBe(
        within(screen.getByRole("region", { name: "Recovery navigation" }))
          .getAllByRole("heading", { level: 2 })
          .find((heading) => heading.tabIndex === -1),
      ),
    );
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("indicator-link-confirmation")),
      { target: { value: "192.0.2.10 " } },
    );
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("indicator-link-submit")),
    );
    expect(
      screen
        .getByTestId(networkAnalysisTestId("indicator-link-confirmation"))
        .getAttribute("aria-invalid"),
    ).toBe("true");
    expect(indicatorLinkRequestBodies(fetchSpy)).toHaveLength(0);
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("indicator-link-confirmation")),
      { target: { value: "192.0.2.10" } },
    );
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("indicator-link-submit")),
    );
    await waitFor(() => {
      expect(indicatorLinkRequestBodies(fetchSpy)).toHaveLength(1);
    });
    expect(indicatorLinkRequestBodies(fetchSpy)[0]).toMatchObject({
      selector: {
        kind: "row_field_value",
        network_flow_table_id: tableId,
        network_flow_row_id: rowId,
        field_key: "network_flow.endpoint_a_ip",
      },
      confirm_exact_value: "192.0.2.10",
    });

    fireEvent.click(await screen.findByRole("button", { name: "Done" }));

    const initialRowsCall = fetchSpy.mock.calls.find(([input]) =>
      requestURL(input).endsWith(
        `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables/${tableId}/query`,
      ),
    );
    expect(JSON.parse(String(initialRowsCall?.[1]?.body))).toEqual({
      schema_id: "cartulary.network_flow.table_query_request.v3",
    });

    fireEvent.change(screen.getByLabelText("Endpoint IP operator"), {
      target: { value: "cidr_contains" },
    });
    fireEvent.change(screen.getByLabelText("Endpoint IP value"), {
      target: { value: "192.0.2.0/24" },
    });
    fireEvent.change(screen.getByLabelText("Flow overlap starts at"), {
      target: { value: "2026-07-10T00:00:00Z" },
    });
    fireEvent.change(screen.getByLabelText("Flow overlap ends before"), {
      target: { value: "2026-07-11T00:00:00Z" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));

    await waitFor(() => {
      const rowQueries = fetchSpy.mock.calls.filter(([input]) =>
        requestURL(input).endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables/${tableId}/query`,
        ),
      );
      expect(rowQueries.length).toBeGreaterThanOrEqual(2);
      expect(JSON.parse(String(rowQueries.at(-1)?.[1]?.body))).toEqual({
        schema_id: "cartulary.network_flow.table_query_request.v3",
        filters: [
          {
            field_key: "network_flow.endpoint_ip",
            op: "cidr_contains",
            value: "192.0.2.0/24",
          },
          {
            field_key: "network_flow.flow_end_utc",
            op: "range",
            value: { gte: "2026-07-10T00:00:00Z", lt: null },
          },
          {
            field_key: "network_flow.flow_start_utc",
            op: "range",
            value: { gte: null, lt: "2026-07-11T00:00:00Z" },
          },
        ],
      });
    });

    fireEvent.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));

    expect(
      await screen.findByTestId(networkAnalysisEdgeTestId(edgeId)),
    ).toBeTruthy();
    expect(
      screen.queryByTestId(networkAnalysisTestId("contributor-drawer")),
    ).toBeNull();
    expect(
      fetchSpy.mock.calls.some(([input]) =>
        requestURL(input).endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/contributors/query",
        ),
      ),
    ).toBe(false);

    const graphCall = fetchSpy.mock.calls.find(([input]) =>
      requestURL(input).endsWith(
        "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/query",
      ),
    );
    expect(JSON.parse(String(graphCall?.[1]?.body))).toEqual({
      schema_id: "cartulary.network_flow.graph_query_request.v3",
      table_scope: { mode: "active_table", active_table_id: tableId },
      filters: [
        {
          field_key: "network_flow.endpoint_ip",
          op: "cidr_contains",
          value: "192.0.2.0/24",
        },
      ],
      time_range: {
        start_utc: "2026-07-10T00:00:00Z",
        end_utc: "2026-07-11T00:00:00Z",
      },
      aggregation: {
        mode: "default_flow_edge_v1",
        include_example_row_refs: false,
      },
    });

    openGraphQueryControls();
    fireEvent.click(screen.getByLabelText("Selected tables"));
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));
    await waitFor(() => {
      expect(graphRequestBodies(fetchSpy).at(-1)?.table_scope).toEqual({
        mode: "selected_tables",
        selected_table_ids: [tableId],
      });
    });
    openGraphQueryControls();
    fireEvent.click(screen.getByLabelText("All active tables"));
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));
    await waitFor(() => {
      expect(graphRequestBodies(fetchSpy).at(-1)?.table_scope).toEqual({
        mode: "all_active_tables",
      });
    });
    openGraphQueryControls();
    fireEvent.click(screen.getByLabelText("Active table"));
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));
    await screen.findByTestId(networkAnalysisEdgeTestId(edgeId));

    const selectEdgeButton = screen.getByRole("button", {
      name: /^Select edge/u,
    });
    fireEvent.click(selectEdgeButton);
    expect(
      await screen.findByTestId(networkAnalysisTestId("contributor-drawer")),
    ).toBeTruthy();
    expect(
      await screen.findByTestId(networkAnalysisTestId("contributor-grid")),
    ).toBeTruthy();

    const contributorCall = fetchSpy.mock.calls.find(([input]) =>
      requestURL(input).endsWith(
        "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/contributors/query",
      ),
    );
    expect(JSON.parse(String(contributorCall?.[1]?.body))).toEqual({
      schema_id: "cartulary.network_flow.graph_contributor_query_request.v3",
      graph_query: graphSemanticQueryResource(),
      graph_query_digest: graphDigest,
      selector: graphDefaultEdgeSelectorResource(),
      limit: 500,
    });
    // Until a page is displayed the result has no other page, so no paging
    // command is drawn (Design §12.8).
    const pages = within(
      screen.getByTestId(networkAnalysisTestId("contributor-drawer")),
    );
    expect(pages.queryByRole("button", { name: "Next" })).toBeNull();
    releaseContributors();
    const nextPage = await pages.findByRole("button", { name: "Next" });
    expect(pages.getByText("Page 1")).toBeTruthy();
    expect(nextPage.getAttribute("aria-disabled")).toBeNull();
    fireEvent.click(nextPage);
    await waitFor(() => {
      expect(contributorRequestBodies(fetchSpy).at(-1)).toEqual({
        schema_id:
          "cartulary.network_flow.graph_contributor_query_continuation.v2",
        cursor_token: "contributor-cursor-2",
      });
    });
    const previousPage = pages.getByRole("button", { name: "Previous" });
    await waitFor(() => {
      expect(pages.getByText("Page 2")).toBeTruthy();
      expect(previousPage.getAttribute("aria-disabled")).toBeNull();
    });
    fireEvent.click(previousPage);
    await waitFor(() => {
      expect(contributorRequestBodies(fetchSpy).at(-1)).toEqual({
        schema_id: "cartulary.network_flow.graph_contributor_query_request.v3",
        graph_query: graphSemanticQueryResource(),
        graph_query_digest: graphDigest,
        selector: graphDefaultEdgeSelectorResource(),
        limit: 500,
      });
    });

    await waitFor(() => {
      expect(pages.getByText("Page 1")).toBeTruthy();
    });
    fireEvent.click(screen.getByRole("button", { name: /link endpoint A/i }));
    expect(
      screen.getByTestId(networkAnalysisTestId("indicator-link-dialog")),
    ).toBeTruthy();
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("indicator-link-confirmation")),
      { target: { value: "192.0.2.10" } },
    );
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("indicator-link-submit")),
    );

    await waitFor(() => {
      expect(
        fetchSpy.mock.calls.some(([input, init]) => {
          const url = requestURL(input);
          return (
            url.endsWith(
              "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/indicator-links",
            ) &&
            init?.method === "POST" &&
            (
              JSON.parse(String(init.body)) as {
                selector: { kind: string };
              }
            ).selector.kind === "graph_edge"
          );
        }),
      ).toBe(true);
    });

    const linkCall = fetchSpy.mock.calls.find(
      ([input, init]) =>
        requestURL(input).endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/indicator-links",
        ) &&
        (JSON.parse(String(init?.body)) as { selector: { kind: string } })
          .selector.kind === "graph_edge",
    );
    expect(JSON.parse(String(linkCall?.[1]?.body))).toMatchObject({
      selector: {
        kind: "graph_edge",
        edge_id: edgeId,
        field_key: "network_flow.endpoint_a_ip",
        graph_query_digest: graphDigest,
      },
      target: {
        mode: "create_indicator",
        indicator_type: "ipv4_addr",
      },
      confirm_exact_value: "192.0.2.10",
    });

    fireEvent.click(await screen.findByRole("button", { name: "Done" }));
    expect(
      screen.queryByTestId(networkAnalysisTestId("contributor-close")),
    ).toBeNull();
    fireEvent.click(selectEdgeButton);
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("contributor-close")),
    );
    await waitFor(() => expect(document.activeElement).toBe(selectEdgeButton));
    fireEvent.click(
      screen.getAllByRole("button", { name: /^Select vertex/u })[0] as Element,
    );
    expect(
      await screen.findByTestId(networkAnalysisTestId("contributor-drawer")),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Link vertex" }));
    fireEvent.click(screen.getByLabelText("Existing indicator"));
    await screen.findByRole("option", { name: /192\.0\.2\.10 · 44444444/u });
    fireEvent.change(
      screen.getByLabelText("Compatible indicators on this page"),
      { target: { value: "44444444-4444-4444-8444-444444444444" } },
    );
    expect(
      (
        screen.getByTestId(
          networkAnalysisTestId("indicator-link-existing-id"),
        ) as HTMLInputElement
      ).value,
    ).toBe("44444444-4444-4444-8444-444444444444");
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("indicator-link-confirmation")),
      { target: { value: "192.0.2.10" } },
    );
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("indicator-link-submit")),
    );

    await waitFor(() => {
      expect(indicatorLinkRequestBodies(fetchSpy)).toHaveLength(3);
    });
    expect(indicatorLinkRequestBodies(fetchSpy).at(-1)).toMatchObject({
      selector: {
        kind: "graph_vertex",
        graph_query_digest: graphDigest,
        vertex_id: srcEndpointId,
      },
      target: {
        mode: "existing_indicator",
        indicator_id: "44444444-4444-4444-8444-444444444444",
      },
      confirm_exact_value: "192.0.2.10",
    });
  });

  it("keeps the import entry role-gated", async () => {
    installNetworkFlowFetchMock({ tables: [] });

    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="viewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await screen.findByText("No active Network Flow tables.");
    expect(
      screen.queryByTestId(networkAnalysisTestId("import-trigger")),
    ).toBeNull();
  });

  it("enforces the viewer, editor, reviewer, and admin command matrix", async () => {
    const expectations = [
      {
        role: "viewer" as const,
        canLink: false,
        canImport: false,
        canRename: false,
        canDelete: false,
      },
      {
        role: "editor" as const,
        canLink: true,
        canImport: true,
        canRename: true,
        canDelete: false,
      },
      {
        role: "reviewer" as const,
        canLink: false,
        canImport: true,
        canRename: false,
        canDelete: true,
      },
      {
        role: "admin" as const,
        canLink: true,
        canImport: true,
        canRename: true,
        canDelete: true,
      },
    ];

    for (const expectation of expectations) {
      const fetchSpy = installNetworkFlowFetchMock();
      const rendered = render(
        <NetworkAnalysisWorkspace
          currentIncidentRole={expectation.role}
          incidentId="11111111-1111-4111-8111-111111111111"
        />,
      );
      await screen.findByTestId(networkAnalysisTestId("accepted-grid"));
      expect(
        screen.queryByTestId(networkAnalysisTestId("import-trigger")) !== null,
      ).toBe(expectation.canImport);
      expect(
        screen.queryByRole("button", {
          name: "Select one IP cell or same-value IP range",
        }) !== null,
      ).toBe(expectation.canLink);
      expect(
        screen.queryByTestId(networkAnalysisTestId("rename-trigger")) !== null,
      ).toBe(expectation.canRename);
      expect(
        screen.queryByTestId(networkAnalysisTestId("delete-trigger")) !== null,
      ).toBe(expectation.canDelete);

      fireEvent.paste(
        screen.getByTestId(networkAnalysisTestId("accepted-grid")),
        { clipboardData: { getData: () => "replacement" } },
      );
      expect(
        fetchSpy.mock.calls.some(
          ([, init]) => init?.method === "PATCH" || init?.method === "DELETE",
        ),
      ).toBe(false);
      rendered.unmount();
    }
  });

  it("withdraws mutation dispatch and retains a copyable draft when the role is downgraded", async () => {
    installNetworkFlowFetchMock();
    const rendered = render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await screen.findByTestId(networkAnalysisTestId("accepted-grid"));
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("rename-trigger")),
    );
    expect(
      screen.getByTestId(networkAnalysisTestId("rename-dialog")),
    ).toBeTruthy();

    rendered.rerender(
      <NetworkAnalysisWorkspace
        currentIncidentRole="viewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await waitFor(() => {
      expect(
        screen.getByTestId(networkAnalysisTestId("rename-submit")),
      ).toHaveProperty("disabled", true);
      expect(
        screen.getByTestId(networkAnalysisTestId("rename-input")),
      ).toHaveProperty("readOnly", true);
    });
    expect(
      screen.queryByTestId(networkAnalysisTestId("rename-trigger")),
    ).toBeNull();
    expect(
      screen.queryByTestId(networkAnalysisTestId("delete-trigger")),
    ).toBeNull();
    expect(
      screen.getByTestId(networkAnalysisTestId("accepted-grid")),
    ).toBeTruthy();
  });

  it("keeps an open link draft current when the workbook passes a new denial callback", async () => {
    installNetworkFlowFetchMock();
    const props = {
      currentIncidentRole: "editor",
      incidentId: "11111111-1111-4111-8111-111111111111",
    } as const;
    // The shell binds each render's denial report to that render's revision,
    // so every render passes a new callback.
    const rendered = render(
      <NetworkAnalysisWorkspace {...props} onAuthorizationDenied={() => {}} />,
    );
    await screen.findByText("192.0.2.10");
    fireEvent.click(
      screen.getByRole("gridcell", { name: /Endpoint A IP: 192\.0\.2\.10/u }),
    );
    fireEvent.click(
      await screen.findByRole("button", { name: "Link 1 selected row" }),
    );
    const confirmation = screen.getByTestId(
      networkAnalysisTestId("indicator-link-confirmation"),
    );
    expect(confirmation).toHaveProperty("readOnly", false);

    rendered.rerender(
      <NetworkAnalysisWorkspace {...props} onAuthorizationDenied={() => {}} />,
    );
    await act(async () => {});

    expect(confirmation).toHaveProperty("readOnly", false);
    expect(screen.queryByText(/source selection or query changed/u)).toBeNull();

    // Close sets the draft aside: the dialog leaves and Recovery still holds the draft.
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("indicator-link-cancel")),
    );
    await waitFor(() =>
      expect(
        screen.queryByTestId(networkAnalysisTestId("indicator-link-dialog")),
      ).toBeNull(),
    );
    expect(screen.getByRole("button", { name: "Recovery (1)" })).toBeTruthy();
  });

  it("conceals table commands during an access check and returns the draft for review when access is confirmed", async () => {
    const fetchSpy = installNetworkFlowFetchMock();
    const props = {
      currentIncidentRole: "editor",
      incidentId: "11111111-1111-4111-8111-111111111111",
    } as const;
    const rendered = render(<NetworkAnalysisWorkspace {...props} />);
    await screen.findByTestId(networkAnalysisTestId("accepted-grid"));
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("rename-trigger")),
    );
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("rename-input")),
      { target: { value: "Checked flows" } },
    );

    rendered.rerender(<NetworkAnalysisWorkspace {...props} suspended />);

    await waitFor(() => {
      expect(
        screen.queryByTestId(networkAnalysisTestId("rename-dialog")),
      ).toBeNull();
    });
    expect(
      screen.queryByTestId(networkAnalysisTestId("rename-trigger")),
    ).toBeNull();
    expect(
      screen.queryByTestId(networkAnalysisTestId("delete-trigger")),
    ).toBeNull();
    expect(
      screen.getByRole("button", { name: /^Recovery \(/u }).textContent,
    ).toBe("Recovery (0)");

    rendered.rerender(<NetworkAnalysisWorkspace {...props} />);
    await screen.findByTestId(networkAnalysisTestId("rename-trigger"));
    fireEvent.click(screen.getByRole("button", { name: "Recovery (1)" }));
    const recovery = screen.getByRole("region", {
      name: "Recovery navigation",
    });
    expect(recovery.textContent).toContain("Review table change");
    fireEvent.click(
      within(recovery).getByRole("button", { name: /^Rename table · / }),
    );

    const input = await screen.findByTestId(
      networkAnalysisTestId("rename-input"),
    );
    expect(input).toHaveProperty("value", "Checked flows");
    expect(
      screen.getByTestId(networkAnalysisTestId("rename-submit")),
    ).toHaveProperty("disabled", true);
    screen.getByText(/Access changed\. Review the current table/);
    const reviewed = screen.getByText(/^Current table: /u);
    expect(reviewed.dataset.tableVersion).toBe("1");
    expect(reviewed.textContent).not.toMatch(/version/u);
    // The notice is about the table, not the typed name: no mark on the field.
    expect(input.hasAttribute("aria-invalid")).toBe(false);
    expect(
      fetchSpy.mock.calls.some(
        ([input, init]) =>
          requestURL(input).endsWith(`/network-flow/tables/${tableId}`) &&
          init?.method === "PATCH",
      ),
    ).toBe(false);
  });

  it("renames by stable table identity and soft-deletes only after exact confirmation", async () => {
    const fetchSpy = installNetworkFlowFetchMock();
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await screen.findByTestId(networkAnalysisTestId("accepted-grid"));

    // Cancel leaves either dialog with nothing written.
    for (const [trigger, cancel, dialog] of [
      ["rename-trigger", "rename-cancel", "rename-dialog"],
      ["delete-trigger", "delete-cancel", "delete-dialog"],
    ] as const) {
      fireEvent.click(screen.getByTestId(networkAnalysisTestId(trigger)));
      const button = screen.getByTestId(networkAnalysisTestId(cancel));
      expect(button.textContent).toBe("Cancel");
      fireEvent.click(button);
      await waitFor(() =>
        expect(screen.queryByTestId(networkAnalysisTestId(dialog))).toBeNull(),
      );
    }
    expect(
      fetchSpy.mock.calls.some(
        ([, init]) => init?.method === "PATCH" || init?.method === "DELETE",
      ),
    ).toBe(false);

    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("rename-trigger")),
    );
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("rename-input")),
      {
        target: { value: "Renamed flows" },
      },
    );
    fireEvent.click(screen.getByTestId(networkAnalysisTestId("rename-submit")));
    await screen.findAllByText("Renamed flows");

    const renameCall = fetchSpy.mock.calls.find(
      ([input, init]) =>
        requestURL(input).endsWith(`/network-flow/tables/${tableId}`) &&
        init?.method === "PATCH",
    );
    expect(JSON.parse(String(renameCall?.[1]?.body))).toMatchObject({
      base_table_version: 1,
      display_name: "Renamed flows",
    });

    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("delete-trigger")),
    );
    const confirm = screen.getByTestId(
      networkAnalysisTestId("delete-confirm"),
    ) as HTMLButtonElement;
    expect(confirm.disabled).toBe(true);
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("delete-confirmation")),
      { target: { value: "Renamed flows" } },
    );
    expect(confirm.disabled).toBe(false);
    fireEvent.click(confirm);

    await waitFor(() => {
      expect(
        screen.queryByTestId(networkAnalysisTableTabTestId(tableId)),
      ).toBeNull();
      expect(
        screen.queryByTestId(networkAnalysisTestId("accepted-grid")),
      ).toBeNull();
    });
    const deleteCall = fetchSpy.mock.calls.find(
      ([input, init]) =>
        requestURL(input).endsWith(`/network-flow/tables/${tableId}`) &&
        init?.method === "DELETE",
    );
    expect(JSON.parse(String(deleteCall?.[1]?.body))).toMatchObject({
      base_table_version: 2,
    });
  });

  it("refreshes table metadata after a rename version conflict before retry", async () => {
    const fetchSpy = installNetworkFlowFetchMock({ renameConflictOnce: true });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await screen.findByTestId(networkAnalysisTestId("accepted-grid"));
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("rename-trigger")),
    );
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("rename-input")),
      {
        target: { value: "Analyst flows" },
      },
    );
    fireEvent.click(screen.getByTestId(networkAnalysisTestId("rename-submit")));

    await screen.findAllByText("server-flows.csv");
    expect(
      screen.getByTestId(networkAnalysisTestId("rename-submit")),
    ).toHaveProperty("disabled", true);
    fireEvent.click(
      screen.getByRole("button", { name: "Review current table" }),
    );
    fireEvent.click(screen.getByTestId(networkAnalysisTestId("rename-submit")));
    await screen.findAllByText("Analyst flows");

    const renameBodies = fetchSpy.mock.calls
      .filter(
        ([input, init]) =>
          requestURL(input).endsWith(`/network-flow/tables/${tableId}`) &&
          init?.method === "PATCH",
      )
      .map(
        ([, init]) => JSON.parse(String(init?.body)) as Record<string, unknown>,
      );
    expect(renameBodies).toHaveLength(2);
    expect(renameBodies.map((body) => body.base_table_version)).toEqual([1, 2]);
  });

  it("clears protected data immediately when authorization is lost", async () => {
    const onAuthorizationDenied = vi.fn();
    installNetworkFlowFetchMock({ rowFailureAfter: 1 });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="viewer"
        incidentId="11111111-1111-4111-8111-111111111111"
        onAuthorizationDenied={onAuthorizationDenied}
      />,
    );
    await screen.findByText("192.0.2.10");
    fireEvent.change(screen.getByLabelText("Endpoint IP value"), {
      target: { value: "192.0.2.10" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));

    await screen.findByRole("region", {
      name: "Network Analysis permission state",
    });
    expect(screen.queryByText("192.0.2.10")).toBeNull();
    expect(
      screen.queryByTestId(networkAnalysisTestId("accepted-grid")),
    ).toBeNull();
    expect(onAuthorizationDenied).toHaveBeenCalledTimes(1);
  });

  it("clears table-scoped state when the active table becomes inactive", async () => {
    installNetworkFlowFetchMock({
      removeTablesOnRowFailure: true,
      rowFailureAfter: 1,
      rowFailureCode: "network_flow_table_not_active",
      rowFailureReason: "soft_deleted",
      rowFailureStatus: 409,
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="reviewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await screen.findByText("192.0.2.10");
    fireEvent.change(screen.getByLabelText("Endpoint IP value"), {
      target: { value: "192.0.2.10" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Apply query" }));

    await screen.findByRole("region", {
      name: "Network Analysis lifecycle state",
    });
    expect(screen.queryByText("192.0.2.10")).toBeNull();
    expect(screen.queryByTestId(networkAnalysisTestId("inspector"))).toBeNull();
  });

  it("renders rejected diagnostics through the semantic grid and applies owner filters", async () => {
    const fetchSpy = installNetworkFlowFetchMock();
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="reviewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await screen.findAllByText("flows.csv");
    fireEvent.click(screen.getByTestId(networkAnalysisTestId("mode-rejected")));

    expect(
      await screen.findByTestId(networkAnalysisTestId("rejected-grid")),
    ).toBeTruthy();
    expect(
      await screen.findByText("The value is not a valid IP address."),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Add error code" }));
    fireEvent.change(screen.getByLabelText("Error code 1"), {
      target: { value: "network_flow_invalid_ip" },
    });
    fireEvent.click(
      screen.getByRole("button", { name: "Apply diagnostics query" }),
    );

    await waitFor(() => {
      const matching = fetchSpy.mock.calls.filter(([input]) =>
        requestURL(input).endsWith("/rejected-rows/query"),
      );
      expect(matching.length).toBeGreaterThanOrEqual(2);
      expect(JSON.parse(String(matching.at(-1)?.[1]?.body))).toEqual({
        schema_id: "cartulary.network_flow.rejected_rows_query_request.v2",
        error_codes: ["network_flow_invalid_ip"],
      });
    });

    // Clear empties the form and reads the diagnostics again without a filter.
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("rejected-query-clear")),
    );
    expect(screen.queryByLabelText("Error code 1")).toBeNull();
    await waitFor(() => {
      const matching = fetchSpy.mock.calls.filter(([input]) =>
        requestURL(input).endsWith("/rejected-rows/query"),
      );
      expect(matching.length).toBeGreaterThanOrEqual(3);
      expect(JSON.parse(String(matching.at(-1)?.[1]?.body))).toEqual({
        schema_id: "cartulary.network_flow.rejected_rows_query_request.v2",
      });
    });
  });

  it("previews an ordinal-aware mapping and selects the returned table resource", async () => {
    const returnedTableId = "nft_22222222222222222222222222222222";
    const fetchSpy = installImportFlowFetchMock(returnedTableId);

    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId={incidentResourceId}
      />,
    );

    await screen.findAllByText("flows.csv");
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("import-input")),
      {
        target: {
          files: [
            new File(["header\nvalue\n"], "new-flows.csv", {
              type: "text/csv",
            }),
          ],
        },
      },
    );

    const mapping = await screen.findByTestId(
      networkAnalysisTestId("mapping-dialog"),
    );
    // The job's identifier is an attribute of its line, not text.
    const job = mapping.querySelector<HTMLElement>("[data-job-id]");
    const jobId = job?.dataset.jobId;
    expect(jobId).toMatch(/^[0-9a-f-]{36}$/u);
    expect(job?.textContent).toContain("1 of 1 steps.");
    expect(mapping.textContent).not.toContain(jobId);
    await waitFor(() =>
      expect(document.activeElement).toBe(
        within(screen.getByRole("region", { name: "Recovery navigation" }))
          .getAllByRole("heading", { level: 2 })
          .find((heading) => heading.tabIndex === -1),
      ),
    );
    // The timezone belongs to RFC 3339 text alone, and both choices reach the preview.
    const timestampMode = screen.getByTestId(
      networkAnalysisTestId("mapping-timestamp-mode"),
    );
    fireEvent.change(
      screen.getByTestId(networkAnalysisTestId("mapping-timezone")),
      { target: { value: "Europe/Berlin" } },
    );
    fireEvent.change(timestampMode, { target: { value: "epoch_seconds" } });
    expect(
      screen.queryByTestId(networkAnalysisTestId("mapping-timezone")),
    ).toBeNull();
    fireEvent.change(timestampMode, { target: { value: "rfc3339" } });
    expect(
      screen.getByTestId(networkAnalysisTestId("mapping-timezone")),
    ).toHaveProperty("value", "Europe/Berlin");
    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("mapping-preview")),
    );
    expect(
      (
        await screen.findByTestId(
          networkAnalysisTestId("mapping-preview-summary"),
        )
      ).textContent,
    ).toContain("1 accepted");
    fireEvent.click(screen.getByTestId(networkAnalysisTestId("mapping-apply")));

    await waitFor(() => {
      expect(
        screen
          .getByTestId(networkAnalysisTableTabTestId(returnedTableId))
          .getAttribute("aria-selected"),
      ).toBe("true");
    });
    expect(
      fetchSpy.mock.calls.some(([input]) =>
        requestURL(input).endsWith("/source-inspection"),
      ),
    ).toBe(true);
    expect(
      fetchSpy.mock.calls.some(([input]) =>
        requestURL(input).endsWith(`/${importUnitId}/preview`),
      ),
    ).toBe(false);
    const previewCall = fetchSpy.mock.calls.find(([input]) =>
      requestURL(input).endsWith("/mapping-preview"),
    );
    expect(JSON.parse(String(previewCall?.[1]?.body))).toEqual({
      target_kind: "network_flow_table",
      extension_profile_id: "network_flow_activity",
      owner_mapping_schema_id: "cartulary.network_flow.mapping_candidate.v2",
      owner_mapping: expect.objectContaining({
        source_profile_id: "cisco_sna_netflow_csv_v2",
        timestamp_profile: expect.objectContaining({
          mode: "rfc3339",
          timezone: "Europe/Berlin",
        }),
      }),
    });
  });

  it("states a table removal once and keeps its message for other changes", () => {
    // The table controller's notice names a removed table. The owner of
    // table lifecycle events adds no sentence of its own to a removal.
    let emit: (change: NetworkFlowExtensionResourceChange) => void = () =>
      undefined;
    const messages: string[] = [];
    const cleared: string[] = [];
    function Probe() {
      useNetworkFlowCollaborationController({
        controller: {
          subscribeChanges: (listener) => {
            emit = listener;
            return () => undefined;
          },
        },
        activeTableId: tableId,
        clearResources: () => cleared.push("resources"),
        clearActiveTable: () => cleared.push("active table"),
        onMessage: (message) => messages.push(message),
        onProtectedStateLoss: () => undefined,
      });
      return null;
    }
    render(<Probe />);
    emit({
      resourceKind: "network_flow_table",
      resourceId: tableId,
      changeKind: "remove",
      reasonCode: "soft_deleted",
    });
    expect(cleared).toEqual(["active table"]);
    expect(messages).toEqual([]);
    emit({
      resourceKind: "network_flow_table",
      resourceId: tableId,
      changeKind: "invalidate",
      reasonCode: "rows_changed",
    });
    expect(messages).toEqual(["Network Analysis data changed."]);
  });

  it("supports keyboard table navigation and restores focus from lifecycle dialogs", async () => {
    const user = userEvent.setup();
    const secondTableId = "nft_22222222222222222222222222222222";
    installNetworkFlowFetchMock({
      tables: [
        tableResource(),
        {
          ...tableResource(),
          network_flow_table_id: secondTableId,
          display_name: "second-flows.csv",
          source_filename_display: "second-flows.csv",
          created_at: "2026-07-10T12:01:00Z",
        },
      ],
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    const firstTab = await screen.findByTestId(
      networkAnalysisTableTabTestId(tableId),
    );
    const secondTab = screen.getByTestId(
      networkAnalysisTableTabTestId(secondTableId),
    );
    firstTab.focus();
    await user.keyboard("{ArrowRight}");
    expect(document.activeElement).toBe(secondTab);
    expect(secondTab.getAttribute("aria-selected")).toBe("true");
    await user.keyboard("{Home}");
    expect(document.activeElement).toBe(firstTab);
    expect(firstTab.getAttribute("aria-selected")).toBe("true");

    // The three views are a tablist too: one tab is selected and names the
    // work area, one is the tab stop, and the arrows select as they move.
    const views = screen.getByRole("tablist", {
      name: "Network Analysis views",
    });
    const [rows, rejected, graph] = within(views).getAllByRole("tab");
    if (!rows || !rejected || !graph) throw new Error("three view tabs");
    expect(
      [rows, rejected, graph].map((tab) => [
        tab.textContent,
        tab.getAttribute("aria-selected"),
        tab.tabIndex,
        tab.hasAttribute("aria-pressed"),
      ]),
    ).toEqual([
      ["Rows", "true", 0, false],
      ["Rejected", "false", -1, false],
      ["Graph", "false", -1, false],
    ]);
    const workArea = screen.getByRole("tabpanel", { name: "Rows" });
    expect(rows.getAttribute("aria-controls")).toBe(workArea.id);
    rows.focus();
    await user.keyboard("{ArrowRight}");
    expect(document.activeElement).toBe(rejected);
    expect(rejected.getAttribute("aria-selected")).toBe("true");
    expect(rejected.tabIndex).toBe(0);
    expect(rows.tabIndex).toBe(-1);
    expect(screen.getByRole("tabpanel", { name: "Rejected" })).toBe(workArea);
    await user.keyboard("{ArrowLeft}");
    expect(document.activeElement).toBe(rows);
    expect(rows.getAttribute("aria-selected")).toBe("true");

    const renameTrigger = screen.getByTestId(
      networkAnalysisTestId("rename-trigger"),
    );
    renameTrigger.focus();
    await user.keyboard("{Enter}");
    await waitFor(() =>
      expect(document.activeElement).toBe(
        within(screen.getByRole("region", { name: "Recovery navigation" }))
          .getAllByRole("heading", { level: 2 })
          .find((heading) => heading.tabIndex === -1),
      ),
    );
    await user.keyboard("{Shift>}{Tab}{/Shift}");
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Return to workbook" }),
    );
    await user.keyboard("{Tab}");
    expect(document.activeElement).toBe(
      screen.getByTestId(networkAnalysisTestId("rename-input")),
    );
    await user.keyboard("{Escape}");
    await waitFor(() => expect(document.activeElement).toBe(renameTrigger));

    const deleteTrigger = screen.getByTestId(
      networkAnalysisTestId("delete-trigger"),
    );
    deleteTrigger.focus();
    await user.keyboard("{Enter}");
    await waitFor(() =>
      expect(document.activeElement).toBe(
        within(screen.getByRole("region", { name: "Recovery navigation" }))
          .getAllByRole("heading", { level: 2 })
          .find((heading) => heading.tabIndex === -1),
      ),
    );
    await user.keyboard("{Escape}");
    await waitFor(() => expect(document.activeElement).toBe(deleteTrigger));
  });

  it("completes the saved graph lifecycle with exact results, last-safe refresh, contributors, bounded rendering, and role-aware controls", async () => {
    const user = userEvent.setup();
    const fetchSpy = installNetworkFlowFetchMock({
      savedGraphs: [savedGraphResource()],
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    expect(await screen.findByText("Graph ready")).toBeTruthy();
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));
    const savedGraphPanel = screen.getByRole("region", {
      name: "Saved Network Flow graphs",
    });

    expect(await waitForSavedGraphTitle("Investigation graph")).toBeTruthy();
    expect(
      (
        await screen.findByTestId(networkAnalysisTestId("saved-graph-result"))
      ).getAttribute("data-projection-result-id"),
    ).toBe(projectionResultId);
    expect(
      screen.getAllByTestId(networkAnalysisSavedGraphVertexTestIdPattern()),
    ).toHaveLength(2);
    expect(
      screen.getAllByTestId(networkAnalysisSavedGraphEdgeTestIdPattern()),
    ).toHaveLength(1);

    await user.click(screen.getByRole("button", { name: "192.0.2.10" }));
    expect(
      await screen.findByRole("complementary", {
        name: "Saved graph contributors",
      }),
    ).toBeTruthy();
    expect(await screen.findByText(/Row 2/u)).toBeTruthy();
    const retainedVertex = screen.getByRole("button", { name: "192.0.2.10" });
    const resultReadCount = () =>
      fetchSpy.mock.calls.filter(([input]) =>
        requestURL(input).endsWith(`/graph-views/${graphViewId}/result`),
      ).length;
    const initialReads = resultReadCount();

    await user.click(
      within(savedGraphPanel).getByRole("button", { name: "Rename" }),
    );
    const renameInput = screen.getByRole("textbox", { name: "Display name" });
    await user.clear(renameInput);
    await user.type(renameInput, "Renamed investigation");
    await user.click(screen.getByRole("button", { name: "Rename graph" }));
    expect(await waitForSavedGraphTitle("Renamed investigation")).toBeTruthy();

    expect(screen.getByRole("button", { name: "192.0.2.10" })).toBe(
      retainedVertex,
    );
    expect(
      screen.getByRole("complementary", { name: "Saved graph contributors" })
        .textContent,
    ).toContain("Vertex 192.0.2.10");
    const listReadIndexes = () =>
      fetchSpy.mock.calls.flatMap(([input, init], index) =>
        (init?.method ?? "GET") === "GET" &&
        requestURL(input).endsWith("/network-flow/graph-views")
          ? [index]
          : [],
      );
    const listReadsBeforeReload = listReadIndexes().length;
    await user.click(
      within(savedGraphPanel).getByRole("button", { name: "Reload" }),
    );
    await waitFor(() =>
      expect(listReadIndexes()).toHaveLength(listReadsBeforeReload + 1),
    );
    const reloadIndex = listReadIndexes()[listReadsBeforeReload];
    await waitFor(() => {
      const reloaded =
        reloadIndex === undefined
          ? undefined
          : fetchSpy.mock.settledResults[reloadIndex];
      expect(reloaded?.type).toBe("fulfilled");
      expect(
        reloaded?.type === "fulfilled" ? reloaded.value.bodyUsed : false,
      ).toBe(true);
    });
    await act(async () => {});
    expect(resultReadCount()).toBe(initialReads);
    const closeContributors = screen.getByRole("button", { name: "Close" });
    closeContributors.focus();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(document.activeElement).toBe(retainedVertex));
    expect(
      screen.queryByRole("complementary", { name: "Saved graph contributors" }),
    ).toBeNull();

    await user.click(
      within(savedGraphPanel).getByRole("button", { name: "Refresh" }),
    );
    await user.click(screen.getByRole("button", { name: "Refresh graph" }));
    // A build over a shown result is said in the result's one line of state,
    // beside its name, and takes no row of its own above the result.
    const resultState = await screen.findByText(
      /\S Showing the last successful result while refresh continues\.$/u,
    );
    expect(resultState.getAttribute("aria-live")).toBe("polite");
    expect(resultState.classList.contains("network-flow-truncate")).toBe(true);
    expect(resultState.getAttribute("title")).toBe(resultState.textContent);
    // It holds no element: one inside the line would run past its cut.
    expect(resultState.childElementCount).toBe(0);
    expect(resultState.previousElementSibling).toBe(
      within(savedGraphPanel).getByTestId(
        networkAnalysisTestId("saved-graph-heading"),
      ),
    );
    expect(
      resultState
        .closest("header")
        ?.nextElementSibling?.getAttribute("data-testid"),
    ).toBe(networkAnalysisTestId("saved-graph-result"));
    expect(
      screen.getAllByTestId(networkAnalysisSavedGraphVertexTestIdPattern()),
    ).toHaveLength(2);

    await user.click(
      within(savedGraphPanel).getByRole("button", { name: "Retire" }),
    );
    await user.click(screen.getByRole("button", { name: "Retire graph" }));
    expect(await screen.findByText("No saved graphs yet.")).toBeTruthy();

    await user.click(
      screen.getByRole("button", { name: "Save current graph" }),
    );
    await user.type(
      screen.getByRole("textbox", { name: "Display name" }),
      "New saved graph",
    );
    await user.click(screen.getByRole("button", { name: "Save graph" }));
    expect(await waitForSavedGraphTitle("New saved graph")).toBeTruthy();
    expect(await screen.findByText("Waiting to build.")).toBeTruthy();

    const savedGraphCalls = fetchSpy.mock.calls.filter(([input]) =>
      requestURL(input).includes("/network-flow/graph-views"),
    );
    expect(savedGraphCalls.some(([, init]) => init?.method === "PATCH")).toBe(
      true,
    );
    expect(
      savedGraphCalls.some(
        ([input, init]) =>
          (init?.method ?? "GET") === "POST" &&
          requestURL(input).endsWith("/refresh"),
      ),
    ).toBe(true);
    expect(savedGraphCalls.some(([, init]) => init?.method === "DELETE")).toBe(
      true,
    );
  });

  it("validates temporal ranges, echoes canonical bucket selectors, and navigates empty buckets without mounting unrelated objects", async () => {
    const user = userEvent.setup();
    const fetchSpy = installNetworkFlowFetchMock();
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    openGraphQueryControls();
    await user.click(screen.getByLabelText("Time buckets"));
    // A refused query leaves the controls open on its fields.
    await user.click(screen.getByRole("button", { name: "Apply query" }));
    expect(
      screen.getByRole("alert", {
        name: "",
      }).textContent,
    ).toContain("require both UTC range bounds");

    await user.type(
      screen.getByLabelText("Flow starts at or after"),
      "2026-07-10T00:00:00Z",
    );
    await user.type(
      screen.getByLabelText("Flow starts before"),
      "2026-07-10T02:00:00Z",
    );
    await user.click(
      screen.getByTestId(networkAnalysisTestId("accepted-query-apply")),
    );

    expect(
      await screen.findByRole("navigation", {
        name: "Time bucket navigation",
      }),
    ).toBeTruthy();
    expect(screen.getByText("Bucket 1 of 2")).toBeTruthy();
    expect(
      screen.getByTestId(networkAnalysisEdgeTestId(temporalEdgeId)),
    ).toBeTruthy();
    expect(graphRequestBodies(fetchSpy).at(-1)).toMatchObject({
      schema_id: "cartulary.network_flow.graph_query_request.v3",
      aggregation: {
        mode: "time_bucket_v1",
        bucket_width_seconds: 3600,
        include_example_row_refs: false,
      },
      time_range: {
        start_utc: "2026-07-10T00:00:00Z",
        end_utc: "2026-07-10T02:00:00Z",
      },
    });

    await user.click(screen.getByRole("button", { name: /^Select edge/u }));
    await waitFor(() => {
      expect(contributorRequestBodies(fetchSpy).at(-1)).toMatchObject({
        schema_id: "cartulary.network_flow.graph_contributor_query_request.v3",
        selector: {
          kind: "time_bucket_edge",
          source_edge_id: temporalEdgeId,
          bucket_start_utc: "2026-07-10T00:00:00.000Z",
          bucket_end_utc: "2026-07-10T01:00:00.000Z",
        },
      });
    });
    await user.click(screen.getByRole("button", { name: "Next bucket" }));
    expect(screen.getByText("Bucket 2 of 2")).toBeTruthy();
    expect(screen.getByText(/0 vertices · 0 edges · 0 rows/u)).toBeTruthy();
    expect(
      screen.queryByTestId(networkAnalysisEdgeTestId(temporalEdgeId)),
    ).toBeNull();
    expect(
      screen.queryByTestId(networkAnalysisTestId("contributor-drawer")),
    ).toBeNull();
    expect(screen.getByRole("button", { name: "Next bucket" })).toBe(
      document.activeElement,
    );
    const requestsBeforeSubview = graphRequestBodies(fetchSpy).length;
    // The active table's import facts stand beside the views of its rows, and
    // not beside a graph, whose scope is its own. A saved graph has a query
    // of its own, so its band is the Graph view's tablist alone.
    const facts = () =>
      screen.queryByTestId(networkAnalysisTestId("diagnostics-summary"));
    expect(facts()).toBeNull();
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));
    expect(facts()).toBeNull();
    const surfaces = screen.getByRole("tablist", {
      name: "Graph workspace mode",
    });
    expect(surfaces.parentElement?.children).toHaveLength(1);
    await user.click(screen.getByRole("tab", { name: "Unsaved exploration" }));
    expect(screen.getByText("Bucket 2 of 2")).toBeTruthy();
    expect(graphRequestBodies(fetchSpy)).toHaveLength(requestsBeforeSubview);

    openGraphQueryControls();
    await user.selectOptions(screen.getByLabelText("Bucket width"), "300");
    await user.click(screen.getByRole("button", { name: "Apply query" }));
    await waitFor(() => {
      expect(graphRequestBodies(fetchSpy).at(-1)).toMatchObject({
        aggregation: {
          mode: "time_bucket_v1",
          bucket_width_seconds: 300,
          include_example_row_refs: false,
        },
      });
    });
  });

  it("enforces viewer, editor, reviewer, and administrator controls for saved graphs", async () => {
    const user = userEvent.setup();
    installNetworkFlowFetchMock({ savedGraphs: [savedGraphResource()] });
    const rendered = render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="viewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));
    const savedGraphPanel = screen.getByRole("region", {
      name: "Saved Network Flow graphs",
    });
    const savedControls = () => within(savedGraphPanel);

    await waitForSavedGraphTitle("Investigation graph");
    expect(
      savedControls().queryByRole("button", { name: "Save current graph" }),
    ).toBeNull();
    expect(
      savedControls().queryByRole("button", { name: "Rename" }),
    ).toBeNull();
    expect(
      savedControls().queryByRole("button", { name: "Refresh" }),
    ).toBeNull();
    expect(
      savedControls().queryByRole("button", { name: "Retire" }),
    ).toBeNull();

    rendered.rerender(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await waitForSavedGraphTitle("Investigation graph");
    expect(
      savedControls().getByRole("button", { name: "Save current graph" }),
    ).toBeTruthy();
    expect(
      savedControls().getByRole("button", { name: "Rename" }),
    ).toBeTruthy();
    expect(
      savedControls().getByRole("button", { name: "Refresh" }),
    ).toBeTruthy();
    expect(
      savedControls().queryByRole("button", { name: "Retire" }),
    ).toBeNull();

    rendered.rerender(
      <NetworkAnalysisWorkspace
        currentIncidentRole="reviewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await waitForSavedGraphTitle("Investigation graph");
    expect(
      savedControls().queryByRole("button", { name: "Save current graph" }),
    ).toBeNull();
    expect(
      savedControls().queryByRole("button", { name: "Rename" }),
    ).toBeNull();
    expect(
      savedControls().queryByRole("button", { name: "Refresh" }),
    ).toBeNull();
    expect(
      savedControls().getByRole("button", { name: "Retire" }),
    ).toBeTruthy();

    rendered.rerender(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );
    await waitForSavedGraphTitle("Investigation graph");
    expect(
      savedControls().getByRole("button", { name: "Save current graph" }),
    ).toBeTruthy();
    expect(
      savedControls().getByRole("button", { name: "Rename" }),
    ).toBeTruthy();
    expect(
      savedControls().getByRole("button", { name: "Refresh" }),
    ).toBeTruthy();
    expect(
      savedControls().getByRole("button", { name: "Retire" }),
    ).toBeTruthy();
  });

  it("recovers an acknowledged graph and paused job independently of the selected declaration", async () => {
    const user = userEvent.setup();
    const fetchSpy = installNetworkFlowFetchMock({
      savedGraphs: [savedGraphResource()],
    });
    const original = fetchSpy.getMockImplementation();
    if (!original) throw new Error("Missing fixture transport");
    let accepted = false;
    let failReads = true;
    fetchSpy.mockImplementation(async (input, init) => {
      const url = requestURL(input);
      if (
        accepted &&
        failReads &&
        (init?.method ?? "GET") === "GET" &&
        (url.includes("/graph-views") || url.includes("/api/v1/jobs/"))
      )
        throw new TypeError("Follow-up unavailable");
      const result = await original(input, init);
      if (url.endsWith("/graph-views") && init?.method === "POST")
        accepted = true;
      return result;
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId={incidentResourceId}
      />,
    );
    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    await screen.findByText("Graph ready");
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));
    await waitForSavedGraphTitle("Investigation graph");
    await user.click(
      screen.getByRole("button", { name: "Save current graph" }),
    );
    const dialog = screen.getByRole("dialog", { name: "Save current graph" });
    // The name is judged once it was typed in or submitted, not at open.
    const newName = within(dialog).getByRole("textbox", {
      name: "Display name",
    });
    expect(newName.hasAttribute("aria-invalid")).toBe(false);
    expect(dialog.textContent).not.toContain("Enter a nonempty name");
    await user.click(
      within(dialog).getByRole("button", { name: "Save graph" }),
    );
    expect(newName.getAttribute("aria-invalid")).toBe("true");
    expect(dialog.textContent).toContain("Enter a nonempty name");
    expect(document.activeElement).toBe(newName);
    expect(
      screen.queryByRole("region", { name: "Saved graph operation" }),
    ).toBeNull();
    fireEvent.change(newName, { target: { value: "Accepted target" } });
    expect(newName.hasAttribute("aria-invalid")).toBe(false);
    await user.click(
      within(dialog).getByRole("button", { name: "Save graph" }),
    );
    const recovery = await screen.findByRole("region", {
      name: "Saved graph operation",
    });
    expect(recovery.textContent).toContain("Accepted target");
    const resume = await within(recovery).findByRole("button", {
      name: "Resume updates",
    });
    expect(resume).toBeTruthy();
    expect(
      within(recovery).getByRole("button", { name: "Reload operation graph" }),
    ).toBeTruthy();
    const panel = screen.getByRole("region", {
      name: "Saved Network Flow graphs",
    });
    await user.click(within(panel).getByRole("button", { name: "Rename" }));
    await user.click(
      within(
        screen.getByRole("dialog", { name: "Rename saved graph" }),
      ).getByRole("button", { name: "Close" }),
    );
    const otherJob = screen.getByRole("region", {
      name: "Saved graph job recovery",
    });
    failReads = false;
    await user.click(
      within(otherJob).getByRole("button", { name: /^Resume updates for/ }),
    );
    await user.click(
      within(otherJob).getByRole("button", { name: /^Reload graph/ }),
    );
    await waitForSavedGraphTitle("Accepted target");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(
      fetchSpy.mock.calls.filter(
        ([input, init]) =>
          requestURL(input).endsWith("/graph-views") && init?.method === "POST",
      ),
    ).toHaveLength(1);
  });

  it("recovers saved graph drafts, conflicts, and uncertain writes locally with keyboard focus", async () => {
    const user = userEvent.setup();
    const fetchSpy = installNetworkFlowFetchMock({
      savedGraphs: [savedGraphResource()],
      savedGraphCreateUncertainOnce: true,
      savedGraphRenameConflictOnce: true,
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId={incidentResourceId}
      />,
    );
    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    await screen.findByText("Graph ready");
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));
    await waitForSavedGraphTitle("Investigation graph");
    const panel = screen.getByRole("region", {
      name: "Saved Network Flow graphs",
    });
    const rename = within(panel).getByRole("button", { name: "Rename" });
    rename.focus();
    await user.keyboard("{Enter}");
    let dialog = screen.getByRole("dialog", { name: "Rename saved graph" });
    let input = within(dialog).getByRole("textbox", { name: "Display name" });
    await waitFor(() => expect(document.activeElement).toBe(input));
    fireEvent.change(input, { target: { value: "é".repeat(33) } });
    expect(dialog.textContent).toContain("exceeds 64 bytes");
    expect(input.getAttribute("aria-invalid")).toBe("true");
    // The command stays available for a name that cannot be saved. Pressing
    // it sends nothing and returns to the field.
    const renameGraph = within(dialog).getByRole("button", {
      name: "Rename graph",
    });
    expect(renameGraph.hasAttribute("disabled")).toBe(false);
    await user.click(renameGraph);
    expect(document.activeElement).toBe(input);
    expect(within(dialog).queryByRole("alert")).toBeNull();
    fireEvent.change(input, { target: { value: "é".repeat(32) } });
    await user.keyboard("{Escape}");
    await waitFor(() => expect(document.activeElement).toBe(rename));
    expect(rename.tabIndex).toBe(0);
    await user.keyboard("{Enter}");
    dialog = screen.getByRole("dialog", { name: "Rename saved graph" });
    input = within(dialog).getByRole("textbox", { name: "Display name" });
    expect((input as HTMLInputElement).value).toBe("é".repeat(32));
    await user.click(
      within(dialog).getByRole("button", { name: "Rename graph" }),
    );
    expect((await within(dialog).findByRole("alert")).textContent).toContain(
      "graph changed",
    );
    expect((input as HTMLInputElement).value).toBe("é".repeat(32));
    await user.click(
      within(dialog).getByRole("button", { name: "Review current graph" }),
    );
    await waitFor(() =>
      expect(dialog.textContent).toContain("Changed remotely"),
    );
    expect(
      dialog
        .querySelector("[data-declaration-version]")
        ?.getAttribute("data-declaration-version"),
    ).toBe("2");
    await user.click(
      within(dialog).getByRole("button", { name: "Rename graph" }),
    );
    await waitForSavedGraphTitle("é".repeat(32));
    await user.click(
      within(panel).getByRole("button", { name: "Save current graph" }),
    );
    dialog = screen.getByRole("dialog", { name: "Save current graph" });
    fireEvent.change(
      within(dialog).getByRole("textbox", { name: "Display name" }),
      { target: { value: "Recovered graph" } },
    );
    await user.click(
      within(dialog).getByRole("button", { name: "Save graph" }),
    );
    await within(dialog).findByRole("button", { name: "Send again" });
    expect(
      (
        within(dialog).getByRole("textbox", {
          name: "Display name",
        }) as HTMLInputElement
      ).value,
    ).toBe("Recovered graph");
    await user.click(within(dialog).getByRole("button", { name: "Close" }));
    await user.click(
      within(panel).getByRole("button", {
        name: "Review saved graph operation",
      }),
    );
    dialog = screen.getByRole("dialog", { name: "Save current graph" });
    await user.click(
      within(dialog).getByRole("button", { name: "Send again" }),
    );
    await waitForSavedGraphTitle("Recovered graph");
    const creates = fetchSpy.mock.calls.filter(
      ([input, init]) =>
        requestURL(input).endsWith("/graph-views") && init?.method === "POST",
    );
    expect(creates).toHaveLength(2);
    expect(creates[0]?.[1]?.body).toBe(creates[1]?.[1]?.body);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("distinguishes initial saved declaration and result failures from empty and unmaterialized states", async () => {
    const user = userEvent.setup();
    installNetworkFlowFetchMock({
      savedGraphs: [savedGraphResource()],
      savedGraphListFailureOnce: true,
      savedGraphResultFailureOnce: true,
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="admin"
        incidentId={incidentResourceId}
      />,
    );
    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    await screen.findByText("Graph ready");
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));
    const panel = screen.getByRole("region", {
      name: "Saved Network Flow graphs",
    });
    await within(panel).findByText(
      "Saved graphs are unavailable. Reload to review current access.",
    );
    expect(within(panel).queryByText("No saved graphs yet.")).toBeNull();
    await user.click(within(panel).getByRole("button", { name: "Reload" }));
    await within(panel).findByText("The result could not be loaded.");
    expect(within(panel).queryByText("No result yet.")).toBeNull();
    await user.click(
      within(panel).getByRole("button", { name: "Retry result" }),
    );
    await within(panel).findByTestId(
      networkAnalysisTestId("saved-graph-result"),
    );
    expect(
      within(panel).queryByRole("button", { name: "Retry result" }),
    ).toBeNull();
  });

  it("bounds saved graph rendering to 500 vertices and 1000 edges with paged navigation", async () => {
    const user = userEvent.setup();
    installNetworkFlowFetchMock({
      savedGraphProjectionResult: sizedGraphProjectionResult(501, 1_001),
      savedGraphs: [savedGraphResource()],
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="viewer"
        incidentId="11111111-1111-4111-8111-111111111111"
      />,
    );

    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    await user.click(screen.getByRole("tab", { name: "Saved graphs" }));

    expect(
      await screen.findAllByTestId(
        networkAnalysisSavedGraphVertexTestIdPattern(),
      ),
    ).toHaveLength(500);
    expect(
      screen.getAllByTestId(networkAnalysisSavedGraphEdgeTestIdPattern()),
    ).toHaveLength(1_000);
    expect(
      screen.getByText(
        "Large results are paged: at most 500 vertices and 1000 edges are mounted at once.",
      ),
    ).toBeTruthy();
    await user.click(
      within(
        screen.getByRole("navigation", { name: "vertices navigation" }),
      ).getByRole("button", { name: "Next" }),
    );
    expect(
      screen.getAllByTestId(networkAnalysisSavedGraphVertexTestIdPattern()),
    ).toHaveLength(1);
    await user.click(
      within(
        screen.getByRole("navigation", { name: "edges navigation" }),
      ).getByRole("button", { name: "Next" }),
    );
    expect(
      screen.getAllByTestId(networkAnalysisSavedGraphEdgeTestIdPattern()),
    ).toHaveLength(1);
  });

  it("preserves off-page exploration selection and restores focus through Reveal and Close", async () => {
    const user = userEvent.setup();
    const requests = installNetworkFlowFetchMock({
      explorationProjection: sizedGraphProjectionResult(501, 1),
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId={incidentResourceId}
      />,
    );
    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    const graph = within(
      await screen.findByRole("region", { name: "Network Flow graph" }),
    );
    const vertices = await graph.findAllByTestId(
      networkAnalysisVertexTestIdPattern(),
    );
    expect(vertices).toHaveLength(500);
    expect(
      graph.getAllByTestId(networkAnalysisEdgeTestIdPattern()),
    ).toHaveLength(1);
    const first = within(vertices[0] as HTMLElement).getByRole("button", {
      name: /^Select vertex/u,
    });
    const firstName = first.getAttribute("aria-label");
    await user.click(first);
    await screen.findByTestId(networkAnalysisTestId("contributor-grid"));
    const drawer = () =>
      within(screen.getByTestId(networkAnalysisTestId("contributor-drawer")));
    const vertexNav = () =>
      graph.getByRole("navigation", { name: "vertices navigation" });
    await user.click(within(vertexNav()).getByRole("button", { name: "Next" }));
    expect(
      graph.getAllByTestId(networkAnalysisVertexTestIdPattern()),
    ).toHaveLength(1);
    expect(
      within(
        screen.getByTestId(networkAnalysisTestId("contributor-drawer")),
      ).getByText(/Selected object is off-page/u),
    ).toBeTruthy();
    const reads = contributorRequestBodies(requests).length;
    await user.click(
      drawer().getByRole("button", { name: "Reveal selected object" }),
    );
    expect(document.activeElement?.getAttribute("aria-label")).toBe(firstName);
    expect(contributorRequestBodies(requests)).toHaveLength(reads);
    await user.click(within(vertexNav()).getByRole("button", { name: "Next" }));
    await user.click(
      drawer().getByRole("button", { name: "Close graph contributors" }),
    );
    expect(document.activeElement).toBe(
      within(vertexNav()).getByRole("button", { name: "Previous" }),
    );
    expect(
      screen.queryByTestId(networkAnalysisTestId("contributor-drawer")),
    ).toBeNull();
  });

  it("preserves a noninitial exploration page through Saved and metadata refresh and restores focus with Escape", async () => {
    const user = userEvent.setup();
    const tables = [tableResource()];
    const requests = installNetworkFlowFetchMock({
      explorationProjection: sizedGraphProjectionResult(501, 1),
      tables,
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId={incidentResourceId}
      />,
    );
    await screen.findByTestId(networkAnalysisTableTabTestId(tableId));
    await user.click(screen.getByTestId(networkAnalysisTestId("mode-graph")));
    const graph = within(
      await screen.findByRole("region", { name: "Network Flow graph" }),
    );
    await user.click(
      within(
        await graph.findByRole("navigation", { name: "vertices navigation" }),
      ).getByRole("button", { name: "Next" }),
    );
    const drawer = () =>
      within(screen.getByTestId(networkAnalysisTestId("contributor-drawer")));
    const reads = contributorRequestBodies(requests).length;
    const selectedControl = () =>
      within(
        screen.getByTestId(networkAnalysisVertexTestIdPattern()),
      ).getByRole("button", {
        name: /^Select vertex/u,
      });
    const last = selectedControl();
    await user.click(last);
    const selectedName = last.getAttribute("aria-label");
    await waitFor(() =>
      expect(contributorRequestBodies(requests).length).toBeGreaterThan(reads),
    );
    const contributorReads = contributorRequestBodies(requests).length;
    const graphReads = graphRequestBodies(requests).length;
    await user.click(
      screen.getByTestId(networkAnalysisTestId("graph-surface-saved")),
    );
    await user.click(
      screen.getByTestId(networkAnalysisTestId("graph-surface-explore")),
    );
    expect(
      screen.getAllByTestId(networkAnalysisVertexTestIdPattern()),
    ).toHaveLength(1);
    expect(selectedControl().getAttribute("aria-pressed")).toBe("true");
    expect(graphRequestBodies(requests)).toHaveLength(graphReads);
    expect(contributorRequestBodies(requests)).toHaveLength(contributorReads);
    expect(document.activeElement).toBe(
      screen.getByTestId(networkAnalysisTestId("graph-surface-explore")),
    );
    // The two graph surfaces are tabs of one tablist with a named panel.
    const surfaces = within(
      screen.getByRole("tablist", { name: "Graph workspace mode" }),
    ).getAllByRole("tab");
    expect(
      surfaces.map((tab) => [
        tab.textContent,
        tab.getAttribute("aria-selected"),
        tab.hasAttribute("aria-pressed"),
      ]),
    ).toEqual([
      ["Unsaved exploration", "true", false],
      ["Saved graphs", "false", false],
    ]);
    expect(
      screen.getByRole("tabpanel", { name: "Unsaved exploration" }).id,
    ).toBe(surfaces[0]?.getAttribute("aria-controls"));
    // Design §13.1: the Graph view's band is closed to one row, which the
    // view's own tablist leads and which names the applied graph query.
    const band = screen.getByTestId(networkAnalysisTestId("filters"));
    expect(band.classList.contains("network-flow-query-band--closed")).toBe(
      true,
    );
    const queryCommand = within(band).getByRole("button", {
      name: "Query controls",
    });
    expect(queryCommand.getAttribute("aria-expanded")).toBe("false");
    expect(
      within(band).getByRole("tablist", { name: "Graph workspace mode" })
        .nextElementSibling,
    ).toBe(queryCommand.parentElement);
    expect(queryCommand.parentElement?.textContent).toMatch(
      /Applied scope: .+· default flow edges/u,
    );
    // The scope is the part that may be cut short; the aggregation is not.
    const aggregation = within(band).getByText("· default flow edges");
    expect(aggregation.classList.contains("network-flow-truncate")).toBe(false);
    expect(
      aggregation.previousElementSibling?.classList.contains(
        "network-flow-truncate",
      ),
    ).toBe(true);
    expect(aggregation.parentElement?.title).toMatch(
      /^Applied graph scope: .+\. Aggregation: default flow edges\.$/u,
    );
    tables[0] = {
      ...tableResource(),
      display_name: "Renamed source",
      table_version: 2,
    };
    await user.click(screen.getByRole("button", { name: "Refresh tables" }));
    await screen.findByRole("tab", { name: /Renamed source/u });
    expect(selectedControl().getAttribute("aria-label")).toBe(selectedName);
    expect(graphRequestBodies(requests)).toHaveLength(graphReads);
    expect(contributorRequestBodies(requests)).toHaveLength(contributorReads);
    drawer().getByRole("button", { name: "Close graph contributors" }).focus();
    await user.keyboard("{Escape}");
    expect(document.activeElement?.getAttribute("aria-label")).toBe(
      selectedName,
    );
    expect(
      screen.queryByTestId(networkAnalysisTestId("contributor-drawer")),
    ).toBeNull();
  });
});

describe("NetworkAnalysisWorkspace seeded entry", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  const secondTableId = "nft_22222222222222222222222222222222";
  const secondRowId =
    "nfr_2222222222222222222222222222222222222222222222222222222222222222";
  const seededAddress = "198.51.100.7";
  const twoTables = () => [
    tableResource(),
    {
      ...tableResource(),
      network_flow_table_id: secondTableId,
      display_name: "second.csv",
      created_at: "2026-07-11T12:00:00Z",
    },
  ];
  const secondTableRow = () => ({
    ...rowResource(),
    network_flow_row_id: secondRowId,
    network_flow_table_id: secondTableId,
    "network_flow.endpoint_a": { ip: seededAddress, port: 53 },
  });

  function seedPort(seed: { entry_target: string; value: string }) {
    let pending: typeof seed | null = seed;
    const listeners = new Set<() => void>();
    return {
      pending: () => pending,
      take: () => {
        const taken = pending;
        pending = null;
        for (const listener of [...listeners]) listener();
        return taken;
      },
      subscribe: (listener: () => void) => {
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
    };
  }

  function requestsCarrying(
    fetchSpy: ReturnType<typeof installNetworkFlowFetchMock>,
    value: string,
  ) {
    return fetchSpy.mock.calls.filter(
      ([input, init]) =>
        requestURL(input).includes(value) ||
        String(init?.body ?? "").includes(value),
    );
  }

  function requestsTo(
    fetchSpy: ReturnType<typeof installNetworkFlowFetchMock>,
    pattern: RegExp,
  ) {
    return fetchSpy.mock.calls.filter(([input]) =>
      pattern.test(requestURL(input)),
    );
  }

  it("applies one removable endpoint filter, lists every active table's matching rows grouped by table, and removing the filter gives the unseeded view", async () => {
    const fetchSpy = installNetworkFlowFetchMock({
      tables: twoTables(),
      flowRows: [rowResource(), secondTableRow()],
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId={incidentResourceId}
        entrySeed={seedPort({
          entry_target: "network_flow.endpoint_ip",
          value: seededAddress,
        })}
      />,
    );
    const seeded = await screen.findByTestId(
      networkAnalysisTestId("seeded-results"),
    );
    expect(await within(seeded).findByText(seededAddress)).toBeTruthy();
    expect(within(seeded).getByText(/second\.csv/u)).toBeTruthy();
    expect(within(seeded).queryByText("192.0.2.10")).toBeNull();
    expect(
      within(seeded).getByTestId(networkAnalysisTestId("seeded-scope"))
        .textContent,
    ).toBe(
      "Flows with this address as either endpoint in all 2 active tables.",
    );
    // The filter is an ordinary removable filter in the Filter selector.
    expect(
      (screen.getByLabelText("Endpoint IP value") as HTMLInputElement).value,
    ).toBe(seededAddress);
    expect(
      (screen.getByLabelText("Endpoint IP operator") as HTMLSelectElement)
        .value,
    ).toBe("eq");
    const rowQueries = requestsTo(fetchSpy, /\/network-flow\/rows\/query$/u);
    expect(rowQueries).toHaveLength(1);
    expect(rowQueries[0]?.[1]?.method).toBe("POST");
    expect(JSON.parse(String(rowQueries[0]?.[1]?.body))).toEqual({
      schema_id: "cartulary.network_flow.rows_query_request.v3",
      table_scope: { mode: "all_active_tables" },
      filters: [
        {
          field_key: "network_flow.endpoint_ip",
          op: "eq",
          value: seededAddress,
        },
      ],
      sort: [{ field_key: "network_flow_table_order", direction: "asc" }],
    });
    // A seed selects no table and starts no table, graph or link request.
    expect(requestsTo(fetchSpy, /\/tables\/[^/]+\/query$/u)).toEqual([]);
    expect(requestsTo(fetchSpy, /\/graphs\/query$/u)).toEqual([]);
    expect(requestsTo(fetchSpy, /\/indicator-links/u)).toEqual([]);
    expect(requestsCarrying(fetchSpy, seededAddress)).toEqual(rowQueries);

    fireEvent.click(
      screen.getByTestId(networkAnalysisTestId("accepted-query-clear")),
    );
    await waitFor(() =>
      expect(
        screen.queryByTestId(networkAnalysisTestId("seeded-results")),
      ).toBeNull(),
    );
    expect(await screen.findByText("192.0.2.10")).toBeTruthy();
    const tableQueries = requestsTo(fetchSpy, /\/tables\/[^/]+\/query$/u);
    expect(tableQueries.length).toBeGreaterThan(0);
    for (const [, init] of tableQueries)
      expect(JSON.parse(String(init?.body))).toEqual({
        schema_id: "cartulary.network_flow.table_query_request.v3",
      });
    expect(requestsCarrying(fetchSpy, seededAddress)).toEqual(rowQueries);
  });

  it("above the selected-table limit covers the first tables in workspace order, states that scope, and offers the rest as a further scope", async () => {
    const fetchSpy = installNetworkFlowFetchMock({
      tables: twoTables(),
      flowRows: [secondTableRow()],
      selectedTableLimit: 1,
    });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="viewer"
        incidentId={incidentResourceId}
        entrySeed={seedPort({
          entry_target: "network_flow.endpoint_ip",
          value: seededAddress,
        })}
      />,
    );
    const seeded = await screen.findByTestId(
      networkAnalysisTestId("seeded-results"),
    );
    await waitFor(() =>
      expect(
        within(seeded).getByTestId(networkAnalysisTestId("seeded-scope"))
          .textContent,
      ).toBe(
        "Flows with this address as either endpoint in table 1 of 2. One query covers at most 1 table; the remaining tables are further scopes.",
      ),
    );
    // An empty scope is stated as that scope, not as absence of flows.
    expect(
      await within(seeded).findByText(
        "No accepted row in table 1 of 2 has this address as either endpoint. Tables outside this scope were not searched.",
      ),
    ).toBeTruthy();
    const scopes = within(seeded).getByTestId(
      networkAnalysisTestId("seeded-further-scopes"),
    );
    fireEvent.click(
      within(scopes).getByRole("button", { name: "Search table 2 of 2" }),
    );
    expect(await within(seeded).findByText(seededAddress)).toBeTruthy();
    expect(
      requestsTo(fetchSpy, /\/network-flow\/rows\/query$/u).map(([, init]) =>
        JSON.parse(String(init?.body)),
      ),
    ).toEqual(
      [[tableId], [secondTableId]].map((selected) => ({
        schema_id: "cartulary.network_flow.rows_query_request.v3",
        table_scope: { mode: "selected_tables", selected_table_ids: selected },
        filters: [
          {
            field_key: "network_flow.endpoint_ip",
            op: "eq",
            value: seededAddress,
          },
        ],
        sort: [{ field_key: "network_flow_table_order", direction: "asc" }],
      })),
    );
    expect(requestsTo(fetchSpy, /\/tables\/[^/]+\/query$/u)).toEqual([]);
    expect(requestsTo(fetchSpy, /\/graphs\/query$/u)).toEqual([]);
  });

  it("an unknown target or an invalid value gives an unseeded load with one notice and no request that carries the value", async () => {
    for (const seed of [
      { entry_target: "network_flow.endpoint_ip", value: "not-an-ip" },
      { entry_target: "network_flow.endpoint_ip", value: " 203.0.113.9" },
      { entry_target: "network_flow.endpoint_a_ip", value: "203.0.113.9" },
    ]) {
      const fetchSpy = installNetworkFlowFetchMock();
      const view = render(
        <NetworkAnalysisWorkspace
          currentIncidentRole="editor"
          incidentId={incidentResourceId}
          entrySeed={seedPort(seed)}
        />,
      );
      expect(await screen.findByText("192.0.2.10")).toBeTruthy();
      expect(
        screen.getAllByTestId(networkAnalysisTestId("entry-seed-notice")),
      ).toHaveLength(1);
      expect(
        screen.queryByTestId(networkAnalysisTestId("seeded-results")),
      ).toBeNull();
      expect(
        (screen.getByLabelText("Endpoint IP value") as HTMLInputElement).value,
      ).toBe("");
      expect(requestsTo(fetchSpy, /\/network-flow\/rows\/query$/u)).toEqual([]);
      expect(requestsCarrying(fetchSpy, seed.value.trim())).toEqual([]);
      view.unmount();
      vi.unstubAllGlobals();
    }
  });

  it("with no active table discards the seed and shows the import empty state", async () => {
    const fetchSpy = installNetworkFlowFetchMock({ tables: [] });
    render(
      <NetworkAnalysisWorkspace
        currentIncidentRole="editor"
        incidentId={incidentResourceId}
        entrySeed={seedPort({
          entry_target: "network_flow.endpoint_ip",
          value: seededAddress,
        })}
      />,
    );
    expect(
      await screen.findByRole("region", {
        name: "Empty Network Analysis workspace",
      }),
    ).toBeTruthy();
    expect(
      screen.queryByTestId(networkAnalysisTestId("seeded-results")),
    ).toBeNull();
    expect(
      screen.queryByTestId(networkAnalysisTestId("entry-seed-notice")),
    ).toBeNull();
    expect(requestsTo(fetchSpy, /\/network-flow\/rows\/query$/u)).toEqual([]);
    expect(requestsCarrying(fetchSpy, seededAddress)).toEqual([]);
  });
});

function installImportFlowFetchMock(returnedTableId: string) {
  const columns = importColumns();
  let tableListRequests = 0;
  const approvedMapping = {
    target_kind: "network_flow_table",
    extension_profile_id: "network_flow_activity",
    owner_mapping_schema_id: "cartulary.network_flow.mapping_candidate.v2",
    owner_mapping: {},
    source_columns: columns.map((column) => ({
      ...column,
      field_key: null,
      entity_binding_mode: null,
      transform_id: null,
      transform_options: {},
      empty_value_policy: "omit_field",
    })),
  };
  const fetchSpy = vi.fn(
    async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = requestURL(input).replace(
        incidentResourceId,
        "11111111-1111-4111-8111-111111111111",
      );
      const method = init?.method ?? "GET";
      if (
        method === "GET" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables",
        )
      ) {
        tableListRequests += 1;
        const tables =
          tableListRequests === 1
            ? [tableResource()]
            : [
                tableResource(),
                {
                  ...tableResource(),
                  network_flow_table_id: returnedTableId,
                  display_name: "new-flows.csv",
                  source_filename_display: "new-flows.csv",
                  committed_source_id: "33333333-3333-4333-8333-333333333333",
                  source_interpretation_sha256: "d".repeat(64),
                  source_raw_cell_scalar_limit: 4096,
                  source_content_sha256: sourceDigest,
                  mapping_fingerprint: mappingFingerprint,
                },
              ];
        return jsonResponse({
          schema_id: "cartulary.network_flow_table_list.v3",
          tables,
          meta: { count: tables.length },
        });
      }
      if (
        method === "GET" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/source-profiles",
        )
      ) {
        return jsonResponse(sourceProfileListResource());
      }
      if (method === "POST" && url.endsWith("/query")) {
        const responseTableId = url.includes(returnedTableId)
          ? returnedTableId
          : tableId;
        return jsonResponse({
          schema_id: "cartulary.network_flow.table_query_result.v4",
          network_flow_table_id: responseTableId,
          rows: [],
          meta: {
            query: {
              filters: [],
              sort: [],
              effective_sort: [],
              table_ids: [responseTableId],
            },
            paging: {
              limit: 200,
              returned_count: 0,
              next_cursor_token: null,
            },
          },
        });
      }
      if (method === "POST" && url.endsWith("/api/v1/import-sessions")) {
        return jsonResponse(importEnvelope(importJob(uploadImportJobId)), 202);
      }
      if (
        method === "GET" &&
        url.endsWith(`/api/v1/jobs/${uploadImportJobId}`)
      ) {
        return jsonResponse(
          importEnvelope(
            importJob(uploadImportJobId, {
              code: "import_session_discovered",
              message: "Import discovery completed.",
              resource_refs: [
                {
                  kind: "import_session",
                  id: importSessionId,
                  route: `/api/v1/import-sessions/${importSessionId}`,
                },
              ],
            }),
          ),
        );
      }
      if (method === "GET" && url.endsWith(`/${importSessionId}`)) {
        return jsonResponse(importEnvelope(importSessionResource()));
      }
      if (
        method === "GET" &&
        url.endsWith(`/${importSessionId}/units?limit=50`)
      ) {
        return jsonResponse({
          data: {
            import_units: [importUnitResource()],
          },
          meta: {
            request_id: "request-import",
            paging: { limit: 50, has_more: false, next_cursor: null },
          },
        });
      }
      if (
        method === "POST" &&
        url.endsWith(`/${importUnitId}/source-inspection`)
      ) {
        return jsonResponse(
          importEnvelope({
            schema_id:
              "cartulary.imports.extension_source_inspection_result.v1",
            import_session_id: importSessionId,
            import_unit_id: importUnitId,
            target_kind: "network_flow_table",
            extension_profile_id: "network_flow_activity",
            owner_result_schema_id:
              "cartulary.network_flow.import_source_inspection_result.v2",
            owner_result: {
              schema_id:
                "cartulary.network_flow.import_source_inspection_result.v2",
              source_content_sha256: sourceDigest,
              source_columns: importPreviewResult({}).source_columns.map(
                (c) => ({ ...c, sample_values: [] }),
              ),
            },
          }),
        );
      }
      if (method === "POST" && url.endsWith("/mapping-preview")) {
        const request = JSON.parse(String(init?.body)) as {
          owner_mapping: Record<string, unknown>;
        };
        return jsonResponse(
          importEnvelope({
            schema_id: "cartulary.imports.extension_mapping_preview_result.v1",
            import_session_id: importSessionId,
            import_unit_id: importUnitId,
            target_kind: "network_flow_table",
            extension_profile_id: "network_flow_activity",
            owner_result_schema_id:
              "cartulary.network_flow.import_preview_result.v2",
            owner_result: importPreviewResult(request.owner_mapping),
          }),
        );
      }
      if (method === "PUT" && url.endsWith("/mapping")) {
        return jsonResponse(
          importEnvelope({
            ...importUnitResource("mapped"),
            mapping_fingerprint: mappingFingerprint,
            approved_mapping: {
              target_kind: "network_flow_table",
              extension_profile_id: "network_flow_activity",
              owner_mapping_schema_id:
                "cartulary.network_flow.approved_mapping.v2",
              owner_mapping: {},
              source_columns: columns.map((column) => ({
                ...column,
                field_key: null,
                entity_binding_mode: null,
                transform_id: null,
                transform_options: {},
                empty_value_policy: "omit_field",
              })),
            },
          }),
        );
      }
      if (method === "POST" && url.endsWith("/select")) {
        return jsonResponse(
          importEnvelope({
            import_session_id: importSessionId,
            session_status: "ready_to_apply",
            selected_unit_ids: [importUnitId],
            unit: {
              ...importUnitResource("ready"),
              mapping_fingerprint: mappingFingerprint,
              approved_mapping: approvedMapping,
            },
          }),
        );
      }
      if (method === "POST" && url.endsWith(`/${importSessionId}/apply`)) {
        return jsonResponse(importEnvelope(importJob(applyImportJobId)), 202);
      }
      if (
        method === "GET" &&
        url.endsWith(`/api/v1/jobs/${applyImportJobId}`)
      ) {
        return jsonResponse(
          importEnvelope(
            importJob(applyImportJobId, {
              code: "import_session_applied",
              message: "Import session applied.",
              resource_refs: [
                {
                  kind: "import_session",
                  id: importSessionId,
                  route: `/api/v1/import-sessions/${importSessionId}`,
                },
                {
                  kind: "network_flow_table",
                  id: returnedTableId,
                  route: `/api/v1/incidents/${incidentResourceId}/network-flow/tables/${returnedTableId}`,
                },
              ],
            }),
          ),
        );
      }
      return jsonResponse({ error: { code: "unexpected_request" } }, 404);
    },
  );
  vi.stubGlobal("fetch", fetchSpy);
  return fetchSpy;
}

function importColumns() {
  return [
    "Flow Start Time",
    "Flow End Time",
    "Source IP Address",
    "Destination IP Address",
    "Source Port",
    "Destination Port",
    "Protocol",
    "Bytes",
    "Packets",
  ].map((sourceHeaderText, index) => ({
    source_column_ordinal: index + 1,
    source_header_text: sourceHeaderText,
  }));
}

function importPreviewResult(ownerMapping: Record<string, unknown>) {
  const sourceColumns = importColumns().map((column) => ({
    source_column_ordinal: column.source_column_ordinal,
    raw_header_text: column.source_header_text,
    normalized_header_for_suggestion: column.source_header_text.toLowerCase(),
    raw_header_sha256: sourceDigest,
    sample_values: [{ safe_sample: "sample", raw_value_sha256: sourceDigest }],
    detected_empty_count: 0,
  }));
  return {
    schema_id: "cartulary.network_flow.import_preview_result.v2",
    source_content_sha256: sourceDigest,
    source_columns: sourceColumns,
    materialized_mapping: { ...ownerMapping, source_columns: sourceColumns },
    mapping_fingerprint: mappingFingerprint,
    preview_record_count: 1,
    preview_accepted_count: 1,
    preview_resolved_direction_count: 1,
    preview_unknown_direction_count: 0,
    preview_rejected_count: 0,
    diagnostics: [],
    diagnostics_truncated: false,
  };
}

function importSessionResource() {
  return {
    import_session_id: importSessionId,
    incident_id: incidentResourceId,
    created_by_user_id: importActorId,
    created_at: "2026-07-28T12:00:00Z",
    source_file_kind: "csv",
    original_filename: "new-flows.csv",
    source_content_sha256: sourceDigest,
    parser_profile_id: "tabular_default",
    parser_version: "1.0.0",
    assistant_profile: "workbook_import_v1",
    session_status: "discovered",
    selected_unit_ids: [],
    blocking_diagnostics: [],
    nonblocking_warning_codes: [],
  } as const;
}

function importUnitResource(
  unitStatus: "discovered" | "mapped" | "ready" = "discovered",
) {
  return {
    import_session_id: importSessionId,
    import_unit_id: importUnitId,
    locator_kind: "csv_file",
    locator: { file: "source" },
    source_rect_a1: null,
    header_row_ref: null,
    data_start_row_ref: null,
    inferred_row_count: null,
    inferred_column_count: null,
    warning_codes: [],
    unit_status: unitStatus,
  } as const;
}

function importJob(
  jobId: string,
  resultSummary: {
    readonly code: string;
    readonly message: string;
    readonly resource_refs: readonly {
      readonly kind: string;
      readonly id: string;
      readonly route: string;
    }[];
  } | null = null,
) {
  return {
    job_id: jobId,
    scope: { kind: "incident", incident_id: incidentResourceId },
    status_route: `/api/v1/jobs/${jobId}`,
    submitted_by_user_id: importActorId,
    status: resultSummary === null ? "queued" : "succeeded",
    cancelable: resultSummary === null,
    progress: { completed: resultSummary === null ? 0 : 1, total: 1 },
    result_summary: resultSummary,
    error_summary: null,
    submitted_at: "2026-07-28T12:00:00Z",
    started_at: resultSummary === null ? null : "2026-07-28T12:00:01Z",
    finished_at: resultSummary === null ? null : "2026-07-28T12:00:02Z",
    retained_until: resultSummary === null ? null : "2026-08-04T12:00:02Z",
    updated_at: "2026-07-28T12:00:02Z",
  } as const;
}

function importEnvelope<T>(data: T) {
  return { data, meta: { request_id: "request-import" } };
}

function installNetworkFlowFetchMock(
  options: {
    readonly explorationProjection?: ReturnType<
      typeof graphResource
    >["graph_projection_result"];
    readonly contributorNextCursor?: string;
    readonly contributorResponseGate?: Promise<void>;
    readonly renameConflictOnce?: boolean;
    readonly removeTablesOnRowFailure?: boolean;
    readonly rowFailureAfter?: number;
    readonly rowFailureCode?: string;
    readonly rowFailureReason?: string;
    readonly rowFailureStatus?: number;
    readonly savedGraphProjectionResult?: ReturnType<
      typeof graphResource
    >["graph_projection_result"];
    readonly savedGraphs?: Array<Record<string, unknown>>;
    readonly savedGraphResultFailureOnce?: boolean;
    readonly savedGraphListFailureOnce?: boolean;
    readonly savedGraphCreateUncertainOnce?: boolean;
    readonly savedGraphRenameConflictOnce?: boolean;
    readonly tables?: Array<Record<string, unknown>>;
    /** Accepted rows that `nf.rows.query` filters by its endpoint value. */
    readonly flowRows?: Array<ReturnType<typeof rowResource>>;
    readonly selectedTableLimit?: number;
  } = {},
) {
  let tables = options.tables ?? [tableResource()];
  let savedGraphs = options.savedGraphs ?? [];
  const savedFixture = networkFlowDecoders.graphViewList.decode({
    schema_id: "cartulary.network_flow.graph_view_list.v6",
    graph_views: savedGraphs,
  });
  if (!savedFixture.ok) throw new Error(JSON.stringify(savedFixture.error));
  let renameConflictUsed = false;
  let savedGraphRenameConflictUsed = false;
  let savedGraphResultFailureUsed = false;
  let savedGraphListFailureUsed = false;
  let uncertainCreateReceipt: { body: string; value: unknown } | null = null;
  let rowQueryCount = 0;
  type ContributorContext = {
    limit: number;
    graph_query_digest: string;
    selector: Record<string, unknown>;
  };
  const contributorCursors = new Map<string, ContributorContext>();
  const fetchSpy = vi.fn(
    async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = requestURL(input);
      const method = init?.method ?? "GET";
      if (
        method === "GET" &&
        /\/api\/v1\/jobs\/(77777777|88888888|99999999)/u.test(url)
      ) {
        const id = url.split("/").at(-1) ?? "";
        const status = id.startsWith("77777777")
          ? "succeeded"
          : id.startsWith("99999999")
            ? "running"
            : "queued";
        const job = savedGraphJobFixture(status);
        return jsonResponse(
          importEnvelope({
            ...job,
            job_id: id,
            status_route: `/api/v1/jobs/${id}`,
            submitted_by_user_id: importActorId,
            scope: { kind: "incident", incident_id: incidentResourceId },
            result_summary:
              status === "succeeded"
                ? {
                    code: "network_flow_graph_view_materialized",
                    message: "Materialized",
                    resource_refs: [
                      {
                        kind: "network_flow_graph_view",
                        id: graphViewId,
                        route: `/api/v1/incidents/${incidentResourceId}/network-flow/graph-views/${graphViewId}`,
                      },
                    ],
                  }
                : null,
          }),
        );
      }
      if (
        method === "GET" &&
        /\/network-flow\/graph-views\/nfgv_[a-f0-9]+$/u.test(url)
      ) {
        const graph = savedGraphs.find(
          (g) => g.graph_view_id === url.split("/").at(-1),
        );
        return jsonResponse({
          schema_id: "cartulary.network_flow.graph_view_get.v6",
          graph_view: graph,
        });
      }

      if (
        method === "GET" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables",
        )
      ) {
        return jsonResponse({
          schema_id: "cartulary.network_flow_table_list.v3",
          tables,
          meta: { count: tables.length },
        });
      }
      if (
        method === "GET" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views",
        )
      ) {
        if (options.savedGraphListFailureOnce && !savedGraphListFailureUsed) {
          savedGraphListFailureUsed = true;
          throw new TypeError("Declarations unavailable");
        }
        return jsonResponse({
          schema_id: "cartulary.network_flow.graph_view_list.v6",
          graph_views: savedGraphs,
        });
      }
      if (
        method === "POST" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views",
        )
      ) {
        const request = JSON.parse(String(init?.body)) as {
          display_name: string;
          semantic_query: ReturnType<typeof graphSemanticQueryResource>;
        };
        if (uncertainCreateReceipt !== null) {
          expect(String(init?.body)).toBe(uncertainCreateReceipt.body);
          return jsonResponse(uncertainCreateReceipt.value, 202);
        }
        const created = savedGraphResource({
          displayName: request.display_name,
          graphViewID: "nfgv_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
          semanticQuery: request.semantic_query,
          selected: false,
          status: "queued",
        });
        savedGraphs = [...savedGraphs, created];
        if (options.savedGraphCreateUncertainOnce) {
          uncertainCreateReceipt = {
            body: String(init?.body),
            value: {
              schema_id: "cartulary.network_flow.graph_view_accepted.v6",
              graph_view: created,
              job: {
                job_id: "88888888-8888-4888-8888-888888888888",
                status_route:
                  "/api/v1/jobs/88888888-8888-4888-8888-888888888888",
              },
            },
          };
          throw new TypeError("Lost acknowledgement after commit");
        }
        return jsonResponse(
          {
            schema_id: "cartulary.network_flow.graph_view_accepted.v6",
            graph_view: created,
            job: {
              job_id: "88888888-8888-4888-8888-888888888888",
              status_route: "/api/v1/jobs/88888888-8888-4888-8888-888888888888",
            },
          },
          202,
        );
      }
      if (
        method === "GET" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views/${graphViewId}/result`,
        )
      ) {
        if (
          options.savedGraphResultFailureOnce &&
          !savedGraphResultFailureUsed
        ) {
          savedGraphResultFailureUsed = true;
          throw new TypeError("Result unavailable");
        }
        const graphView = savedGraphs.find(
          (candidate) => candidate.graph_view_id === graphViewId,
        );
        const projection = {
          ...(options.savedGraphProjectionResult ??
            graphResource().graph_projection_result),
          graph_view_id: graphViewId,
        };
        return jsonResponse({
          schema_id: "cartulary.network_flow.graph_view_result.v6",
          graph_view: graphView,
          result: graphResultForProjection(projection),
        });
      }
      if (
        method === "POST" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views/${graphViewId}/contributors/query`,
        )
      ) {
        const request = JSON.parse(String(init?.body)) as {
          selector: Record<string, unknown>;
        };
        return jsonResponse({
          schema_id:
            "cartulary.network_flow.graph_view_contributor_query_result.v3",
          graph_view_id: graphViewId,
          projection_result_id: projectionResultId,
          selector: request.selector,
          contributors: [{ row_ref: rowRefResource(), row: rowResource() }],
          meta: {
            paging: {
              limit: 100,
              returned_count: 1,
              next_cursor_token: null,
            },
          },
        });
      }
      if (
        method === "PATCH" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views/${graphViewId}`,
        )
      ) {
        const request = JSON.parse(String(init?.body)) as {
          display_name: string;
        };
        const current = savedGraphs.find(
          (candidate) => candidate.graph_view_id === graphViewId,
        );
        if (
          options.savedGraphRenameConflictOnce &&
          !savedGraphRenameConflictUsed
        ) {
          savedGraphRenameConflictUsed = true;
          savedGraphs = savedGraphs.map((g) =>
            g.graph_view_id === graphViewId
              ? {
                  ...g,
                  display_name: "Changed remotely",
                  graph_view_version: 2,
                }
              : g,
          );
          return jsonResponse(
            {
              error: {
                code: "network_flow_graph_view_version_conflict",
                status: 409,
                request_id: "req-saved-conflict",
                retryable: false,
                message: "The graph changed. Review current state.",
                details: {
                  field: "base_graph_view_version",
                  reason_code: "stale_version",
                },
              },
            },
            409,
          );
        }
        const renamed = {
          ...current,
          display_name: request.display_name,
          graph_view_version: Number(current?.graph_view_version ?? 1) + 1,
        };
        savedGraphs = savedGraphs.map((candidate) =>
          candidate.graph_view_id === graphViewId ? renamed : candidate,
        );
        return jsonResponse({
          schema_id: "cartulary.network_flow.graph_view_mutation_result.v6",
          graph_view: renamed,
        });
      }
      if (
        method === "POST" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views/${graphViewId}/refresh`,
        )
      ) {
        const current = savedGraphs.find(
          (candidate) => candidate.graph_view_id === graphViewId,
        );
        const refreshing = {
          ...current,
          graph_view_version: Number(current?.graph_view_version ?? 1) + 1,
          materialization_generation:
            Number(current?.materialization_generation ?? 1) + 1,
          latest_job_id: "99999999-9999-4999-8999-999999999999",
        };
        savedGraphs = savedGraphs.map((candidate) =>
          candidate.graph_view_id === graphViewId ? refreshing : candidate,
        );
        return jsonResponse(
          {
            schema_id: "cartulary.network_flow.graph_view_accepted.v6",
            graph_view: refreshing,
            job: {
              job_id: "99999999-9999-4999-8999-999999999999",
              status_route: "/api/v1/jobs/99999999-9999-4999-8999-999999999999",
            },
          },
          202,
        );
      }
      if (
        method === "DELETE" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graph-views/${graphViewId}`,
        )
      ) {
        savedGraphs = savedGraphs.filter(
          (candidate) => candidate.graph_view_id !== graphViewId,
        );
        return new Response(null, { status: 204 });
      }
      if (
        method === "GET" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/source-profiles",
        )
      ) {
        const profiles = sourceProfileListResource();
        return jsonResponse(
          options.selectedTableLimit === undefined
            ? profiles
            : {
                ...profiles,
                effective_limits: {
                  ...profiles.effective_limits,
                  "network_flow.max_selected_tables_per_query":
                    options.selectedTableLimit,
                },
              },
        );
      }
      if (
        method === "POST" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/rows/query",
        )
      ) {
        const request = JSON.parse(String(init?.body)) as {
          table_scope:
            | { mode: "selected_tables"; selected_table_ids: string[] }
            | { mode: "all_active_tables" };
          filters: Array<{ field_key: string; op: string; value: string }>;
          sort: Array<{ field_key: string; direction: string }>;
        };
        const scopeIds =
          request.table_scope.mode === "all_active_tables"
            ? tables.map((table) => String(table.network_flow_table_id))
            : request.table_scope.selected_table_ids;
        const value = request.filters[0]?.value;
        const rows = (options.flowRows ?? [rowResource()]).filter(
          (row) =>
            scopeIds.includes(row.network_flow_table_id) &&
            (row["network_flow.endpoint_a"].ip === value ||
              row["network_flow.endpoint_b"].ip === value),
        );
        return jsonResponse({
          schema_id: "cartulary.network_flow.rows_query_result.v4",
          table_scope: { mode: request.table_scope.mode, table_ids: scopeIds },
          rows,
          meta: {
            query: {
              filters: request.filters,
              sort: request.sort,
              effective_sort: request.sort,
              table_ids: scopeIds,
            },
            paging: {
              limit: 200,
              returned_count: rows.length,
              next_cursor_token: null,
            },
          },
        });
      }
      if (
        method === "PATCH" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables/${tableId}`,
        )
      ) {
        if (options.renameConflictOnce && !renameConflictUsed) {
          renameConflictUsed = true;
          tables = tables.map((table) =>
            table.network_flow_table_id === tableId
              ? {
                  ...table,
                  display_name: "server-flows.csv",
                  table_version: 2,
                  updated_at: "2026-07-10T12:01:00Z",
                }
              : table,
          );
          return jsonResponse(
            {
              error: {
                code: "network_flow_table_version_conflict",
                status: 409,
                request_id: "req-table-conflict",
                retryable: false,
                message: "The table changed.",
                details: {
                  field: "base_table_version",
                  reason_code: "stale_version",
                },
              },
            },
            409,
          );
        }
        const request = JSON.parse(String(init?.body)) as {
          base_table_version: number;
          display_name: string;
        };
        const current = tables.find(
          (table) => table.network_flow_table_id === tableId,
        );
        if (current === undefined) {
          return jsonResponse({ error: { code: "unexpected_table" } }, 404);
        }
        const unchanged = current.display_name === request.display_name.trim();
        const renamed = {
          ...current,
          display_name: request.display_name.trim(),
          table_version: unchanged
            ? current.table_version
            : Number(current.table_version) + 1,
          updated_at: unchanged ? current.updated_at : "2026-07-10T12:02:00Z",
        };
        tables = tables.map((table) =>
          table.network_flow_table_id === tableId ? renamed : table,
        );
        return jsonResponse({
          schema_id: "cartulary.network_flow_table_mutation_result.v3",
          table: renamed,
        });
      }
      if (
        method === "DELETE" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables/${tableId}`,
        )
      ) {
        const current = tables.find(
          (table) => table.network_flow_table_id === tableId,
        );
        if (current === undefined) {
          return jsonResponse({ error: { code: "unexpected_table" } }, 404);
        }
        const deleted = {
          ...current,
          table_status: "soft_deleted",
          table_version: Number(current.table_version) + 1,
          updated_at: "2026-07-10T12:03:00Z",
          deleted_at: "2026-07-10T12:03:00Z",
        };
        tables = tables.filter(
          (table) => table.network_flow_table_id !== tableId,
        );
        return jsonResponse({
          schema_id: "cartulary.network_flow_table_mutation_result.v3",
          table: deleted,
        });
      }
      if (
        method === "POST" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables/${tableId}/rejected-rows/query`,
        )
      ) {
        rowQueryCount += 1;
        if (
          options.rowFailureAfter !== undefined &&
          rowQueryCount > options.rowFailureAfter
        ) {
          if (options.removeTablesOnRowFailure) {
            tables = [];
          }
          return jsonResponse(
            {
              error: {
                code: options.rowFailureCode ?? "authorization_denied",
                status: options.rowFailureStatus ?? 403,
                request_id: "query-failure",
                retryable: false,
                message: "Network Flow query access changed.",
                details: {
                  reason_code: options.rowFailureReason ?? "role_changed",
                },
              },
            },
            options.rowFailureStatus ?? 403,
          );
        }
        return jsonResponse({
          schema_id: "cartulary.network_flow.rejected_rows_query_result.v2",
          network_flow_table_id: tableId,
          diagnostics: [diagnosticResource()],
          meta: {
            query: {
              error_codes: [],
              field_keys: [],
              source_row_range: null,
              effective_sort: [],
            },
            paging: {
              limit: 200,
              returned_count: 1,
              next_cursor_token: null,
            },
          },
        });
      }
      if (
        method === "POST" &&
        url.endsWith(
          `/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/tables/${tableId}/query`,
        )
      ) {
        rowQueryCount += 1;
        if (
          options.rowFailureAfter !== undefined &&
          rowQueryCount > options.rowFailureAfter
        ) {
          if (options.removeTablesOnRowFailure) {
            tables = [];
          }
          return jsonResponse(
            {
              error: {
                code: options.rowFailureCode ?? "authorization_denied",
                status: options.rowFailureStatus ?? 403,
                request_id: "query-failure",
                retryable: false,
                message: "Network Flow query access changed.",
                details: {
                  reason_code: options.rowFailureReason ?? "role_changed",
                },
              },
            },
            options.rowFailureStatus ?? 403,
          );
        }
        return jsonResponse({
          schema_id: "cartulary.network_flow.table_query_result.v4",
          network_flow_table_id: tableId,
          rows: [rowResource()],
          meta: {
            query: {
              filters: [],
              sort: [],
              effective_sort: [],
              table_ids: [tableId],
            },
            paging: {
              limit: 200,
              returned_count: 1,
              next_cursor_token: null,
            },
          },
        });
      }
      if (
        method === "POST" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/query",
        )
      ) {
        if (options.explorationProjection)
          return jsonResponse(
            graphResultForProjection(options.explorationProjection),
          );
        const request = JSON.parse(String(init?.body)) as {
          aggregation: ReturnType<
            typeof graphSemanticQueryResource
          >["aggregation"];
          filters?: ReturnType<typeof graphSemanticQueryResource>["filters"];
          table_scope:
            | { mode: "active_table"; active_table_id: string }
            | { mode: "selected_tables"; selected_table_ids: string[] }
            | { mode: "all_active_tables" };
          time_range?: ReturnType<
            typeof graphSemanticQueryResource
          >["time_range"];
        };
        const selectedTableIds =
          request.table_scope.mode === "selected_tables"
            ? request.table_scope.selected_table_ids
            : request.table_scope.mode === "active_table"
              ? [request.table_scope.active_table_id]
              : tables.map((table) => String(table.network_flow_table_id));
        return jsonResponse(
          graphResource({
            aggregation: request.aggregation,
            filters: request.filters ?? [],
            selectedTableIds,
            timeRange: request.time_range ?? {
              start_utc: null,
              end_utc: null,
            },
          }),
        );
      }
      if (
        method === "POST" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/contributors/query",
        )
      ) {
        const request = JSON.parse(String(init?.body)) as
          | (ContributorContext & {
              schema_id: "cartulary.network_flow.graph_contributor_query_request.v3";
            })
          | {
              schema_id: "cartulary.network_flow.graph_contributor_query_continuation.v2";
              cursor_token: string;
            };
        const initial =
          request.schema_id ===
          "cartulary.network_flow.graph_contributor_query_request.v3";
        const context = initial
          ? request
          : contributorCursors.get(request.cursor_token);
        if (!context) throw new Error("Unknown contributor fixture cursor");
        const nextCursor = initial
          ? (options.contributorNextCursor ?? null)
          : null;
        if (nextCursor !== null) contributorCursors.set(nextCursor, context);
        await options.contributorResponseGate;
        return jsonResponse({
          schema_id: "cartulary.network_flow.graph_contributor_query_result.v3",
          graph_query_digest: context.graph_query_digest,
          selector: context.selector,
          contributors: [{ row_ref: rowRefResource(), row: rowResource() }],
          meta: {
            paging: {
              limit: context.limit,
              returned_count: 1,
              next_cursor_token: nextCursor,
            },
          },
        });
      }
      if (
        method === "POST" &&
        url.endsWith("/views/cartulary.view.indicators.v1/query")
      )
        return jsonResponse({
          data: {
            incident_id: incidentResourceId,
            view_schema_id: "cartulary.view.indicators.v1",
            rows: [
              {
                record_id: "44444444-4444-4444-8444-444444444444",
                row_version: 1,
                cells: {
                  "indicator.indicator_type": { value: "ipv4_addr" },
                  "indicator.value_kind": { value: "atomic" },
                  "indicator.normalized_value": { value: "192.0.2.10" },
                },
              },
            ],
          },
          meta: {
            request_id: "req-indicator-query",
            query: { filters: [], sort: [] },
            paging: { limit: 100, has_more: false, next_cursor: null },
          },
        });
      if (
        method === "POST" &&
        url.endsWith(
          "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/indicator-links",
        )
      ) {
        return jsonResponse(
          {
            schema_id: "cartulary.network_flow_indicator_link_result.v2",
            duplicate: false,
            binding: {
              network_flow_indicator_binding_id:
                "nfb_33333333333333333333333333333333",
              incident_id: incidentResourceId,
              target_indicator_ref: {
                indicator_id: "44444444-4444-4444-8444-444444444444",
                indicator_type: "ipv4_addr",
                value_kind: "atomic",
                normalized_value: "192.0.2.10",
              },
              selector_kind: (
                JSON.parse(String(init?.body)) as {
                  selector: { kind: string };
                }
              ).selector.kind,
              candidate_value: "192.0.2.10",
              source_row_refs: [rowRefResource()],
              source_row_refs_truncated: false,
              source_row_refs_total_count: 1,
              created_observation_refs: [],
              created_by_user_id: importActorId,
              created_at: "2026-07-10T12:00:00Z",
            },
          },
          201,
        );
      }
      return jsonResponse({ error: { code: "unexpected_request" } }, 404);
    },
  );
  vi.stubGlobal("fetch", fetchSpy);
  return fetchSpy;
}

function tableResource() {
  return {
    network_flow_table_id: tableId,
    incident_id: incidentResourceId,
    display_name: "flows.csv",
    table_version: 1,
    table_status: "active",
    committed_source_id: "33333333-3333-4333-8333-333333333333",
    source_interpretation_sha256: "d".repeat(64),
    source_raw_cell_scalar_limit: 4096,
    source_content_sha256: sourceDigest,
    source_filename_display: "flows.csv",
    source_filename_digest: sourceDigest,
    source_filename_digest_key_id: "filename-key-1",
    mapping_fingerprint: mappingFingerprint,
    source_profile_id: "cisco_sna_netflow_csv_v2",
    counter_semantics: "source_reported_flow_total",
    parser_profile_id: "rfc4180_headered_csv_v1",
    row_count_accepted: 1,
    row_count_rejected: 0,
    diagnostics_truncated: false,
    created_by_user_id: "user-1",
    created_at: "2026-07-10T12:00:00Z",
    updated_at: "2026-07-10T12:00:00Z",
    deleted_at: null,
  };
}

function rowRefResource() {
  return {
    network_flow_table_id: tableId,
    network_flow_row_id: rowId,
    source_row_number: 2,
    mapping_fingerprint: mappingFingerprint,
  };
}

function rowResource() {
  return {
    network_flow_row_id: rowId,
    network_flow_table_id: tableId,
    incident_id: incidentResourceId,
    source_row_number: 2,
    source_row_digest_sha256: sourceRowDigest,
    normalized_row_digest_sha256: sourceRowDigest,
    mapping_fingerprint: mappingFingerprint,
    "network_flow.flow_start_utc": "2026-07-10T12:00:00Z",
    "network_flow.flow_end_utc": "2026-07-10T12:00:05Z",

    "network_flow.direction": {
      kind: "source_to_destination",
      from_endpoint: "a",
    },
    "network_flow.direction_evidence": {
      derivation_id: "declared_source_destination_v1",
      first_endpoint: "a",
      first_role: "",
      second_role: "",
      inputs: [
        {
          input_key: "network_flow.input_first_ip",
          source_column_ordinal: 1,
          raw_header_sha256: "a".repeat(64),
          raw_value_sha256: "b".repeat(64),
        },
        {
          input_key: "network_flow.input_second_ip",
          source_column_ordinal: 2,
          raw_header_sha256: "c".repeat(64),
          raw_value_sha256: "d".repeat(64),
        },
      ],
    },
    "network_flow.endpoint_a": { ip: "192.0.2.10", port: 443 },
    "network_flow.endpoint_b": { ip: "192.0.2.20", port: 51515 },

    "network_flow.ip_protocol": 6,
    "network_flow.bytes_count": "1234",
    "network_flow.packets_count": "12",
    "network_flow.exporter_id": null,
    "network_flow.input_interface": "Gi0/1",
    "network_flow.output_interface": "Gi0/2",
    "network_flow.tcp_flags": null,
    "network_flow.application_label": null,
    unmapped_raw: {},
    "network_flow.observation_source_ref": {
      committed_source_id: "33333333-3333-4333-8333-333333333333",
      source_content_sha256: sourceDigest,
      source_profile_id: "cisco_sna_netflow_csv_v2",
      parser_profile_id: "rfc4180_headered_csv_v1",
      mapping_fingerprint: mappingFingerprint,
      source_row_number: 2,
      source_row_digest_sha256: sourceRowDigest,
    },
    created_at: "2026-07-10T12:00:00Z",
    created_by_user_id: "user-1",
  };
}

function diagnosticResource() {
  return {
    diagnostic_id: diagnosticId,
    source_row_number: 2,
    source_column_ordinal: 3,
    raw_header_sha256: sourceDigest,
    field_key: "network_flow.endpoint_a_ip",
    error_code: "network_flow_invalid_ip",
    reason_code: "invalid_ipv4",
    safe_sample: "999.0.2.1",
    raw_value_sha256: sourceDigest,
    message_key: "network_flow.diagnostic.network_flow_invalid_ip.invalid_ipv4",
    message_args: {},
    message: "network_flow.diagnostic.network_flow_invalid_ip.invalid_ipv4",
    limit_name: null,
    limit_value: null,
    actual_value: null,
  };
}

function graphResource(
  options: {
    readonly aggregation?:
      | {
          readonly mode: "default_flow_edge_v1";
          readonly include_example_row_refs?: boolean;
        }
      | {
          readonly mode: "time_bucket_v1";
          readonly bucket_width_seconds: 60 | 300 | 900 | 3600 | 21600 | 86400;
          readonly include_example_row_refs?: boolean;
        };
    readonly filters?: ReturnType<typeof graphSemanticQueryResource>["filters"];
    readonly selectedTableIds?: readonly string[];
    readonly timeRange?: ReturnType<
      typeof graphSemanticQueryResource
    >["time_range"];
  } = {},
) {
  const semanticQuery = graphSemanticQueryResource(options);
  const aggregation = semanticQuery.aggregation;
  const temporal = aggregation.mode === "time_bucket_v1";
  const buckets =
    aggregation.mode === "time_bucket_v1"
      ? timeBucketResources(
          semanticQuery.time_range.start_utc as string,
          semanticQuery.time_range.end_utc as string,
          aggregation.bucket_width_seconds,
        )
      : [];
  const firstBucket = buckets[0];
  const sourceEdgeId = temporal ? temporalEdgeId : edgeId;
  const edgeSelector =
    temporal && firstBucket !== undefined
      ? {
          kind: "time_bucket_edge" as const,
          direction_kind: "source_to_destination" as const,
          counter_semantics: "source_reported_flow_total" as const,
          source_edge_id: temporalEdgeId,
          bucket_start_utc: firstBucket.start_utc,
          bucket_end_utc: firstBucket.end_utc,
          source_endpoint_value: "192.0.2.10",
          destination_endpoint_value: "198.51.100.20",
          protocol: 6,
          destination_port_present: false as const,
        }
      : graphDefaultEdgeSelectorResource();
  return {
    schema_id: "cartulary.network_flow.graph_query_result.v3",
    graph_query_digest: graphDigest,
    semantic_query: semanticQuery,
    graph_projection_result: {
      projection_schema_id: "graph_projection.v2",
      projection_result_id:
        "gpres_0000000000000000000000000000000000000000000000000000000000000000",
      graph_view_id:
        "gv_0000000000000000000000000000000000000000000000000000000000000000",
      source_owner_id: "network_flow_activity",
      source_snapshot_id: "snapshot-1",
      projection_version: temporal
        ? "network_flow_activity.time_bucket.v2"
        : "network_flow_activity.v2",
      normalized_configuration_sha256: graphDigest,
      normalized_source_sha256: sourceDigest,
      canonical_output_sha256:
        "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
      mapped_metadata: {},
      schema_registry: {
        vertex_kinds: [],
        edge_kinds: [],
        property_keys: [],
        metadata_keys: [],
      },
      vertices: [
        graphVertexResource({
          candidateValue: "192.0.2.10",
          endpointId: srcEndpointId,
          projectedVertexId: projectedSrcVertexId,
        }),
        graphVertexResource({
          candidateValue: "198.51.100.20",
          endpointId: dstEndpointId,
          projectedVertexId: projectedDstVertexId,
        }),
      ],
      edges: [
        {
          edge_id: projectedEdgeId,
          edge_kind: temporal
            ? "network_flow.bucketed_flow_edge.v2"
            : "network_flow.flow_edge.v2",
          edge_family: "direct",
          src_vertex_id: projectedSrcVertexId,
          dst_vertex_id: projectedDstVertexId,
          direction: "directed",
          labels: [],
          properties: {
            edge_id: sourceEdgeId,
            src_endpoint_id: srcEndpointId,
            dst_endpoint_id: dstEndpointId,
            ip_protocol: 6,
            direction_kind: "source_to_destination",
            counter_semantics: "source_reported_flow_total",
            flow_row_count: 1,
            ...(firstBucket === undefined
              ? {}
              : {
                  bucket_start_utc: firstBucket.start_utc,
                  bucket_end_utc: firstBucket.end_utc,
                }),
          },
          metadata: {
            mapping_rule_id: "nf.map.flow_edge.v1",
            aggregation_rule_id: null,
            is_reverse_edge: false,
            reverse_of_edge_id: null,
            aggregation_source_refs: [],
            mapped_metadata: {},
          },
          source_relationship_ref: {
            source_relationship_id: sourceEdgeId,
            source_relationship_kind: temporal
              ? "network_flow.bucketed_flow_edge.v2"
              : "network_flow.flow_edge.v2",
            mapping_rule_id: "nf.map.flow_edge.v1",
          },
          sort_key: sourceEdgeId,
        },
      ],
      validation_summary: {
        status: "passed",
        fatal_count: 0,
        error_count: 0,
        warning_count: 0,
        info_count: 0,
        issues: [],
      },
      consumer_capabilities: {
        query_shapes: [],
        supports_direct_vertex_lookup: false,
        supports_direct_edge_lookup: false,
        supports_breadth_first_traversal: false,
        supports_alternate_traversal_order: [],
        max_traversal_depth: 0,
        max_traversal_seed_vertices: 0,
        max_kind_filters: 0,
      },
    },
    edge_annotations: [
      {
        projected_edge_id: projectedEdgeId,
        selector: edgeSelector,
        example_row_refs: [rowRefResource()],
        example_refs_truncated: false,
        example_refs_total_count: 1,
      },
    ],
    source_table_refs: [
      {
        network_flow_table_id: tableId,
        table_version: 1,
        mapping_fingerprint: mappingFingerprint,
        row_count_accepted: 1,
        row_count_rejected: 0,
      },
    ],
    result_limits: {
      max_vertices: 1000,
      max_edges: 1000,
      max_example_row_refs_per_edge: 10,
      max_aggregate_counter_digits: 20,
      max_contributing_rows_per_graph: 250000,
      max_time_buckets_per_graph: 256,
    },
    vertex_selectors: [
      {
        projected_vertex_id: projectedSrcVertexId,
        selector: graphVertexSelectorResource(),
      },
      {
        projected_vertex_id: projectedDstVertexId,
        selector: {
          kind: "vertex",
          source_vertex_id: dstEndpointId,
          endpoint_value: "198.51.100.20",
        },
      },
    ],
    result_variant: temporal
      ? { kind: "time_bucket_v1", time_buckets: buckets }
      : { kind: "default_flow_edge_v1" },
  };
}

function savedGraphResource(
  options: {
    readonly displayName?: string;
    readonly graphViewID?: string;
    readonly selected?: boolean;
    readonly semanticQuery?: ReturnType<typeof graphSemanticQueryResource>;
    readonly status?:
      | "not_started"
      | "queued"
      | "running"
      | "succeeded"
      | "failed"
      | "cancelled";
  } = {},
) {
  const selected = options.selected ?? true;
  const semanticQuery = options.semanticQuery ?? graphSemanticQueryResource();
  const selectedResult = selected
    ? {
        projection_result_id: projectionResultId,
        source_snapshot_id: "snapshot-1",
        projection_schema_id: "graph_projection.v2",
        projection_version: "network_flow_activity.v2",
        normalized_configuration_sha256: graphDigest,
        normalized_source_sha256: sourceDigest,
        canonical_output_sha256: "e".repeat(64),
      }
    : null;
  return {
    schema_id: "cartulary.network_flow.graph_view.v6",
    graph_view_id: options.graphViewID ?? graphViewId,
    incident_id: incidentResourceId,
    display_name: options.displayName ?? "Investigation graph",
    graph_view_version: 1,
    materialization_generation: 1,
    state: "active",
    semantic_query: semanticQuery,
    refresh_intent: {
      schema_id: "cartulary.network_flow.refresh_intent.v1",
      scope: "selected_tables",
      semantic_query: semanticQuery,
    },
    selected_source_binding: selectedResult
      ? {
          schema_id: "cartulary.network_flow.selected_source_binding.v1",
          algorithm_id: "network_flow_activity.selected_source.v1",
          semantic_query: semanticQuery,
          expected_result_binding: selectedResult,
          computation_limits: {
            max_vertices: 1000,
            max_edges: 1000,
            max_example_row_refs_per_edge: 10,
            max_aggregate_counter_digits: 20,
            max_contributing_rows: 250000,
            max_time_buckets: 256,
          },
          tables: semanticQuery.selected_table_ids.map((selectedTableId) => ({
            network_flow_table_id: selectedTableId,
            table_version: 1,
            committed_source_id: "33333333-3333-4333-8333-333333333333",
            source_content_sha256: sourceDigest,
            source_interpretation_sha256: "d".repeat(64),
            mapping_fingerprint: mappingFingerprint,
            source_profile_id: "cisco_sna_netflow_csv_v2",
            parser_profile_id: "rfc4180_headered_csv_v1",
            row_count_accepted: 1,
            row_count_rejected: 0,
            content_fingerprint:
              "bc6a1688f756bb5e1db06c00ae96251ce96d99d972469e8b1128843094b66176",
          })),
        }
      : null,
    selected_result_binding: selectedResult,
    latest_job_id: selected
      ? "77777777-7777-4777-8777-777777777777"
      : "88888888-8888-4888-8888-888888888888",
    semantic_query_sha256: graphDigest,
    desired_source_snapshot_id: "snapshot-1",
    created_by: importActorId,
    last_failure_code:
      options.status === "failed"
        ? "network_flow_graph_materialization_timeout"
        : null,
    last_failed_at: options.status === "failed" ? "2026-07-10T12:00:00Z" : null,
    created_at: "2026-07-10T12:00:00Z",
    updated_at: "2026-07-10T12:00:00Z",
  };
}

function graphResultForProjection(
  projection: ReturnType<typeof graphResource>["graph_projection_result"],
) {
  const base = graphResource();
  const endpointByProjectedVertex = new Map(
    projection.vertices.map((vertex) => [
      vertex.vertex_id,
      {
        value: vertex.properties.endpoint_value,
      },
    ]),
  );
  return {
    ...base,
    graph_projection_result: projection,
    vertex_selectors: projection.vertices.map((vertex) => ({
      projected_vertex_id: vertex.vertex_id,
      selector: {
        kind: "vertex" as const,
        source_vertex_id: vertex.source_entity_ref.source_entity_id,
        endpoint_value: vertex.properties.endpoint_value,
      },
    })),
    edge_annotations: projection.edges.map((edge) => {
      const source = endpointByProjectedVertex.get(edge.src_vertex_id);
      const destination = endpointByProjectedVertex.get(edge.dst_vertex_id);
      if (source === undefined || destination === undefined) {
        throw new Error("saved graph fixture edge has an unknown endpoint");
      }
      const destinationPort = (edge.properties as Record<string, unknown>)
        .dst_port;
      return {
        projected_edge_id: edge.edge_id,
        selector: {
          kind: "default_edge" as const,
          direction_kind: "source_to_destination" as const,
          counter_semantics: "source_reported_flow_total" as const,
          source_edge_id: edge.source_relationship_ref.source_relationship_id,
          source_endpoint_value: source.value,
          destination_endpoint_value: destination.value,
          protocol: edge.properties.ip_protocol,
          ...(typeof destinationPort === "number"
            ? {
                destination_port_present: true as const,
                destination_port: destinationPort,
              }
            : { destination_port_present: false as const }),
        },
        example_row_refs: [],
        example_refs_truncated: false,
        example_refs_total_count: edge.properties.flow_row_count,
      };
    }),
  };
}

function sizedGraphProjectionResult(vertexCount: number, edgeCount: number) {
  const base = graphResource().graph_projection_result;
  const baseEdge = base.edges[0];
  if (baseEdge === undefined) {
    throw new Error("saved graph fixture requires one base edge");
  }
  const vertices = Array.from({ length: vertexCount }, (_, index) => {
    const identity = index.toString(16).padStart(64, "0");
    return graphVertexResource({
      candidateValue: `192.0.${Math.floor(index / 256)}.${index % 256}`,
      endpointId: `nfe_${identity}`,
      projectedVertexId: `vx_${identity}`,
    });
  });
  const edges = Array.from({ length: edgeCount }, (_, index) => {
    const identity = index.toString(16).padStart(64, "0");
    const sourceIdentity = (index % vertices.length)
      .toString(16)
      .padStart(64, "0");
    const destinationIdentity = ((index + 1) % vertices.length)
      .toString(16)
      .padStart(64, "0");
    return {
      ...baseEdge,
      edge_id: `ed_${identity}`,
      src_vertex_id: `vx_${sourceIdentity}`,
      dst_vertex_id: `vx_${destinationIdentity}`,
      properties: {
        ...baseEdge.properties,
        edge_id: `nff_${identity}`,
        src_endpoint_id: `nfe_${sourceIdentity}`,
        dst_endpoint_id: `nfe_${destinationIdentity}`,
      },
      source_relationship_ref: {
        ...baseEdge.source_relationship_ref,
        source_relationship_id: `nff_${identity}`,
      },
      sort_key: `nff_${identity}`,
    };
  });
  return { ...base, vertices, edges };
}

function graphSemanticQueryResource(
  options: {
    readonly aggregation?:
      | {
          readonly mode: "default_flow_edge_v1";
          readonly include_example_row_refs?: boolean;
        }
      | {
          readonly mode: "time_bucket_v1";
          readonly bucket_width_seconds: 60 | 300 | 900 | 3600 | 21600 | 86400;
          readonly include_example_row_refs?: boolean;
        };
    readonly filters?: readonly Record<string, unknown>[];
    readonly selectedTableIds?: readonly string[];
    readonly timeRange?: {
      readonly end_utc: string | null;
      readonly start_utc: string | null;
    };
  } = {},
) {
  return {
    schema_id: "cartulary.network_flow.graph_semantic_query.v3" as const,
    selected_table_ids: [...(options.selectedTableIds ?? [tableId])],
    filters: [
      ...(options.filters ?? [
        {
          field_key: "network_flow.endpoint_ip",
          op: "cidr_contains",
          value: "192.0.2.0/24",
        },
      ]),
    ],
    time_range: options.timeRange ?? {
      start_utc: "2026-07-10T00:00:00Z",
      end_utc: "2026-07-11T00:00:00Z",
    },
    aggregation:
      options.aggregation ??
      ({
        mode: "default_flow_edge_v1" as const,
        include_example_row_refs: false,
      } as const),
  };
}

function timeBucketResources(
  startUTC: string,
  endUTC: string,
  widthSeconds: number,
) {
  const widthMilliseconds = widthSeconds * 1000;
  const first =
    Math.floor(Date.parse(startUTC) / widthMilliseconds) * widthMilliseconds;
  const endExclusive =
    Math.ceil(Date.parse(endUTC) / widthMilliseconds) * widthMilliseconds;
  return Array.from(
    { length: (endExclusive - first) / widthMilliseconds },
    (_, index) => ({
      start_utc: new Date(first + index * widthMilliseconds).toISOString(),
      end_utc: new Date(first + (index + 1) * widthMilliseconds).toISOString(),
      unique_vertex_count: index === 0 ? 2 : 0,
      edge_count: index === 0 ? 1 : 0,
      contributing_row_count: index === 0 ? 1 : 0,
    }),
  );
}

function graphVertexSelectorResource() {
  return {
    kind: "vertex" as const,
    source_vertex_id: srcEndpointId,
    endpoint_value: "192.0.2.10",
  };
}

function graphDefaultEdgeSelectorResource() {
  return {
    kind: "default_edge" as const,
    direction_kind: "source_to_destination" as const,
    counter_semantics: "source_reported_flow_total" as const,
    source_edge_id: edgeId,
    source_endpoint_value: "192.0.2.10",
    destination_endpoint_value: "198.51.100.20",
    protocol: 6,
    destination_port_present: false as const,
  };
}

function graphVertexResource(options: {
  readonly candidateValue: string;
  readonly endpointId: string;
  readonly projectedVertexId: string;
}) {
  return {
    vertex_id: options.projectedVertexId,
    vertex_kind: "network_flow.ip_endpoint.v1",
    vertex_family: "network_flow.ip_endpoint.v1",
    labels: [],
    properties: {
      endpoint_kind: "ip",
      endpoint_value: options.candidateValue,
      contributing_table_ids: [tableId],
      flow_row_count: 1,
      indicator_candidate_value: options.candidateValue,
    },
    metadata: {
      mapping_rule_id: "nf.map.ip_endpoint.v1",
      aggregation_rule_id: null,
      aggregation_source_refs: [],
      mapped_metadata: {},
    },
    source_entity_ref: {
      source_entity_id: options.endpointId,
      source_entity_kind: "network_flow.ip_endpoint.v1",
      mapping_rule_id: "nf.map.ip_endpoint.v1",
    },
    sort_key: options.endpointId,
  };
}

function sourceProfileListResource() {
  return {
    schema_id: "cartulary.network_flow.source_profile_list.v3",
    source_profiles: [],
    effective_limits: {
      "network_flow.max_active_tables_per_incident": 8,
      "network_flow.max_retained_tables_per_incident": 32,
      "network_flow.max_selected_tables_per_query": 8,
      "network_flow.max_columns_per_csv": 128,
      "network_flow.max_header_scalar_length": 256,
      "network_flow.max_raw_cell_scalar_length": 8192,
      "network_flow.max_rows_per_csv": 100000,
      "network_flow.max_accepted_rows_per_table": 100000,
      "network_flow.max_rejected_row_diagnostics": 10000,
      "network_flow.max_filters_per_query": 16,
      "network_flow.max_sorts_per_query": 4,
      "network_flow.max_query_limit": 1000,
      "network_flow.max_graph_vertices": 1000,
      "network_flow.max_graph_edges": 1000,
      "network_flow.max_example_row_refs_per_edge": 10,
      "network_flow.max_binding_source_row_refs": 100,
      "network_flow.max_aggregate_counter_digits": 20,
      "network_flow.max_active_graph_views_per_incident": 32,
      "network_flow.max_retained_graph_views_per_incident": 128,
      "network_flow.max_nonterminal_graph_jobs_per_incident": 4,
      "network_flow.max_contributing_rows_per_graph": 250000,
      "network_flow.max_time_buckets_per_graph": 256,
      "network_flow.graph_materialization_timeout_seconds": 300,
    },
    meta: { count: 0 },
  };
}

function jsonResponse(body: unknown, status = 200): Response {
  const envelope =
    status >= 200 &&
    status < 300 &&
    body !== null &&
    typeof body === "object" &&
    !Array.isArray(body) &&
    "schema_id" in body &&
    typeof body.schema_id === "string" &&
    (body.schema_id.startsWith("cartulary.network_flow.") ||
      body.schema_id.startsWith("cartulary.network_flow_"))
      ? { data: body, meta: { request_id: "req-network-flow-unit" } }
      : body;
  return new Response(JSON.stringify(envelope), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function graphRequestBodies(
  fetchSpy: ReturnType<typeof installNetworkFlowFetchMock>,
): Array<Record<string, unknown>> {
  return fetchSpy.mock.calls
    .filter(([input]) =>
      requestURL(input).endsWith(
        "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/query",
      ),
    )
    .map(
      ([, init]) => JSON.parse(String(init?.body)) as Record<string, unknown>,
    );
}

function indicatorLinkRequestBodies(
  fetchSpy: ReturnType<typeof installNetworkFlowFetchMock>,
): Array<Record<string, unknown>> {
  return fetchSpy.mock.calls
    .filter(([input]) =>
      requestURL(input).endsWith(
        "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/indicator-links",
      ),
    )
    .map(
      ([, init]) => JSON.parse(String(init?.body)) as Record<string, unknown>,
    );
}

function contributorRequestBodies(
  fetchSpy: ReturnType<typeof installNetworkFlowFetchMock>,
): Array<Record<string, unknown>> {
  return fetchSpy.mock.calls
    .filter(([input]) =>
      requestURL(input).endsWith(
        "/api/v1/incidents/11111111-1111-4111-8111-111111111111/network-flow/graphs/contributors/query",
      ),
    )
    .map(
      ([, init]) => JSON.parse(String(init?.body)) as Record<string, unknown>,
    );
}

function requestURL(input: RequestInfo | URL): string {
  if (typeof input === "string") {
    return input;
  }
  if (input instanceof URL) {
    return input.toString();
  }
  return input.url;
}

async function waitForSavedGraphTitle(title: string) {
  const heading = await screen.findByTestId(
    networkAnalysisTestId("saved-graph-heading"),
  );
  await waitFor(() => expect(heading.textContent).toBe(title));
  return heading;
}
