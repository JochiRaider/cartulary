import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react";
import { createRef } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { WorkbookRecoveryNavigation } from "../../shared/workbookRecoveryNavigation";
import type {
  AuthorizationRecoveryPort,
  AuthorizationRecoveryResult,
} from "../../shared/workbookShellContracts";
import { deferred } from "../../testing/fetchMockTestSupport";
import { useWorkbookRecoveryFocus } from "../hooks/useWorkbookRecoveryFocus";
import { WorkbookIncidentAuthority } from "../runtime/WorkbookIncidentAuthority";
import type { WorkbookMutationRuntime } from "../runtime/WorkbookMutationRuntime";
import { WorkbookIncidentAccessNotice } from "./WorkbookIncidentAccessNotice";

afterEach(cleanup);

const checking =
  "Confirming access. Protected content is hidden and unsaved work is kept.";
const failure =
  "Access could not be confirmed. Checking continues automatically, and Retry is available.";
const unavailable = { kind: "unavailable", failure: "transient" } as const;

function authorityHarness() {
  const reads: ReturnType<typeof deferred<AuthorizationRecoveryResult>>[] = [];
  const recover = vi.fn<AuthorizationRecoveryPort["recover"]>(() => {
    const read = deferred<AuthorizationRecoveryResult>();
    reads.push(read);
    return read.promise;
  });
  const scheduled: (() => void)[] = [];
  let now = 0;
  const authority = new WorkbookIncidentAuthority(
    "incident-1",
    { recover },
    {
      clock: { now: () => now },
      scheduler: {
        scheduleDelay: (_delay, task) => {
          scheduled.push(task);
          return () => {
            const index = scheduled.indexOf(task);
            if (index >= 0) scheduled.splice(index, 1);
          };
        },
      },
    },
    { uncertain: () => {}, observed: () => {} },
  );
  /** Settles read `index` and lets the authority publish its outcome. */
  const settle = (index: number, result: AuthorizationRecoveryResult) =>
    act(async () => {
      reads[index]?.resolve(result);
    });
  /** Runs the scheduled retry once its delay has passed. */
  const runRetry = () =>
    act(async () => {
      now += 1_000;
      scheduled.shift()?.();
    });
  return { authority, recover, runRetry, settle };
}

const polite = () =>
  screen.getByRole("status", { name: "Incident access updates" });
const alert = () =>
  screen.getByRole("alert", { name: "Incident access alerts" });
const notice = () =>
  screen.queryByRole("region", { name: "Incident access check" });

describe("WorkbookIncidentAccessNotice", () => {
  it("announces a check once per episode and each failed check, and offers Retry only after a failure", async () => {
    const { authority, recover, runRetry, settle } = authorityHarness();
    render(<WorkbookIncidentAccessNotice authority={authority} />);
    expect(polite().textContent).toBe("");
    expect(alert().textContent).toBe("");
    expect(notice()).toBeNull();

    act(() => {
      void authority.reportUncertain(authority.getSnapshot().revision);
    });
    expect(polite().textContent).toBe(checking);
    expect(alert().textContent).toBe("");
    expect(notice()).toBeNull();

    // The first failed check is announced once and offers Retry.
    await settle(0, unavailable);
    expect(alert().textContent).toBe(failure);
    const announced = alert();
    expect(notice()?.textContent).toContain("Access could not be confirmed.");
    const retry = screen.getByRole("button", { name: "Retry" });
    expect(retry.getAttribute("aria-disabled")).toBe("false");

    // An automatic retry that fails again is the same failed check.
    await runRetry();
    expect(recover).toHaveBeenCalledTimes(2);
    await settle(1, unavailable);
    expect(alert()).toBe(announced);
    expect(polite().textContent).toBe(checking);

    // Retry checks at once; nothing more is offered while it runs.
    fireEvent.click(retry);
    expect(recover).toHaveBeenCalledTimes(3);
    expect(retry.getAttribute("aria-disabled")).toBe("true");
    expect(alert().textContent).toBe("");
    expect(notice()?.textContent).toContain("Checking access again…");
    fireEvent.click(retry);
    expect(recover).toHaveBeenCalledTimes(3);

    // Its failure is a new failed check and is announced again.
    await settle(2, unavailable);
    expect(alert()).not.toBe(announced);
    expect(alert().textContent).toBe(failure);
    expect(polite().textContent).toBe(checking);

    // Restoration removes the notice and announces nothing.
    await runRetry();
    await settle(3, { kind: "authorized", userId: "user-1", role: "editor" });
    expect(polite().textContent).toBe("");
    expect(alert().textContent).toBe("");
    expect(notice()).toBeNull();

    // A later episode is announced again.
    await act(async () => {
      void authority.reportUncertain(authority.getSnapshot().revision);
    });
    expect(polite().textContent).toBe(checking);
  });

  it("receives focus from the footer status after a failed check without starting session recovery", async () => {
    const { authority, settle } = authorityHarness();
    const noticeRef = createRef<HTMLElement>();
    render(
      <WorkbookIncidentAccessNotice
        authority={authority}
        noticeRef={noticeRef}
      />,
    );
    act(() => {
      void authority.reportUncertain(authority.getSnapshot().revision);
    });
    await settle(0, unavailable);
    const onSessionRecovery = vi.fn(async () => undefined);
    const navigation = new WorkbookRecoveryNavigation();
    // Replay is paused while access is uncertain; the access action still
    // routes to the notice rather than to session recovery.
    const runtime = {
      getSnapshot: () => ({ authPaused: true }),
    } as unknown as WorkbookMutationRuntime;
    const focus = renderHook(() =>
      useWorkbookRecoveryFocus({
        activeSurfaceRef: { current: null },
        runtime,
        onSessionRecovery,
        navigation,
        invokerRef: { current: null },
        incidentAccessNoticeRef: noticeRef,
      }),
    );
    act(() => {
      focus.result.current.activate(document.createElement("button"), {
        kind: "incident_access",
      });
    });
    expect(document.activeElement).toBe(notice());
    expect(onSessionRecovery).not.toHaveBeenCalled();
    navigation.dispose();
  });

  it("shows an episode already in progress at mount without announcing its earlier failure", async () => {
    const { authority, recover, settle } = authorityHarness();
    void authority.reportUncertain(authority.getSnapshot().revision);
    await settle(0, unavailable);
    expect(authority.getSnapshot().phase).toBe("retrying");

    render(<WorkbookIncidentAccessNotice authority={authority} />);
    expect(polite().textContent).toBe(checking);
    expect(alert().textContent).toBe("");
    expect(notice()).not.toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(recover).toHaveBeenCalledTimes(2);
    await settle(1, unavailable);
    expect(alert().textContent).toBe(failure);
  });
});
