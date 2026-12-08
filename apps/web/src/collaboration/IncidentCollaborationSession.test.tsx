import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { useEffect, useRef } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  type IncidentCollaborationEvent,
  IncidentCollaborationSession,
  useIncidentCollaborationSession,
} from "./IncidentCollaborationSession";

class FakeWebSocket {
  static readonly OPEN = 1;
  static instances: FakeWebSocket[] = [];
  readonly sent: string[] = [];
  readyState = 0;
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  onclose: ((event: { code: number; reason: string }) => void) | null = null;
  onerror: (() => void) | null = null;

  constructor(readonly url: string) {
    FakeWebSocket.instances.push(this);
  }

  send(payload: string) {
    this.sent.push(payload);
  }

  close() {
    this.readyState = 3;
  }
}

function expectClientEnvelope(
  raw: string | undefined,
  incidentId: string,
  emittedAt: string,
) {
  const message = JSON.parse(raw ?? "{}");
  expect(Object.keys(message).sort()).toEqual([
    "emitted_at",
    "incident_id",
    "payload",
    "type",
  ]);
  expect(message).toMatchObject({
    incident_id: incidentId,
    emitted_at: emittedAt,
  });
  expect(message.payload).toBeTypeOf("object");
  expect(message.payload).not.toBeNull();
  expect(Array.isArray(message.payload)).toBe(false);
}

let serverEventOrdinal = 0;

function serverMessage(message: Record<string, unknown>) {
  serverEventOrdinal += 1;
  return {
    emitted_at: "2026-07-13T12:00:00Z",
    event_id: `event-${serverEventOrdinal}`,
    incident_id: "incident-1",
    ...message,
  };
}

function Consumer({
  onEvent,
  sheetId,
}: {
  readonly onEvent: (event: IncidentCollaborationEvent) => void;
  readonly sheetId: string;
}) {
  const session = useIncidentCollaborationSession();
  useEffect(() => session.subscribe(onEvent), [onEvent, session]);
  useEffect(() => {
    session.publishPresence({
      sheet_ref: { kind: "view_schema", id: sheetId },
      mode: "viewing",
    });
  }, [session, sheetId]);
  return null;
}

function ResetProbe({
  onEvent,
}: {
  readonly onEvent: (event: IncidentCollaborationEvent) => void;
}) {
  const session = useIncidentCollaborationSession();
  const generationRef = useRef<number | null>(null);
  useEffect(
    () =>
      session.subscribe((event) => {
        if (event.kind === "reset_required") {
          generationRef.current = event.generation;
        }
        onEvent(event);
      }),
    [onEvent, session],
  );
  return (
    <button
      onClick={() => {
        if (generationRef.current !== null) {
          session.completeReset(generationRef.current);
        }
      }}
      type="button"
    >
      {session.status}
    </button>
  );
}

