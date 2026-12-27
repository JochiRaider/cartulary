# app/

[Source overview / parent](../README.md)

Application shell, route entry surfaces, authentication, account settings, and incident/deployment administration.

Session acceptance belongs to [appSessionController.ts](appSessionController.ts);
[useAppSession.ts](useAppSession.ts) binds its snapshot and lifetime to React.
Session discovery and supporting reads have independent 30-second observation
bounds. Preference failures remain local, unresolved extension discovery does
not admit extension actions, and credential reads belong to account security.

Same-account reauthentication retains workbook pending edits while replay is
paused. Replacement-shell authorization and an accepted current-surface query
precede replay. Account replacement retires previous protected state and pending
work. Directory and incident-creation recovery have separate lifetimes.

The nine retained incident/workbook workflows use named `create*Workflow`
adapters. Adapters own feature authority, activation, and recovery; React only
commits their environment and presentation. Import adapters distinguish pending
route readiness from definitive unavailability and protocol defects. Returning
current authority restores review; observation and uncertain replay require an
explicit action. Accepted metadata flows through `IncidentResourceController`,
including in integration fixtures, independently of drawer presentation.

Presentations attach through typed `update(binding)` / `detach()` handles. A
replacement invalidates the old handle; subject mismatches are rejected. The
shared [committed bridge](../shared/useWorkflowAttachment.ts) owns visibility
listeners and cleanup through [attachment identity](../shared/workflowAttachment.ts), while adapters
retain feature activation policy. Detachment releases presentation only and
cannot retire application work. Import shell detachment pauses and conceals
retained work; returning review does not resume polling or replay a command.

Workbook internals are documented in the [workbook guide](../workbook/README.md).

## Subdirectories

| Directory | Responsibility |
| --- | --- |
| [api/](api/README.md) | App-shell operation adapters and private protocol types for authentication, accounts, and administration. |

## Shell and navigation

| File | Responsibility |
| --- | --- |
| [App.auth.support.test.tsx](App.auth.support.test.tsx) | Account security and deployment-user adapter integration tests. |
| [App.auth.test.tsx](App.auth.test.tsx) | Authentication app behavior tests for auth/account/route readiness. |
| [App.landing.test.tsx](App.landing.test.tsx) | Landing-surface tests for app startup and landing interactions. |
| [App.timeline-invalidation.support.test.tsx](App.timeline-invalidation.support.test.tsx) | Tests self-originated Timeline invalidation suppression without moving draft-row focus. |
| [App.tsx](App.tsx) | Top-level application composition and route/surface selection for the web app. |
| [AppRoot.tsx](AppRoot.tsx) | Root React wrapper that connects app-level providers and the rendered `App`. |
| [fontBundle.node.test.ts](fontBundle.node.test.ts) | Font bundle availability and packaging boundary tests. |
| [fontRoles.test.tsx](fontRoles.test.tsx) | Font-role presentation tests for app and workbook surfaces. |
| [IncidentLanding.tsx](IncidentLanding.tsx) | Incident directory landing panel, search/filter controls, and create-incident dialog. A row's title and its Open control both open the incident. |
| [LandingAdminDisplay.tsx](LandingAdminDisplay.tsx) | Shared display helpers for landing/admin panels. |
| [LandingAdminLayout.tsx](LandingAdminLayout.tsx) | Landing and deployment-administration shell layout plus the account/application menu. |
| [landingAdminStyles.ts](landingAdminStyles.ts) | Shared style constants for landing/admin panels. |
| [landingAdminTypes.ts](landingAdminTypes.ts) | Shared landing/admin TypeScript model types. |
| [otelBoundary.test.ts](otelBoundary.test.ts) | OpenTelemetry import and runtime-boundary tests. |
| [routeState.test.ts](routeState.test.ts) | Route-state parsing and history write tests. |
| [routeState.ts](routeState.ts) | Pure app-route parsing and history URL construction helpers. |
| [useAppRouteRuntime.ts](useAppRouteRuntime.ts) | React hook for route state, popstate handling, and history writes. |

