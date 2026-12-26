import {
  incidentControlsSurfaceTestId,
  incidentMembershipAdminNoteTestId,
  incidentMembershipCreateButtonTestId,
  incidentMembershipDeleteButtonTestId,
  incidentMembershipEmailInputTestId,
  incidentMembershipListTestId,
  incidentMembershipPatchButtonTestId,
  incidentMembershipRoleDisplayTestId,
  incidentMembershipRoleInputTestId,
  incidentMembershipRoleSelectTestId,
  incidentMembershipRowTestId,
} from "@cartulary/ui-contracts";
import {
  type CSSProperties,
  type RefObject,
  useLayoutEffect,
  useRef,
  useSyncExternalStore,
} from "react";
import { Button } from "../shared/controls/controls";
import { countNoun } from "../shared/countNoun";
import { ListPaging } from "../shared/ListPaging";
import { ListTimestamp } from "../shared/listTimestamp";
import { stillUnknownText } from "../shared/publicError";
import { useWorkflowAttachment } from "../shared/useWorkflowAttachment";
import type {
  WorkbookDensityMode,
  WorkbookIncidentControlsRendererProps,
} from "../shared/workbookShellContracts";
import type { AttachWorkflow } from "../shared/workflowAttachment";
import { AccountDialog } from "./AccountDialog";
import type { IncidentMembershipManagementController } from "./incidentMembershipManagementController";
import {
  type MembershipOperation,
  membershipConfirmedText,
  membershipProblemText,
  membershipRoles,
} from "./incidentMembershipManagementModel";

