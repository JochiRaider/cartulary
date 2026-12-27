import { reportBuilderEvidenceTestId } from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type {
  EvidenceCatalogItem,
  EvidenceCatalogPage,
} from "../../services/evidenceImageCatalog";
import type { EvidencePreviewClient } from "../../services/evidencePreviewClient";
import { BuilderContext } from "../builderContext";
import { incidentId } from "../model/deckModelTestSupport";
import { sha256Hex } from "../model/sha256";
import {
  builderServices,
  pngFile,
  renderInBuilder,
  stubIntersection,
} from "./drawerTestSupport";
import { ScreenshotPicker } from "./ScreenshotPicker";

const record = (n: number) =>
  `20000000-0000-4000-8000-${String(n).padStart(12, "0")}`;

const image = (
  n: number,
  overrides: Partial<EvidenceCatalogItem> = {},
): EvidenceCatalogItem => ({
  recordId: record(n),
  title: `Screenshot ${n}`,
  previewKind: "image_inline",
  rowVersion: 1,
  ineligible: null,
  ...overrides,
});

const page = (
  items: readonly EvidenceCatalogItem[],
  nextCursor: string | null = null,
): EvidenceCatalogPage => ({ kind: "page", items, nextCursor });

function previewsFor(
  answers: Record<string, "png" | "other-incident" | "quarantined">,
): EvidencePreviewClient {
  return {
    issue: vi.fn(async (recordId: string) => {
      const answer = answers[recordId];
      if (answer === "quarantined")
        return { kind: "refused", reason: "evidence_quarantined" } as const;
      return {
        kind: "issued",
        handle: {
          recordId,
          incidentId:
            answer === "other-incident"
              ? "10000000-0000-4000-8000-000000000009"
              : incidentId,
          previewKind: "image_inline",
          sha256: await sha256Hex(pngFile(4, 3)),
          href: `/handles/${recordId}`,
        },
      } as const;
    }),
    read: vi.fn(async () => ({ kind: "read", bytes: pngFile(4, 3) }) as const),
  };
}