## Authentication and accounts

| File | Responsibility |
| --- | --- |
| [AccountApplicationMenu.test.tsx](AccountApplicationMenu.test.tsx) | Tests menu keyboard handling, nested navigation, focus handoff, and focus restoration. |
| [AccountApplicationMenu.tsx](AccountApplicationMenu.tsx) | Account and application menu with nested navigation and semantic focus handoff. |
| [accountAuthenticationLifecycle.node.test.ts](accountAuthenticationLifecycle.node.test.ts) | Tests bounded session observations, outstanding login admission, and security transport retirement. |
| [AccountDialog.tsx](AccountDialog.tsx) | Shared account-action dialog with dismissal and focus restoration. |
| [accountFrontendBoundaries.test.tsx](accountFrontendBoundaries.test.tsx) | Tests account dialog dismissal, focus restoration, and single-source error announcements. |
| [accountInputValidation.ts](accountInputValidation.ts) | Account email and provisioning-password validation shared by account controls. |
| [accountOperation.ts](accountOperation.ts) | Normalizes account-operation failures into safe public errors. |
| [accountPanelStyles.ts](accountPanelStyles.ts) | Shared account-panel form, card, action, and feedback styles. |
| [accountSecurityModel.ts](accountSecurityModel.ts) | Credential and security-operation controller bound to the current account session. `credentialFormsFor` is the one table of what the credential forms ask for in each authenticator state: proofs of the active factor only when one exists (Core 01 REQ-01-524, REQ-01-525), and no form until the state has been read. The commands send only what that table names, and an enrollment that leaves the session open reads the state again. The controller keeps the key of its begin request for as long as that setup is pending, so the same command reopens the setup after the dialog was closed (REQ-01-525); `authenticatorSetupFor` derives from the key, the state and the time whether a setup is none, held by this page, or begun elsewhere. |
| [AccountSecurityPanel.tsx](AccountSecurityPanel.tsx) | Account security controls for credentials, password changes, TOTP, and session actions. The forms and the authenticator section's title come from `credentialFormsFor`; the setup key and code entry exist only while an enrollment is held and take the place of the begin command, and focus that either held moves to the section's title when it leaves. A setup begun elsewhere is stated with its end time and offers no begin. |
| [AccountSettingsDialog.tsx](AccountSettingsDialog.tsx) | Account-settings dialog that hosts profile, appearance, and security panels. Its header is the shared [PanelHeader](../shared/PanelHeader.tsx). |
| [accountSettingsEditing.test.tsx](accountSettingsEditing.test.tsx) | Tests profile retry, accessible field validation, and draft preservation during refresh. |
| [accountSettingsModel.node.test.ts](accountSettingsModel.node.test.ts) | Tests account edit admission, revision acknowledgements, conflicts, and explicit review. |
| [accountSettingsModel.ts](accountSettingsModel.ts) | Profile and appearance draft state, validation, review, and save coordination. |
| [AccountSettingsPanels.tsx](AccountSettingsPanels.tsx) | Account profile and appearance settings panels. |
| [appSessionController.test.tsx](appSessionController.test.tsx) | Tests session discovery, anonymous confirmation, supporting-read isolation, and replacement fencing. |
| [appSessionController.ts](appSessionController.ts) | Accepts session observations and coordinates account lifetime, preferences, and extension discovery. |
| [authenticationModel.ts](authenticationModel.ts) | Local and enterprise authentication controller with safe error and navigation handling. |
| [AuthGateway.tsx](AuthGateway.tsx) | Authentication-state gate around app content and login/account readiness. |
| [useAccountMenuLayout.ts](useAccountMenuLayout.ts) | Positions the account menu within the effective viewport while preserving DOM tab order. |
| [useAccountSecurity.ts](useAccountSecurity.ts) | React binding for the account security controller and its session lifetime. |
| [useAppSession.ts](useAppSession.ts) | Binds accepted session snapshots and controller lifetime to React. |
| [useAuthentication.ts](useAuthentication.ts) | React binding for authentication commands, local inputs, and TOTP normalization. |