describe("IncidentCollaborationSession", () => {
  // Reconnect delays use full jitter (REQ-03-299a); pin the draw so timing
  // assertions are deterministic. Tests that exercise jitter override it.
  beforeEach(() => {
    vi.spyOn(Math, "random").mockReturnValue(0);
  });
  afterEach(() => {
    cleanup();
    FakeWebSocket.instances = [];
    serverEventOrdinal = 0;
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("backs off server-initiated reconnects with full jitter and resets after hello (REQ-03-299a)", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-07-13T12:00:00Z"));
    vi.stubGlobal("WebSocket", FakeWebSocket);
    vi.spyOn(Math, "random").mockReturnValue(0.999);
    render(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <Consumer onEvent={vi.fn()} sheetId="timeline" />
      </IncidentCollaborationSession>,
    );
    const open = (index: number) => {
      const socket = FakeWebSocket.instances[index];
      act(() => {
        if (socket) socket.readyState = FakeWebSocket.OPEN;
        socket?.onopen?.();
      });
      return socket;
    };
    const closeGoingAway = (index: number) =>
      act(() =>
        FakeWebSocket.instances[index]?.onclose?.({ code: 1001, reason: "" }),
      );
    const advance = (ms: number) => act(() => vi.advanceTimersByTime(ms));

    // First server-initiated close: the delay is drawn below the 1 s bound.
    open(0);
    closeGoingAway(0);
    advance(998);
    expect(FakeWebSocket.instances).toHaveLength(1);
    advance(1);
    expect(FakeWebSocket.instances).toHaveLength(2);

    // A second consecutive failure doubles the bound to 2 s.
    open(1);
    closeGoingAway(1);
    advance(1_997);
    expect(FakeWebSocket.instances).toHaveLength(2);
    advance(1);
    expect(FakeWebSocket.instances).toHaveLength(3);

    // An accepted hello resets the backoff to the 1 s bound.
    const third = open(2);
    act(() => {
      third?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "hello_ack",
            payload: {
              connection_id: "connection-3",
              resume_token: "resume-3",
              server_time: "2026-07-13T12:00:03Z",
              heartbeat_interval_ms: 15_000,
              presence_ttl_ms: 45_000,
              resume_window_ms: 300_000,
            },
          }),
        ),
      });
    });
    closeGoingAway(2);
    advance(998);
    expect(FakeWebSocket.instances).toHaveLength(3);
    advance(1);
    expect(FakeWebSocket.instances).toHaveLength(4);
  });

  it("reports an attempt that closes before its socket opens and keeps reconnecting", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-07-13T12:00:00Z"));
    vi.stubGlobal("WebSocket", FakeWebSocket);
    vi.spyOn(Math, "random").mockReturnValue(0.999);
    const onEvent = vi.fn<(event: IncidentCollaborationEvent) => void>();
    render(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <Consumer onEvent={onEvent} sheetId="timeline" />
      </IncidentCollaborationSession>,
    );
    const unopenedCloses = () =>
      onEvent.mock.calls.filter(
        ([event]) => event.kind === "closed_before_open",
      ).length;

    // A refused upgrade reaches the browser as an abnormal close before open.
    act(() => {
      FakeWebSocket.instances[0]?.onerror?.();
      FakeWebSocket.instances[0]?.onclose?.({ code: 1006, reason: "" });
    });
    expect(unopenedCloses()).toBe(1);
    // The backoff is unchanged: the next attempt waits below the 1 s bound.
    act(() => vi.advanceTimersByTime(998));
    expect(FakeWebSocket.instances).toHaveLength(1);
    act(() => vi.advanceTimersByTime(1));
    expect(FakeWebSocket.instances).toHaveLength(2);

    // A socket that opened and then closed reports nothing of the kind.
    const second = FakeWebSocket.instances[1];
    act(() => {
      if (second) second.readyState = FakeWebSocket.OPEN;
      second?.onopen?.();
    });
    act(() => second?.onclose?.({ code: 1006, reason: "" }));
    expect(unopenedCloses()).toBe(1);
    act(() => vi.advanceTimersByTime(1_999));
    expect(FakeWebSocket.instances).toHaveLength(3);
  });

  it("ignores duplicate stream sequences and refreshes on sequence gaps", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-07-13T12:00:00Z"));
    vi.stubGlobal("WebSocket", FakeWebSocket);
    const onEvent = vi.fn();
    const view = render(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <Consumer onEvent={onEvent} sheetId="timeline" />
      </IncidentCollaborationSession>,
    );
    const socket = FakeWebSocket.instances[0];
    expect(socket).toBeDefined();
    act(() => {
      if (socket) {
        socket.readyState = FakeWebSocket.OPEN;
      }
      socket?.onopen?.();
    });
    expect(JSON.parse(socket?.sent[0] ?? "{}")).toMatchObject({
      type: "hello",
      payload: { presence: { sheet_ref: { id: "timeline" } } },
    });
    act(() => {
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "hello_ack",
            payload: {
              connection_id: "connection-1",
              resume_token: "resume-1",
              server_time: "2026-07-13T12:00:00Z",
              heartbeat_interval_ms: 15_000,
              presence_ttl_ms: 45_000,
              resume_window_ms: 300_000,
            },
          }),
        ),
      });
    });

    view.rerender(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <Consumer onEvent={onEvent} sheetId="notes" />
      </IncidentCollaborationSession>,
    );
    expect(FakeWebSocket.instances).toHaveLength(1);
    expect(JSON.parse(socket?.sent.at(-1) ?? "{}")).toMatchObject({
      type: "presence_update",
      payload: { presence: { sheet_ref: { id: "notes" } } },
    });

    const change = serverMessage({
      ignored_envelope_route: "/must-not-follow",
      type: "extension_resource_changed",
      stream_seq: 1,
      payload: {
        extension_profile_id: "network_flow_activity",
        resource_kind: "network_flow_table",
        resource_id: "nft-1",
        change_kind: "invalidate",
        ignored_payload_action: "must-not-execute",
        reason_code: "changed",
      },
    });
    act(() => {
      socket?.onmessage?.({ data: JSON.stringify(change) });
      socket?.onmessage?.({ data: JSON.stringify(change) });
      socket?.onmessage?.({
        data: JSON.stringify({ ...change, stream_seq: 3 }),
      });
      socket?.onmessage?.({
        data: JSON.stringify(serverMessage({ type: "ping", payload: {} })),
      });
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "future_extension",
            payload: {},
          }),
        ),
      });
    });
    expect(
      onEvent.mock.calls.filter(([event]) => event.kind === "message"),
    ).toHaveLength(1);
    expect(JSON.stringify(onEvent.mock.calls)).not.toContain("must-not");
    expect(onEvent).toHaveBeenCalledWith({
      generation: 1,
      kind: "reset_required",
      reason: "sequence_gap",
    });
    expect(JSON.parse(socket?.sent.at(-1) ?? "{}")).toEqual({
      type: "pong",
      incident_id: "incident-1",
      emitted_at: "2026-07-13T12:00:00.000Z",
      payload: {},
    });
    for (const raw of socket?.sent ?? []) {
      expectClientEnvelope(raw, "incident-1", "2026-07-13T12:00:00.000Z");
    }

    view.rerender(
      <IncidentCollaborationSession
        incidentId="incident-2"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <Consumer onEvent={onEvent} sheetId="timeline" />
      </IncidentCollaborationSession>,
    );
    expect(socket?.readyState).toBe(3);
    expect(FakeWebSocket.instances).toHaveLength(2);
    const nextSocket = FakeWebSocket.instances[1];
    act(() => {
      if (nextSocket) {
        nextSocket.readyState = FakeWebSocket.OPEN;
      }
      nextSocket?.onopen?.();
    });
    expectClientEnvelope(
      nextSocket?.sent[0],
      "incident-2",
      "2026-07-13T12:00:00.000Z",
    );
    expect(JSON.parse(nextSocket?.sent[0] ?? "{}")).toMatchObject({
      type: "hello",
      payload: { presence: { sheet_ref: { id: "timeline" } } },
    });
  });

  it("builds hello and resume session messages from socket resume state", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-07-13T12:00:00Z"));
    vi.stubGlobal("WebSocket", FakeWebSocket);
    const onEvent = vi.fn();
    render(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <Consumer onEvent={onEvent} sheetId="timeline" />
      </IncidentCollaborationSession>,
    );
    const socket = FakeWebSocket.instances[0];
    act(() => {
      if (socket) {
        socket.readyState = FakeWebSocket.OPEN;
      }
      socket?.onopen?.();
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "hello_ack",
            payload: {
              connection_id: "connection-1",
              resume_token: "resume-private",
              server_time: "2026-07-13T12:00:00Z",
              heartbeat_interval_ms: 15_000,
              presence_ttl_ms: 45_000,
              resume_window_ms: 300_000,
            },
          }),
        ),
      });
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "extension_resource_changed",
            stream_seq: 7,
            payload: {
              extension_profile_id: "network_flow_activity",
              resource_kind: "network_flow_table",
              resource_id: "nft-1",
              change_kind: "invalidate",
              reason_code: "changed",
            },
          }),
        ),
      });
    });
    expect(JSON.parse(socket?.sent[0] ?? "{}")).toMatchObject({
      type: "hello",
      payload: { client_instance_id: expect.any(String) },
    });
    expect(onEvent).toHaveBeenCalledWith({
      kind: "established",
      messageType: "hello_ack",
      payload: { connection_id: "connection-1" },
    });
    expect(JSON.stringify(onEvent.mock.calls)).not.toContain("resume-private");

    act(() => {
      socket?.onclose?.({ code: 1006, reason: "" });
      vi.advanceTimersByTime(1000);
    });
    const resumedSocket = FakeWebSocket.instances[1];
    act(() => {
      if (resumedSocket) {
        resumedSocket.readyState = FakeWebSocket.OPEN;
      }
      resumedSocket?.onopen?.();
    });
    expectClientEnvelope(
      socket?.sent[0],
      "incident-1",
      "2026-07-13T12:00:00.000Z",
    );
    expectClientEnvelope(
      resumedSocket?.sent[0],
      "incident-1",
      "2026-07-13T12:00:01.000Z",
    );
    expect(JSON.parse(resumedSocket?.sent[0] ?? "{}")).toMatchObject({
      type: "resume",
      payload: {
        resume_token: "resume-private",
        last_seen_stream_seq: 7,
      },
    });
    // A dead connection does not revoke the authenticated session. In
    // particular, server clock advances may expire cursors and heartbeats
    // together; only actual authorization loss may clear protected state.
    onEvent.mockClear();
    act(() => {
      resumedSocket?.onclose?.({ code: 1008, reason: "heartbeat_timeout" });
      vi.advanceTimersByTime(1000);
    });
    expect(onEvent.mock.calls).not.toContainEqual([
      { kind: "authorization_lost" },
    ]);
    expect(FakeWebSocket.instances).toHaveLength(3);
  });

  it("keeps replayable events unsynchronized until the owner completes reset", () => {
    vi.stubGlobal("WebSocket", FakeWebSocket);
    const onEvent = vi.fn();
    render(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <ResetProbe onEvent={onEvent} />
      </IncidentCollaborationSession>,
    );
    const socket = FakeWebSocket.instances[0];
    act(() => {
      if (socket) {
        socket.readyState = FakeWebSocket.OPEN;
      }
      socket?.onopen?.();
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "resume_ack",
            payload: {
              resume_token: "resume-private",
              server_high_water_stream_seq: 1,
              status: "replayed",
            },
          }),
        ),
      });
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "extension_resource_changed",
            stream_seq: 3,
            payload: {
              extension_profile_id: "network_flow_activity",
              resource_kind: "network_flow_table",
              resource_id: "nft-1",
              change_kind: "invalidate",
              reason_code: "changed",
            },
          }),
        ),
      });
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "extension_resource_changed",
            stream_seq: 4,
            payload: {
              extension_profile_id: "network_flow_activity",
              resource_kind: "network_flow_table",
              resource_id: "nft-1",
              change_kind: "invalidate",
              reason_code: "changed",
            },
          }),
        ),
      });
    });

    expect(screen.getByRole("button").textContent).toBe("resetting");
    expect(onEvent).toHaveBeenCalledWith({
      generation: 1,
      kind: "reset_required",
      reason: "sequence_gap",
    });
    expect(
      onEvent.mock.calls.filter(
        ([event]) =>
          event.kind === "message" &&
          event.message.type === "extension_resource_changed",
      ),
    ).toHaveLength(0);

    fireEvent.click(screen.getByRole("button"));
    expect(screen.getByRole("button").textContent).toBe("connected");
  });

  it("suppresses reconnect and clears connection state after revocation", () => {
    vi.useFakeTimers();
    vi.stubGlobal("WebSocket", FakeWebSocket);
    const onEvent = vi.fn();
    render(
      <IncidentCollaborationSession
        incidentId="incident-1"
        initialPresence={{
          sheet_ref: { kind: "view_schema", id: "timeline" },
          mode: "viewing",
        }}
      >
        <ResetProbe onEvent={onEvent} />
      </IncidentCollaborationSession>,
    );
    const socket = FakeWebSocket.instances[0];
    act(() => {
      if (socket) {
        socket.readyState = FakeWebSocket.OPEN;
      }
      socket?.onopen?.();
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "hello_ack",
            payload: {
              connection_id: "connection-1",
              resume_token: "resume-private",
              server_time: "2026-07-13T12:00:00Z",
              heartbeat_interval_ms: 15_000,
              presence_ttl_ms: 45_000,
              resume_window_ms: 300_000,
            },
          }),
        ),
      });
      socket?.onmessage?.({
        data: JSON.stringify(
          serverMessage({
            type: "session_revoked",
            payload: { reason_code: "session_revoked" },
          }),
        ),
      });
      vi.advanceTimersByTime(5_000);
    });

    expect(screen.getByRole("button").textContent).toBe("authorization_lost");
    expect(onEvent).toHaveBeenCalledWith({
      kind: "authorization_revoked",
      scope: "session",
      reasonCode: "session_revoked",
      incidentId: "incident-1",
    });
    expect(FakeWebSocket.instances).toHaveLength(1);
  });
});