export function IncidentMembershipManagementFeature({
  controller,
  attachSurface,
  ...surface
}: WorkbookIncidentControlsRendererProps & {
  readonly controller: IncidentMembershipManagementController;
  readonly attachSurface: AttachWorkflow<WorkbookIncidentControlsRendererProps>;
}) {
  useWorkflowAttachment(attachSurface, surface, true);
  return (
    <IncidentMembershipManagementPanel
      controller={controller}
      density={surface.density}
    />
  );
}
const css = `
[data-membership-management] :is(input,select,button):focus-visible { outline: var(--ct-border-focus); outline-offset: var(--ct-spacing-xs); }
[data-membership-management] :is(input,select) { font: inherit; max-inline-size: 100%; }
[data-membership-management] :is(input,select) { box-sizing: border-box; min-inline-size: 0; inline-size: 100%; }
`;
const stack: CSSProperties = {
  display: "grid",
  gap: "var(--ct-spacing-md)",
  minWidth: 0,
};
const actions: CSSProperties = {
  display: "flex",
  gap: "var(--ct-spacing-sm)",
  flexWrap: "wrap",
  alignItems: "center",
  minWidth: 0,
};
const card: CSSProperties = {
  ...stack,
  padding: "var(--ct-spacing-md)",
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-sm)",
  background: "var(--ct-colors-surface-2)",
  overflowWrap: "anywhere",
};
const text: CSSProperties = { margin: 0, overflowWrap: "anywhere" };
const muted: CSSProperties = { ...text, color: "var(--ct-colors-ink-muted)" };
const inputStyle: CSSProperties = {
  padding: "var(--ct-component-text-input-padding)",
  border: "var(--ct-component-text-input-border)",
  borderRadius: "var(--ct-component-text-input-rounded)",
  background: "var(--ct-component-text-input-backgroundColor)",
  color: "var(--ct-component-text-input-textColor)",
};
export function IncidentMembershipManagementPanel({
  controller,
  density = "default",
}: {
  readonly controller: IncidentMembershipManagementController;
  readonly density?: WorkbookDensityMode | undefined;
}) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const root = useRef<HTMLElement>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const focused = useRef<HTMLElement | null>(null);
  const previousEditor = useRef(state.editor?.id);
  const { editor, page, read, operation } = state;
  const busy = read.kind === "pending";
  const allowed = state.authority !== null && state.access === "ready";
  const admin = allowed && state.authority?.role === "admin";
  useLayoutEffect(() => {
    if (!state.active || document.visibilityState === "hidden") {
      focused.current = null;
      return;
    }
    if (editor?.id !== previousEditor.current) {
      if (editor)
        (
          root.current?.querySelector<HTMLElement>(
            "[data-membership-editor] input, [data-membership-editor] select",
          ) ??
          root.current?.querySelector<HTMLElement>(
            "[data-membership-review-title]",
          )
        )?.focus({ preventScroll: true });
      previousEditor.current = editor?.id;
    }
    if (
      focused.current &&
      !focused.current.isConnected &&
      (document.activeElement === document.body ||
        document.activeElement === null)
    )
      heading.current?.focus({ preventScroll: true });
  }, [state, editor]);
  const readText =
    state.access === "unavailable"
      ? "Current membership access could not be checked. Your draft is kept; check access to continue."
      : read.kind === "cursor_rejected"
        ? "This membership continuation is no longer usable. Reload the first page."
        : read.kind === "failed"
          ? read.reason === "access"
            ? "Current membership access could not be checked. Your draft is kept; check access to continue."
            : page
              ? "Membership refresh failed. The members shown may be out of date."
              : "Memberships are unavailable. Try the read again."
          : busy
            ? page
              ? "Refreshing memberships. Displayed members are previous results."
              : "Loading memberships…"
            : page
              ? page.rows.length === 0
                ? "No memberships on this page."
                : `${countNoun(page.rows.length, "member", "members")}.`
              : "Checking membership access…";
  const editBlocked =
    !admin ||
    operation.kind === "pending" ||
    operation.kind === "uncertain" ||
    operation.kind === "conflicted" ||
    state.transportPending;
  const label = editor?.base?.display_name ?? "existing account";
  const nav = (
    <ListPaging
      focusList={() => list.current?.focus({ preventScroll: true })}
      label="Membership pages"
      next={{
        available: controller.canPage() && page?.paging.has_more === true,
        go: controller.next,
      }}
      paged={Boolean(
        page && (page.position.number > 1 || page.paging.has_more),
      )}
      position={`Page ${page?.position.number ?? 1}`}
      previous={{
        available: controller.canPage() && state.history.length > 0,
        go: controller.previous,
      }}
      style={actions}
    >
      {page && page.position.number > 1 ? (
        <Button
          tone="secondary"
          aria-disabled={!allowed || busy}
          onClick={() => {
            if (allowed && !busy) controller.refresh();
          }}
        >
          First page
        </Button>
      ) : null}
    </ListPaging>
  );
  return (
    <section
      ref={root}
      aria-label="Incident memberships"
      data-membership-management=""
      data-testid={incidentControlsSurfaceTestId()}
      data-incident-controls-section="memberships"
      data-membership-operation={operation.kind}
      style={{
        ...stack,
        fontSize: `var(--ct-density-${density}-fontSize)`,
        lineHeight: `var(--ct-density-${density}-lineHeight)`,
      }}
      onFocusCapture={(event) => {
        if (event.target instanceof HTMLElement) focused.current = event.target;
      }}
    >
      <style>{css}</style>
      <header style={actions}>
        <h3 ref={heading} tabIndex={-1} style={text}>
          Incident memberships
        </h3>
        <Button
          tone="secondary"
          aria-disabled={!state.authority || busy}
          onClick={() => {
            if (state.authority && !busy) controller.refresh();
          }}
        >
          Refresh
        </Button>
      </header>
      <p style={muted}>
        Browse incident access in join order. Add an existing account by email,
        change its role, or remove its access to this incident.
      </p>
      <p
        role={
          read.kind === "failed" || read.kind === "cursor_rejected"
            ? "alert"
            : "status"
        }
        style={text}
      >
        {readText}
      </p>
      {read.kind === "failed" ? (
        <div style={actions}>
          <Button tone="secondary" onClick={controller.retryRead}>
            {read.reason === "access"
              ? "Check access and reload"
              : "Retry membership read"}
          </Button>
        </div>
      ) : null}
      {read.kind === "cursor_rejected" ? (
        <Button tone="secondary" onClick={controller.refresh}>
          Reload first page
        </Button>
      ) : null}
      {state.access === "unavailable" && read.kind !== "failed" ? (
        <div style={card}>
          <p role="alert" style={text}>
            Current access is unavailable. Membership editing is suspended; your
            draft is kept.
          </p>
          <Button
            tone="secondary"
            onClick={() => {
              void controller.recoverAccess();
            }}
          >
            Check access
          </Button>
        </div>
      ) : null}
      {state.transportPending &&
      operation.kind !== "pending" &&
      operation.kind !== "uncertain" ? (
        <p role="status" style={text}>
          An earlier membership change has not finished. New membership changes
          are unavailable until it does.
        </p>
      ) : null}
      <MembershipOperationFeedback
        protectedVisible={allowed}
        controller={controller}
        operation={operation}
        canRecover={admin && !state.transportPending}
      />
      {allowed ? (
        <>
          {!admin ? (
            <p data-testid={incidentMembershipAdminNoteTestId()} style={muted}>
              Only incident admins can add, change, or remove memberships.
            </p>
          ) : (
            <div style={actions}>
              <Button
                tone="primary"
                aria-disabled={editBlocked}
                onClick={() => {
                  if (!editBlocked) controller.openAdd();
                }}
              >
                Add existing account
              </Button>
            </div>
          )}
          {admin && editor ? (
            <form
              noValidate
              data-membership-editor=""
              aria-label={
                editor.kind === "add"
                  ? "Add existing incident member"
                  : editor.kind === "role"
                    ? `Edit role for ${label}`
                    : `Review removal of ${label}`
              }
              style={card}
              onSubmit={(event) => {
                event.preventDefault();
                controller.submit();
              }}
            >
              <h4 style={text} tabIndex={-1} data-membership-review-title="">
                {editor.kind === "add"
                  ? "Add existing account"
                  : editor.kind === "role"
                    ? `Change role for ${label}`
                    : `Remove incident access for ${label}`}
              </h4>
              {editor.kind === "add" ? (
                <label style={stack}>
                  User email
                  <input
                    type="text"
                    inputMode="email"
                    autoComplete="off"
                    spellCheck={false}
                    data-testid={incidentMembershipEmailInputTestId()}
                    style={inputStyle}
                    value={editor.email}
                    aria-invalid={state.fieldError ? true : undefined}
                    aria-describedby={
                      state.fieldError
                        ? "membership-field-error"
                        : "membership-add-help"
                    }
                    onChange={(event) =>
                      controller.editEmail(event.target.value)
                    }
                  />
                </label>
              ) : (
                <p
                  data-membership-version={editor.base?.membership_version}
                  style={muted}
                >
                  Saved role: {editor.base?.role}.
                </p>
              )}
              {editor.kind === "add" ? (
                <p id="membership-add-help" style={muted}>
                  The account must already exist and be active. This does not
                  create an account or send an invitation.
                </p>
              ) : null}
              {editor.kind !== "remove" ? (
                <label style={stack}>
                  {editor.kind === "add"
                    ? "Role for added account"
                    : `Role for ${label}`}
                  <select
                    data-testid={
                      editor.kind === "add"
                        ? incidentMembershipRoleSelectTestId()
                        : incidentMembershipRoleInputTestId(
                            editor.base?.user_id ?? "",
                          )
                    }
                    style={inputStyle}
                    value={editor.role}
                    onChange={(event) => {
                      const role = membershipRoles.find(
                        (role) => role === event.target.value,
                      );
                      if (role) controller.editRole(role);
                    }}
                  >
                    {membershipRoles.map((role) => (
                      <option key={role} value={role}>
                        {role}
                      </option>
                    ))}
                  </select>
                </label>
              ) : (
                <p style={text}>
                  This removes only this incident membership. The account and
                  its access to other incidents are not deleted.
                </p>
              )}
              {editor.base?.user_id === state.authority?.actorId &&
              (editor.kind === "remove" || editor.role !== "admin") ? (
                <p style={text}>
                  {editor.kind === "remove"
                    ? "You will lose access to this incident and return to Incidents. Your account session remains valid."
                    : "You will lose membership administration for this incident. Your new role still determines ordinary incident access."}{" "}
                  Another current incident administrator must remain.
                </p>
              ) : null}
              {state.fieldError ? (
                <p
                  id="membership-field-error"
                  role="alert"
                  style={{
                    ...text,
                    color: "var(--ct-colors-semantic-conflict)",
                  }}
                >
                  {state.fieldError}
                </p>
              ) : null}
              {editor.reviewRequired ? (
                <div style={stack}>
                  <p role="alert" style={text}>
                    The saved membership changed. Your draft is kept; review it
                    against the current membership.
                  </p>
                  <Button tone="secondary" onClick={controller.refresh}>
                    Check current membership
                  </Button>
                  <Button
                    tone="secondary"
                    aria-disabled={
                      !page?.rows.some(
                        (r) => r.user_id === editor.base?.user_id,
                      )
                    }
                    onClick={controller.reviewObserved}
                  >
                    Review current membership
                  </Button>
                </div>
              ) : null}
              <div style={actions}>
                <Button
                  tone={editor.kind === "remove" ? "danger" : "primary"}
                  type="submit"
                  aria-disabled={!controller.canSubmit()}
                  data-testid={
                    editor.kind === "add"
                      ? incidentMembershipCreateButtonTestId()
                      : editor.kind === "role"
                        ? incidentMembershipPatchButtonTestId(
                            editor.base?.user_id ?? "",
                          )
                        : undefined
                  }
                >
                  {editor.kind === "add"
                    ? "Add membership"
                    : editor.kind === "role"
                      ? "Save role"
                      : "Confirm removal"}
                </Button>
                <Button
                  tone="secondary"
                  aria-disabled={
                    operation.kind === "pending" ||
                    operation.kind === "uncertain" ||
                    operation.kind === "conflicted"
                  }
                  onClick={controller.cancelEditor}
                >
                  Cancel
                </Button>
              </div>
            </form>
          ) : null}
          {nav}
          {page && state.history.length === 20 ? (
            <p style={muted}>
              Previous goes back up to 20 pages. First page always reads the
              list again.
            </p>
          ) : null}
          <div
            ref={list}
            aria-busy={busy}
            data-testid={incidentMembershipListTestId()}
            style={stack}
            tabIndex={-1}
          >
            {page?.rows.map((member) => (
              <article
                className="mm-member"
                key={`${member.incident_id}:${member.user_id}`}
                data-membership-version={member.membership_version}
                data-testid={incidentMembershipRowTestId(member.user_id)}
                data-user-id={member.user_id}
                aria-label={`Member ${member.display_name}`}
                style={card}
              >
                <strong style={text}>{member.display_name}</strong>
                <span style={muted}>
                  Member since <ListTimestamp value={member.joined_at} />
                </span>
                <span
                  data-testid={incidentMembershipRoleDisplayTestId(
                    member.user_id,
                  )}
                  style={text}
                >
                  {member.role}
                </span>
                {admin ? (
                  <div style={actions}>
                    <Button
                      tone="secondary"
                      aria-label={`Change role for ${member.display_name}`}
                      aria-disabled={editBlocked}
                      onClick={() => {
                        if (!editBlocked) controller.openMember(member, "role");
                      }}
                    >
                      Change role
                    </Button>
                    <Button
                      tone="secondary"
                      data-testid={incidentMembershipDeleteButtonTestId(
                        member.user_id,
                      )}
                      aria-label={`Remove incident access for ${member.display_name}`}
                      aria-disabled={editBlocked}
                      onClick={() => {
                        if (!editBlocked)
                          controller.openMember(member, "remove");
                      }}
                    >
                      Remove incident access
                    </Button>
                  </div>
                ) : null}
              </article>
            ))}
          </div>
        </>
      ) : null}
      <IncidentMembershipDepartureDialog
        controller={controller}
        kind="editor"
        fallbackFocusRef={heading}
      />
    </section>
  );
}