The fixed contribution record in [AppWorkflows.ts](AppWorkflows.ts) supplies
synchronization, synchronous retirement and terminal disposal for all nine
owners. [useAppWorkflows.ts](useAppWorkflows.ts) commits environment changes and
maintains one session subscription; `useAppSession` schedules terminal cleanup
without disposing live owners during Strict Mode replay. Construction and
abandoned rendering do not subscribe, dispatch or change active bindings.

## Shared app coordination

| File | Responsibility |
| --- | --- |
| [appDepartureReview.node.test.ts](appDepartureReview.node.test.ts) | Tests sequential owner departure review, Stay cancellation, and newly outstanding work. |
| [appDepartureReview.ts](appDepartureReview.ts) | Sequences outstanding owner reviews before app navigation can proceed. |
| [IncidentAdminPanel.test.tsx](IncidentAdminPanel.test.tsx) | Incident administration panel tests. |
| [IncidentAdminPanel.tsx](IncidentAdminPanel.tsx) | Incident administration panel UI for incident metadata, preferences, membership, and audit affordances. |
| [incidentResourceController.ts](incidentResourceController.ts) | Shared incident summary observation and reconciliation bound to incident authority. |

## Incident directory and creation

| File | Responsibility |
| --- | --- |
| [IncidentCreationForm.tsx](IncidentCreationForm.tsx) | Incident-creation form with field errors, pending feedback, and recovery actions. Its dialog takes its header from `PanelHeader`. |
| [incidentCreationModel.node.test.ts](incidentCreationModel.node.test.ts) | Tests exact creation payloads, synchronous admission, uncertain replay, and late-response rejection. |
| [incidentCreationModel.ts](incidentCreationModel.ts) | Incident-creation drafts, request capture, operation recovery, and successful workbook handoff. |
| [incidentDirectoryModel.test.ts](incidentDirectoryModel.test.ts) | Tests search debounce, immediate filter application, continuation, and obsolete-response suppression. |
| [incidentDirectoryModel.ts](incidentDirectoryModel.ts) | Incident directory query controller with search, filtering, continuation, and read-state feedback. `incidentDirectoryStatusText` is the one wording of the directory's status, an empty result with and without a query included; the landing draws it once. |
| [useIncidentCreation.ts](useIncidentCreation.ts) | React binding for incident-creation drafts, submission, recovery, and navigation handoff. |
| [useIncidentDirectory.ts](useIncidentDirectory.ts) | React binding for membership-scoped incident directory queries and continuation. |

## Incident metadata

| File | Responsibility |
| --- | --- |
| [incidentMetadataCharacterization.test.tsx](incidentMetadataCharacterization.test.tsx) | Tests sparse metadata saves, duplicate admission, and acknowledgement of captured revisions. |
| [incidentMetadataController.node.test.ts](incidentMetadataController.node.test.ts) | Tests sparse field construction, immutable save attempts, and authority-bound admission. |
| [incidentMetadataController.ts](incidentMetadataController.ts) | Incident metadata draft ownership, sparse saves, conflict review, and acknowledgement reconciliation. |
| [incidentMetadataLifecycle.test.tsx](incidentMetadataLifecycle.test.tsx) | Tests metadata drafts across drawer transitions, role changes, access loss, and session replacement. |
| [incidentMetadataModel.ts](incidentMetadataModel.ts) | Incident metadata values, field revisions, authority, drafts, and review models. |
| [IncidentMetadataPanel.tsx](IncidentMetadataPanel.tsx) | Incident metadata editing, save/review feedback, and departure-dialog composition. |
| [createIncidentMetadataWorkflow.ts](createIncidentMetadataWorkflow.ts) | Feature adapter for metadata drafts, incident summary reconciliation, and departure review. |

