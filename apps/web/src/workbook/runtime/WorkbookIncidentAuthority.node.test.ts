import { describe, expect, it, vi } from "vitest";
import type {
  AuthorizationRecoveryPort,
  AuthorizationRecoveryResult,
} from "../../shared/workbookShellContracts";
import { deferred } from "../../testing/fetchMockTestSupport";
import { workspaceDenialReport } from "../mutations/workbookMutationAuthority";
import { WorkbookIncidentAuthority } from "./WorkbookIncidentAuthority";

const incidentId = "10000000-0000-4000-8000-000000000001";
const editor = {
  kind: "authorized",
  userId: "user-1",
  role: "editor",
} as const;
const reviewer = {
  kind: "authorized",
  userId: "user-1",
  role: "reviewer",
} as const;

function harness(recover = vi.fn<AuthorizationRecoveryPort["recover"]>()) {
  const scheduled: { delay: number; task: () => void; cancelled: boolean }[] =
    [];
  const effects = { uncertain: vi.fn(), observed: vi.fn() };
  const losses: string[] = [];
  let now = 0;
  const authority = new WorkbookIncidentAuthority(
    incidentId,
    { recover },
    {
      clock: { now: () => now },
      scheduler: {
        scheduleDelay: (delay, task) => {
          const entry = { delay, task, cancelled: false };
          scheduled.push(entry);
          return () => {
            entry.cancelled = true;
          };
        },
      },
    },
    effects,
  );
  const unsubscribe = authority.subscribeLoss((loss) => losses.push(loss));
  const advance = (ms: number) => {
    now += ms;
  };
  return {
    advance,
    authority,
    effects,
    losses,
    recover,
    scheduled,
    unsubscribe,
  };
}

