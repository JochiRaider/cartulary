import {
  referencePackAdminPanelTestId,
  referencePackCancelButtonTestId,
  referencePackErrorTestId,
  referencePackFileInputTestId,
  referencePackImportButtonTestId,
  referencePackJobStatusTestId,
  referencePackListStatusTestId,
  referencePackRefreshAllButtonTestId,
  referencePackReloadButtonTestId,
  referencePackRowTestId,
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
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  deferred,
  errorResponse,
  jsonResponse,
} from "../testing/fetchMockTestSupport";
import {
  referencePackFixture,
  referencePackJobFixture,
  referencePackRejectedJobFixture,
  referencePackValidationFixture,
} from "../testing/referencePackTestSupport";
import type { SessionData } from "./api/publicHttpTypes";
import { ReferencePackAdminPanel as Panel } from "./ReferencePackAdminPanel";
import { useReferencePackAdmin } from "./useReferencePackAdmin";

function ReferencePackAdminPanel({
  session,
  active = true,
  visible = true,
}: {
  session: SessionData;
  active?: boolean;
  visible?: boolean;
}) {
  const authority = session.is_deployment_admin
    ? { lifetime: session.authenticated_at, actorId: session.user_id }
    : null;
  const controller = useReferencePackAdmin({
    authority,
    active,
    isCurrent: (value) =>
      session.is_deployment_admin &&
      value.actorId === session.user_id &&
      value.lifetime === session.authenticated_at,
    confirmAccess: async () => ({ kind: "authorized" }),
    authorizationFailed: () => {},
  });
  return visible ? <Panel controller={controller} active={active} /> : null;
}