## Incident lifecycle

| File | Responsibility |
| --- | --- |
| [incidentLifecycleCharacterization.test.tsx](incidentLifecycleCharacterization.test.tsx) | Tests lifecycle action deduplication, uncertain replay, and distinct conflict recovery paths. |
| [incidentLifecycleController.node.test.ts](incidentLifecycleController.node.test.ts) | Tests reviewed lifecycle admission, current authority, secure identity, and exact replay. |
| [incidentLifecycleController.ts](incidentLifecycleController.ts) | Incident close/reopen operation ownership, reviewed request capture, replay, and recovery. |
| [incidentLifecycleIntegration.test.tsx](incidentLifecycleIntegration.test.tsx) | Tests lifecycle draft retention across drawer transitions, role changes, and session replacement. |
| [incidentLifecycleModel.ts](incidentLifecycleModel.ts) | Lifecycle authority, action drafts, reviews, captured attempts, and problem-state models. |
| [IncidentLifecyclePanel.tsx](IncidentLifecyclePanel.tsx) | Incident lifecycle controls, action review, recovery, and departure-dialog composition. |
| [createIncidentLifecycleWorkflow.ts](createIncidentLifecycleWorkflow.ts) | Feature adapter for incident lifecycle ownership, authority updates, and departure review. |

## Incident membership management

| File | Responsibility |
| --- | --- |
| [incidentMembershipManagementCharacterization.test.tsx](incidentMembershipManagementCharacterization.test.tsx) | Tests membership continuation, repeated-create admission, and newer-draft preservation. |
| [incidentMembershipManagementController.node.test.ts](incidentMembershipManagementController.node.test.ts) | Tests bounded membership browsing, request fencing, cursor cycles, and refresh recovery. |
| [incidentMembershipManagementController.ts](incidentMembershipManagementController.ts) | Membership browsing and reviewed mutation ownership with retained drafts and operation recovery. |
| [incidentMembershipManagementLifecycle.test.tsx](incidentMembershipManagementLifecycle.test.tsx) | Tests membership draft lifetime, role-loss retirement, and account or incident access boundaries. |
| [incidentMembershipManagementModel.ts](incidentMembershipManagementModel.ts) | Membership page, authority, draft, review, and mutation-attempt models. |
| [IncidentMembershipManagementPanel.test.tsx](IncidentMembershipManagementPanel.test.tsx) | Tests reviewed membership writes, permission-sensitive controls, and dirty-input departure review. |
| [IncidentMembershipManagementPanel.tsx](IncidentMembershipManagementPanel.tsx) | Membership browsing, add/edit/remove review, operation recovery, and departure controls. A change to a listed member is made in that member's card, in place of its commands; an added account has its form at the head of the list. `Save role` waits for a role that differs from the saved one. A change whose follow-up reads are done is confirmed for a moment in a status (Design 10.7); every other operation state keeps its card. The panel alone places focus when a form closes: on the command that opened it, or on the list when the member is gone. |
| [createIncidentMembershipManagementWorkflow.ts](createIncidentMembershipManagementWorkflow.ts) | Feature adapter for membership browsing, reviewed mutations, and departure review. |

## Incident membership audit