describe("WorkbookIncidentAuthority", () => {
  it("shares one authoritative read among concurrent uncertainty reports and settles the whole incident", async () => {
    const read = deferred<AuthorizationRecoveryResult>();
    const { authority, effects, recover } = harness(
      vi.fn<AuthorizationRecoveryPort["recover"]>(() => read.promise),
    );
    const first = authority.reportUncertain(authority.getSnapshot().revision);
    const second = authority.reportUncertain(authority.getSnapshot().revision);
    expect(recover).toHaveBeenCalledOnce();
    expect(recover.mock.calls[0]?.[0].incidentId).toBe(incidentId);
    expect(effects.uncertain).toHaveBeenCalledTimes(2);
    expect(authority.getSnapshot().phase).toBe("checking");
    expect(effects.observed).not.toHaveBeenCalled();
    read.resolve(editor);
    await Promise.all([first, second]);
    expect(authority.getSnapshot()).toEqual({
      phase: "accepted",
      observation: { userId: "user-1", role: "editor" },
      loss: null,
      revision: 1,
    });
    expect(effects.observed).toHaveBeenCalledOnce();
  });

  it("drops an obsolete read when a terminal envelope observes loss", async () => {
    const refreshed = harness();
    const reporter = {
      revision: () => refreshed.authority.getSnapshot().revision,
      reportUncertain: vi.fn(),
    };
    const stale = workspaceDenialReport(reporter);
    refreshed.recover.mockResolvedValueOnce(editor);
    await refreshed.authority.refresh();
    expect(stale()).toBe("obsolete");
    expect(reporter.reportUncertain).not.toHaveBeenCalled();
    expect(workspaceDenialReport(reporter)()).toBe("reported");
    expect(reporter.reportUncertain).toHaveBeenCalledWith(1);
    refreshed.authority.dispose();

    const read = deferred<AuthorizationRecoveryResult>();
    const { authority, effects, losses, recover } = harness(
      vi.fn<AuthorizationRecoveryPort["recover"]>(() => read.promise),
    );
    const pending = authority.refresh();
    const signal = recover.mock.calls[0]?.[0].signal;
    authority.observeLoss("session");
    expect(signal?.aborted).toBe(true);
    read.resolve(reviewer);
    await pending;
    expect(authority.getSnapshot()).toMatchObject({
      phase: "lost",
      observation: null,
      loss: "session",
      revision: 1,
    });
    expect(losses).toEqual(["session"]);
    expect(effects.observed).not.toHaveBeenCalled();

    // A report that began under an older observation is obsolete.
    await authority.reportUncertain(0);
    expect(effects.uncertain).not.toHaveBeenCalled();
    expect(recover).toHaveBeenCalledOnce();
  });

  it("answers recovery requests from the shared read so callers never write authority back", async () => {
    const read = deferred<AuthorizationRecoveryResult>();
    const recover = vi
      .fn<AuthorizationRecoveryPort["recover"]>()
      .mockReturnValueOnce(read.promise)
      .mockResolvedValueOnce({ kind: "unavailable", failure: "transient" })
      .mockResolvedValueOnce({ kind: "access_lost" });
    const { authority, effects } = harness(recover);
    const signal = new AbortController().signal;
    const first = authority.recover({ incidentId, signal });
    const joined = authority.recover({ incidentId, signal });
    expect(recover).toHaveBeenCalledOnce();
    read.resolve(reviewer);
    const authorized = {
      kind: "authorized",
      userId: "user-1",
      role: "reviewer",
    };
    await expect(first).resolves.toEqual(authorized);
    await expect(joined).resolves.toEqual(authorized);
    expect(effects.observed).toHaveBeenCalledOnce();
    expect(effects.uncertain).not.toHaveBeenCalled();

    // A failed read leaves the observation and answers unavailable.
    await expect(authority.recover({ incidentId, signal })).resolves.toEqual({
      kind: "unavailable",
      failure: "transient",
    });
    expect(authority.getSnapshot()).toMatchObject({
      phase: "accepted",
      revision: 1,
    });
    await expect(authority.recover({ incidentId, signal })).resolves.toEqual({
      kind: "access_lost",
    });

    // Another incident's request and a stopped wait read nothing.
    const stopped = new AbortController();
    stopped.abort();
    await expect(
      authority.recover({ incidentId: "other", signal }),
    ).resolves.toEqual({ kind: "cancelled" });
    await expect(
      authority.recover({ incidentId, signal: stopped.signal }),
    ).resolves.toEqual({ kind: "cancelled" });
    expect(recover).toHaveBeenCalledTimes(3);
  });

  it("retries failed reads only while authorization is uncertain and spaces uncertainty reads on the same schedule", async () => {
    const recover = vi
      .fn<AuthorizationRecoveryPort["recover"]>()
      .mockResolvedValueOnce({ kind: "unavailable", failure: "transient" })
      .mockRejectedValueOnce(new TypeError("offline"))
      .mockResolvedValueOnce(editor)
      .mockResolvedValueOnce(reviewer)
      .mockResolvedValueOnce({ kind: "unavailable", failure: "transient" })
      .mockResolvedValueOnce(editor);
    const { advance, authority, scheduled } = harness(recover);

    // A failed refresh establishes nothing and does not retry.
    await authority.refresh();
    expect(authority.getSnapshot().phase).toBe("unobserved");
    expect(scheduled).toHaveLength(0);

    // A thrown read counts as a transient failure while uncertain.
    await authority.reportUncertain(authority.getSnapshot().revision);
    expect(authority.getSnapshot().phase).toBe("retrying");
    expect(scheduled).toHaveLength(1);
    expect(scheduled[0]?.delay).toBe(1_000);
    advance(1_000);
    scheduled[0]?.task();
    await vi.waitFor(() =>
      expect(authority.getSnapshot().phase).toBe("accepted"),
    );
    expect(recover).toHaveBeenCalledTimes(3);
    expect(scheduled).toHaveLength(1);

    // A reporter that fails again after an authorized observation waits for
    // the schedule; reports in the meantime share the deferred read.
    advance(400);
    const first = authority.reportUncertain(authority.getSnapshot().revision);
    const second = authority.reportUncertain(authority.getSnapshot().revision);
    expect(authority.getSnapshot().phase).toBe("checking");
    expect(recover).toHaveBeenCalledTimes(3);
    expect(scheduled).toHaveLength(2);
    expect(scheduled[1]?.delay).toBe(600);
    advance(600);
    scheduled[1]?.task();
    await Promise.all([first, second]);
    expect(recover).toHaveBeenCalledTimes(4);
    expect(authority.getSnapshot()).toMatchObject({
      phase: "accepted",
      observation: { role: "reviewer" },
    });

    // Only a failed check offers the explicit retry, which checks at once and
    // replaces the scheduled retry.
    await authority.retry();
    expect(recover).toHaveBeenCalledTimes(4);
    advance(1_000);
    await authority.reportUncertain(authority.getSnapshot().revision);
    expect(authority.getSnapshot().phase).toBe("retrying");
    expect(scheduled).toHaveLength(3);
    const retried = authority.retry();
    expect(authority.getSnapshot().phase).toBe("checking");
    expect(scheduled[2]?.cancelled).toBe(true);
    await retried;
    expect(recover).toHaveBeenCalledTimes(6);
    expect(authority.getSnapshot().phase).toBe("accepted");
    expect(scheduled).toHaveLength(3);
  });

  it("backs off checks that work repeats after each unchanged confirmation until access or the view changes", async () => {
    const recover = vi
      .fn<AuthorizationRecoveryPort["recover"]>()
      .mockResolvedValue(editor);
    const { advance, authority, scheduled } = harness(recover);
    await authority.refresh();

    // The first check reads at once and confirms unchanged access.
    await authority.reportUncertain(authority.getSnapshot().revision);
    expect(recover).toHaveBeenCalledTimes(2);
    expect(scheduled).toHaveLength(0);

    // Work started after each confirmation is denied again: each check waits
    // twice as long as the last, up to 30 s. A report during a check joins it.
    const delays: number[] = [];
    for (let check = 0; check < 6; check++) {
      advance(100);
      const pending = authority.reportUncertain(
        authority.getSnapshot().revision,
      );
      if (check === 0)
        void authority.reportUncertain(authority.getSnapshot().revision);
      const entry = scheduled.at(-1);
      if (!entry) throw new Error("A repeated check waits for the schedule.");
      delays.push(entry.delay);
      advance(entry.delay);
      entry.task();
      await pending;
    }
    expect(delays).toEqual([1_900, 3_900, 7_900, 15_900, 29_900, 29_900]);
    expect(scheduled).toHaveLength(6);
    expect(recover).toHaveBeenCalledTimes(8);

    // Moving to another view returns to the bounded schedule, and a check
    // deferred longer than that starts on it.
    advance(100);
    const moved = authority.reportUncertain(authority.getSnapshot().revision);
    expect(scheduled.at(-1)?.delay).toBe(29_900);
    authority.activeViewChanged();
    expect(scheduled.at(-2)?.cancelled).toBe(true);
    expect(scheduled.at(-1)?.delay).toBe(900);
    advance(900);
    scheduled.at(-1)?.task();
    await moved;
    expect(recover).toHaveBeenCalledTimes(9);
    advance(100);
    recover.mockResolvedValueOnce(reviewer);
    const restarted = authority.reportUncertain(
      authority.getSnapshot().revision,
    );
    expect(scheduled.at(-1)?.delay).toBe(1_900);
    advance(1_900);
    scheduled.at(-1)?.task();
    await restarted;

    // A check that changes access ends the repetition.
    expect(authority.getSnapshot().observation?.role).toBe("reviewer");
    advance(100);
    const changed = authority.reportUncertain(authority.getSnapshot().revision);
    expect(scheduled.at(-1)?.delay).toBe(900);
    advance(900);
    scheduled.at(-1)?.task();
    await changed;
    expect(recover).toHaveBeenCalledTimes(11);
  });

  it("checks freshness through the shared read without suspending and waits for the bounded schedule while uncertain", async () => {
    const shared = deferred<AuthorizationRecoveryResult>();
    const stopped = deferred<AuthorizationRecoveryResult>();
    const recover = vi
      .fn<AuthorizationRecoveryPort["recover"]>()
      .mockResolvedValueOnce(editor)
      .mockReturnValueOnce(shared.promise)
      .mockResolvedValueOnce({ kind: "unavailable", failure: "transient" })
      .mockReturnValueOnce(stopped.promise)
      .mockResolvedValueOnce({ kind: "unavailable", failure: "transient" })
      .mockResolvedValueOnce(reviewer)
      .mockResolvedValueOnce({ kind: "access_lost" });
    const { advance, authority, effects, scheduled } = harness(recover);
    await authority.refresh();
    const accepted = authority.getSnapshot().revision;

    // Concurrent checks share one read; they hold nothing and suspend nothing.
    const checks = [
      authority.observeCurrent(new AbortController().signal),
      authority.observeCurrent(new AbortController().signal),
    ];
    expect(recover).toHaveBeenCalledTimes(2);
    shared.resolve(editor);
    expect(await Promise.all(checks)).toEqual([true, true]);
    expect(authority.getSnapshot()).toMatchObject({
      phase: "accepted",
      revision: accepted + 1,
    });
    expect(effects.uncertain).not.toHaveBeenCalled();

    // A failed check refuses without assuming loss, suspending or retrying.
    expect(await authority.observeCurrent(new AbortController().signal)).toBe(
      false,
    );
    expect(authority.getSnapshot()).toMatchObject({
      phase: "accepted",
      revision: accepted + 1,
    });
    expect(scheduled).toHaveLength(0);

    // A stopped check stops only its own wait; the shared read still settles.
    const controller = new AbortController();
    const waiting = authority.observeCurrent(controller.signal);
    controller.abort();
    expect(await waiting).toBe(false);
    stopped.resolve(editor);
    await vi.waitFor(() =>
      expect(authority.getSnapshot().revision).toBe(accepted + 2),
    );

    // While uncertain, a check joins the scheduled read instead of reading.
    advance(1_000);
    await authority.reportUncertain(authority.getSnapshot().revision);
    expect(authority.getSnapshot().phase).toBe("retrying");
    const uncertain = authority.observeCurrent(new AbortController().signal);
    expect(recover).toHaveBeenCalledTimes(5);
    expect(scheduled).toHaveLength(1);
    advance(1_000);
    scheduled[0]?.task();
    expect(await uncertain).toBe(true);
    expect(authority.getSnapshot().observation?.role).toBe("reviewer");

    // An observation that finds loss is not a fresh authorization.
    expect(await authority.observeCurrent(new AbortController().signal)).toBe(
      false,
    );
    expect(authority.getSnapshot().phase).toBe("lost");
  });

  it("publishes incident access and session loss to loss listeners", async () => {
    const recover = vi
      .fn<AuthorizationRecoveryPort["recover"]>()
      .mockResolvedValueOnce(editor)
      .mockResolvedValueOnce({ kind: "session_lost" })
      .mockResolvedValueOnce({ kind: "access_lost" })
      .mockResolvedValueOnce({ kind: "access_lost" });
    const { authority, effects, losses, unsubscribe } = harness(recover);
    await authority.refresh();
    expect(effects.observed).toHaveBeenCalledOnce();

    // Session loss keeps the observation; the application owns the session.
    await authority.refresh();
    expect(authority.getSnapshot()).toMatchObject({
      phase: "lost",
      loss: "session",
      observation: { role: "editor" },
    });
    expect(effects.observed).toHaveBeenCalledOnce();
    expect(losses).toEqual(["session"]);

    // Losing incident access settles the incident without the observation.
    await authority.reportUncertain(authority.getSnapshot().revision);
    expect(authority.getSnapshot()).toMatchObject({
      phase: "lost",
      loss: "incident_access",
      observation: null,
    });
    expect(effects.observed).toHaveBeenCalledTimes(2);
    expect(losses).toEqual(["session", "incident_access"]);

    unsubscribe();
    await authority.refresh();
    expect(losses).toEqual(["session", "incident_access"]);
  });

  it("forgets the observation when the session is replaced and stops after disposal", async () => {
    const read = deferred<AuthorizationRecoveryResult>();
    const recover = vi
      .fn<AuthorizationRecoveryPort["recover"]>()
      .mockResolvedValueOnce(editor)
      .mockReturnValueOnce(read.promise)
      .mockResolvedValueOnce({ kind: "unavailable", failure: "transient" });
    const { authority, effects, scheduled } = harness(recover);
    await authority.refresh();
    const pending = authority.refresh();
    authority.forget();
    expect(authority.getSnapshot()).toEqual({
      phase: "unobserved",
      observation: null,
      loss: null,
      revision: 2,
    });
    read.resolve(reviewer);
    await pending;
    expect(authority.getSnapshot().observation).toBeNull();

    await authority.reportUncertain(authority.getSnapshot().revision);
    expect(scheduled).toHaveLength(1);
    const listener = vi.fn();
    authority.subscribe(listener);
    authority.dispose();
    expect(scheduled[0]?.cancelled).toBe(true);
    await authority.reportUncertain(authority.getSnapshot().revision);
    await authority.refresh();
    authority.observeLoss("session");
    authority.forget();
    expect(recover).toHaveBeenCalledTimes(3);
    expect(effects.uncertain).toHaveBeenCalledOnce();
    expect(listener).not.toHaveBeenCalled();
  });
});