function MembershipOperationFeedback({
  controller,
  operation: op,
  canRecover,
  protectedVisible,
}: {
  readonly controller: IncidentMembershipManagementController;
  readonly operation: MembershipOperation;
  readonly canRecover: boolean;
  readonly protectedVisible: boolean;
}) {
  if (op.kind === "idle") return null;
  if (op.kind === "retired")
    return (
      <p role="status" style={text}>
        {op.message}
      </p>
    );
  if (!protectedVisible)
    return (
      <section aria-label="Membership operation" style={card}>
        <p
          role={
            op.kind === "uncertain" ||
            op.kind === "conflicted" ||
            op.kind === "rejected"
              ? "alert"
              : "status"
          }
          style={text}
        >
          {op.kind === "confirmed"
            ? "The membership change is saved. Your access must be checked before its details are shown; the change will not be sent again."
            : op.kind === "pending"
              ? "A membership action is pending. Leaving cannot cancel server execution."
              : op.kind === "uncertain"
                ? "The outcome of the earlier membership change is still unknown. Check your access to continue."
                : "The membership request was rejected. Check current access to review its details."}
        </p>
      </section>
    );
  const title =
    op.attempt.input.kind === "add"
      ? `Add ${op.attempt.label}`
      : op.attempt.input.kind === "role"
        ? `Change role for ${op.attempt.label}`
        : `Remove incident access for ${op.attempt.label}`;
  return (
    <section aria-label="Membership operation" style={card}>
      <strong style={text}>{title}</strong>
      {op.kind === "pending" ? (
        <p role="status" style={text}>
          {op.stage === "authorization"
            ? "Checking administrator access…"
            : "Saving the reviewed membership action…"}{" "}
          Closing this panel cannot cancel a server operation.
        </p>
      ) : null}
      {op.kind === "confirmed" ? (
        <>
          <p role="status" style={text}>
            {membershipConfirmedText(op)}
          </p>
          {op.listRefresh === "pending" || op.accessRefresh === "pending" ? (
            <p style={muted}>
              The change is saved. Refreshing members and access…
            </p>
          ) : null}
          {op.listRefresh === "failed" || op.accessRefresh === "failed" ? (
            <div style={stack}>
              <p role="alert" style={text}>
                The change is saved, but the member list or your access could
                not be refreshed. Retry the refresh; the change will not be sent
                again.
              </p>
              <div style={actions}>
                {op.listRefresh === "failed" ? (
                  <Button tone="secondary" onClick={controller.refresh}>
                    Retry member refresh
                  </Button>
                ) : null}
                {op.accessRefresh === "failed" ? (
                  <Button
                    tone="secondary"
                    onClick={() => {
                      void controller.recoverAccess();
                    }}
                  >
                    Retry access check
                  </Button>
                ) : null}
              </div>
            </div>
          ) : null}
        </>
      ) : null}
      {op.kind === "rejected" || op.kind === "conflicted" ? (
        <p role="alert" style={text}>
          {membershipProblemText(op.problem)}
        </p>
      ) : null}
      {op.kind === "uncertain" ? (
        <p role="alert" style={text}>
          {op.problem.code === "service_unavailable"
            ? stillUnknownText()
            : "The outcome of the membership change is unknown. A timeout, a matching member list or a missing member does not show whether it went through."}
        </p>
      ) : null}
      {op.kind === "uncertain" || op.kind === "conflicted" ? (
        <>
          <p
            data-membership-version={
              op.attempt.input.kind === "add"
                ? undefined
                : op.attempt.input.payload.base_membership_version
            }
            style={muted}
          >
            {op.attempt.input.kind === "add"
              ? `Reviewed email: ${op.attempt.input.payload.email}; role: ${op.attempt.input.payload.role}.`
              : `Reviewed member: ${op.attempt.label}.`}
          </p>
          <div style={actions}>
            {op.kind === "uncertain" && op.attempt.input.kind === "add" ? (
              <Button
                tone="secondary"
                aria-disabled={!canRecover}
                onClick={() => {
                  if (canRecover) controller.replay();
                }}
              >
                Send again
              </Button>
            ) : (
              <>
                <Button tone="secondary" onClick={controller.observeCurrent}>
                  Check current membership
                </Button>
                <Button
                  tone="secondary"
                  aria-disabled={!canRecover || !op.observed}
                  onClick={controller.reviewObserved}
                >
                  Review current membership
                </Button>
              </>
            )}
            <Button
              tone="secondary"
              aria-disabled={!canRecover}
              onClick={() => {
                if (canRecover) controller.forgetRecovery();
              }}
            >
              Discard draft and dismiss recovery
            </Button>
          </div>
          {op.attempt.input.kind !== "add" ? (
            <p
              data-membership-version={op.observed?.membership_version}
              style={muted}
            >
              {op.observed
                ? `Current role: ${op.observed.role}. Review before a new change.`
                : "Look through the member list, using Next, to find the member. A missing member does not show that the change failed; nothing is sent again automatically."}
            </p>
          ) : null}
          {!canRecover ? (
            <p style={muted}>
              Recovery needs current administrator access, and the earlier
              request must have finished.
            </p>
          ) : null}
        </>
      ) : null}
    </section>
  );
}