| File | Responsibility |
| --- | --- |
| [incidentMembershipAuditCharacterization.test.tsx](incidentMembershipAuditCharacterization.test.tsx) | Tests audit loading presentation, accepted-query continuation, and duplicate-read coalescing. |
| [incidentMembershipAuditController.node.test.ts](incidentMembershipAuditController.node.test.ts) | Tests membership audit query replacement, stale-response fencing, and bounded cursor history. |
| [incidentMembershipAuditController.ts](incidentMembershipAuditController.ts) | Incident membership audit read ownership with applied filters and bounded page navigation. |
| [incidentMembershipAuditLifecycle.test.tsx](incidentMembershipAuditLifecycle.test.tsx) | Tests audit drawer lifetime, role-loss cleanup, and incident-scoped access retirement. |
| [incidentMembershipAuditModel.node.test.ts](incidentMembershipAuditModel.node.test.ts) | Tests membership audit vocabulary, timestamp precision, target validation, and authority binding. |
| [incidentMembershipAuditModel.ts](incidentMembershipAuditModel.ts) | Membership audit filter validation, paging, authority, and read-state models. |
| [IncidentMembershipAuditPanel.test.tsx](IncidentMembershipAuditPanel.test.tsx) | Tests incident audit placement, exact-filter validation, and stale or unavailable read feedback. |
| [IncidentMembershipAuditPanel.tsx](IncidentMembershipAuditPanel.tsx) | Incident membership audit filters, event browsing, paging, and read-state presentation. |
| [createIncidentMembershipAuditWorkflow.ts](createIncidentMembershipAuditWorkflow.ts) | Feature adapter for membership audit activation, applied filters, and read lifetime. |

## Import workflows

| File | Responsibility |
| --- | --- |
| [incidentImportHardening.node.test.ts](incidentImportHardening.node.test.ts) | Tests malformed import outcomes, retained result actions, and fresh-read admission before opening. |
| [incidentImportModel.node.test.ts](incidentImportModel.node.test.ts) | Tests immutable import replay, uncertain admission, read recovery, and retained validated status. |
| [incidentImportModel.ts](incidentImportModel.ts) | Session-bound incident import admission, observation, cancellation, and result-access coordination. |
| [IncidentImportPanel.test.tsx](IncidentImportPanel.test.tsx) | Tests single import admission, uncertain-response recovery, and file-replacement locking. |
| [IncidentImportPanel.tsx](IncidentImportPanel.tsx) | Incident bundle import panel and import-job polling controls. |
| [incidentImportState.node.test.ts](incidentImportState.node.test.ts) | Tests immutable import transitions, terminal-result consistency, protected reset, and unavailable state. |
| [incidentImportState.ts](incidentImportState.ts) | Pure incident import state transitions, authority checks, and action availability. |
| [useIncidentImport.ts](useIncidentImport.ts) | React binding and presentation projection for incident import ownership and recovery. |
| [useNetworkFlowImport.test.tsx](useNetworkFlowImport.test.tsx) | Tests analytical import intent retention, claim withdrawal, and account/incident replacement fencing. |
| [createNetworkFlowImportWorkflow.ts](createNetworkFlowImportWorkflow.ts) | App-lifetime binding for Network Flow import authority, retained work, and surface handoff. |
| [useWorkbookImport.test.tsx](useWorkbookImport.test.tsx) | Tests workbook import retention on role loss and retirement on profile or session replacement. |
| [createWorkbookImportWorkflow.ts](createWorkbookImportWorkflow.ts) | App-lifetime binding for workbook import authority and protected workflow state. |

## Deployment-user administration

| File | Responsibility |
| --- | --- |
| [DeploymentUserActionDialog.tsx](DeploymentUserActionDialog.tsx) | Reviewed deployment-user action dialog for the selected administrative operation. It draws `PanelHeader` and a padded body, so a caller passes a context, a title and a close label and no style. |
| [DeploymentUserLeaveDialog.tsx](DeploymentUserLeaveDialog.tsx) | Departure review for unresolved deployment-user edits and operations. |
| [deploymentUsersModel.node.test.ts](deploymentUsersModel.node.test.ts) | Tests user browsing activation, uncertain-operation review, stale pages, and cursor recovery. |
| [deploymentUsersModel.ts](deploymentUsersModel.ts) | Deployment-user browsing and administrative-operation controller tied to session authority. |
| [DeploymentUsersPanel.tsx](DeploymentUsersPanel.tsx) | Deployment-user browsing, selection, editing, and administrative action controls. |
| [useDeploymentUsers.ts](useDeploymentUsers.ts) | React binding for deployment-user browsing and administrative operations. |