describe("Report builder screenshot picker", () => {
  let intersection: ReturnType<typeof stubIntersection>;
  const urls: Blob[] = [];

  beforeEach(() => {
    intersection = stubIntersection();
    urls.length = 0;
    Object.defineProperty(URL, "createObjectURL", {
      configurable: true,
      value: (blob: Blob) => {
        urls.push(blob);
        return `blob:preview-${urls.length}`;
      },
    });
    Object.defineProperty(URL, "revokeObjectURL", {
      configurable: true,
      value: () => {},
    });
  });

  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("lists image evidence with titles, shows Evidence's reason for ineligible items and inserts only eligible images", async () => {
    const services = builderServices({
      evidence: {
        read: vi.fn(),
        page: vi.fn(async () =>
          page([
            image(1),
            image(2, {
              title: null,
              ineligible: "blob_pending",
            }),
            image(3, { previewKind: "pdf_inline", title: "Contract" }),
            image(4, {
              previewKind: null,
              title: "Disk image",
              ineligible: "unsupported_preview",
            }),
          ]),
        ),
      },
    });
    const onPick = vi.fn();
    renderInBuilder(<ScreenshotPicker onPick={onPick} />, services);
    const insert = await screen.findByRole("button", {
      name: "Insert Screenshot 1",
    });
    expect(screen.getByText("Untitled evidence")).toBeTruthy();
    expect(
      screen.getByText("The evidence file's upload is not complete."),
    ).toBeTruthy();
    expect(screen.queryByText("Contract")).toBeNull();
    expect(screen.queryByText("Disk image")).toBeNull();
    expect(screen.getAllByRole("button")).toEqual([insert]);
    fireEvent.click(insert);
    expect(onPick).toHaveBeenCalledWith(record(1));
    expect(services.evidence.page).toHaveBeenCalledWith(
      incidentId,
      null,
      expect.any(AbortSignal),
      "",
    );

    fireEvent.click(
      screen.getByRole("checkbox", {
        name: "Show evidence that is not an image",
      }),
    );
    expect(screen.getByText("Contract")).toBeTruthy();
    expect(screen.getByText("Disk image")).toBeTruthy();
    expect(screen.getAllByRole("button")).toEqual([insert]);
    expect(
      screen
        .getByTestId(reportBuilderEvidenceTestId(record(3)))
        .closest("button"),
    ).toBeNull();
  });

  it("keeps attached order but uses the newest evidence eligibility regardless of arrival order", async () => {
    for (const linkedFirst of [false, true]) {
      for (const latest of [
        image(1, {
          rowVersion: 2,
          title: "Blocked",
          ineligible: "evidence_quarantined",
        }),
        image(1, { rowVersion: 2, title: "Other", previewKind: "pdf_inline" }),
        image(1, { rowVersion: 2, title: "Fresh" }),
      ]) {
        let attach!: (value: EvidenceCatalogPage) => void;
        let list!: (value: EvidenceCatalogPage) => void;
        const evidence = {
          page: () =>
            new Promise<EvidenceCatalogPage>((resolve) => {
              list = resolve;
            }),
          read: () =>
            new Promise<EvidenceCatalogPage>((resolve) => {
              attach = resolve;
            }),
        };
        const older = image(1, {
          ineligible: latest.title === "Fresh" ? "blob_pending" : null,
        });
        const onPick = vi.fn(),
          onDragItem = vi.fn();
        renderInBuilder(
          <ScreenshotPicker
            first={[record(1)]}
            firstHeading="Attached"
            onPick={onPick}
            onDragItem={onDragItem}
          />,
          builderServices({ evidence }),
        );
        const ordinary = () => list(page([latest]));
        const linked = () => attach(page([older]));
        await act(async () => {
          (linkedFirst ? linked : ordinary)();
        });
        await act(async () => {
          (linkedFirst ? ordinary : linked)();
        });
        expect(screen.queryByText("Screenshot 1")).toBeNull();
        if (latest.title === "Other")
          expect(screen.queryByText("Other")).toBeNull();
        else if (latest.title === "Blocked") {
          const row = screen.getByText("Blocked");
          expect(row.closest("button")).toBeNull();
          fireEvent.click(row);
          fireEvent.dragStart(row);
          expect(onPick).not.toHaveBeenCalled();
          expect(onDragItem).not.toHaveBeenCalled();
        } else {
          const insert = screen.getByRole("button", { name: "Insert Fresh" });
          expect(insert.closest("section")?.getAttribute("aria-label")).toBe(
            "Attached",
          );
          expect(insert.draggable).toBe(true);
        }
        cleanup();
      }
    }
  });

  it("retries a temporarily unavailable preview independently of the list", async () => {
    const previews = previewsFor({ [record(1)]: "png" });
    vi.mocked(previews.read).mockResolvedValueOnce({ kind: "temporary" });
    const evidence = {
      read: vi.fn(),
      page: vi.fn(async () => page([image(1)])),
    };
    const onPick = vi.fn();
    renderInBuilder(
      <ScreenshotPicker onPick={onPick} />,
      builderServices({ previews, evidence }),
    );
    await screen.findByText("Loading preview");
    await act(async () => intersection.reveal());
    fireEvent.click(await screen.findByText("Retry preview of Screenshot 1"));
    await waitFor(() => expect(urls).toHaveLength(1));
    expect(onPick).not.toHaveBeenCalled();
    expect(evidence.page).toHaveBeenCalledOnce();
  });

  it("reads a preview only once its item scrolls into view and shows it in the stored grid or Evidence's reason", async () => {
    const previews = previewsFor({
      [record(1)]: "png",
      [record(2)]: "other-incident",
      [record(3)]: "quarantined",
    });
    const services = builderServices({
      previews,
      evidence: {
        read: vi.fn(),
        page: vi.fn(async () => page([image(1), image(2), image(3)])),
      },
    });
    const { container } = renderInBuilder(
      <ScreenshotPicker onPick={vi.fn()} />,
      services,
    );
    await screen.findByRole("button", { name: "Insert Screenshot 1" });
    expect(screen.getAllByText("Loading preview")).toHaveLength(3);
    expect(previews.issue).not.toHaveBeenCalled();
    expect(intersection.observed()).toBe(3);

    await act(async () =>
      intersection.reveal(
        (element) =>
          element.closest("button")?.getAttribute("data-testid") ===
          reportBuilderEvidenceTestId(record(1)),
      ),
    );
    await waitFor(() =>
      expect(container.querySelector("img")?.getAttribute("src")).toBe(
        "blob:preview-1",
      ),
    );
    expect(previews.issue).toHaveBeenCalledTimes(1);
    expect(urls[0]?.type).toBe("image/png");

    await act(async () => intersection.reveal());
    expect(
      await screen.findByText("The evidence record is not in this incident."),
    ).toBeTruthy();
    expect(
      await screen.findByText("The evidence is quarantined."),
    ).toBeTruthy();
    expect(previews.issue).toHaveBeenCalledTimes(3);
    // The other incident's file is never read.
    expect(previews.read).toHaveBeenCalledTimes(1);

    const revoked = vi.spyOn(URL, "revokeObjectURL");
    const images = services.slideView.images;
    const issue = vi.mocked(previews.issue);
    let finish!: () => void;
    const late = new Promise<void>((resolve) => {
      finish = resolve;
    });
    const original = issue.getMockImplementation();
    if (!original) throw new Error("Missing preview mock");
    issue.mockImplementationOnce(async (id, signal) => {
      await late;
      return original(id, signal);
    });
    act(() => images.forget(new Set([record(1)])));
    expect(container.querySelector("img")).toBeNull();
    expect(revoked).toHaveBeenCalledWith("blob:preview-1");
    const stale = issue.mock.calls.at(-1)?.[1];
    issue.mockResolvedValueOnce({
      kind: "refused",
      reason: "evidence_quarantined",
    });
    await act(async () => images.forget("every"));
    expect(stale?.aborted).toBe(true);
    await act(async () => finish());
    expect(screen.getAllByText("The evidence is quarantined.")).toHaveLength(2);
    expect(container.querySelector("img")).toBeNull();
    expect(urls).toHaveLength(1);
    await act(async () => images.forget(new Set([record(1)])));
    await waitFor(() =>
      expect(container.querySelector("img")?.src).toBe("blob:preview-2"),
    );
    // Insertion and replacement ask again, independently of collaboration.
    issue.mockResolvedValueOnce({ kind: "failed" });
    await act(async () => {
      await images.currentFile(record(1));
    });
    expect(container.querySelector("img")).toBeTruthy();
    issue.mockResolvedValueOnce({
      kind: "refused",
      reason: "evidence_quarantined",
    });
    await act(async () => {
      await images.currentFile(record(1));
    });
    expect(container.querySelector("img")).toBeNull();
    expect(revoked).toHaveBeenCalledWith("blob:preview-2");
    await act(async () => {
      await images.currentFile(record(1));
    });
    await waitFor(() =>
      expect(container.querySelector("img")?.src).toBe("blob:preview-3"),
    );
    act(() => images.close());
    expect(container.querySelector("img")).toBeNull();
    expect(revoked).toHaveBeenCalledWith("blob:preview-3");
    revoked.mockRestore();
  });

  it("pages with Show more, reads pages without images on its own up to five and keeps focus on its command", async () => {
    const pages: Record<string, EvidenceCatalogPage> = {
      start: page([image(1)], "a"),
      a: page([image(2, { previewKind: "text_inline" })], "b"),
      b: page([image(3)], "c"),
      c: page([], "d"),
      d: page([], "e"),
      e: page([], "f"),
      f: page([], "g"),
      g: page([], "h"),
      h: page([image(9)]),
    };
    const services = builderServices({
      evidence: {
        read: vi.fn(),
        page: vi.fn(
          async (_incident, cursor) => pages[cursor ?? "start"] ?? page([]),
        ),
      },
    });
    renderInBuilder(<ScreenshotPicker onPick={vi.fn()} />, services);
    await screen.findByRole("button", { name: "Insert Screenshot 1" });
    fireEvent.click(screen.getByRole("button", { name: "Show more" }));
    // Page a adds no image, so page b is read with it.
    await screen.findByRole("button", { name: "Insert Screenshot 3" });
    expect(services.evidence.page).toHaveBeenCalledTimes(3);

    fireEvent.click(screen.getByRole("button", { name: "Show more" }));
    await waitFor(() =>
      expect(services.evidence.page).toHaveBeenCalledTimes(8),
    );
    // Five quiet pages: the picker stops and offers Show more again.
    expect(
      (await screen.findByRole("button", { name: "Show more" })).hasAttribute(
        "disabled",
      ),
    ).toBe(false);
    expect(screen.queryByText("Screenshot 9")).toBeNull();

    const more = screen.getByRole("button", { name: "Show more" });
    act(() => more.focus());
    fireEvent.click(more);
    const last = await screen.findByRole("button", {
      name: "Insert Screenshot 9",
    });
    // The last page arrived. No item takes focus: the command keeps it,
    // unavailable, until focus departs.
    expect(document.activeElement).toBe(more);
    expect(more.getAttribute("aria-disabled")).toBe("true");
    act(() => last.focus());
    expect(screen.queryByRole("button", { name: "Show more" })).toBeNull();
  });

  it("shows loading, a failure with Retry, an empty incident and a refusal that asks the workspace to confirm access", async () => {
    let answer: EvidenceCatalogPage = { kind: "failed" };
    let release: () => void = () => {};
    const services = builderServices({
      evidence: {
        read: vi.fn(),
        page: vi.fn(
          () =>
            new Promise<EvidenceCatalogPage>((resolve) => {
              release = () => resolve(answer);
            }),
        ),
      },
    });
    renderInBuilder(<ScreenshotPicker onPick={vi.fn()} />, services);
    expect(screen.getByRole("status").textContent).toBe("Loading evidence");
    await act(async () => release());
    expect(screen.getByText("Evidence could not be loaded.")).toBeTruthy();

    answer = { kind: "temporary" };
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await act(async () => release());
    expect(screen.getByText(/temporarily unavailable/)).toBeTruthy();
    answer = page([image(1, { previewKind: "text_inline" })]);
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await act(async () => release());
    expect(screen.getByRole("status").textContent).toBe(
      "This incident has no screenshots in its evidence.",
    );

    const refused = builderServices({
      evidence: {
        page: vi.fn(async () => ({ kind: "refused" }) as const),
        read: vi.fn(),
      },
    });
    const picker = (accessSuspended: boolean) => (
      <BuilderContext.Provider value={{ ...refused, accessSuspended }}>
        <ScreenshotPicker onPick={vi.fn()} first={[record(2)]} />
      </BuilderContext.Provider>
    );
    vi.mocked(refused.evidence.read)
      .mockResolvedValueOnce({ kind: "refused" })
      .mockResolvedValue(page([image(2)]));
    const opened = render(picker(false));
    expect(
      await screen.findByText("You no longer have access to this evidence."),
    ).toBeTruthy();
    opened.rerender(picker(true));
    expect(refused.evidence.page).toHaveBeenCalledTimes(1);
    expect(refused.evidence.read).toHaveBeenCalledTimes(1);
    vi.mocked(refused.evidence.page).mockResolvedValue(page([image(1)]));
    opened.rerender(picker(false));
    expect(await screen.findByText("Screenshot 1")).toBeTruthy();
    expect(await screen.findByText("Screenshot 2")).toBeTruthy();
    // The client reports each refusal once, never through a later callback.
    expect(refused.onAuthorizationDenied).not.toHaveBeenCalled();
  });
});