function connectionFixture() {
  vi.useFakeTimers();
  vi.stubGlobal("WebSocket", FakeWebSocket);
  const onEvent = vi.fn();
  function Controls() {
    const session = useIncidentCollaborationSession();
    useEffect(() => session.subscribe(onEvent), [session]);
    return (
      <button onClick={session.reconnect} type="button">
        Authorized reconnect
      </button>
    );
  }
  const element = (incidentId = "incident-1", account = "account-1") => (
    <IncidentCollaborationSession
      key={account}
      incidentId={incidentId}
      initialPresence={{
        mode: "viewing",
        sheet_ref: { kind: "view_schema", id: "timeline" },
      }}
    >
      <Controls />
    </IncidentCollaborationSession>
  );
  const view = render(element());
  const socket = FakeWebSocket.instances.at(-1);
  if (!socket) throw new Error("Missing socket");
  const send = (message: Record<string, unknown>, target = socket) =>
    act(() => {
      target.onmessage?.({ data: JSON.stringify(serverMessage(message)) });
    });
  act(() => {
    socket.readyState = FakeWebSocket.OPEN;
    socket.onopen?.();
  });
  send({
    type: "hello_ack",
    payload: {
      connection_id: "connection-1",
      resume_token: "private-resume",
      server_time: "2026-07-13T12:00:00Z",
      heartbeat_interval_ms: 15_000,
      presence_ttl_ms: 45_000,
      resume_window_ms: 300_000,
    },
  });
  onEvent.mockClear();
  return { view, element, socket, send, onEvent };
}