## Deployment audit

| File | Responsibility |
| --- | --- |
| [administrativeAuditController.node.test.ts](administrativeAuditController.node.test.ts) | Tests draft/applied/accepted audit state, stale-response suppression, and bounded paging. |
| [administrativeAuditController.ts](administrativeAuditController.ts) | Deployment audit read controller with applied queries, paging, and injected transport ports. |
| [administrativeAuditModel.node.test.ts](administrativeAuditModel.node.test.ts) | Tests exact audit query vocabulary, filter dependencies, and timestamp boundaries. |
| [administrativeAuditModel.ts](administrativeAuditModel.ts) | Deployment audit query, authority, paging, validation, and read-state models. |
| [DeploymentAuditPanel.test.tsx](DeploymentAuditPanel.test.tsx) | Tests applied audit filters, native form submission, continuation, and read feedback. |
| [DeploymentAuditPanel.tsx](DeploymentAuditPanel.tsx) | Deployment administrative audit panel and audit-event formatting. |
| [useAdministrativeAudit.ts](useAdministrativeAudit.ts) | React binding for deployment audit activation, query state, and page commands. |

## Reference Pack administration

| File | Responsibility |
| --- | --- |
| [referencePackAdminController.node.test.ts](referencePackAdminController.node.test.ts) | Tests Reference Pack operation capture, replay reconciliation, and capability-loss retirement. |
| [referencePackAdminController.ts](referencePackAdminController.ts) | Reference Pack catalog reads, upload/reload operations, job observation, and authority retirement. |
| [referencePackAdminModel.node.test.ts](referencePackAdminModel.node.test.ts) | Tests Reference Pack read generations, version identity, ordering, and search normalization. |
| [referencePackAdminModel.ts](referencePackAdminModel.ts) | Reference Pack query, resource identity, authority, paging, and operation-state models. `referencePackCancellationShown` keeps an acknowledged cancellation's sentence only until its operation ends. |
| [ReferencePackAdminPanel.test.tsx](ReferencePackAdminPanel.test.tsx) | Reference-pack administration panel tests. |
| [ReferencePackAdminPanel.tsx](ReferencePackAdminPanel.tsx) | Reference-pack administration panel UI for import, reload, cancellation, and job-status controls. |
| [useReferencePackAdmin.ts](useReferencePackAdmin.ts) | React binding and presentation projection for Reference Pack administration. |

## Workbook preferences and saved views

| File | Responsibility |
| --- | --- |
| [createWorkbookPreferencesWorkflow.ts](createWorkbookPreferencesWorkflow.ts) | App-lifetime binding for workbook preference ownership and departure review. |
| [createWorkbookSavedViewsWorkflow.ts](createWorkbookSavedViewsWorkflow.ts) | App-lifetime binding for saved-view controller state and operations. |
| [WorkbookPreferenceDepartureDialog.tsx](WorkbookPreferenceDepartureDialog.tsx) | Departure review for outstanding workbook preference edits. |
| [workbookPreferenceIntegration.test.tsx](workbookPreferenceIntegration.test.tsx) | Tests preference work across drawer transitions, role changes, and session replacement. |

Incident presentation test compositions live in [testing](../testing/README.md).

## Reporting workflow

[createReportingWorkflow.ts](createReportingWorkflow.ts) binds the retained Reporting
controller to current incident membership, session lifetime, and supported claimed
Reporting routes. The drawer borrows presentation; retirement belongs to the app.

[createReportingWorkflow.test.tsx](createReportingWorkflow.test.tsx) exercises
claimed-contract admission, current role changes, drawer detachment, exact retained
requests and definitive profile withdrawal through the ordinary feature binding.