export function IncidentMembershipDepartureDialog({
  controller,
  kind,
  fallbackFocusRef,
}: {
  readonly controller: IncidentMembershipManagementController;
  readonly kind: "editor" | "route";
  readonly fallbackFocusRef?: RefObject<HTMLElement | null> | undefined;
}) {
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  if (state.departure?.kind !== kind) return null;
  return (
    <AccountDialog
      labelledBy="membership-departure-title"
      describedBy="membership-departure-description"
      fallbackFocusRef={fallbackFocusRef}
      onClose={() => controller.resolveDeparture("stay")}
      style={card}
    >
      {(dismiss) => (
        <>
          <h2 id="membership-departure-title" style={text}>
            {kind === "route"
              ? "Leave membership work?"
              : "Discard this membership draft?"}
          </h2>
          <p id="membership-departure-description" style={text}>
            {kind === "route"
              ? "Leaving discards your draft and this incident's recovery record. It does not cancel a change that is still running, and it does not show whether a change with an unknown outcome went through."
              : "Stay to continue editing, or discard this draft before changing the active editor. Saving is an explicit action in the form."}
          </p>
          <div style={actions}>
            <Button tone="secondary" onClick={dismiss}>
              Stay
            </Button>
            <Button
              tone="danger"
              onClick={() => controller.resolveDeparture("discard")}
            >
              {kind === "route" ? "Leave and forget recovery" : "Discard draft"}
            </Button>
          </div>
        </>
      )}
    </AccountDialog>
  );
}