describe("Scoped connection termination", () => {
  afterEach(() => {
    cleanup();
    FakeWebSocket.instances = [];
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });
  it("preserves each canonical scope once across duplicate terminal messages and close", () => {
    for (const reasonCode of [
      "incident_access_revoked",
      "session_expired",
      "session_revoked",
      "concurrency_limit",
    ]) {
      const f = connectionFixture();
      f.send({
        type: "session_revoked",
        payload: { reason_code: reasonCode, future_member: true },
      });
      f.send({
        type: "session_revoked",
        payload: { reason_code: "concurrency_limit" },
      });
      f.send({
        type: "error",
        payload: {
          code: "incident_closed",
          message: "closed",
          retryable: false,
        },
      });
      act(() => {
        f.socket.onclose?.({ code: 1008, reason: "session_revoked" });
        vi.advanceTimersByTime(10_000);
      });
      expect(f.onEvent.mock.calls).toEqual([
        [
          {
            kind: "authorization_revoked",
            incidentId: "incident-1",
            reasonCode,
            scope:
              reasonCode === "incident_access_revoked" ? "incident" : "session",
          },
        ],
      ]);
      expect(FakeWebSocket.instances).toHaveLength(1);
      f.view.unmount();
      FakeWebSocket.instances = [];
    }
  });
  it("recovers uncertain terminals without promoting invalid reasons or close-only hints to session loss", () => {
    for (const reasonCode of [undefined, null, 42, "future_reason", ""]) {
      const f = connectionFixture();
      f.send({ type: "session_revoked", payload: { reason_code: reasonCode } });
      act(() => f.socket.onclose?.({ code: 1008, reason: "session_revoked" }));
      expect(f.onEvent.mock.calls).toEqual([[{ kind: "authorization_lost" }]]);
      f.view.unmount();
      FakeWebSocket.instances = [];
    }
    const f = connectionFixture();
    act(() =>
      f.socket.onclose?.({ code: 1008, reason: "authorization_denied" }),
    );
    f.send({
      type: "session_revoked",
      payload: { reason_code: "session_revoked" },
    });
    act(() => vi.advanceTimersByTime(10_000));
    expect(f.onEvent.mock.calls).toEqual([[{ kind: "authorization_lost" }]]);
    expect(FakeWebSocket.instances).toHaveLength(1);
    fireEvent.click(
      screen.getByRole("button", { name: "Authorized reconnect" }),
    );
    const next = FakeWebSocket.instances[1];
    act(() => {
      if (next) {
        next.readyState = FakeWebSocket.OPEN;
        next.onopen?.();
      }
    });
    expect(JSON.parse(next?.sent[0] ?? "{}").type).toBe("hello");
    expect(next?.sent[0]).not.toContain("private-resume");
  });
  it("fences foreign incidents replaced sockets account lifetimes and disposal before stream mutation", () => {
    const f = connectionFixture();
    f.send({
      incident_id: "foreign",
      type: "session_revoked",
      payload: { reason_code: "session_revoked" },
    });
    const change = {
      type: "extension_resource_changed",
      stream_seq: 100,
      payload: {
        extension_profile_id: "network_flow_activity",
        resource_kind: "network_flow_table",
        resource_id: "table-1",
        change_kind: "invalidate",
        reason_code: "changed",
      },
    };
    f.send({ ...change, incident_id: "foreign" });
    f.send({ ...change, stream_seq: 1 });
    expect(f.onEvent.mock.calls).toHaveLength(1);
    expect(f.onEvent.mock.calls[0]?.[0]).toMatchObject({
      kind: "message",
      message: { stream_seq: 1 },
    });
    f.onEvent.mockClear();
    f.view.rerender(f.element("incident-2"));
    f.send({
      type: "session_revoked",
      payload: { reason_code: "session_revoked" },
    });
    act(() => f.socket.onclose?.({ code: 1008, reason: "session_revoked" }));
    const acknowledgeLive = (target: FakeWebSocket) => {
      act(() => {
        target.readyState = FakeWebSocket.OPEN;
        target.onopen?.();
      });
      f.send(
        {
          incident_id: "incident-2",
          type: "hello_ack",
          payload: {
            connection_id: "connection-replacement",
            resume_token: "replacement-resume",
            server_time: "2026-07-13T12:00:00Z",
            heartbeat_interval_ms: 15_000,
            presence_ttl_ms: 45_000,
            resume_window_ms: 300_000,
          },
        },
        target,
      );
      f.onEvent.mockClear();
      f.send({ ...change, incident_id: "incident-2", stream_seq: 1 }, target);
      expect(f.onEvent).toHaveBeenCalledOnce();
      f.onEvent.mockClear();
    };
    const second = FakeWebSocket.instances.at(-1);
    if (!second) throw new Error("Missing second socket");
    expect(second).not.toBe(f.socket);
    acknowledgeLive(second);
    f.view.rerender(f.element("incident-2", "account-2"));
    f.send(
      {
        incident_id: "incident-2",
        type: "session_revoked",
        payload: { reason_code: "session_revoked" },
      },
      second,
    );
    expect(f.onEvent).not.toHaveBeenCalled();
    const third = FakeWebSocket.instances.at(-1);
    if (!third) throw new Error("Missing third socket");
    expect(third).not.toBe(second);
    acknowledgeLive(third);
    f.view.unmount();
    f.send(
      {
        incident_id: "incident-2",
        type: "session_revoked",
        payload: { reason_code: "session_revoked" },
      },
      third,
    );
    expect(f.onEvent).not.toHaveBeenCalled();
  });
});
