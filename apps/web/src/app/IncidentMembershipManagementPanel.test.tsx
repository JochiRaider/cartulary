import { incidentMembershipListTestId } from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MembershipTestSurface } from "../testing/incidentMembershipManagementSurfaceTestSupport";
import {
  membershipAuthority as authority,
  membershipJSON as json,
  membershipEnvelope,
  membershipFixture,
} from "../testing/incidentMembershipManagementTestSupport";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
describe("Incident membership management presentation", () => {
  it("issues versioned create patch and bodyless delete with deliberate review and retained receipts", async () => {
    let rows: ReturnType<typeof membershipFixture>[] = [];
    const writes: {
      method: string;
      body: Record<string, unknown>;
      headers: Headers;
    }[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (_input: unknown, init?: RequestInit) => {
        const method = init?.method ?? "GET";
        if (method === "GET") return json(membershipEnvelope(rows));
        const body = JSON.parse(String(init?.body)) as Record<string, unknown>;
        writes.push({ method, body, headers: new Headers(init?.headers) });
        if (method === "DELETE") {
          rows = [];
          return new Response(null, { status: 204 });
        }
        rows = [
          membershipFixture({
            role: method === "POST" ? "viewer" : "reviewer",
            membership_version: method === "POST" ? 1 : 2,
          }),
        ];
        return json(
          { data: rows[0], meta: { request_id: "write" } },
          method === "POST" ? 201 : 200,
        );
      }),
    );
    render(
      <MembershipTestSurface
        incidentId={authority.incidentId}
        currentIncidentRole="admin"
        activeSection="memberships"
      />,
    );
    await screen.findByText("No memberships on this page.");
    fireEvent.click(
      screen.getByRole("button", { name: "Add existing account" }),
    );
    fireEvent.change(screen.getByRole("textbox", { name: "User email" }), {
      target: { value: " analyst@example.test " },
    });
    fireEvent.click(screen.getByRole("button", { name: "Add membership" }));
    await screen.findByText("Membership added.");
    await screen.findByText("Analyst");
    const memberCard = () =>
      screen.getByRole("article", { name: "Member Analyst" });
    // A finished change is confirmed in the panel's status, with no card of
    // its own left behind.
    const confirmation = (text: string) =>
      waitFor(() => {
        expect(screen.getByText(text).getAttribute("role")).toBe("status");
        expect(
          screen.queryByRole("region", { name: "Membership operation" }),
        ).toBeNull();
      });
    await confirmation("Membership added.");
    const changeRole = () =>
      screen.getByRole("button", { name: /Change role for Analyst/u });
    changeRole().focus();
    fireEvent.click(changeRole());
    // The role form opens in the member's own card, in place of its commands.
    const roleForm = screen.getByRole("form", {
      name: "Edit role for Analyst",
    });
    expect(memberCard().contains(roleForm)).toBe(true);
    expect(
      screen.queryByRole("button", { name: /Change role for Analyst/u }),
    ).toBeNull();
    expect(
      screen.queryByRole("button", {
        name: /Remove incident access for Analyst/u,
      }),
    ).toBeNull();
    // Save role waits for a role that differs from the saved one, and says so.
    const saveRole = screen.getByRole("button", { name: "Save role" });
    expect((saveRole as HTMLButtonElement).disabled).toBe(true);
    expect(
      document.getElementById(saveRole.getAttribute("aria-describedby") ?? "")
        ?.textContent,
    ).toBe("Choose a different role to save.");
    fireEvent.submit(roleForm);
    expect(writes).toHaveLength(1);
    fireEvent.change(
      screen.getByRole("combobox", { name: /Role for Analyst/u }),
      { target: { value: "reviewer" } },
    );
    expect((saveRole as HTMLButtonElement).disabled).toBe(false);
    expect(saveRole.getAttribute("aria-describedby")).toBeNull();
    expect(screen.queryByText("Choose a different role to save.")).toBeNull();
    saveRole.focus();
    fireEvent.click(saveRole);
    await confirmation("Membership role saved.");
    // Focus returns to the command that opened the form.
    await waitFor(() => expect(document.activeElement).toBe(changeRole()));
    await waitFor(() =>
      expect(
        screen
          .getByRole("article", { name: "Member Analyst" })
          .getAttribute("data-membership-version"),
      ).toBe("2"),
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: /Remove incident access for Analyst/u,
      }),
    );
    expect(writes).toHaveLength(2);
    expect(
      screen.getByText(
        /account and its access to other incidents are not deleted/u,
      ),
    ).toBeTruthy();
    const confirm = screen.getByRole("button", { name: "Confirm removal" });
    confirm.focus();
    fireEvent.click(confirm);
    await confirmation("Incident membership removed.");
    await waitFor(() => expect(screen.queryByText("Analyst")).toBeNull());
    // The member is gone, so focus returns to the list.
    expect(document.activeElement).toBe(
      screen.getByTestId(incidentMembershipListTestId()),
    );
    expect(writes.map((write) => write.method)).toEqual([
      "POST",
      "PATCH",
      "DELETE",
    ]);
    expect(writes[0]?.body).toEqual({
      email: "analyst@example.test",
      role: "viewer",
      client_txn_id: expect.any(String),
    });
    expect(writes[1]?.body).toEqual({
      base_membership_version: 1,
      role: "reviewer",
    });
    expect(writes[2]?.body).toEqual({ base_membership_version: 2 });
    for (const write of writes)
      expect(write.headers.get("Content-Type")).toBe("application/json");
  });
  it("keeps non-admin incident browsing and excludes privileged forms", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => json(membershipEnvelope())),
    );
    const view = render(
      <MembershipTestSurface
        incidentId={authority.incidentId}
        currentIncidentRole="viewer"
        activeSection="memberships"
      />,
    );
    await screen.findByText("Analyst");
    expect(screen.getByText(/Only incident admins/u)).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Add existing account" }),
    ).toBeNull();
    view.rerender(
      <MembershipTestSurface
        incidentId={authority.incidentId}
        currentIncidentRole="admin"
        activeSection="memberships"
      />,
    );
    fireEvent.click(
      screen.getByRole("button", { name: /Change role for Analyst/u }),
    );
    expect(
      screen.getByRole("combobox", { name: /Role for Analyst/u }),
    ).toBeTruthy();
    view.rerender(
      <MembershipTestSurface
        incidentId={authority.incidentId}
        currentIncidentRole="reviewer"
        activeSection="memberships"
      />,
    );
    expect(screen.queryByRole("combobox")).toBeNull();
    expect(screen.getByText("Analyst")).toBeTruthy();
  });
  it("requires Stay or Discard before replacing dirty input and preserves explicit cancellation", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => json(membershipEnvelope())),
    );
    render(
      <MembershipTestSurface
        incidentId={authority.incidentId}
        currentIncidentRole="admin"
        activeSection="memberships"
      />,
    );
    await screen.findByText("Analyst");
    fireEvent.click(
      screen.getByRole("button", { name: "Add existing account" }),
    );
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "draft@example.test" },
    });
    fireEvent.click(
      screen.getByRole("button", { name: /Change role for Analyst/u }),
    );
    expect(
      screen.getByRole("dialog", { name: "Discard this membership draft?" }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Stay" }));
    expect((screen.getByRole("textbox") as HTMLInputElement).value).toBe(
      "draft@example.test",
    );
    fireEvent.click(
      screen.getByRole("button", { name: /Change role for Analyst/u }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Discard draft" }));
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(
      screen.getByRole("combobox", { name: /Role for Analyst/u }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await act(async () => {});
    expect(screen.queryByRole("form")).toBeNull();
  });
});