describe("ReferencePackAdminPanel", () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("shows ordered validation details with a read retry that never resubmits work", async () => {
    let diagnosticReads = 0;
    fetchMock.mockImplementation((input, init) => {
      const path = String(input);
      if (path.includes("/validation-summaries/")) {
        diagnosticReads++;
        if (diagnosticReads === 1) return Promise.reject(new Error("Offline"));
        return Promise.resolve(
          jsonResponse({
            data: referencePackValidationFixture(),
            meta: { request_id: "details" },
          }),
        );
      }
      if (init?.method === "POST")
        return Promise.resolve(
          jsonResponse(
            {
              data: referencePackJobFixture(),
              meta: { request_id: "admission" },
            },
            202,
          ),
        );
      if (path.startsWith("/api/v1/jobs/"))
        return Promise.resolve(
          jsonResponse({
            data: referencePackRejectedJobFixture(),
            meta: { request_id: "outcome" },
          }),
        );
      return Promise.resolve(jsonResponse(packListEnvelope([packResource()])));
    });
    const view = render(<ReferencePackAdminPanel session={session(true)} />);
    await waitFor(() =>
      expect(
        (
          screen.getByTestId(
            referencePackRefreshAllButtonTestId(),
          ) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    fireEvent.click(screen.getByTestId(referencePackRefreshAllButtonTestId()));
    fireEvent.click(
      await screen.findByRole("button", { name: "View validation details" }),
    );
    const retry = await screen.findByRole("button", {
      name: "Retry validation details",
    });
    retry.focus();
    fireEvent.click(retry);
    expect(await screen.findByText('$.entries[0]["<unknown>"]')).toBeTruthy();
    expect(screen.getByText("1 validation issue.")).toBeTruthy();
    expect(document.activeElement).toBe(retry);
    expect(document.querySelector("unknown")).toBeNull();
    expect(
      fetchMock.mock.calls.filter(([, init]) => init?.method === "POST"),
    ).toHaveLength(1);
    view.rerender(<ReferencePackAdminPanel session={session(false)} />);
    expect(screen.queryByText('$.entries[0]["<unknown>"]')).toBeNull();
  });

  it("shows health and retention blockers without offering an ineligible mutation", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(
        packListEnvelope([
          packResource({
            health: "failed",
            pack_version_state: "failed",
            administratively_disabled: true,
            pending_work: true,
            reproducibility_pinned: true,
          }),
        ]),
      ),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    await screen.findByText("Work pending for this pack key.");
    expect(screen.getByText("Health: Failed")).toBeTruthy();
    expect(
      screen.getByText(
        "In use by a snapshot, report or imported incident. Removal is unavailable.",
      ),
    ).toBeTruthy();
    for (const label of ["Activate", "Disable", "Reverify"]) {
      expect(
        (screen.getByRole("button", { name: label }) as HTMLButtonElement)
          .disabled,
      ).toBe(true);
    }
    expect(
      screen.getByText(
        /A snapshot or report keeps the details of the pack set/,
      ),
    ).toBeTruthy();
    expect(screen.queryByText("Remove version")).toBeNull();
  });

  it("identifies active Base safety fallback without labelling its content unhealthy", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(
        packListEnvelope([
          packResource({
            active: true,
            distribution_kind: "packaged_builtin",
            fallback_from_version: "failed-import.2",
          }),
        ]),
      ),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    expect(
      await screen.findByText(
        "Base safety fallback is active. It replaced version failed-import.2.",
      ),
    ).toBeTruthy();
    expect(screen.getByText("Health: Verified, available")).toBeTruthy();
    expect(
      (screen.getByRole("button", { name: "Activate" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    expect(screen.queryByText("Remove version")).toBeNull();
  });

  it("hides deployment Reference Pack controls from non-admin sessions", () => {
    render(<ReferencePackAdminPanel session={session(false)} />);
    expect(
      screen.getByTestId(referencePackAdminPanelTestId()).textContent,
    ).toContain("Deployment admin access is required");
    expect(screen.queryByTestId(referencePackFileInputTestId())).toBeNull();
  });

  it("exposes exact verified source digests and dependencies in version details", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(
        packListEnvelope([
          packResource({
            source_version: "<source-version>",
            source_as_of: "2026-10-01T00:00:00Z",
            previous_active_version: "previous.1",
            dependencies: [
              {
                pack_key: "framework.attack",
                pack_version: "fixture.1",
                payload_sha256: "f".repeat(64),
              },
            ],
          }),
        ]),
      ),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    const summary = await screen.findByText("Version details");
    fireEvent.click(summary);
    expect(summary.closest("details")?.open).toBe(true);
    expect(screen.getByText("<source-version>")).toBeTruthy();
    expect(screen.getByText("2026-10-01T00:00:00Z")).toBeTruthy();
    expect(screen.getByText("previous.1")).toBeTruthy();
    expect(screen.getByText("a".repeat(64))).toBeTruthy();
    expect(screen.getByText("b".repeat(64))).toBeTruthy();
    expect(screen.getByText("framework.attack@fixture.1")).toBeTruthy();
    expect(screen.getByText(`Payload SHA-256: ${"f".repeat(64)}`)).toBeTruthy();
    expect(document.querySelector("source-version")).toBeNull();
    expect(screen.getByText("Remove version")).toBeTruthy();
  });

  it("admits material search and filter edits without a separate submit", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(packListEnvelope([packResource()])),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    fireEvent.change(screen.getByLabelText("Search reference packs"), {
      target: { value: "identity" },
    });
    await waitFor(() =>
      expect(
        fetchMock.mock.calls.some(([input]) =>
          String(input).includes("search=identity"),
        ),
      ).toBe(true),
    );
    fireEvent.change(screen.getByLabelText("Reference pack active state"), {
      target: { value: "false" },
    });
    await waitFor(() =>
      expect(
        fetchMock.mock.calls.some(
          ([input]) =>
            String(input).includes("active=false") &&
            String(input).includes("search=identity"),
        ),
      ).toBe(true),
    );

    // Reload catalog reads the list again.
    const reads = fetchMock.mock.calls.length;
    fireEvent.click(screen.getByTestId(referencePackReloadButtonTestId()));
    await waitFor(() =>
      expect(fetchMock.mock.calls.length).toBeGreaterThan(reads),
    );
  });

  it("retains a selected upload across panel remount without native validation blocking import", async () => {
    fetchMock.mockResolvedValue(jsonResponse(packListEnvelope([])));
    const currentSession = session(true);
    const view = render(<ReferencePackAdminPanel session={currentSession} />);
    // With no file the command is available: pressing it sends nothing and
    // answers at the chooser.
    const chooser = screen.getByLabelText("Reference pack bundle");
    await waitFor(() =>
      expect((chooser as HTMLInputElement).disabled).toBe(false),
    );
    const requests = fetchMock.mock.calls.length;
    const start = screen.getByTestId(referencePackImportButtonTestId());
    expect(start.getAttribute("aria-disabled")).toBeNull();
    fireEvent.click(start);
    expect(document.activeElement).toBe(chooser);
    expect(chooser.getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByText("Select a reference pack bundle.")).toBeTruthy();
    expect(fetchMock.mock.calls.length).toBe(requests);
    const file = new File(["retained bytes"], "Retained.tar");
    fireEvent.change(chooser, { target: { files: [file] } });
    expect(chooser.hasAttribute("aria-invalid")).toBe(false);
    expect(screen.queryByText("Select a reference pack bundle.")).toBeNull();
    view.rerender(
      <ReferencePackAdminPanel
        session={currentSession}
        active={false}
        visible={false}
      />,
    );
    view.rerender(<ReferencePackAdminPanel session={currentSession} />);
    const input = screen.getByLabelText(
      "Reference pack bundle",
    ) as HTMLInputElement;
    await waitFor(() => expect(input.disabled).toBe(false));
    expect(input.files?.length).toBe(0);
    expect(screen.getByText("Retained.tar")).toBeTruthy();
    expect(input.checkValidity()).toBe(true);
    // The server validates the bundle. A refused import shows the issues its
    // response carries, with no diagnostic read.
    fetchMock.mockImplementation((_input, init) =>
      Promise.resolve(
        init?.method === "POST"
          ? errorResponse("reference_pack_verification_failed", 409, {
              reason_code: "content_schema_invalid",
              check_id: "content_schema",
              validation_summary: referencePackValidationFixture(),
            })
          : jsonResponse(packListEnvelope([])),
      ),
    );
    fireEvent.click(screen.getByTestId(referencePackImportButtonTestId()));
    const refused = within(
      await screen.findByRole("region", { name: "Validation details" }),
    );
    expect(refused.getByText("1 validation issue.")).toBeTruthy();
    expect(refused.getByText('$.entries[0]["<unknown>"]')).toBeTruthy();
    expect(
      screen.getByText(
        "The bundle content failed validation. Review the validation details.",
      ),
    ).toBeTruthy();
    expect(
      fetchMock.mock.calls.some(([input]) =>
        String(input).includes("/validation-summaries/"),
      ),
    ).toBe(false);
  });

  it("does not load an inactive administration panel", async () => {
    fetchMock.mockResolvedValue(jsonResponse(packListEnvelope([])));
    render(
      <ReferencePackAdminPanel
        {...{ session: session(true), active: false }}
      />,
    );
    await Promise.resolve();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("retains the actual ancestor scroll position across ordinary panel concealment", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(packListEnvelope([packResource()])),
    );
    const presentation = (active: boolean) => (
      <section
        aria-label="Scroll retention fixture"
        style={{ overflowY: "auto" }}
      >
        <ReferencePackAdminPanel session={session(true)} active={active} />
      </section>
    );
    const view = render(presentation(true));
    await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    const host = screen.getByRole("region", {
      name: "Scroll retention fixture",
    });
    Object.defineProperties(host, {
      scrollHeight: { value: 1000 },
      clientHeight: { value: 100 },
    });
    fireEvent.scroll(host, { target: { scrollTop: 375 } });
    view.rerender(presentation(false));
    fireEvent.scroll(host, { target: { scrollTop: 0 } });
    view.rerender(presentation(true));
    expect(host.scrollTop).toBe(375);
  });

  it("offers observation recovery after a failed job read", async () => {
    const id = "11111111-1111-4111-8111-111111111111";
    fetchMock.mockImplementation((input, init) => {
      if (String(input).startsWith("/api/v1/jobs/"))
        return Promise.resolve(errorResponse("internal_error", 500));
      if (init?.method === "POST")
        return Promise.resolve(
          jsonResponse(
            {
              data: jobResource(id, "queued", true, 0, 1),
              meta: { request_id: "accepted" },
            },
            202,
          ),
        );
      return Promise.resolve(jsonResponse(packListEnvelope([packResource()])));
    });
    render(<ReferencePackAdminPanel session={session(true)} />);
    await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    fireEvent.click(screen.getByTestId(referencePackRefreshAllButtonTestId()));
    expect(
      await screen.findByRole("button", { name: "Check status" }),
    ).toBeTruthy();
  });

  it("admits only one request for the same pending cursor", async () => {
    const page = deferred<Response>();
    fetchMock.mockImplementation((input) =>
      String(input).includes("cursor_token=")
        ? page.promise
        : Promise.resolve(
            jsonResponse(
              packListEnvelope([packResource()], {
                limit: 100,
                has_more: true,
                next_cursor: "next",
              }),
            ),
          ),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    const more = await screen.findByRole("button", { name: "Load more" });
    fireEvent.click(more);
    fireEvent.click(more);
    await waitFor(() =>
      expect(
        fetchMock.mock.calls.filter(([input]) =>
          String(input).includes("cursor_token="),
        ).length,
      ).toBe(1),
    );
    page.resolve(jsonResponse(packListEnvelope([])));
  });

  it("does not replace an unresolved refresh with a duplicate command", async () => {
    const admission = deferred<Response>();
    fetchMock.mockImplementation((_input, init) =>
      init?.method === "POST"
        ? admission.promise
        : Promise.resolve(jsonResponse(packListEnvelope([packResource()]))),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    const refresh = screen.getByTestId(referencePackRefreshAllButtonTestId());
    fireEvent.click(refresh);
    fireEvent.click(refresh);
    await waitFor(() =>
      expect(
        fetchMock.mock.calls.filter(([, init]) => init?.method === "POST")
          .length,
      ).toBe(1),
    );
    admission.resolve(errorResponse("invalid_reference_pack_request", 400));
  });

  it("leaves focus where a press on a blank place puts it while the pressed command is unavailable", async () => {
    const jobRead = deferred<Response>();
    fetchMock.mockImplementation((input, init) =>
      init?.method === "POST"
        ? Promise.resolve(
            jsonResponse(
              {
                data: referencePackJobFixture(),
                meta: { request_id: "admission" },
              },
              202,
            ),
          )
        : String(input).startsWith("/api/v1/jobs/")
          ? jobRead.promise
          : Promise.resolve(jsonResponse(packListEnvelope([packResource()]))),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    const refresh = screen.getByTestId(referencePackRefreshAllButtonTestId());
    act(() => refresh.focus());
    fireEvent.click(refresh);
    act(() => refresh.blur());
    await waitFor(() => expect(refresh).toHaveProperty("disabled", true));
    expect(document.activeElement).toBe(document.body);
  });

  it("keeps uncertain refresh recovery beside the exact captured request", async () => {
    fetchMock.mockImplementation((_input, init) =>
      init?.method === "POST"
        ? Promise.resolve(errorResponse("internal_error", 500))
        : Promise.resolve(jsonResponse(packListEnvelope([packResource()]))),
    );
    render(<ReferencePackAdminPanel session={session(true)} />);
    await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    fireEvent.click(screen.getByTestId(referencePackRefreshAllButtonTestId()));
    const retry = await screen.findByRole("button", {
      name: "Send again",
    });
    fireEvent.click(retry);
    await waitFor(() =>
      expect(
        fetchMock.mock.calls.filter(([, init]) => init?.method === "POST")
          .length,
      ).toBe(2),
    );
    const bodies = fetchMock.mock.calls
      .filter(([, init]) => init?.method === "POST")
      .map(([, init]) => init.body);
    expect(bodies[1]).toBe(bodies[0]);
    expect(JSON.parse(bodies[0])).not.toHaveProperty("pack_keys");
  });

  it("shows job progress and cancel controls for deployment-admin Reference Pack work", async () => {
    const jobID = "11111111-1111-4111-8111-111111111111";
    fetchMock.mockImplementation((input, init) => {
      const url = String(input);
      const method = (init?.method ?? "GET").toUpperCase();
      if (url.startsWith("/api/v1/reference-packs?") && method === "GET") {
        const parsed = new URL(url, "http://cartulary.test");
        const search = parsed.searchParams.get("search");
        const filtered =
          search === "identity"
            ? [
                packResource({
                  pack_key: "type_registry.identity",
                  pack_version_state: "staged",
                  active: false,
                }),
              ]
            : [
                packResource({
                  pack_key: "type_registry.host",
                  pack_version_state: "verified_available",
                  active: true,
                }),
                packResource({
                  pack_key: "type_registry.identity",
                  pack_version_state: "staged",
                  active: false,
                }),
              ];
        return Promise.resolve(jsonResponse(packListEnvelope(filtered)));
      }
      if (url === "/api/v1/reference-packs/refresh" && method === "POST") {
        return Promise.resolve(
          jsonResponse(
            {
              data: jobResource(jobID, "queued", true, 0, 1),
              meta: { request_id: "request-1" },
            },
            202,
          ),
        );
      }
      if (url === `/api/v1/jobs/${jobID}` && method === "GET") {
        return Promise.resolve(
          jsonResponse({
            data: jobResource(jobID, "running", true, 0, 1),
            meta: { request_id: "request-2" },
          }),
        );
      }
      if (url === `/api/v1/jobs/${jobID}/cancel` && method === "POST") {
        return Promise.resolve(
          jsonResponse({
            data: jobResource(jobID, "cancel_requested", false, 0, 1),
            meta: { request_id: "request-3" },
          }),
        );
      }
      throw new Error(`unexpected fetch ${method} ${url}`);
    });

    render(<ReferencePackAdminPanel session={session(true)} />);
    expect(screen.getByTestId(referencePackAdminPanelTestId())).toBeTruthy();
    expect(screen.getByTestId(referencePackFileInputTestId())).toBeTruthy();
    expect(screen.queryByText("Filter loaded packs")).toBeNull();

    const packRow = await screen.findByTestId(
      referencePackRowTestId("type_registry.host", "1"),
    );
    expect(packRow.textContent).toContain("type_registry.host@1");
    expect(
      screen.getByTestId(referencePackRowTestId("type_registry.identity", "1")),
    ).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Search reference packs"), {
      target: { value: "identity" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => {
      expect(
        screen.queryByTestId(referencePackRowTestId("type_registry.host", "1")),
      ).toBeNull();
    });
    expect(
      screen.getByTestId(referencePackRowTestId("type_registry.identity", "1")),
    ).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Search reference packs"), {
      target: { value: "" },
    });
    fireEvent.change(screen.getByLabelText("Reference pack state"), {
      target: { value: "verified_available" },
    });
    fireEvent.change(screen.getByLabelText("Reference pack active state"), {
      target: { value: "true" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => {
      expect(
        fetchMock.mock.calls.some(
          ([input]) =>
            String(input) ===
            "/api/v1/reference-packs?active=true&limit=100&pack_version_state=verified_available",
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByTestId(referencePackRefreshAllButtonTestId()));
    await waitFor(() => {
      expect(
        screen.getByTestId(referencePackJobStatusTestId()).textContent,
      ).toContain("Running");
    });
    expect(screen.getByTestId(referencePackCancelButtonTestId())).toBeTruthy();

    fireEvent.click(screen.getByTestId(referencePackCancelButtonTestId()));
    await waitFor(() => {
      expect(
        screen.getByTestId(referencePackJobStatusTestId()).textContent,
      ).toMatch(/cancel/i);
    });
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        `/api/v1/jobs/${jobID}/cancel`,
        expect.objectContaining({ method: "POST" }),
      );
    });
  });

  it("discards stale reference pack search responses", async () => {
    const initialResponse = deferred<Response>();
    const searchResponse = deferred<Response>();
    fetchMock.mockImplementation((input, init) => {
      const url = String(input);
      const method = (init?.method ?? "GET").toUpperCase();
      if (url === "/api/v1/reference-packs?limit=100" && method === "GET") {
        return initialResponse.promise;
      }
      if (
        url === "/api/v1/reference-packs?limit=100&search=identity" &&
        method === "GET"
      ) {
        return searchResponse.promise;
      }
      throw new Error(`unexpected fetch ${method} ${url}`);
    });

    render(<ReferencePackAdminPanel session={session(true)} />);
    fireEvent.change(screen.getByLabelText("Search reference packs"), {
      target: { value: "identity" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Search" }));

    searchResponse.resolve(
      jsonResponse(
        packListEnvelope([
          packResource({
            pack_key: "type_registry.identity",
            pack_version_state: "staged",
            active: false,
          }),
        ]),
      ),
    );
    expect(
      await screen.findByTestId(
        referencePackRowTestId("type_registry.identity", "1"),
      ),
    ).toBeTruthy();

    const staleResponse = jsonResponse(
      packListEnvelope([
        packResource({
          pack_key: "type_registry.host",
          pack_version_state: "verified_available",
          active: true,
        }),
      ]),
    );
    await act(async () => {
      initialResponse.resolve(staleResponse);
    });

    await act(async () => {});
    expect(
      screen.queryByTestId(referencePackRowTestId("type_registry.host", "1")),
    ).toBe(null);
    expect(
      screen.getByTestId(referencePackRowTestId("type_registry.identity", "1")),
    ).toBeTruthy();
  });

  it("retains accepted rows while searching, resets paging on Enter, and ignores stale terminal results", async () => {
    const appendResponse = deferred<Response>();
    const searchResponse = deferred<Response>();
    fetchMock.mockImplementation((input, init) => {
      const url = String(input);
      const method = (init?.method ?? "GET").toUpperCase();
      if (url === "/api/v1/reference-packs?limit=100" && method === "GET") {
        return Promise.resolve(
          jsonResponse(
            packListEnvelope(
              [packResource({ pack_key: "type_registry.host" })],
              {
                limit: 100,
                has_more: true,
                next_cursor: "cursor-a",
              },
            ),
          ),
        );
      }
      if (
        url === "/api/v1/reference-packs?cursor_token=cursor-a&limit=100" &&
        method === "GET"
      ) {
        return appendResponse.promise;
      }
      if (
        url === "/api/v1/reference-packs?limit=100&search=identity" &&
        method === "GET"
      ) {
        return searchResponse.promise;
      }
      throw new Error(`unexpected fetch ${method} ${url}`);
    });

    render(<ReferencePackAdminPanel session={session(true)} />);
    expect(
      await screen.findByTestId(
        referencePackRowTestId("type_registry.host", "1"),
      ),
    ).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Load more" }));
    fireEvent.change(screen.getByLabelText("Search reference packs"), {
      target: { value: "identity" },
    });
    fireEvent.submit(
      screen.getByRole("form", { name: "Reference pack catalog query" }),
    );

    expect(
      screen.getByTestId(referencePackListStatusTestId()).textContent,
    ).toBe("Searching reference packs");
    expect(
      screen.getByTestId(referencePackRowTestId("type_registry.host", "1")),
    ).toBeTruthy();
    await waitFor(() =>
      expect(
        fetchMock.mock.calls.some(
          ([input]) =>
            String(input) ===
            "/api/v1/reference-packs?limit=100&search=identity",
        ),
      ).toBe(true),
    );

    searchResponse.resolve(errorResponse("internal_error", 500));
    await waitFor(() => {
      expect(
        screen.getByTestId(referencePackErrorTestId()).textContent,
      ).toContain("request was rejected");
    });
    await act(async () => {
      appendResponse.resolve(
        jsonResponse(
          packListEnvelope([packResource({ pack_key: "type_registry.stale" })]),
        ),
      );
    });
    await act(async () => {});
    expect(
      screen.queryByTestId(referencePackRowTestId("type_registry.stale", "1")),
    ).toBeNull();
    expect(
      screen.getByTestId(referencePackRowTestId("type_registry.host", "1")),
    ).toBeTruthy();
    expect(
      screen.getByTestId(referencePackErrorTestId()).textContent,
    ).toContain("request was rejected");
  });

  it("clears protected list state and invalidates pending generations on authorization loss", async () => {
    const pendingResponse = deferred<Response>();
    fetchMock.mockImplementation((input, init) => {
      const url = String(input);
      const method = (init?.method ?? "GET").toUpperCase();
      if (url === "/api/v1/reference-packs?limit=100" && method === "GET") {
        return Promise.resolve(
          jsonResponse(
            packListEnvelope([
              packResource({ pack_key: "type_registry.host" }),
            ]),
          ),
        );
      }
      if (
        url === "/api/v1/reference-packs?limit=100&search=identity" &&
        method === "GET"
      ) {
        return pendingResponse.promise;
      }
      throw new Error(`unexpected fetch ${method} ${url}`);
    });

    const view = render(<ReferencePackAdminPanel session={session(true)} />);
    expect(
      await screen.findByTestId(
        referencePackRowTestId("type_registry.host", "1"),
      ),
    ).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Search reference packs"), {
      target: { value: "identity" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Search" }));

    view.rerender(<ReferencePackAdminPanel session={session(false)} />);
    expect(
      screen.getByTestId(referencePackAdminPanelTestId()).textContent,
    ).toContain("Deployment admin access is required");
    expect(
      screen.queryByTestId(referencePackRowTestId("type_registry.host", "1")),
    ).toBeNull();

    pendingResponse.resolve(
      jsonResponse(
        packListEnvelope([
          packResource({ pack_key: "type_registry.identity" }),
        ]),
      ),
    );
    await waitFor(() => {
      expect(
        screen.queryByTestId(
          referencePackRowTestId("type_registry.identity", "1"),
        ),
      ).toBeNull();
    });
  });

  it("rejects malformed successful Reference Pack responses", async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({
        data: { pack_versions: [{ pack_key: "incomplete" }] },
        meta: { request_id: "request-invalid" },
      }),
    );

    render(<ReferencePackAdminPanel session={session(true)} />);
    await waitFor(() => {
      expect(
        screen.getByTestId(referencePackErrorTestId()).textContent,
      ).toContain("could not be validated");
    });
    expect(
      screen.getByTestId(referencePackListStatusTestId()).textContent,
    ).toBe("Reference packs unavailable");
  });
});

function session(isDeploymentAdmin: boolean): SessionData {
  return {
    user_id: "22222222-2222-4222-8222-222222222222",
    display_name: "Operator",
    provider_type: "local",
    mfa_state: "satisfied",
    is_deployment_admin: isDeploymentAdmin,
    authenticated_at: "2026-05-24T00:00:00Z",
    idle_expires_at: "2026-05-24T01:00:00Z",
    absolute_expires_at: "2026-05-24T02:00:00Z",
    session_expires_at: "2026-05-24T01:00:00Z",
    memberships: [],
  };
}

function jobResource(
  jobID: string,
  status: string,
  cancelable: boolean,
  completed: number,
  total: number,
) {
  return {
    job_id: jobID,
    status,
    cancelable,
    scope: { kind: "deployment" },
    status_route: `/api/v1/jobs/${jobID}`,
    submitted_by_user_id: "22222222-2222-4222-8222-222222222222",
    submitted_at: "2026-05-24T00:00:00Z",
    // A Job is updated when it starts, so it never starts after its update.
    updated_at:
      status === "queued" ? "2026-05-24T00:00:00Z" : "2026-05-24T00:00:01Z",
    progress: { completed, total },
    started_at: status === "queued" ? null : "2026-05-24T00:00:01Z",
    finished_at: null,
    retained_until: null,
    result_summary: null,
    error_summary: null,
  };
}

function packResource(
  overrides: Parameters<typeof referencePackFixture>[0] = {},
) {
  return referencePackFixture(overrides);
}

function packListEnvelope(
  packVersions: ReturnType<typeof packResource>[],
  paging = { limit: 100, has_more: false, next_cursor: null as string | null },
) {
  return {
    data: { pack_versions: packVersions },
    meta: {
      request_id: "request-list",
      paging,
    },
  };
}
