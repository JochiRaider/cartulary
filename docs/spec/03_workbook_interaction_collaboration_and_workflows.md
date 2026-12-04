# Cartulary Normative Core 03: Workbook Interaction, Collaboration, and Workflows


## 1. Interaction model

**REQ-03-001**
Cartulary MUST be **grid first and forms second**.
Profiles: base
Verified by: AC-001, AC-002, AC-005, AC-043, AC-231

**REQ-03-002**
The primary interaction surface MUST be a workbook-like grid with:

- inline editing,
- keyboard navigation,
- paste,
- low-friction row creation,
- saved or system views over projections,
- a collapsible inspector for enrichment, relationships, history, and destructive actions.
Profiles: base
Verified by: AC-001, AC-002, AC-005, AC-043, AC-231

**REQ-03-003**
The implementation MUST preserve the spreadsheet mental model at the view layer while keeping source data relational and auditable underneath.
Profiles: base
Verified by: AC-001, AC-002, AC-005, AC-043, AC-231

**REQ-03-286**
Every workbook surface MUST render inside a shell-owned work area between the active surface view bar and the status strip. That work area MUST fill the available workbook shell block size. The primary grid and, when open, the inspector MUST fill that same work area while allowing grid content and inspector content to scroll independently. Workbook layout MUST NOT introduce document-level vertical scrolling. Work-area and inspector block geometry MUST be independent of rendered row count and MUST remain stable for zero, one, three, and many rendered rows, including empty, loading, error, and draft-row states. Implementations MUST NOT satisfy this requirement by inserting synthetic rows, calculating surface height from row count, applying fixed `100vh - Npx` offsets, or adding surface-specific minimum-height workarounds.
Profiles: base
Verified by: AC-005, AC-043, AC-231

## 2. Workbook surface

Ordinary explicit selection of a base workbook surface MUST transfer focus
to its first visible, currently authorized writable creation control in field
order. When no such control is available, entry MUST select the first eligible
committed cell in visible row and field order in navigation mode, then fall back
to the grid container when no eligible cell exists. Selecting a surface MUST NOT
create a record. Dismissing a surface menu without selecting MUST instead return
focus to its invoking control. A focus request is complete only when its intended
target receives focus; requesting that an unmounted target scroll into view is
not completion. Surface replacement, unmount, authority loss, or subsequent
deliberate user navigation MUST invalidate obsolete entry requests. A late mount
or completion MUST NOT steal focus from newer work. Extension workspaces retain
their own owner-defined entry capabilities. Record-directed entry and Return
instead follow §2.5; they do not use creation-first focus.

### 2.1 Built-in tabs

**REQ-03-004**
The workbook MUST expose these built-in tabs in the base profile:

- Timeline,
- Hosts,
- Identities,
- Evidence,
- Notes.

The Notes sheet is the built-in-sheet member of the tagged-variant family defined by Core 02 §10.4.4A.
Profiles: base
Verified by: AC-112, AC-116, AC-231, AC-410

### 2.2 System views

**REQ-03-005**
The workbook MUST support additional contract-backed system views, including indicator, compromise-assessment, task-request, decision, and party surfaces.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231, AC-277

**REQ-03-006**
The Indicators system view MUST surface canonical indicator rows and support pivots to source-bound observations and lifecycle history without leaving the workbook interaction model.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231

**REQ-03-007**
The Compromise Assessments system view MUST surface incident-scoped assessment rows and support pivots to the assessed host or identity and that subject's prior assessment history without leaving the workbook interaction model.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231

**REQ-03-008**
The Task Requests system view MUST surface `task_request` rows and support queue-oriented filtering and sorting by `status`, `owner_user_id`, `priority`, `task_kind`, `workstream`, `due_at`, `requester_party_text`, `blocked_reason`, `completed_at`, `external_ticket_ref`, and `updated_at` without leaving the workbook interaction model.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231

**REQ-03-009**
The Decisions system view MUST surface `decision` rows and support review-oriented filtering and sorting by `status`, `owner_user_id`, `decision_type`, and `decided_at` without leaving the workbook interaction model.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231

**REQ-03-010**
Structured coordination artifacts such as `comm_log`, `handoff`, `status_review`, and `lesson` MUST be available as workbook-native base-profile surfaces identified canonically by `cartulary.view.comm_log.v1`, `cartulary.view.handoff.v1`, `cartulary.view.status_review.v1`, and `cartulary.view.lesson.v1`. These surfaces MUST NOT require additional built-in tabs in the base profile.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231, AC-281, AC-282, AC-283, AC-284

**REQ-03-011**
Such surfaces MUST remain workbook surfaces rather than separate application modules. Their canonical public identity MUST be the `view_schema` form of `sheet_ref` using that surface's standardized `view_schema_id`. In the current profile, only standardized base-profile `view_schema_id` values and the explicitly standardized optional artifact-backed `view_schema_id` values are valid `sheet_ref.kind='view_schema'` workbook-surface identities. Pack-dependent framework overlays such as ATT&CK, D3FEND, and VERIS MUST NOT be exposed or referenced as workbook-native `sheet_ref.kind='view_schema'` targets in the current profile. A saved view over the same `view_schema_id` MAY exist as an additional workbook surface, but it is a distinct saved-view object and MUST NOT replace the canonical identity of the required base surface. Variant membership, durable-discriminator semantics, and the no-separate-hypothesis rule for the artifact-backed note/coordination/finding family remain owned by Core 02 §10.4.4A and §10.4.5.
The phrase "workbook surfaces" is a public interaction and navigation requirement, not an implementation mandate that workbook presentation or transport code own source-record mutations, projection materialization, saved-view lifecycle, revision conflict semantics, or collaboration publication. Saved views remain saved-view objects over immutable base `view_schema_id` values, and direct base surfaces remain addressable without creating or mutating saved-view objects.
For the authoritative cross-layer workbook-surface mapping, including `source_record_types`, canonical source discriminator or filter, `surface_status`, and `required_reference_pack_keys`, see Core 01 Table 7.4-A.
Profiles: base
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231, AC-281, AC-282, AC-283, AC-284, AC-410, AC-411

**REQ-03-011A**
Claimed extension profiles MAY contribute an extension workspace to the top-level incident workbook shell only when Core 00 and Core 01 discovery identify the profile as recognized and claimed for the current deployment. An extension workspace is not a Base Profile built-in tab, not a `view_schema`, not a saved view, not a system view, and not a member of the Core 01 REQ-01-307 base surface registry. Adding an extension workspace MUST NOT change the base built-in tab list in REQ-03-004 or the canonical view-schema registry order.

The stable `sheet_ref` identity for an extension workspace MUST use `kind='extension_workspace'` with exact `extension_profile_id` and `workspace_key` members as defined by Core 01 §3.3.10.1. Visible labels, icons, route segments, React component names, and inner workspace tab labels MUST NOT define identity. For Network Flow Activity, after that profile is adopted and claimed, the only current-profile extension workspace key is `workspace_key='network_analysis'` under `extension_profile_id='network_flow_activity'`; its user-facing label MAY be `Network Analysis`.

The workbook shell MUST render an extension workspace entry only when its exact `(extension_profile_id, workspace_key)` is in the intersection of: current discovery with `claimed=true`; the packaged `client_build_class='standard'` support row whose one major equals discovery; the current no-store workbook-startup `extension_workspace_availability`; and the client's current local availability epoch/generation. The support registry MUST contain a row for every claimable profile with workspaces; its Network Flow row MUST select the current contract major adopted by Network Flow Activity NF-REQ-006a and workspace `network_analysis`; capability arrays are empty. Discovery does not authorize, packaged code does not claim support by itself, and a stale availability response never renders. Unclaimed, unsupported, mismatched-major, undeclared, stale, or unauthorized extension workspaces MUST be omitted from available workbook navigation and MUST fail closed when supplied as an explicit launch, home, default, presence, or deep-link target. Omission behavior MUST be indistinguishable from ordinary unavailability except for owner-approved errors on explicit route requests.
Profiles: base, network_flow_activity
Verified by: AC-078, AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-121, AC-122, AC-231, EXT-AC-156, EXT-AC-157

### 2.3 Saved views

**REQ-03-012**
A saved view MUST be an incident-bound workbook configuration over exactly one `view_schema_id`.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-152, AC-231

**REQ-03-013**
A saved view MUST persist, at minimum:

- stable `saved_view_id`,
- owning `incident_id`,
- immutable `view_schema_id`,
- `scope` with one of `private`, `shared`, or `system`,
- `display_name`,
- normalized `query_json`,
- `layout_json`,
- `owner_user_id`,
- `created_at`,
- `updated_at`,
- `saved_view_version`.

`layout_json` carries only shared portable layout state. Selection, scroll position, focused cell, local popover state, open inspector state, active inspector panel, preview state, local inspector forms, rollback previews, merge plans, stale confirmations, and presence remain client-local and MUST NOT be persisted as part of a saved view.

Persisted saved-view `query_json` MUST use the same stable field-key grammar as workbook view queries. Omitted `sort` and `filters` members MUST persist as empty arrays. Inactive grouping MUST persist by omitting `query_json.group_by`; explicit JSON `null` for `group_by` is invalid. Omitted create-time `layout_json` and create-time `layout_json={}` MUST normalize to the schema-derived `cartulary.layout.v2` default before persistence.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-152, AC-231

**REQ-03-014**
A saved view created from another saved view MUST persist a normalized canonical copy of that source view's `view_schema_id`, `query_json`, and `layout_json`. After creation, the new saved view MUST NOT inherit runtime behavior from the source `saved_view_id`.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-152, AC-231

**REQ-03-291**
Workbook inspector behavior MUST be derived from the active immutable `view_schema_id` inspector config. A saved view inherits inspector behavior from its immutable `view_schema_id`; switching between saved views over the same `view_schema_id` MUST NOT change inspector configuration, and switching to a saved view over another `view_schema_id` MUST select that other schema's config.

The inspector MUST be closed by default on workbook open, surface switch, saved-view switch, and hard refresh. This default-closed state MUST be established before the newly active surface becomes interactive and MUST NOT be replayed asynchronously after a later explicit open action in the same surface lifecycle. Opening the inspector MUST be an explicit user action and MUST NOT be required for ordinary row creation, inline editing, paste, correction, or rough capture.

When the inspector is open and no saved row is selected, it MUST enter the exact semantic no-row state `no_row_selected` and MUST render the exact ordinary-user sentence `Select a saved row to inspect its details.` The token `no_row_selected` remains the required `inspector_config_v1.no_row_state`, reducer and status identity, disabled-condition identity, semantic selector identity, and conformance-test anchor; it MUST NOT be rendered as ordinary visible heading or message copy. The no-row state MUST NOT display details, confirmations, previews, merge plans, rollback plans, local forms, or workflow state from a prior row.

When the selected `record_id` changes, every inspector panel MUST retarget to the new row or clear before showing new row data. Pending destructive confirmations, rollback previews, merge plans, and workflow forms MUST invalidate on selected-row change, row-version change, incident closure, authorization loss, record deletion, or merge. Mutating inspector actions that refresh the same surface MUST preserve selected row, grid scroll, and focus continuity where the route response and current authorization still allow it.
Profiles: base
Verified by: AC-453

### 2.3A Inspector workflow interaction semantics

**REQ-03-292**
The workbook client MUST execute inspector feature groups using the deterministic algorithms in this subsection. These algorithms govern client-visible interaction only. Server-side authorization, route validation, mutation legality, and source-state changes remain owned by the route and domain owners.
Profiles: base
Verified by: AC-456, AC-457, AC-458, AC-571

Algorithm: `open_inspector(origin, selected_record_id)`.

1. If the inspector is already open for the same selected `record_id`, preserve the active panel unless the invoking origin names another declared panel.
2. If no saved row is selected, open the inspector in `no_row_selected` state.
3. If a saved row is selected, bind the inspector subject to `(view_schema_id, record_id, row_version)`.
4. Opening the inspector MUST never be required before ordinary row creation, inline edit, paste, correction, or rough capture.
5. Once the invoking control for the current surface lifecycle is actionable, one activation MUST mount the matching inspector subject and MUST NOT be superseded by initialization, reset work, or query completion from an older lifecycle.

Algorithm: `retarget_inspector(next_record_id, next_row_version)`.

1. If `next_record_id` differs from the active inspector subject, synchronously invalidate local forms, previews, destructive confirmations, rollback previews, merge plans, supersede forms, and stale errors.
2. Clear panel content or show panel-local loading state before painting new-row data.
3. Fetch or derive the new panel data using the active `view_schema_id` config.
4. If no saved row remains selected, enter `no_row_selected`.

Algorithm: `execute_feature_group(feature_group_key, current_subject)`.

1. Verify that `feature_group_key` exists in the active `view_schema_id` config.
2. Verify that a saved row is selected unless the feature explicitly supports `no_row_selected`.
3. Verify that current local state does not contain a matching `disabled_when[]` token.
4. If `requires_confirmation=true`, show a row-bound confirmation that names the affected record or records by stable identifiers and relevant display labels.
5. Submit only the existing route family declared by `route_binding.owner`.
6. Do not infer routes, write targets, or permissions from labels, component names, menu text, row order, or grid coordinates.
7. Treat any server authorization or validation failure as authoritative even if the control appeared enabled.
8. Render a feature group in the `workflow` panel as a command. It MUST NOT render a read region, a count, or data fetched for display.

Algorithm: `complete_mutating_action(result)`.

1. If the result refreshes the same row and the caller still has access, preserve selected row, grid scroll, and focus where possible.
2. If the result retargets to a survivor, replacement, or created record, select the server-returned target when it is visible under the current surface or pivot to the declared target surface when `success_result_behavior='surface_pivot'`.
3. If the selected row is deleted, merged away, no longer visible, or no longer authorized, enter `no_row_selected`.
4. Do not navigate away from the workbook shell unless the feature group is an explicit `surface_pivot`.

Review validity, captured operation lifetime, and presentation continuity are
separate concerns. A new version of the same live source MUST invalidate stale
reviews and confirmations without treating that passive replacement as a new
attachment or deliberate user navigation. An admitted operation and its complete
correlated receipt retain their source-owner lifetimes independently of that
review invalidation. The operation's pending continuity remains eligible under
REQ-03-283 while the same attachment, current authorization, and interaction
ownership remain valid.

Successful mention-mutation restoration MUST wait for the rendered source row
to reach at least the response's `source_record.row_version`; an accepted higher
version satisfies that floor. A committed cache observation alone does not prove
rendered convergence. Completion requires actual focus acknowledgement at the
eligible semantic target. Terminal refresh failure retains the accepted receipt
and uses the visible fallback required by REQ-03-283; subsequent recovery performs
reads only. Newer interaction, attachment replacement, close, surface departure,
hard refresh, authorization loss, incident closure, deletion, merge, or unmount
MUST cancel obsolete restoration. Returning to the same record or receiving a
late completion MUST NOT revive the cancelled intention.

Algorithm: `invalidate_confirmation(reason)`.

Pending confirmations, rollback previews, merge plans, supersede forms, and workflow forms MUST invalidate on selected-row change, row-version change, incident closure, authorization loss, record deletion, record merge, hard refresh, and active `view_schema_id` change.

Algorithm: `surface_pivot(binding)`.

1. Capture the origin under §2.5.5 before navigation begins.
2. Construct the target `sheet_ref` as the canonical base surface named by `target_view_schema_id`. A pivot MUST NOT select, modify, or create a saved view.
3. Construct exactly one target filter from the declared seed, with `op='eq'` and the seed value as `arg.value`. Use the target schema's ordinary sort and inactive grouping.
4. If the seed value is absent or null, do not navigate; the feature is disabled with `pivot_target_unavailable`.
5. Execute navigation inside the same workbook shell. Preserve browser session, incident context, and status strip.
6. An empty result is a successful pivot. The target shows its ordinary filtered-empty state and the active filter in the query context row.
7. Do not use visible labels, storage tables, row indexes, or grid vendor coordinates as pivot identity.

Algorithm: `open_related_record(binding, reference)`.

1. Take the target record identifier and the target surface from the reference the analyst activated, as Core 01 REQ-01-615a defines. Selection, focus, and row order MUST NOT supply a substitute. The client MUST NOT guess a surface and MUST NOT ask the analyst to choose one.
2. A reference that supplies no surface offers no open command.
3. Invoke record-directed navigation under §2.5.4 with the target surface's ordinary query. Located, outside-query, unavailable, failure, and superseded outcomes follow REQ-03-314 unchanged.
4. Select a located target in navigation mode. Record opens only when the analyst chose an explicit Inspect destination.

Ordinary inspector draft lifetime. Invalidating an ordinary existing-record
form, review, or subject attachment MUST NOT silently discard its raw authoring.
Within the same authorized account and incident runtime, the client MUST retain
unfinished ordinary inspector values in memory by `view_schema_id`, `record_id`,
and field/action identity, separately from saved values, reviewed dependencies,
and any dispatched attempt. Raw text, omission, explicit null/clear intent, and
stable selected reference/item identities MUST remain distinct.

Refresh or query-row replacement MUST preserve dirty raw authoring. A row-version
change invalidates prior form authority; the client MAY derive current authority
without additional analyst review when the edited field and all owner-declared
dependencies are unchanged. If they changed, the client MUST preserve the draft
and require explicit review before a new submission; it MUST NOT silently advance
the reviewed baseline. This allowance never preserves a destructive confirmation
or a specialized workflow's owner-required review.

Closing, retargeting, changing field/action, or switching sheet/saved view MUST
detach the prior ordinary editor without blocking navigation. Returning to its
original selected record and schema MUST offer explicit Resume and Discard for
retained work after current access and field eligibility are revalidated. A
detached draft MUST NOT appear as an actionable form under another subject or in
`no_row_selected`. Record deletion, merge, filtering, and field unavailability
MUST NOT retarget the draft; resumption requires the original identity to be
independently eligible again. Grid and inspector authoring remain separate, and
ordinary inspector submission MUST NOT implicitly include unrelated authoring.

An acknowledged attempt MUST clear only the authoring revision it captured.
Newer authoring and detached presentation MUST survive older completion; such
completion MUST NOT restore obsolete selection, steal focus from newer work, or
reopen an inspector. Captured attempts and complete correlated receipts outlive
form attachment, uncertain recovery reuses the same captured request, and
acknowledged recovery performs reads only. Existing source-owner validation,
conflict classes, specialized workflow policy, and REQ-03-299/100 security
lifetimes continue to apply. Retained work grants no authorization and adds no
browser persistence, cross-account archive, or reload guarantee.

Explicit ordinary Clear changes only local draft intent and MUST NOT dispatch,
discard, or cancel an operation. Nullable Timeline Clear sets explicit `null`;
deleting every character sets `""`. Other fields use their declared clear
operation or omit Clear. Specialized collections and relationships retain their
own commands. The Timeline explanation is “Sets the value to Not set when updated.”
Safe Resume revalidates the original field/action, current access and dependencies
and attaches in one activation when unchanged. Changed dependencies require
explicit review without silently accepting a newer baseline.

Record-scoped attention MUST be a projection of existing owners, not another
operation or authoring owner. Owners supply stable work identity, authorized
subject/context, safe category and label, original destination, admitted commands
and attempt/outcome identity. The shared shell orders, renders and navigates;
it MUST NOT inspect draft stores, classify success or construct recovery requests.
Separate revisions and operations remain distinct even when they concern the
same field. Revoking a contribution removes protected labels, counts and pending
presentation destinations before replacement; stale callbacks grant no authority.
A single attention entry navigates directly to its original owner controls;
multiple entries navigate through an ordered summary. Navigation MUST NOT invoke
Resume, submit, retry, or an unrequested read.

Field feedback shares this canonical edit identity and captured authoring
revision. An obsolete response MUST NOT invalidate another field or newer draft;
changing the corresponding authoring revision retires its validation feedback.
Design §12.5 owns placement and accessible presentation.

Inspector contributions MUST distinguish accepted saved content, read progress,
read access, action eligibility, unfinished authoring, and operation outcomes.
Independently read regions MUST retain their own observation scope and recovery
target: one region's failure MUST NOT hide a still-authorized sibling or imply
that an unobserved collection is empty. Initial reads, intentionally unrequested
resources, failed reads, and successful empty observations are distinct. Read
results MUST be admitted against their captured subject, request, and authority;
retargeting MUST clear or replace the previous subject before new-subject content
is painted. Design §12.7 owns the presentation vocabulary and composition.

Ordinary Details MUST open with saved values and explicit field-level editing.
Only `Update` or `Ctrl/Cmd+Enter` submits its attached ordinary editor. Blur,
Tab, field switching, closing, and navigation MUST NOT submit it. Enter retains
native control behavior; IME composition and nested picker commands precede
submission. Escape first detaches the ordinary editor while retaining unfinished
authoring; a subsequent Escape follows the inspector-close contract. Explicit
Discard retires the draft. At most one ordinary Details editor is attached at a
time. These rules apply to Timeline inspector scalar editing as well as other
ordinary inspectors; they do not change grid autosave, collection-token departure,
or specialized Assessment, alias, relationship, and creation workflow contracts.

An outcome's semantic presentation destination MUST be captured when its read or
mutation attempt begins, not inferred from selection when it completes. Field
feedback remains revision-bound; region and action feedback stays local to its
origin. Recording a complete correlated receipt is independent of displaying it:
a changed presentation or the acknowledged row-version advance MUST NOT reject
an otherwise valid receipt. Existing exact-replay and acknowledged read-recovery
rules continue to apply. Presentation adds no retry permission or persistence.

Notes association attempts under Core 01 REQ-01-675 MUST use a narrowly scoped
operation owner independent of Note-creation drafts. Captured transaction identity,
request bytes, accepted receipts and uncertain recovery outlive inspector
attachment under the existing account/incident security lifetimes. An acknowledged
write followed by failed refresh permits read-only refresh recovery, never another
write. Closing or retargeting the inspector cannot erase an accepted outcome.

**REQ-03-319**
The Workflow section presents its commands in four groups, in this order, on
every surface. An empty group is omitted.

| Group | Members |
| --- | --- |
| Change state | A `record_patch` binding whose panel is `workflow` |
| Create related | `view_row_create` bindings and linked-note creation |
| Show related | `surface_pivot` bindings |
| Open in | Eligible record-context entries under REQ-03-321 |

`relationships.open_record` is one command with one binding, and Relationships
is its home panel. The same command MUST be offered beside every related-record
reference that any Record panel presents for the selected record, including a
single reference field in Details and an Evidence item.

Pivots and related-record opening are navigation. They MUST NOT submit, discard,
or detach authoring beyond what §2.5.4 already permits, MUST NOT mutate source
state, and MUST push exactly one Return origin on success. A pivot filter is an
ordinary working query filter: the analyst MAY remove it, combine it, or save it
through the ordinary saved-view path. The UI MUST label the result as records
related to the named subject and MUST NOT present it as a complete inventory of
any single relationship.

Under REQ-03-312, every admitted inspector feature group contributes exactly
one command with target kind `committed record`. Its family follows from its
binding and never from a label.

| Binding | Family |
| --- | --- |
| `panel_read`, `evidence_access`, `record_references`, `details.update` | Inspect |
| `record_patch`, `entity_mention_action`, `indicator_observations`, and `note_associations` in the `relationships` or `evidence` panel | Relate |
| `view_row_create`, linked-note creation, `surface_pivot`, `record_location`, and `workflow`-panel patches | Follow up |
| Every binding in the `history` panel | Review |

Commands derives these descriptors from the same admitted contributions the
Record destination renders. It MUST NOT hold a second registry of inspector
actions.
Profiles: base
Verified by: AC-621, AC-622, AC-632

**REQ-03-015**
`owner_user_id` MUST be present for `private` and `shared` saved views. It MAY be null only for `system` saved views.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-152, AC-231

**REQ-03-016**
`incident_id`, `saved_view_id`, and `view_schema_id` MUST be immutable after creation.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-152, AC-231

A `system` saved view is a saved-view configuration object with `scope='system'`. It is not the same object as a contract-backed system view identified by `view_schema_id`.

#### 2.3.1 Scope and discoverability

**REQ-03-017**
Saved-view scope MUST use exactly these three values:

- `private`,
- `shared`,
- `system`.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-231

**REQ-03-018**
`private` means the saved-view object is visible only to its owner and incident admins. Any incident member MUST be able to create a `private` saved view for their own use.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-231

**REQ-03-019**
`shared` means the saved-view object is visible to all incident members. It MUST still record one owner for accountability. The owner and incident admins MUST be able to update or delete it in place. Other incident members MAY open it and duplicate it, but MUST NOT update or delete it in place through the ordinary saved-view routes.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-231

**REQ-03-020**
`system` means an implementation-owned or admin-seeded saved-view configuration still bound to one incident. It MUST be visible to all incident members, but it MUST be immutable through the ordinary saved-view write path. Users MAY duplicate a visible `system` saved view, but they MUST NOT edit or delete it in place through the ordinary saved-view routes.
Profiles: base
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-231

**REQ-03-021**
Saved-view scope controls discoverability and mutability of the saved-view object only. It MUST NOT widen or narrow access to underlying incident rows, fields, search results, export redaction behavior, or evidence visibility.
Profiles: base, snapshot_reporting
Verified by: AC-146, AC-147, AC-148, AC-149, AC-151, AC-231, AC-233

#### 2.3.2 Ordinary lifecycle semantics

**REQ-03-022**
Ordinary saved-view listing MUST return only the saved views visible to the caller.
Profiles: base
Verified by: AC-152, AC-231

**REQ-03-022A**
The active workbook surface MUST discover saved views using the schema-scoped collection contract independently of selected-resource observation. Discovery MUST publish each accepted page without waiting for later pages and MUST retain one accepted page of at most 50 candidates, at most ten previous page-start cursors, and current/next cursors. It MUST NOT automatically traverse remaining pages. Previous refetches a retained checkpoint; First and Refresh start a new chain. Pending replacement or continuation failure MUST retain the accepted page and provide local retry; a rejected cursor MUST offer First. A terminal later page MUST NOT be described as a complete loaded catalog. Client ordering MUST preserve the server's order.

Closing the browser MUST cancel pending browsing and selection resolution while retaining the accepted page and cursor history for the same authority/schema. Reopening MUST revalidate that page; schema replacement MUST retire discovery. A selected identity/resource, retained operation and inspected preference pointer MUST remain independently addressed and MUST NOT be evicted with candidate pages. These observations remain memory-local and subject to REQ-03-299/100 security lifetimes.

Explicit candidate activation MUST resolve the resource by ID before applying query, layout and identity, and MUST fence completion against newer selection intent or working configuration. Opening, paging, focus movement and background observations MUST NOT apply a saved configuration. Newer accepted saved-resource versions MAY change the saved baseline and Modified comparison but MUST NOT overwrite working edits. Create, Update, Duplicate, Delete and local Reset MUST NOT require complete discovery; their existing authority, scope, version and operation-admission rules remain mandatory.

Partial results, page eviction and transient failures MUST NOT prove resource deletion or trigger fallback. After authoritative resource unavailability and incident-access classification, selected identity MUST fall back to the base schema with a local message while preserving working query/layout. Reads MUST NOT repair preferences; startup fallback and pointer repair remain owned by §2.4. An empty discovery result never removes a contract-backed base surface.

Known-target recovery MUST observe the captured stable resource ID independently of discovery. Only a fresh usable target observation permits applying submitted changes to a reviewed version. A receipt remains confirmed after a read failure. Current resource state or absence MUST NOT establish whether an uncertain write committed. Uncertain creation/duplication has no idempotent replay: matching names/configurations are not receipts, and a new explicitly reviewed create requires acknowledgement that it may duplicate an earlier uncertain create. Ending recovery or creating anew after current-authority review MUST NOT require successful discovery.
Profiles: base
Verified by: AC-151A, AC-480A

**REQ-03-023**
Ordinary saved-view creation MUST default `scope` to `private` when the request omits it. The ordinary public create path MUST reject `scope='system'`.
Profiles: base
Verified by: AC-152, AC-231

**REQ-03-024**
Ordinary saved-view update MUST allow mutation only of `display_name`, `query_json`, `layout_json`, and, when permitted by scope rules, `scope` between `private` and `shared`. It MUST reject attempted mutation of `incident_id`, `saved_view_id`, or `view_schema_id`. A structurally valid no-op update MUST return the current saved-view configuration without advancing `saved_view_version` or `updated_at`. Any materially changed successful in-place saved-view mutation MUST advance `saved_view_version` and refresh `updated_at`.
Profiles: base
Verified by: AC-152, AC-231

**REQ-03-025**
Ordinary saved-view delete MUST delete only the saved-view configuration object. It MUST NOT delete or mutate underlying incident rows, links, tags, evidence records, or canonical entities.
Profiles: base
Verified by: AC-152, AC-231

**REQ-03-026**
A user who can open a visible saved view MUST be able to duplicate it into a new saved view by persisting a normalized copy of its current `view_schema_id`, `query_json`, and `layout_json`.
Profiles: base
Verified by: AC-152, AC-231, AC-480

**REQ-03-295**
The workbook MUST own column order, hidden field keys, sparse widths, and the nullable frozen-through field identity by `view_schema_id` using `cartulary.layout.v2`. Selecting or starting on a saved view MUST apply its layout; create and update MUST capture the current working semantic layout; duplicate MUST copy the selected saved configuration’s semantic layout under REQ-03-026; dirty comparison MUST include that layout; and reset MUST restore the selected saved-view layout or the schema default when no saved view is selected. The complete nontechnical field permutation remains authoritative even when fields are hidden. Structural grid columns, selection, focus, scroll, expansion, inspector, and vendor state MUST NOT enter the saved layout.

The reset above is saved-view Reset. `Reset columns` MUST restore only schema
column order, default visibility, empty width overrides and a null frozen boundary, preserving query and
selected saved-view identity. Restoring one column's default MUST remove only its
sparse width override. Setting a width equal to its current default MUST retain
an explicit override. All rendered data-column widths and sizing gestures MUST
honor REQ-01-143's integer CSS-pixel range. Omitted widths use the surface's
declared defaults, including Timeline's adaptive defaults; explicit widths remain
fixed until another explicit sizing or configuration action.

Fit MUST be a one-time operation over the header and currently viewport-visible,
authorized committed-cell presentation of that field. It MUST exclude unloaded
and overscan-only rows, draft rows, active editors, local-value overlays, group
rows and structural columns. It MUST NOT fetch, scroll, expand collections or
disable virtualization. Empty and collapsed results use the header alone.
Unavailable geometry or unready fonts MUST leave layout unchanged. A cancelled
or obsolete measurement MUST NOT change layout or focus. Subsequent query,
collaboration, font or viewport changes MUST NOT refit an explicit width.

Local column controls MAY borrow editor focus without submitting or discarding
raw authoring. Pointer sizing MUST preserve the active editor and caret. Hiding
an edited field or resetting it out of presentation MUST detach only its editor
presentation, retaining work under REQ-03-298. Layout actions MUST NOT dispatch
record mutations. This exception does not alter ordinary editor-to-cell or
outside-focus acceptance rules in REQ-03-218/300.
The existing Columns surface MUST expose Freeze through this column and Unfreeze
columns. Resolve the prefix against complete semantic order, preserve hidden
boundary identity and recompute after reorder. All-hidden layouts retain a usable
Columns control and their configured identity. Local freeze changes are available
to readable surfaces independently of permission to persist a shared saved view.
They MUST NOT submit, discard or replace unrelated authoring. Selection, traversal,
clipboard, fill, clear and Find retain logical visible field order and source-owned
mutation eligibility across the boundary. Existing retained authoring, query
admission, saved-view replacement and authority transitions remain in force.

Requested freezing and effective viewport placement MUST be separate. Adapter
MUST suspend the entire data prefix when the design-owned work-area budget is
unavailable, and resume when it fits without focus theft. Suspension, grouping,
Inspector/Recovery opening and viewport changes MUST NOT rewrite configuration,
shrink explicit widths or dirty a saved view. No disconnected/right pins, duplicate
grids, row freezing, split panes or vendor state persistence are defined.
Profiles: base
Verified by: AC-480, AC-480B

**REQ-03-296**
Workbook sorting MUST be a controlled ordered list. Ordinary header or View-bar activation replaces the list; Ctrl/Cmd activation adds, cycles, or removes one field without changing the relative priority of other entries; both pointer and keyboard-accessible controls MUST expose priority and removal; and the adopted eight-entry maximum MUST be enforced before a query is dispatched. Sort state MUST use semantic field keys and MUST NOT persist vendor coordinates.
Profiles: base
Verified by: AC-480

**REQ-03-297**
Bulk record selection MUST be opt-in per view schema and MUST exist only when an adopted multi-record command consumes it. In the current profile, Timeline MAY expose selection for `multi_row_tag_assignment_v1`; other surfaces MUST omit bulk selection until an owner adopts a command. Active cell, inspector subject, and bulk selection are distinct state. Selection MUST use committed `record_id` values, exclude group and draft rows, carry current `base_row_version` targets at dispatch, and prune records removed from the accepted query result or authorization scope. Select-all means selectable committed records in the current loaded query window only. Appending a response page MUST NOT expand existing selection. An out-of-query creation pin MUST NOT become a bulk target merely because it is displayed. Eviction MUST prune record selection and MUST clear a cell range whose original members no longer form a valid contiguous range. These presentation transitions MUST NOT alter already captured mutation targets.

Transient local autosave MUST NOT remove an otherwise authorized committed query
member from record selection or hide its checkbox. Selection membership and
mutation readiness are distinct. Explicit tag submission MUST revalidate the
complete intended set; temporary ineligibility MUST NOT silently reduce it.
An admitted assignment MAY wait for its captured prerequisite saves through the
existing batch coordinator, with only owner-permitted undispatched version
advancement. Failed or unsubmitted blocking edits preserve selection and raw tag
authoring with a local explanation. Becoming ready MUST NOT submit an unsubmitted
tag draft. Later selection changes MUST NOT rewrite an admitted operation.

Exact raw bulk-tag text and its authoring revision MUST remain memory-local
within the same account, incident and client-instance runtime independently of
presentation attachment. Selection remains governed by accepted-query membership
and pruning; returning MUST NOT restore mutation targets. Reattachment, readiness
and authorization recovery MUST NOT submit unsubmitted authoring or automatically
focus its input. A nonempty retained draft MUST remain visible with zero selection,
with assignment unavailable and a local explanation requiring explicit selection.
`Clear tag draft` MUST explicitly clear raw authoring and its revision-scoped
feedback without canceling admitted operations, discarding cell drafts or clearing
otherwise valid selection. Admission and acknowledgement MUST NOT automatically
clear tag authoring. Late outcomes MUST NOT overwrite newer revisions, recreate
cleared authoring, restore selection or steal focus.

REQ-03-299/100 governs bulk-tag authoring's authority lifetime. Same-account
suspension MUST conceal protected authoring and expose it again only under
restored authority. Readable closure or write-role loss preserves text but
prohibits assignment. Account replacement, incident retirement and runtime
disposal MUST clear it; obsolete callbacks MUST NOT repopulate retired state.
Retaining text alone MUST NOT create a request, pending mutation, save failure or
Recovery item. No reload, crash, cross-tab, cross-incident or durable persistence
guarantee is added. Captured operations retain their independent batch ownership.
Profiles: base
Verified by: AC-481

**REQ-03-298**
Existing-row grid editing MUST be offered exactly for fields whose discovery entry declares `grid_editable=true`. Editors MUST preserve invalid local text and the original base row version until accepted, canceled, or explicitly discarded; MUST distinguish validation, conflict, stale-target, authorization, and other rejection outcomes; and MUST restore focus to the semantic record-and-field anchor after close. Create-only Indicator fields, append-only Assessment fields, action-payload fields, group rows, draft-as-record targets, and read-only interaction mode MUST reject existing-row grid mutation.

Ordinary committed-cell and recordless Timeline capture authoring MUST remain
memory-local within the same account, incident and client-instance runtime
independently of presentation attachment. The retained identity includes
`view_schema_id`, `record_id`, `field_key`, editor context and an authoring revision.
Before creation, a runtime-local draft identity replaces `record_id`; promotion
binds that identity to the accepted record without reusing it for another draft.
Raw text, explicit
clear intent, original authoring baseline, queued intent, captured attempt and
accepted row MUST remain distinct. Grid and inspector authoring are independent.
Acknowledgement or discard MUST retire only the authoring revisions owned by that
operation; newer, unrelated and refused local work MUST remain available.

Explicit sheet or saved-view switching MAY detach an invalid or unsubmitted
editor without committing or discarding its work. Returning to the surface MUST
NOT itself reopen an editor or restore an obsolete focus destination. Explicit
activation of the original currently eligible cell MUST restore its raw draft
inline, with local correction or discard. Filtering, grouping, sorting,
virtualization, hidden fields, deletion and merge MUST NOT retarget retained work.
An unavailable target remains non-actionable until that original identity is
eligible again. Closure or loss of write role preserves readable rejected work
where read access remains; REQ-03-299/100 controls concealment, suspension and
account/incident retirement. This retention adds no reload, crash or cross-tab
recovery guarantee.

The original authoring baseline is not an immutable request captured before
admission. Before a never-dispatched patch is captured, its owner MAY prepare
the latest accepted committed version when the edited fields and their declared
validation dependencies are unchanged, or have advanced through that work's own
accepted predecessor. A relevant independent change MUST preserve the draft and
require explicit local review before a new submission. Missing current record or
dependency evidence requires an authorized query or local rejection, never a
guessed base. This preparation MUST NOT alter a dispatched uncertain attempt.
Profiles: base
Verified by: AC-482

**REQ-03-299**
Workbook grids MUST model query data state independently from interaction permission. The closed data-state vocabulary is `initial_loading`, `ready`, `refreshing`, `empty`, `filtered_empty`, `stale_error`, `unavailable`, and `permission_denied`; the interaction vocabulary is `editable` and `read_only`. Refreshing and stale-error states preserve prior authorized rows and dirty drafts; permission or incident-access loss clears protected rows and follows the existing access-loss path. Closed incidents retain readable rows and copy behavior, display the exact lifecycle text `Closed, read-only`, and prohibit editor, paste, fill, create, and bulk-command dispatch. These states are status or overlay presentation and MUST NOT be synthetic record rows.

Retained inspector observations MUST remain bound to the record and authority
under which their source accepted them. Cloning, converting, caching or rendering
an observation MUST NOT establish new authority. A late observation from a
retired authority lifetime MUST NOT repopulate protected presentation. An
authorized observation arriving with a new authority lifetime MAY be admitted
only when its source accepted it under that lifetime; without such evidence the
inspector remains concealed or awaits an authorized read. Ordinary query-window
eviction MUST NOT by itself revoke an otherwise authorized retained observation.

A validated `session_revoked` message with `reason_code='incident_access_revoked'`
MUST immediately invalidate the addressed incident's protected presentation,
including rows, previews, inspectors and dependent extension projections, and
return to the incident directory. The client MUST preserve the otherwise valid
account session, refresh account authorization independently of the removed
workbook, and require explicit incident reentry. A transient refresh failure MUST
NOT restore protected content, reopen the incident or imply account-session loss.
An authoritative session failure follows REQ-03-100 instead. Pending work follows
its existing owner lifetime; leaving an incident does not reverse committed
operations or create a cross-incident archive.

Terminal outcomes MUST be scoped to the current incident, socket generation and
account lifetime. The first accepted terminal message is authoritative for that
connection; duplicate messages and the subsequent close MUST NOT repeat or
replace its outcome. Foreign-incident messages and obsolete callbacks MUST NOT
alter stream state, authorization or presentation. A policy close without an
accepted terminal envelope, or a recognizable same-incident terminal envelope
with invalid reason data, MUST suspend protected presentation and mutations and
use bounded authoritative authorization recovery. Such uncertainty alone MUST
NOT end the account session. Transient recovery failure retains suspension and
permits read-only retry. Automatic reconnect and resume MUST remain suppressed
until applicable authorization and refresh requirements are satisfied.
Profiles: base
Verified by: AC-598, AC-484

**REQ-03-299a**
A server-initiated close without an accepted terminal message, with close code
`1001` (going away), `1006` (abnormal) or `1011` (server error), is transient.
The client MUST keep the incident's protected presentation, show the
disconnected state, and reconnect and `resume` with exponential backoff: a
1 s base delay that doubles per consecutive failed attempt up to a 30 s cap,
each delay drawn uniformly from zero to its bound (full jitter). An accepted
`hello` resets the backoff. This clause does not change terminal outcomes or
the REQ-03-299 suppression of reconnect pending authorization recovery, and it
defines no server shutdown event (Core 04 REQ-04-146a).
Profiles: base
Verified by: AC-607

### 2.4 Startup and default surface selection

**REQ-03-027**
Saved-view scope and startup/default surface selection MUST remain separate concerns.
Profiles: base
Verified by: AC-150, AC-153, AC-231

**REQ-03-028**
The per-user startup pointer MUST be `user_workbook_preferences.home_sheet_ref`. The incident-wide fallback pointer MUST be `incident_workbook_preferences.default_sheet_ref`.
Profiles: base
Verified by: AC-150, AC-153, AC-231

**REQ-03-029**
Both pointers MUST use the stable `sheet_ref` shape defined by Core 01 §3.3.10.1. When the pointed surface is any pack-independent base-profile registry surface listed in Core 01 REQ-01-307, the stored `sheet_ref` MUST use `{ "kind": "view_schema", "id": <view_schema_id> }` for the required base surface itself; the `saved_view` form remains valid only for a distinct saved-view object over that schema.

When the pointed surface is an extension workspace, the stored `sheet_ref` MUST use the `extension_workspace` form. A persisted extension-workspace pointer is valid only while the addressed extension profile is claimed, the workspace key remains declared by that profile, and the caller is currently authorized to open the workspace shell. Extension workspace pointers MUST NOT be silently converted to `view_schema`, `saved_view`, visible label, or route-string forms.
Profiles: base, network_flow_activity
Verified by: AC-150, AC-153, AC-231

**REQ-03-030**
Workbook open MUST select the starting surface in this order:

1. an explicit launch `sheet_ref`, if present and still valid for the caller,
2. the caller's `home_sheet_ref`, if present, still valid, and visible to the caller,
3. the incident-wide `default_sheet_ref`, if present, still valid, and visible to the caller,
4. `cartulary.view.timeline.v2`.
The startup selection resource defined by Core 01 MUST return both the selected `sheet_ref` identity and the base `view_schema_id` used for workbook queries so a selected saved view is not collapsed into the base surface identity.
Profiles: base
Verified by: AC-150, AC-153, AC-231

**REQ-03-031**
If a persisted referenced saved view or view schema is missing, deleted, no longer visible to the caller, invalid because a required optional pack is unavailable, or invalid because the referenced `view_schema_id` is not standardized for the current profile, the implementation MUST clear the invalid pointer and continue to the next step in the ordered fallback chain rather than failing workbook open. Invalid explicit launch pointers are not persisted and therefore MUST be skipped without reporting a cleared pointer. This fallback logic MUST NOT depend on the existence of a saved-view object for any pack-independent base-profile registry surface listed in Core 01 REQ-01-307, because those surfaces remain directly addressable by standardized `view_schema_id`.

Startup request-validation failures and persisted-pointer clearing reasons MUST use the Core 01 REQ-01-151.1 reason-code registries. The current profile represents hard-deleted and never-existing saved-view references with `saved_view_not_found`; it does not expose a distinct deleted-vs-never-existed public state. Pack-unavailability fallback MUST use `required_reference_pack_unavailable` only when the addressed view contract declares unavailable `required_reference_pack_keys`. Extension-workspace fallback MUST use extension-specific cleared-pointer reasons only for the `extension_workspace` form; it MUST NOT use `unknown_view_schema` or saved-view reasons for extension workspace unavailability.

An automatic persisted-pointer repair MUST compare and clear the exact stored pointer that was validated as unusable. If the stored pointer changed before the repair write, the implementation MUST preserve the replacement and restart startup selection from current state. An effective clear MUST advance the affected preference resource's `updated_at` exactly once. An effective incident-default clear MUST also set `updated_by_user_id` to the authenticated caller whose startup request triggered the validated repair. A failed comparison, an already-null pointer, or any other no-op MUST preserve `updated_at` and, for the incident default, `updated_by_user_id`. Automatic repair does not grant a non-admin caller the general ability to set, replace, or explicitly clear the incident default.
Profiles: base, network_flow_activity
Verified by: AC-150, AC-153, AC-231

For explicit incident-directory selection or successful creation that opens a workbook without a launch `sheet_ref`, Core 01 §3.3.2.1A reuses this same ordered fallback chain. Authenticated root entry itself displays the directory and does not select a workbook.

**REQ-03-290**
Deployment administration is not a workbook startup surface. The `/deployment-administration` browser context defined by Core 01 §3.3.2.1B MUST NOT be represented as a `sheet_ref`, saved view, system view, built-in tab, `home_sheet_ref`, `default_sheet_ref`, startup fallback candidate, or workbook-surface registry entry.

When a successful incident-bundle import exposes an `Open imported incident` action, activating that action MUST open the imported incident without an explicit launch `sheet_ref` and MUST use the ordinary startup chain in REQ-03-030. The action MUST preserve the imported incident's actual lifecycle state; if the imported incident is `closed`, ordinary closed/read-only behavior applies after open.

Every incident-import Cancel or Open activation MUST obtain a new authoritative
job read started after that activation before cancellation dispatch or workbook
handoff. Action reads MUST take the next serial read slot, with duplicate intents
suppressed. Preflight MUST settle within 30 seconds including queue time. Ordinary
reads, cancel dispatch and workbook handoff each have separate 30-second limits;
admission has a 120-second limit. Client timeout or abort is not evidence of
server cancellation. Pause suppresses automatic observation, not explicit actions.

A preflight failure MUST NOT mutate or navigate. Cancellation requires a currently
cancelable queued/running job. Open requires supported terminal import success and
current incident membership. Selection, departure, hidden state or lifetime change
invalidates undispatched intent. Dispatched cancellation retains its exact replay
ownership across ordinary panel changes; an uncertain attempt is replayable only
after another eligible preflight. Failed handoff retries opening, never import.

Clients MUST retain the last validated job snapshot independently of read activity,
reject conflicting committed incident targets, and tolerate unknown additive result
reference kinds without inferring navigation. Browser time MUST NOT establish job
expiry or availability; server reads do. An unavailable job does not imply deletion
of its durable output. Protected import state MUST clear on session retirement or
confirmed capability loss. Access restoration MUST use an explicit completed
session observation bound to the current lifetime, not session-object identity;
failed confirmation MUST expose explicit retry. Restoration after retirement starts
an empty workflow. A concealed job lookup alone does not prove global access loss.
Profiles: base, incident_portability
Verified by: AC-441, AC-442

**REQ-03-032**
Any incident member MUST be able to set or clear their own `home_sheet_ref`. Only incident admins MUST be able to set or clear `incident_workbook_preferences.default_sheet_ref`.
Profiles: base
Verified by: AC-150, AC-153, AC-231

**REQ-03-289**
Workbook rendering MUST apply the effective density computed by the account-preference contract in Core 01 §3.3.2.3. When the caller's `account_preferences.density_mode` is `null`, the Timeline surface uses `compact` and every other workbook surface uses `default`; when it is non-null, the exact token `compact`, `default`, or `comfortable` applies as the user's density override. Implementations MUST NOT invent custom density tokens, custom row-height persistence, or per-surface density overrides in the current profile.

Changing account density is a presentation preference only. It MUST NOT alter `view_schema` definitions, saved-view objects, saved-view `query_json`, saved-view `layout_json`, query request JSON, row data, row versions, collaboration ordering, `presence_snapshot` or `presence_delta` ordering, per-incident `user_workbook_preferences.home_sheet_ref`, `incident_workbook_preferences.default_sheet_ref`, workbook-startup selection, or incident portability content.
Profiles: base
Verified by: AC-431, AC-432

### 2.5 Investigation workbench navigation and commands

#### 2.5.1 Auxiliary destinations and source fidelity

**REQ-03-311**
The shell MUST provide one auxiliary attachment with destinations Record, Work
and Recovery, closed on initial entry. Startup-surface selection remains §2.4.
Opening another destination MUST detach the previous presentation without
canceling admitted operations, discarding retained authoring, acknowledging
conflicts or dismissing receipts. Execution and authorization remain owner-held.

Record MUST use §2.3A's admitted Details, Relationships, Evidence, History and
Workflow contributions. Inspect value MUST open the complete committed field
in Details with selectable text, Copy and, when writable, explicit Edit.
Copy MUST preserve the complete source, including visually clipped text.
RAW Activity MUST remain inert and preserve whitespace and line endings.
Soft wrap defaults on, remains reader-local and changes no copied or stored text.
Saved content, local authoring, submission, accepted receipt and failed refresh
MUST remain distinct. Ordinary Details still submits only through its declared
Update action or shortcut. Independent reads/failures remain independent.

Work MUST first open to Session working set and provide labeled navigation to
Task Requests, Decisions, Handoffs and Status Reviews. This revision MUST NOT
render inline coordination queue previews or fetch their counts on opening.
Those links open canonical surfaces through §2.5.4 with return context.
Coordination source models and legal transitions remain unchanged.
Recovery retains its existing owner catalog, admission and ordering; Work items
MUST NOT contribute to recovery counts.
Profiles: base
Verified by: AC-572, AC-591, AC-594, AC-595

#### 2.5.2 Commands

**REQ-03-312**
The visible Commands control MUST open a non-modal metadata search. No new
default global shortcut is added; Ctrl/Cmd+K retains link/resolve ownership.

| Descriptor member | Required meaning |
| --- | --- |
| Command ID | Stable client identity independent of label. |
| Family | Capture, Inspect, Relate, Follow up, Review, View, in this order. |
| Label / search terms | Static metadata; source text cannot define commands. |
| Target kind | Exactly shell, surface, committed record, cell, or existing bounded selection. |
| Availability | Current owner-derived eligibility with an authorized safe explanation. |
| Invocation | Exactly one declared owner binding; unknown bindings cannot execute. |

Commands MUST capture its semantic target and pre-launch interaction origin
before taking focus. It MUST borrow focus without blur submission, draft
discard or copying authoring into another store. This is an explicit
focus-borrowing exception like Find, not ordinary editor-to-cell navigation.
The captured target MUST remain visible through an authorized context label;
selection changes MUST NOT silently retarget it.

Each opening starts with empty search and page one. Normalize input, labels and
terms to NFC and locale-independent lowercase; split input on Unicode
whitespace. Every nonempty token MUST occur as a substring in the label or a
static term. Rank by label prefix matching the normalized tokens joined with one
ASCII space, then all tokens in the label, then matches requiring terms.
Ties use family order, normalized label and command ID, with strings compared
by Unicode code-point order. Empty input uses family order and these tie-breaks.
Explicit pages MUST contain at most twenty results. A search change resets
to page one; no result can be hidden solely below the first page.

| Event | Required result |
| --- | --- |
| Type, page, or move focus | No source operation or incident-content search. |
| Cancel | Restore eligible borrowed origin, else the invoking control and existing semantic fallback. |
| New deliberate interaction outside Commands | Close without restoring obsolete focus. |
| Explicit activation | Owner revalidates captured identities, authority, versions, selection and authoring gates. |
| Invocation unavailable | Keep Commands open with a safe reason; no execution. |
| Invocation admitted | Close Commands; invoked owner owns destination focus. |
| Review required | Open owner review; command activation is not confirmation. |
| Completion after detachment | Owner settles operation; no reopening or focus theft. |

The search input and ordinary result buttons MUST be labeled and keyboard
reachable. Enter in the search input MUST NOT execute a result. Optional absent
contributions MUST be omitted; required actions on readable content that are
temporarily blocked MUST expose a safe reason. Unknown bindings and protected
feature details MUST NOT become executable/disclosed through search.
The index MUST NOT become an authorization service, extension registry or
mutation/retry engine. Every action also has a labeled home outside Commands.
Profiles: base
Verified by: AC-574, AC-575, AC-576, AC-596

#### 2.5.3 Session working set

**REQ-03-313**
Pins MUST be insertion-ordered, labeled Session only, and limited to twenty.
A pin is a navigational descriptor, never a record, draft or operation store.

| Kind | Duplicate identity | Opening behavior |
| --- | --- | --- |
| Committed record | Incident + canonical base view schema + record ID | Fresh locator using that base schema's default query. |
| Base surface | Incident + canonical base sheet reference | Default query; compatible current schema working layout, otherwise schema defaults. |
| Saved view | Incident + saved-view ID | Fresh authorized saved-view observation; current persisted query and layout. |
| Supported extension root | Incident + canonical extension sheet reference | Existing owner-declared root entry. |

Record pins use the base-surface pin layout rule. A record pin contains identity,
an optional eligible field hint and an in-memory
authorized display label; a surface pin contains identity and such a label.
The field hint and label MUST NOT participate in duplicate equality.
A duplicate MUST leave position and hint unchanged and announce
Already in working set. Check duplicates before capacity. A twenty-first
distinct target MUST be refused with Working set is full; remove a pin first.
Removing a pin changes no source. Silent eviction is forbidden.

Pinning a modified query MUST be labeled Pin base surface; preserving its query
requires Save as. Saved-view rename does not alter pin identity.
Draft-only records, evidence handles, operation payloads, rows, query pages,
cursor tokens and copied authoring MUST NOT be stored in pins.
Pin record belongs in the Record header, Pin view/Pin base surface in the view
selector, and Remove in Work. Unavailable pins conceal protected labels and
offer generic unavailable feedback and removal.
Record opens use §2.5.4; view opens use ordinary entry after current validation.
Profiles: base
Verified by: AC-587, AC-588, AC-592

#### 2.5.4 Record-directed navigation and window adoption

**REQ-03-314**
A deliberate record-location action MUST capture its semantic destination and
origin and retain the prior authorized presentation until the destination is
admissible. Explicit browsing MAY detach invalid/unsubmitted authoring under
§14.9; omission of detachment leaves the existing attachment. Navigation MUST
NOT submit or discard authoring or bypass ordinary cell acceptance gates.

| Outcome | Required presentation |
| --- | --- |
| Located | Validate and atomically install rows, canonical metadata, surface/query identity and target selection. |
| Outside query | Preserve origin; show This record is outside the current filters, Cancel and Open on base surface. |
| Explicit base opening | New locator request with base defaults; no saved-view update or silent filter reset. |
| Unavailable | Preserve origin; generic unavailable feedback with local recovery, no deletion/existence inference. |
| Operational or contract failure | Preserve eligible origin and offer local read retry; do not reinterpret as unavailable. |
| Unsupported endpoint | Navigation capability unavailable; no page-scanning fallback. |
| Superseded request | No attachment, selection or focus effects. |

The located page's producing request MUST be the ordinary query with its
authored query overrides, limit 100 and returned window-start cursor; null maps
to omitted cursor. Passive reconciliation MUST replay this request, not locate
the original target again. Target movement/deletion follows ordinary live-query
anchor fallback. The initial located window has no earlier checkpoint; its
cursor alone MUST NOT create one. Later actual browsing uses §14.9's bounds.
Refresh explicitly starts at the query beginning.

Successful deliberate location MUST expand only the target's collapsed group,
derived from current accepted `group_values`. It MUST preserve column visibility,
other groups, filters and saved resources. Expansion remains ordinary local
presentation state. Find, passive refresh and range movement do not acquire
this reveal rule.

Focus MUST target the requested visible eligible field, then the first eligible
visible field, then the grid container. Navigation selects a committed cell in
navigation mode; it MUST NOT reopen an editor. Only an explicit Inspect
destination additionally opens Record. New deliberate interaction, unmount or
authority loss invalidates pending attachment and focus intent. A scroll or
mount request is not focus completion. Each admitted navigation intent MUST have
an instance-local attempt identity and distinguish pending admission, accepted
destination, completed presentation, failure and cancellation. Selecting an
already selected saved view MUST observe and apply its current authorized
persisted configuration; matching the prior identity alone is not completion.
Newer attempts MUST fence late outcomes. Presentation completion MUST be observed
from its current owner, independently of read acceptance, and MUST NOT create
another row, draft or operation store. Cancellation by newer deliberate
interaction MUST preserve delivery of that interaction to its intended control.
Profiles: base
Verified by: AC-577, AC-578, AC-579, AC-581, AC-584, AC-589, AC-597

#### 2.5.5 Return trail

**REQ-03-315**
Return MUST use a memory-local stack of at most thirty-two origins, separate
from §14.9's twenty query checkpoints. An origin contains incident and canonical
sheet reference, accepted authored query overrides, compatible `cartulary.layout.v2`
snapshot, optional committed record/field anchor, eligible semantic invoker and
observed saved-view version when applicable. It MUST NOT contain unapplied query
changes, server-added sort tails, rows, editor payloads, evidence, cursor tokens,
DOM references or vendor indices. Extension roots carry only their supported
root reference and eligible invoker; unsupported record/query anchors are absent.

| Event | Stack effect |
| --- | --- |
| Successful explicit surface pivot, pin open, record-location action, related-record opening or record-context entry | Push origin captured when navigation began. |
| Failed, canceled or superseded navigation | No change. |
| Already satisfied semantic destination | No additional entry. |
| Successful Return | Pop restored entry; do not push departing context. |
| Failed/canceled Return | Keep entry. |
| Explicit fallback successfully opens | Consume entry being restored. |
| Thirty-third push | Evict oldest entry only. |

Same pending navigation activation MUST be coalesced. Ordinary cell movement,
editing, inspector section changes and passive reconciliation MUST NOT push.
Return to an already satisfied authorized context counts as successful and pops
once. There is no forward stack and browser Back MUST NOT be intercepted.

Return MUST revalidate current access and schema compatibility. For a record
anchor it first re-fetches one eligible existing checkpoint; if none exists or
the target is absent from that accepted read, it invokes the locator once.
Checkpoint and locator observations MUST be staged; a checkpoint lacking the
anchor MUST NOT replace the origin while location is pending.
It MUST NOT scan pages or retain another checkpoint cache. Invalid-cursor and
freshness recovery share §14.9's existing limit of two automatic recovery
attempts, including at most one invalid-cursor restart; locator fallback MUST
NOT restart that budget. Exhaustion preserves the origin and offers local retry.
A recordless base/view origin without an eligible checkpoint uses a first-page
query. An extension root uses its owner entry contract.

For a changed saved view, restore the captured compatible working query/layout
and independently observe the latest authorized resource as comparison baseline.
Modified reflects actual difference, not version change alone. Overwriting a
changed saved resource requires the existing reviewed update path.
Unavailable saved views or incompatible configurations preserve origin and offer
explicit authorized base opening. This pending-destination rule does not change
REQ-03-022A's fallback for a currently selected resource becoming unavailable.
Outside-query anchors follow §2.5.4. Unavailable record anchors preserve origin
and offer the original authorized surface without asserting record existence.
Displaying or canceling a fallback offer MUST NOT consume the entry.

Successful Return MUST detach an ordinary Record presentation without retiring
owner work; it restores navigation focus, never an editor. Return and inspect
additionally opens the authorized Record destination after admission.
A labeled Return control and one-level Return and inspect alternative MUST be
available in the View bar, with equivalent compact View-menu access.
Profiles: base
Verified by: AC-582, AC-583, AC-584, AC-585, AC-586

#### 2.5.6 Timeline presets and scope

**REQ-03-316**
Timeline's view selector MUST offer these non-persisted presets. Each replaces
the complete authored sort/filter/group configuration, preserves column layout
and leaves saved-view resources unchanged. Modified MUST reflect actual
query/layout difference; applying an identical configuration is not a change.

| Preset | Sort override | Equality filter field and value | Grouping |
| --- | --- | --- | --- |
| Full timeline | Empty | None | Inactive |
| Recent edits | `timeline.edited_at desc` | None | Inactive |
| Unresolved references | Empty | `timeline.has_unresolved_mentions` = true | Inactive |
| Date mismatch | Empty | `timeline.activity_time_pair_state` = `paired_mismatch` | Inactive |
| With attached files | Empty | `timeline.has_evidence` = true | Inactive |

Empty sort uses schema defaults. Inactive grouping omits `group_by`.
Equality filters MUST use Core 01's `field_key`, `op:"eq"` and
`arg:{value:…}` shape. No new predicate or field whitelist is admitted.
Recent edits is not a historical diff; Date mismatch is not all temporal
uncertainty; attached files retain Core 01's finalized-file definition.

Commands searches metadata; Find in loaded rows searches only §13.5's admitted
accepted presentation; Filter changes a server-evaluated query. The UI MUST
label these scopes and avoid incident-wide absence/total claims from local
results. Pending/failed replacement retains accepted rows and labels, with the
request shown as Not applied and Retry/Revert. Applying a preset never writes
source records or creates a snapshot.
Profiles: base
Verified by: AC-590, AC-595

#### 2.5.7 Keyboard ownership and workflow continuity

**REQ-03-317**
Design §8.5 owns the one-event Escape ladder. Native picker and IME ownership,
nested popup dismissal, modal safe cancellation, grid-editor discard and
ordinary Details draft-retaining detachment MUST retain their distinct effects.
A focus-borrowed or detached editor MUST NOT be treated as an active editor for
Escape cancellation. One event MUST NOT cascade through owners.
Overlay focus containment and adjacent-dock focus movement MUST preserve that
ladder and semantic fallback. Existing shortcuts retain their admission rules;
an unavailable shortcut MUST NOT consume the event.
Profiles: base
Verified by: AC-573, AC-574, AC-593

**REQ-03-318**
Capture, paste, correction and rough creation MUST remain usable with the dock
closed and without new canonical-entity, evidence, chronology or coordination
requirements. Core 01 §7.4.1 continues to own the ten source-preserving Timeline
fields. Structural resolution MUST NOT rewrite their raw source strings.
Source activity time, source-entered date text and record/edit attribution MUST
remain distinct; an absent activity instant MUST NOT fall back to creation time.

Related-record authoring MUST display its source association before submission.
Opening it MUST NOT create a record. Success preserves the original context
where the existing binding requires it; failure retains the exact owner draft
and retry identity. Task ownership is not a row lock, review is not proof of
truth, and handoff acknowledgement does not complete linked work. Notes,
Tasks, Decisions, Handoffs and Status Reviews remain the durable source owners;
no working-set record type or mandatory Timeline workflow fields are added.

Opening Record, Work or Commands MUST NOT scan the incident, prefetch every
surface, load full History or retrieve evidence bytes. Passive reads detach
with their destination unless the existing owner requires a read for operation
recovery. Grid adapters, owner commands, query/locator transport, shell
presentation and ephemeral navigation MUST remain independently testable,
using semantic identities rather than vendor coordinates.
Profiles: base
Verified by: AC-591, AC-594, AC-595, AC-596, AC-627

## 3. Collaboration and concurrency model

### 3.1 Concurrency strategy

**REQ-03-033**
The implementation MUST use **field-level optimistic concurrency on top of row versioning**.
Profiles: base
Verified by: AC-009, AC-013, AC-047, AC-231

**REQ-03-034**
Each visible row MUST be bound to the `record_id` and `row_version` emitted by its projection row.
Profiles: base
Verified by: AC-009, AC-013, AC-047, AC-231

**REQ-03-035**
Every grid write MUST include:

- `record_id`,
- the client’s `base_row_version`,
- changed fields only.

For client-driven dependent writes to the same record, including autosave-originated collection actions and non-grid record actions such as review, supersede, delete, restore, rollback, mention-resolution, and evidence-attachment actions, the client MUST derive `base_row_version` from the latest committed `row_version` it has accepted for that record from a prior successful mutation response, authoritative live row patch, or full row returned by the workbook query route. A same-record pending write MUST NOT be considered safe for dependent dispatch until that committed version has been accepted into the client's local committed-version source. If that latest committed version is not available at dispatch time, the dependent write MUST remain queued or the client MUST refresh before dispatching it. The client MUST NOT intentionally dispatch a dependent same-record write from an older rendered row snapshot when a newer committed row version is already known locally. For every active workbook surface, the client MUST treat that local committed-version source as a per-`record_id` high-water mark. An incoming full query row, row-refreshing mutation response, action response, or live sparse row patch whose `row_version` is lower than that high-water mark MUST NOT replace the rendered committed row state for that `record_id` or lower the version used for later optimistic writes.

For editable collection controls, an Enter or Tab commit and the blur event caused by that same keyboard commit are one logical collection commit. The client MUST NOT emit a second autosave mutation for the same control value solely because focus moved after the keyboard commit.
Profiles: base
Verified by: AC-009, AC-013, AC-047, AC-231

**REQ-03-283**
After a successful same-surface row mutation that refreshes or replaces the rendered row, the workbook client MUST preserve the selected `record_id`, restore the owned grid scroll position, and restore focus to a deterministic same-surface continuity target. If the original editor remains active and visible, that editor MAY be the continuity target. If the original editor is removed, hidden, inert, compacted behind an overflow presentation, or otherwise unsuitable for visible focus, the continuity target MUST be a visible row-local fallback such as the row action or inspector affordance for the same `record_id`. This requirement applies to autosave-originated collection actions, inline scalar edits, reviewer lifecycle actions, mention-resolution actions, and other row-local inspector actions that complete without leaving the current workbook surface.

When a row-local mutation requires follow-up same-surface refresh or render work before the workbook can show the mutation's canonical consequences, the mutation's continuity boundary includes that follow-up work. The client MUST NOT treat continuity as settled solely because the mutation response rendered. It MUST preserve the row-local continuity target until the required follow-up has rendered, or until that follow-up reaches a terminal failure state and the client restores a deterministic row-local fallback.
Profiles: base
Verified by: AC-005, AC-006, AC-188, AC-190, AC-205, AC-231

### 3.2 Server-side conflict behavior

**REQ-03-036**
If the current row version matches the supplied `base_row_version`, the patch MUST apply normally.
Profiles: base
Verified by: AC-009, AC-126, AC-231

**REQ-03-037**
If another user has changed the row:

- when the other change touched a different field, the server MUST auto-rebase and accept the write,
- when the other change touched the same field, the server MUST reject the write with a conflict payload.
Profiles: base
Verified by: AC-009, AC-126, AC-231

**REQ-03-038**
For `conflict_resolution_class='text_compare_merge'`, same-field detection MUST be keyed by `field_key`, not by textual subrange. The server MUST reject the original patch with `error.code='same_field_conflict'` whenever another committed write changed that same writable `field_key` after `base_row_version`, even if a deterministic clean text merge suggestion would be possible.
Profiles: base
Verified by: AC-009, AC-126, AC-231

**REQ-03-039**
At minimum, the conflict payload MUST preserve:

- the stable `field_key`,
- the client-submitted value,
- the persisted server value,
- the client `base_row_version`,
- the current `row_version`.
Profiles: base
Verified by: AC-009, AC-126, AC-231

**REQ-03-040**
A same-field conflict MUST remain unresolved until an analyst explicitly chooses a resolution. Same-field edits MUST NOT silently overwrite each other.
Profiles: base
Verified by: AC-009, AC-126, AC-231

### 3.3 Analyst-facing same-field conflict resolution

#### 3.3.1 Resolver surface and conflict state

**REQ-03-041**
When a same-field conflict occurs, only the affected cell MUST enter conflict state.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

**REQ-03-042**
The conflicted cell MUST continue to display the current saved server value plus a visible conflict marker. The client MUST retain the analyst's unsaved local value separately and MUST NOT render that local value as though it were already saved.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

**REQ-03-043**
The analyst-facing resolver MUST open from the conflicted cell and MUST keep the main grid visible while the resolver is open. The implementation MAY realize this as a compare drawer or another same-surface panel, provided the row containing the conflicted cell remains in view.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

**REQ-03-044**
Closing the resolver without selecting a resolution MUST leave the cell in conflict state.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

**REQ-03-045**
The workbook save-state presentation MUST remain `Conflict` until every unresolved same-field conflict local to that client has been cleared or resolved.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

When same-cell presence is available before the conflict occurs, the UI SHOULD show a hint equivalent to another analyst actively editing the field.

**REQ-03-046**
The analyst MUST be able to continue editing other rows or cells while a same-field conflict on a different cell remains unresolved.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

**REQ-03-047**
After an explicit same-field conflict resolution or clear action, focus MUST return to the same cell and scroll position MUST be preserved.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-042, AC-231

#### 3.3.2 Resolver contents and safety rules

**REQ-03-048**
The resolver MUST display:

- row context sufficient to identify the record without leaving the sheet,
- the field display label and stable `field_key`,
- the saved value plus the actor and timestamp of that saved value,
- the analyst's unsaved local value,
- for merge-capable fields, a diff summary against the common base,
- direct resolution actions in plain language.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-040, AC-041, AC-042, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

The resolver SHOULD open with a message equivalent to: `This field changed before your edit was saved. Review the saved value and your unsaved value.`

**REQ-03-049**
The resolver MUST NOT default focus to a destructive action such as `Use my unsaved value`.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-040, AC-041, AC-042, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-050**
Initial keyboard focus MUST land on the conflict summary or an equivalent non-destructive element.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-040, AC-041, AC-042, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-051**
Pressing Enter while the resolver first opens MUST NOT resolve the conflict.
Profiles: base
Verified by: AC-037, AC-038, AC-039, AC-040, AC-041, AC-042, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

#### 3.3.3 Contract-declared resolution classes

**REQ-03-052**
For each write-back-capable `field_key`, `view_schemas.writeback_contract` MUST declare `conflict_resolution_class`.
Profiles: base
Verified by: AC-118, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

The closed vocabulary is:

| `conflict_resolution_class` | Required use | Required resolver behavior |
| --- | --- | --- |
| `atomic_replace` | scalar fields such as timestamps, enums, numbers, single-value identifiers, and state fields | present explicit `Keep saved value` and `Use my unsaved value` actions |
| `text_compare_merge` | analyst-authored free text such as Timeline v2 visible operational text, note body, and description | present side-by-side comparison with change highlighting and an optional `Edit merged value` path |
| `collection_review` | multi-value chip or set fields such as tags, support refs, and hidden inspector-side Timeline mention actions | present base, saved, and local deltas plus a final preview before commit |

**REQ-03-053**
Unknown or omitted classes MUST behave as `atomic_replace`.
Profiles: base
Verified by: AC-118, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

#### 3.3.3.1 Operational semantics for `text_compare_merge`

**REQ-03-054**
`text_compare_merge` is a plain-text merge-capable conflict class. It MUST treat the field value as a scalar text value and MUST NOT parse or interpret Markdown structure, HTML structure, entity chips, links, or any other rendered representation.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-055**
For merge computation only:

- `null` MUST be treated as the empty string,
- line endings MUST be normalized from `CRLF` or `CR` to `LF`,
- all other code points MUST be preserved exactly.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-056**
The authoritative merge unit is the line. The server MAY compute a deterministic three-way merge suggestion from `base_value`, `server_value`, and `client_value`, but the presence or absence of a clean suggestion MUST NOT change same-field conflict detection under §3.2.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-057**
For this class, a changed line hunk is a maximal contiguous changed line range relative to the normalized `base_value`. A clean merge suggestion exists only when the client-side and server-side changed line hunks are disjoint in base-line coordinates and the two sides do not both insert at the same base boundary. When a clean suggestion exists, the server MUST materialize `suggested_merged_value` by applying the non-overlapping hunks to the normalized `base_value` in ascending base order.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-058**
Word-level or character-level highlighting MAY be used for presentation inside changed lines, but that highlighting is non-authoritative and MUST NOT control conflict detection or merge validity.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-059**
The server MUST NOT silently auto-commit, auto-accept, or auto-retry a same-field text edit. If the deterministic line merge is clean, the conflict object MAY include `suggested_merged_value`. If the merge detects overlapping changed line hunks, or competing insertions at the same base position, the conflict object MUST omit `suggested_merged_value`.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-060**
The merge editor MUST start from the current saved value and MUST keep the analyst's unsaved local draft visible as reference. If `suggested_merged_value` is present, the UI MAY offer `Apply suggested merge` or equivalent, but MUST NOT apply it implicitly.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

For short one-line fields such as `task.title`, this line-based rule means a clean suggestion will often be absent. In that case the analyst resolves the conflict explicitly using the saved value and local draft already shown in the resolver.

**REQ-03-061**
A later profile that needs structured Markdown, rich-text, or semantic entity-aware merge MUST define a new `conflict_resolution_class` rather than widening `text_compare_merge`.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-062**
For relationship cells that mix unresolved mention tokens and canonical entity links, the resolver MUST preserve those as different object types. It MUST NOT coerce unresolved tokens and canonical chips into plain delimited text solely for conflict presentation.
Profiles: base
Verified by: AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

#### 3.3.4 Same-field conflict transport contract

**REQ-03-063**
A same-field conflict response MUST use `409 Conflict` or an equivalent explicit concurrency-conflict status in deployments that do not expose HTTP directly.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-064**
A same-field conflict response MUST use the generic error envelope defined in Core 01 §3.3.6 rather than the normal transient retry path.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-065**
The response MUST set `error.code` to `same_field_conflict`, set `error.status` to `409`, and include an `error.conflict` object.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-066**
The `error.conflict` object MUST include at least:

- `conflict_token`,
- `record_id`,
- `field_key`,
- `conflict_resolution_class`,
- `base_row_version`,
- `current_row_version`,
- `client_value`,
- `server_value`,
- `server_updated_by`,
- `server_updated_at`,
- `base_value` for merge-capable fields, or `base_revision_ref` only when a later profile or future `conflict_resolution_class` explicitly allows it.

`conflict_token` is an opaque server-issued value. Clients MUST NOT parse, alter, mint, or depend on token internals. The server MUST verify that the token is valid for the addressed route family, record, field, current conflict window, and submitted resolution payload before accepting an explicit resolution request; unsigned or client-editable conflict claims are not sufficient authority.

The current base-profile token format is conflict token v3. Its external form
is `cft3.<key_id>.<sealed_payload>`, is at most `4096` bytes, and carries no
client-readable claim payload. The sealed canonical claims are exactly token
version, route key, record ID, view-schema ID, field key, conflict-resolution
class, base row version, current row version, request hash, `issued_at`, and
`expires_at`. The fixed TTL is `30` minutes and `expires_at` MUST equal
`issued_at + 30 minutes`; a verifier MAY admit at most `60` seconds of positive
issuance clock skew. Malformed, unsupported-version, unknown-key, retired-key,
tampered, expired, or binding-invalid tokens MUST collapse to the same
authorized invalid-token response. Conflict token v2 and every unsealed or
authentication-master-derived format are unsupported after v3 adoption.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231, AC-526, AC-529

Contract ownership: this section owns the public same-field conflict interaction and transport contract. Revisions MUST own the generic cryptographic token, revision-window, deterministic plain-text merge, and revisionless `keep_saved` coordination behind one `conflicts` capability. Workbook transport MUST NOT own those mechanics. Each authoritative source owner remains responsible for its writable fields, collection operations, current source state, conflict revalidation, and mutation. Application composition constructs source-owner providers and validates the complete immutable catalog. This split MUST preserve token opacity, route-family binding, field binding, request-hash binding, current conflict-window validation, and the public route and envelopes in this section.

**REQ-03-067**
When `conflict_resolution_class='text_compare_merge'`, the conflict object MUST include `base_value`; `base_revision_ref` alone is insufficient for the base profile. In that case `error.conflict.client_value`, `error.conflict.server_value`, and `error.conflict.base_value` MUST each be the raw text scalar for the field or `null`. The conflict object MAY additionally include `suggested_merged_value`, which, when present, MUST also be the raw text scalar for the field or `null`. The presence of `suggested_merged_value` means only that the server found a deterministic clean line merge suggestion and MUST NOT imply that the rejected write has been accepted.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-068**
When `resolution_kind='merged_value'` targets `conflict_resolution_class='text_compare_merge'`, `resolved_value` MUST be the final plain-text scalar for the field or `null`. `resolved_value` MUST NOT be a diff script, markup object, token list, AST, or field-specific merge action object. The server MUST persist that value through the field's ordinary write target, subject only to ordinary field validation and the same newline canonicalization used by ordinary writes.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-069**
When `conflict_resolution_class='collection_review'`, the conflict object MUST include `base_value`. In that case `error.conflict.client_value`, `error.conflict.server_value`, and `error.conflict.base_value` MUST each use `collection_value_v1`. The server MUST preserve distinct item kinds in those values and MUST NOT collapse unresolved mentions, resolved entity refs, tags, aliases, or linked-record references into raw string arrays or plain delimited text for conflict transport.
For a Timeline `timeline.attached_evidence_ids` conflict preview, the source owner
MUST validate every requested `add_record_ref` target against current Evidence
facts before base-collection simulation or duplicate coalescing. Each target MUST
be a non-deleted Evidence record in the source Timeline row's incident. Evidence
availability or completed upload is not a prerequisite for attachment. An
ineligible target MUST reject with `400 invalid_mutation_payload`,
`error.details.field=timeline.attached_evidence_ids`, and
`error.details.reason_code=invalid_value`, without source, projection, history,
successful idempotency or Collaboration effects. This read-only preview admission
does not replace the protected current-target admission required for an actual
write or later conflict resolution.
For Timeline Host/Identity Mention conflict previews, every target of
`add_resolved_ref` or `resolve_item` MUST likewise pass read-only current source
admission before preview simulation. Its Records envelope MUST be non-deleted,
in the source Timeline incident, and of the field-derived Host/Identity type;
its typed entity state MUST be `stub` or `canonical`. Merged entities are
ineligible even when their envelope remains live. Ineligibility MUST reject with
`400 invalid_mutation_payload`, `error.details.field` identifying the affected
Mention collection and `error.details.reason_code=invalid_value`, without
persisted effects. Later accepted writes still require their ordinary protected
current-target admission; a preview is not a reservation or authorization to write.
Existing-item actions in a Timeline Mention conflict preview MUST identify a
current Mention belonging to the addressed source row, collection field and
field-derived entity type. Missing, foreign-row or wrong-field identities MUST
reject with `400 invalid_mutation_payload`, the affected collection in
`error.details.field`, and `error.details.reason_code=invalid_value`, without
persisted effects. Dismissed Mentions remain valid source identities for this
check. Identity admission neither makes an illegal lifecycle transition legal
nor replaces the source owner's transition checks at an accepted write.
For base-visible Mention identities, the preview MUST evaluate the ordered action
sequence against the simulated base state using the legal transition matrix in
Core 01 Table 3.3.5.5-A. A dismissal hides the item but preserves its private
simulation slot, so a later legal restore returns it to its original position.
An illegal step MUST reject with `409 illegal_transition`, its simulated
`from_status` and requested `to_status`, `reason_code = transition_not_allowed`
and empty `violated_guards[]`, without persisted effects. Preview actions MUST retain factual Mention version
tokens; they MUST NOT invent versions for hypothetical future commits.
A referenced Mention absent from `base_value` MAY supplement the simulation only
when its current source state is `dismissed`. The source owner MUST then seed a
private dismissed slot from its current identity, entity type, raw text, factual
Mention version and ordinal; it MUST NOT add that slot to `base_value` or claim
these current facts reconstruct historical hidden state. The ordinary transition
matrix governs the slot. A legal restore MUST make it visible in source ordinal
position, before newly requested Mention additions. A current active identity
absent from the base MUST reject with `400 invalid_mutation_payload`, the affected
collection in `error.details.field`, and `error.details.reason_code=invalid_value`.
If source facts needed to establish retained-item order are unavailable, the server
MUST use the ordinary unavailable-base `row_version_conflict` fallback. These
preview rules do not authorize a subsequent write against stale source state.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-070**
When `resolution_kind='merged_value'` targets `conflict_resolution_class='collection_review'`, `resolved_value` MUST use `collection_actions_v1` evaluated against the `server_value` collection carried in the same conflict object.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-071**
The client MUST place same-field conflicts into a client-local conflict queue keyed by the canonical composite `record_id:field_key`.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-072**
The client MUST keep this conflict queue separate from the transient local pending queue used for retryable transport failures.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231, AC-381

**REQ-03-073**
A same-field conflict MUST NOT auto-retry.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-074**
When exposed over the public HTTP surface, the explicit resolution request MUST use `POST /api/v1/records/{record_id}/conflicts/{conflict_token}/resolve`.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

**REQ-03-075**
An explicit resolution request MUST include:

- `conflict_token`,
- `resolution_kind` with one of `keep_saved`, `use_unsaved`, or `merged_value`,
- `resolved_value` when required by the chosen `resolution_kind`.

For a validly routed request, enforcement MUST proceed in this order: authenticate the current session and enforce CSRF for cookie authentication; parse the path `record_id`; resolve that path record through caller-visible membership lookup and require incident role `editor` or higher; only then parse and verify the conflict token and its path and route binding; strictly decode the request body and require its token to equal the path token; then dispatch to the authoritative source owner for atomic incident-lifecycle, record, view, field, conflict-window, idempotency, and resolution revalidation. Publication MUST occur only after a non-replayed commit.

The resulting precedence is fixed: missing, invalid, or inactive session returns `401 session_required`; CSRF failure returns `403 csrf_verification_failed`; a missing record or caller without incident membership returns hidden `404 incident_not_found`; a visible record with role below `editor` returns `403 authorization_denied`; only an authorized caller can receive `400 invalid_mutation_payload` with `details.field='conflict_token'` for a malformed, tampered, unsupported-route, path-mismatched, or cross-record token; invalid body then receives the route-owned `400` validation result; a valid stale token receives `409 same_field_conflict` with a fresh conflict object; and a valid current token uses the existing success contract. Every rejected request MUST leave source state, change sets, revisions, projections, idempotency state, and collaboration publication unchanged.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231, AC-526, AC-528

**REQ-03-076**
If the same field changes again before the analyst resolves the conflict, the server MUST reject the stale `conflict_token` and return a fresh same-field conflict payload in the same generic error envelope. The client MUST preserve the analyst's unsaved local draft and refresh the compare surface against the newest saved value.

Conflict-resolution idempotency is scoped to the authenticated actor, addressed record, and `client_txn_id`. Exact replay with the same normalized resolution request MUST return the original successful result. Reuse of that idempotency key with different normalized resolution content MUST fail with `409` and `error.code='client_txn_conflict'`. Reuse of the same conflict token with a new idempotency key is a new attempt and MUST repeat current authorization, incident-lifecycle, record, field, and source conflict-window validation; when the token's otherwise valid conflict window is now stale, that attempt MUST return `409 same_field_conflict` with a fresh conflict object. Rejected requests and exact successful replays MUST create no duplicate source mutation, change set, revision, projection update, successful idempotency result, or Collaboration publication.
Profiles: base
Verified by: AC-126, AC-203, AC-204, AC-226, AC-227, AC-228, AC-229, AC-230, AC-231

#### 3.3.5 Local draft, history, and analytics boundary

**REQ-03-077**
Unresolved same-field conflict drafts MUST be treated as client-local unsaved work rather than authoritative incident state.
Profiles: base
Verified by: AC-041, AC-163, AC-231

**REQ-03-078**
Until explicitly committed, they:

- MUST NOT be broadcast to other analysts,
- MUST NOT appear in history, search, exports, or snapshots,
- MUST remain memory-local in the base profile.
Profiles: base, snapshot_reporting
Verified by: AC-041, AC-163, AC-231, AC-233

**REQ-03-079**
If a deployment later adds durable local draft persistence, that persistence MUST be explicitly configured and session-scoped.
Profiles: base
Verified by: AC-041, AC-163, AC-231

**REQ-03-080**
Selecting `Use my unsaved value` or `Edit merged value` MUST create a new attributed `change_set` and a new row-field mutation against the current row version.
Profiles: base
Verified by: AC-041, AC-163, AC-231

**REQ-03-081**
Selecting `Keep saved value` MUST clear the local conflict without creating a new source revision.
Profiles: base
Verified by: AC-041, AC-163, AC-231

**REQ-03-082**
The implementation MAY record same-field conflict analytics, but it MUST NOT persist discarded field content solely for analytics. Conflict analytics SHOULD be limited to field identifier, timing, actors, and chosen outcome.
Profiles: base
Verified by: AC-041, AC-163, AC-231

#### 3.3.6 Paste-time same-field conflicts

**REQ-03-083**
During multi-cell paste:

- non-conflicting cells MUST commit normally,
- same-field conflicts MUST move into the same-field conflict queue,
- conflict entries MUST be ordered by source row ordinal and then source column ordinal for the paste operation,
- the UI MUST present one grouped same-surface conflict navigator for the paste operation rather than one blocking modal per conflicted cell. The implementation MAY realize this as a grouped conflict tray or another same-surface grouped navigator.
Profiles: base
Verified by: AC-040, AC-231

**REQ-03-084**
When a paste produces at least one same-field conflict, the committed non-conflicting portion of the paste MUST remain one visible `change_set`. If a valid paste produces only same-field conflicts, the batch result MUST contain an empty `rows[]` and no `change_set_id`. Each later per-cell conflict resolution MUST create its own attributed `change_set`.
Profiles: base
Verified by: AC-040, AC-231

**REQ-03-085**
The base profile MUST NOT offer a blanket action such as `Use my value for all conflicts`.
Profiles: base
Verified by: AC-040, AC-231

### 3.4 Client addressing rules

**REQ-03-086**
The client MUST NOT address or mutate a row by:

- visible row number,
- sort position,
- filtered position,
- grouped position,
- displayed cell values.
Profiles: base
Verified by: AC-013, AC-047, AC-125, AC-231

**REQ-03-086a — Client public-error decoding**
The client MUST decode every public HTTP error response against the
operation's contract (Core 01 REQ-01-702):

- the body MUST be a valid error envelope;
- `error.status` MUST equal the HTTP status;
- `error.code` MUST be a code the operation declares for that status. Every
  operation declares `500` `internal_error` (Core 01 REQ-01-229) and `503`
  `service_unavailable` (Core 01 REQ-01-702).

A response that fails any check is a client contract failure, handled exactly
like an invalid success response; its code MUST NOT drive feature behaviour.
A `503` `service_unavailable`, which every operation declares, MUST be shown as
temporary unavailability with a retry path, never as a contract failure.
Feature code MUST branch only on the operation's declared codes, typed from the
generated operation bindings. Failures the client originates itself, such as
transport loss, timeouts and contract failures, use one closed client-local
code set that MUST NOT overlap the registered server codes.
Profiles: base
Verified by: AC-611, AC-618

## 4. Save behavior and presence

### 4.1 Autosave

**REQ-03-087**
The grid MUST autosave on:

- Enter,
- Tab,
- blur,
- paste completion.
Profiles: base
Verified by: AC-043, AC-231

**REQ-03-088**
The normal workflow MUST NOT require an explicit Save button.
Profiles: base
Verified by: AC-043, AC-231

### 4.2 Save-state presentation

**REQ-03-089**
The UI MUST present a compact save state using exactly these user-visible labels:

- `Syncing`,
- `Saved`,
- `Conflict`.

For the base profile, the label mapping is:

- `Syncing`: at least one workbook mutation is in flight or the local pending queue is non-empty, including while replay is paused waiting for connectivity recovery, re-authentication, or an HTTP re-query required by `REQ-03-096`.
- `Saved`: no workbook mutation is in flight, the local pending queue is empty, and the client has no unresolved same-field local drafts for that workbook state.
- `Conflict`: at least one unresolved same-field conflict exists, or queue overflow has refused admission of a new replay unit, or replay is halted on a non-retryable failure that requires analyst action.

When the save-state label is `Conflict` because unresolved same-field local drafts exist, the status strip MUST render exactly one primary label, `Conflict`, and MAY render one user-facing same-surface secondary message that summarizes the affected conflict count. That ordinary visible status-strip summary MUST NOT use `record_id`, `field_key`, `conflict_token`, route names, or raw public error text as its primary copy. The client MAY retain those anchors for resolver routing and MAY expose them as technical metadata in an appropriate secondary detail surface.

Ambient collaboration state MUST NOT change this label mapping.

An admitted explicit workbook mutation awaiting authoritative settlement remains
in flight for this presentation, including an uncertain transport outcome. An
unsubmitted retained draft is not an admitted mutation or pending replay unit.
An acknowledged mutation is saved even when its follow-up reads require recovery;
those reads MUST NOT count as in-flight mutations. A definitive rejection outside
FIFO replay MUST NOT alone produce `Conflict` unless it establishes an unresolved
same-field conflict. Feature-specific review, uncertain replay, and refresh
obligations remain discoverable separately from the three primary save labels.
Profiles: base
Verified by: AC-043, AC-231, AC-376

**REQ-03-282**
When a workbook-dispatched record action requires `base_row_version`, the client MUST NOT dispatch that action while same-record local workbook mutation work is queued, in flight, or blocked by a refresh boundary. The client MUST first wait until the row has a known latest committed `row_version` for that record, then use that committed version as the action's `base_row_version`. If the pending queue is halted, authentication-paused, overflowing, or blocked by an unresolved same-field conflict, the client MUST fail the action locally through the workbook conflict state rather than guessing a stale base version.
Profiles: base
Verified by: AC-043, AC-125, AC-126, AC-181, AC-183, AC-200, AC-231

### 4.3 Presence

**REQ-03-090**
The UI MUST provide all of the following presence indicators:

- workbook-header presence avatars for users on the same sheet,
- row-gutter indicators when another analyst is focused on a row,
- same-cell indicators when another analyst is actively editing the same field and such a signal is available.
Profiles: base
Verified by: AC-008, AC-132, AC-231

**REQ-03-091**
Presence and live row updates MUST be driven by the bounded WebSocket message families defined in Core 01 §3.3.10 rather than by a second mutation API.
Profiles: base
Verified by: AC-008, AC-132, AC-231

#### 4.3.1 Collaboration message application

Implementation note: replayable `record_changed`, incident `job_progress`, and
admitted `extension_resource_changed` messages share one Collaboration-owned,
per-incident durable sequencer. Source owners append deterministic semantic
intents in their authoritative transactions. Each participating committed live
record revision contributes exactly one `record_changed` intent; transaction
rollback contributes none, and historical incident-bundle import contributes
none for imported historical revisions. The dispatcher assigns public event IDs
and stream sequences after commit. The live hub owns delivery and presence, not
sequence or replay history. Resume and live delivery recheck current session,
incident, and membership authorization. These internal boundaries do not change
the WebSocket v1 JSON message shapes below.

**REQ-03-092**
The client MUST include its initial workbook presence in `hello` or `resume` and MUST send `presence_update` whenever any of the following changes:

- the active workbook surface changes to a different `sheet_ref`,
- the focused `record_id` changes,
- same-cell editing starts or stops for a writable `field_key`,
- the client becomes `idle` or returns from `idle`.

When the active workbook surface is any pack-independent base-profile registry surface listed in Core 01 REQ-01-307 and the user is on the required base surface itself rather than a distinct saved-view object over the same schema, the transmitted `sheet_ref` MUST use `kind = view_schema` with the standardized `view_schema_id`; opening a distinct saved view over that schema MUST instead transmit `kind = saved_view` with that saved view's `saved_view_id`.

When the active workbook surface is an extension workspace, the transmitted `sheet_ref` MUST use the `extension_workspace` form with the exact extension profile and workspace key. In the current Network Flow Activity revision, extension-workspace presence MUST NOT populate `record_id` or `field_key`, because Network Flow tables and rows are not Core record envelopes or view-schema fields. A later extension that needs richer presence anchors MUST define extension-owned focus anchors and Core 01 wire semantics before emitting them.
Profiles: base, network_flow_activity
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231

**REQ-03-093**
The client MAY coalesce rapid local cursor motion, but the server-visible presence state for any stable user-visible change MUST settle within 1 second.
Profiles: base
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231

**REQ-03-094**
Workbook-header presence avatars MUST be derived from `presence_snapshot` and `presence_delta` records whose `sheet_ref` exactly matches the active workbook surface. Row-gutter indicators MUST be derived from matching `record_id`. Same-cell indicators MUST be derived from matching `record_id` plus `field_key` with `mode = editing`. The client MUST key these indicators from `sheet_ref`, `record_id`, and `field_key`; it MUST NOT infer collaboration state from visible tab labels, row numbers, or column headers. The client MUST treat `presence_snapshot.payload.presences[]` as a keyed collection by exact `connection_id` and MUST NOT infer recency, tie-break, or presentation order from array position. The client MUST also preserve the distinction between a direct base coordination surface addressed as `sheet_ref.kind="view_schema"` and a distinct saved view over the same schema addressed as `sheet_ref.kind="saved_view"`. Any avatar order shown in the UI MAY use a separate deterministic local presentation rule, but that presentation order is non-authoritative and MUST NOT be fed back into diffing, cache keys, or resume-state checks.

For extension workspaces, presence matching MUST compare the full `extension_workspace` `sheet_ref` exactly. A client MUST NOT merge presence for two extension profiles, two workspace keys, an extension workspace and a same-label base surface, or an extension workspace and any saved view. Extension-workspace presence MAY be shown at the workspace header level, but row-gutter and same-cell indicators MUST remain unavailable unless a later owner defines stable extension focus anchors.
Profiles: base, snapshot_reporting, network_flow_activity
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231, AC-233

**REQ-03-095**
Presence updates are ambient last-write-wins state. They MUST NOT change the local save state, conflict queue, or local pending queue.
Profiles: base
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231, AC-376

**REQ-03-096**
When a replayable `record_changed` message arrives, the client MUST de-duplicate it by `(incident_id, stream_seq)`. If the client detects a gap in replayable `stream_seq` or receives `resume_ack.status = reset_required`, it MUST stop incremental apply and re-query the current view through the HTTP query route before presenting the sheet as synchronized again. A replayed or live `record_changed` message whose `row_version` is older than the client's accepted high-water mark for the same `record_id` MUST be treated as stale and MUST NOT trigger a row regression or a compensating refresh solely for that stale message.
Profiles: base
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231

**REQ-03-097**
When the active surface's underlying `view_schema_id` appears in `record_changed.payload.affected_views[]`, the client MUST locate the relevant entry by exact `view_schema_id` rather than by array position, MUST treat `changed_field_keys[]` as a canonical set of exact `field_key` identifiers rather than mutation order, and MUST apply the matching entry as follows:

- `patch`: treat `patch_cells` as `view_row_patch_v1`; update only the `patch_cells.cells` members present in the event, apply only the `patch_cells.group_values` members present in the event, replace the row's `row_version` with the authoritative value from `patch_cells.row_version` only when that value is not older than the client's accepted high-water mark for the same `record_id`, treat an included cell `{ "value": null }` as authoritative null when that field contract admits null, treat omitted cells and omitted grouping scalars as unchanged, preserve selection and edit anchoring by `record_id`, and clear any matching local pending-queue entry only when the authoritative event covers that row and row version or a later committed row version,
- `invalidate`: mark the row or affected visible block dirty and refresh it through the existing HTTP view-query route rather than inventing a separate WebSocket read path or synthesizing a sparse patch the server did not send,
- `remove`: remove the row from the current materialized grid or mark it absent on the next synchronized query, and if the removed row was selected, clear the selection or move it according to the normal row-removal behavior without silently rebinding the old selection to a different `record_id`.

The client MAY use `changed_field_keys[]` for cache invalidation or reconciliation hints, but MUST NOT attach semantics to the order of those entries.
Profiles: base
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231, AC-368

**REQ-03-098**
A client that originated the mutation MUST reconcile against the same echoed `record_changed` message family as every other subscriber. Incoming collaboration messages MUST NOT surface unresolved same-field local drafts as saved state or overwrite the client-local conflict queue defined in §3.3.4 and §3.3.5. When a terminal polled job resource or a terminal `job_progress` message includes `result_summary.resource_refs[]`, the client MUST treat those refs as a compact navigation summary rather than a deep result payload. The client MUST surface known current-profile `kind` values as non-modal result chips or links on the current surface, MUST degrade unknown `kind` values to `result_summary.message`-only rendering without failing job rendering, MUST treat `route` as an opaque same-origin path rather than a UI-local route or preview/download handle, and MUST NOT auto-follow `route` or automatically change the active workbook surface, selection, or scroll position when the terminal result arrives. If the client already has a stronger local navigation affordance for a known `kind`, it MAY use that affordance, but it MUST NOT require UI-route strings inside the job resource.
Profiles: base
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231

**REQ-03-098A**
When a replayable `extension_resource_changed` message arrives for an extension workspace or extension resource that the client currently has materialized, the client MUST de-duplicate it by `(incident_id, stream_seq)` using the same replay high-water mark as `record_changed`. The client MUST key the event by `extension_profile_id`, `resource_kind`, and `resource_id`, never by visible label, route text, current inner tab label, sort order, or array position.

For `change_kind='invalidate'`, the client MUST mark the matching extension resource, workspace list, or derived view dirty and refetch only through the extension owner's HTTP routes after rechecking that the profile remains claimed and the caller remains authorized. A `reason_code='renamed'` event is an invalidation, not a client-side label patch; the client MUST refetch authoritative resource metadata before displaying the new label.

For `change_kind='remove'`, the client MUST immediately remove the matching extension resource from local navigation, close any resource-specific panel or inner tab scoped to that resource, discard cursors or graph/query result state scoped to that resource, and clear active selection if it points at the removed resource. `reason_code='soft_deleted'` and `reason_code='authorization_lost'` MUST both remove the resource from the current client view; authorization loss MUST NOT surface stale resource labels, row data, graph state, cursor contents, or import-source metadata after the event is applied. If the active extension workspace itself is no longer visible after applying the event, the client MUST leave the extension workspace and run the ordinary startup fallback chain from REQ-03-030 rather than keeping an empty unauthorized shell.

Unknown extension profiles, resource kinds, resource identifiers not currently materialized by the client, and future `reason_code` values MUST NOT fail the socket or corrupt base workbook state. The client MAY ignore such events after advancing the replay high-water mark, but it MUST NOT infer base `view_schema_id`, saved-view, or Core record effects from an extension-resource event.
Profiles: base, network_flow_activity
Verified by: AC-129, AC-131, AC-132, AC-133, AC-134, AC-135, AC-136, AC-231

#### 4.3.2 Closed incident workbook mode

**REQ-03-287**
When the incident resource exposes `status='closed'`, the workbook MUST remain visible and readable to current incident members, render a persistent incident-lifecycle state labeled exactly `Closed, read-only`, and treat that lifecycle state as separate from the compact save-state labels defined in §4.2. The client MUST disable or hide authoritative source-state write affordances, including row creation, cell editing, destructive actions, same-field conflict resolution, mention resolution, evidence attachment, and incident metadata patch controls. The client MUST retain read affordances and allowed derived operations, including incident list/get navigation, workbook queries, record history, evidence preview/download, saved views, workbook preferences, and extension-authorized snapshot, report, release, or incident-export actions.
Profiles: base, snapshot_reporting, incident_portability
Verified by: AC-424

**REQ-03-287a**
For the Snapshot and Reporting Extension Profile, Core 03 owns only workbook-surface interaction with source-state fields and extension-route affordances. It MUST expose ordinary inspector controls for the six Core-owned Host/Identity party assignment collections, using the ordinary Party picker, retained drafts, current row version, and entity mutation authority. The controls MUST remain readable when editing is unavailable and MUST apply the existing lifecycle and conflict behavior. It MAY link to snapshot, release, report-composition, validation, or preview routes allowed by Core 01 and Core 04. It MUST NOT define report export-model derivation, render bytes, redaction outcomes, composition operation effects, diagram layout semantics, authored-text substitution, release approval, or report-builder schema conformance. Those behaviors remain owned by the Reporting Subsystem NLSpec, Report Composition NLSpec, Core 01, and Core 04.
Profiles: snapshot_reporting
Verified by: AC-233

**REQ-03-287b — proposed coordinated Reporting companion**
When the Snapshot and Reporting Extension Profile is claimed and its exact contract
major and snapshot/release route families are supported by the client, the workbook
MUST expose `Snapshots and reports` in its nonmodal incident controls. Editors,
reviewers and admins MAY create an immutable snapshot, then request a Slidev
internal draft using the current built-in default template and admission-resolved
internal redaction. The UI MUST identify the output as an internal draft; it MUST
NOT imply approval, publication or a download endpoint. Existing server role,
profile and incident authorization applies, including to closed incidents.

The presentation MUST show progress and cancellation for the exact admitted common
Job while the grid remains usable. A successful snapshot result MUST bind the
exact snapshot ID and incident before report admission. A successful render MUST
bind the exact release ID. Contradictory scope, result identity, route, terminal
state or regressing observation MUST fail closed. The UI MUST capture command and
cancellation transaction identities before dispatch. Uncertain outcomes require
explicit replay of the same request; no automatic retry or new transaction is
permitted. Drawer detachment or uncertain authority pauses observation without
canceling server work. Returning restores review and requires explicit refresh or
recovery. Account/incident replacement or definitive profile/access loss retires
protected state. Current role loss denies new commands and cancellation while
preserving permitted read review. Reads have an independent bounded observation;
a stalled status read MUST NOT block an explicit cancellation action.
Profiles: snapshot_reporting
Verified by: AC-030, AC-046

**REQ-03-288**
When an in-flight or queued workbook source-state mutation receives `incident_closed` from HTTP replay or the collaboration stream terminates with `error.payload.code = incident_closed`, the client MUST treat the condition as terminal for that queued source-state work, not as a retryable transport outage. Queued or unsent source-state mutations for the closed incident MUST become non-authoritative rejected drafts that MAY remain locally visible and copyable, but they MUST NOT be auto-replayed while the incident is closed and MUST NOT auto-replay after a later successful reopen. After reopen, committing any retained draft requires a fresh user action that dispatches a new current-profile mutation request subject to ordinary authorization, lifecycle, version, and conflict checks.
Profiles: base
Verified by: AC-424, AC-426

**REQ-03-275**
When the client continues a pageable workbook surface with `cursor_token`, it MUST treat every page obtained from that cursor chain as an ordered live-authorized continuation, not as an immutable content snapshot. The client MUST NOT parse, alter, or manufacture cursor tokens. On explicit refresh, or on `400` with `error.code='invalid_view_query'` and a pagination `reason_code`, the client MUST discard the old chain and restart from page 1 without `cursor_token`. Where practical, that restart SHOULD preserve the same workbook surface, focus target, and viewport anchor rather than forcing full-page navigation.
Profiles: base
Verified by: AC-231

#### 4.3.3 Deployment-local stream-quarantine requeue transition

**REQ-03-307**
The Collaboration stream-quarantine requeue semantic operation accepts one
request containing a non-zero operation UUID, a non-zero incident UUID, and
one UTC mutation timestamp. It returns the exact number of pending intents
admitted for requeue. Its typed failure kinds distinguish incident not
quarantined, repair not verified, storage or transaction failure, commit
outcome unknown, caller cancellation, and timeout. Transport codes, messages,
JSON, and exit selection remain owned by Core 01 REQ-01-655.

The operation MUST perform exactly one transaction with these ordered effects:

1. Lock the incident stream cursor only when `quarantined_at` is non-null.
   A missing cursor and a present non-quarantined cursor both return
   `incident_not_quarantined` without mutation.
2. Lock every `dispatch_state='pending'` intent for the incident in stable
   `intent_key ASC` order and validate each intent's current canonical payload
   against its declared event-family contract. Any invalid pending payload
   returns `repair_not_verified` without mutation.
3. Set the locked cursor's `failure_count=0`, `quarantined_at=null`, and
   `quarantine_reason=null`, and set its `updated_at` to the request timestamp.
4. For the locked pending intents only, set `attempt_count=0`,
   `next_attempt_at` to the request timestamp, `last_error_code=null`, and
   `updated_at` to the request timestamp.
5. Append exactly one raw, non-public administrative-audit journal row in the
   same transaction. The row records operator source, operation ID, incident
   ID, a safe prior-quarantine summary, a safe terminal summary, and the exact
   requeued-intent count under Core 04 REQ-04-151.
6. Commit once. Journal failure rolls back every preceding effect. A failed
   commit attempt returns the typed commit-outcome-unknown failure and MUST NOT
   be represented as a proven rollback.

Requeue MUST NOT change an intent's canonical payload, intent key, event
family, incident identity, source identity, dispatch state, event ID, stream
sequence, creation timestamp, or other sequencing identity. It MUST NOT skip,
delete, replace, or synthesize an event. It MUST NOT create an incident
revision, public administrative-audit projection, browser action, HTTP route,
WebSocket action, common job, event selector, or idempotency alias.

The quarantined-cursor lock is the single-winner boundary. Of concurrent
attempts against one quarantine instance, exactly one may commit; every later
or losing attempt returns `incident_not_quarantined` and creates no duplicate
intent reset or journal row. A second invocation after a committed success is
therefore a deliberate non-idempotent rejection. Cancellation or timeout
before commit rolls back; the result-delivery exception after commit belongs
to Core 01 and does not reverse the committed transition.
Profiles: base
Verified by: AC-535

### 4.4 Local pending queue

**REQ-03-099**
The client MUST maintain a local pending queue for autosave-originated workbook hot-path mutations so that transient network interruptions do not lose typed data. A replay unit is exactly one autosave-originated workbook hot-path mutation: one row-create intent or one row-patch intent.

In the base profile, the local pending queue is client-memory-local, incident-scoped, and client-instance-scoped by `(incident_id, client_instance_id)`. It MUST NOT be shared across tabs or client instances.

In the base profile, the local pending queue MUST survive:

- transient transport failure,
- an HTTP auth failure on a queued write,
- `session_revoked` within the same browser runtime.

In the base profile, the local pending queue MUST NOT be relied on to survive:

- full page reload,
- tab close,
- browser restart,
- cross-tab transfer,
- tab crash.

The client MUST support a capacity of exactly `64` replay units per `(incident_id, client_instance_id)`. Replay MUST be FIFO by original enqueue order. The client MUST NOT reorder queued writes by visible row order, sort order, record type, or other presentation-derived state.

Local queue admission is not authoritative acceptance. Ordinary editor-to-cell
navigation under REQ-03-300 and REQ-03-218 MUST wait for authoritative acceptance.
Explicit sheet or saved-view switching MUST allow presentation to detach while
retaining admitted work in the same incident and client instance. Returning MUST
preserve the original edit identity and pending state. Detachment MUST NOT cancel
an admitted mutation, admit it again, or mark it saved. Completion after
detachment MUST NOT reopen the old editor or restore its obsolete focus or
navigation destination. Overflow refusal MUST retain the unsaved local draft
across explicit surface detachment within the same live runtime. Dismissing an
overflow notice changes presentation only; its status action MUST remain
available until the refused work is explicitly handled.

Coalescing is allowed only as follows:

- For a still-uncommitted local row, eligible later authoring MUST fold into the same create only while that unit has never dispatched and the contiguous FIFO coalescing boundaries below permit it. First dispatch freezes the create request under REQ-03-100. Later admitted authoring MUST remain associated with that logical draft and its create predecessor; after acceptance it MUST become patches to that accepted record, never another create.
- For an existing authoritative row, unsent patch units for the same `record_id` MAY coalesce only within one contiguous same-record run in the queue. The coalesced unit MUST preserve the final direct-write value for each `field_key` and the declared order of any `collection_actions_v1.actions[]`.

The client MUST NOT coalesce:

- across record boundaries,
- across intervening queued units for a different record,
- across destructive actions,
- across conflict-resolution actions,
- across non-hot-path operations.

When admitting a new replay unit would exceed capacity, the client MUST:

- keep every already queued unit,
- refuse admission of the new replay unit,
- preserve the current visible edit as unsaved local work,
- set save state to `Conflict`,
- show a same-surface non-modal overflow message.

On overflow the client MUST NOT silently evict oldest or newest queued units, and MUST NOT reorder queued units to make room.

When the platform permits, the client SHOULD warn before unload while the local pending queue is non-empty or unresolved same-field local drafts exist.
Profiles: base
Verified by: AC-156, AC-157, AC-158, AC-159, AC-160, AC-161, AC-162, AC-163, AC-231, AC-376, AC-377, AC-378, AC-379, AC-380, AC-381, AC-382

**REQ-03-100**
An authentication failure on a queued write, or a `session_revoked` event on the collaboration stream, MUST NOT discard unresolved same-field local drafts or queued unsent writes. This requirement applies when `session_revoked` is caused by self-service password change, self-service TOTP replacement, administrator password reset, administrator TOTP reset, or explicit session revoke-all. The client MUST preserve that client-local unsaved work and prompt for re-authentication when required.

The client MUST preserve the canonical revocation reason and distinguish its
scope using Core 01 §3.3.6.2. `session_expired`, `session_revoked`, and
`concurrency_limit` require account-session recovery; `incident_access_revoked`
MUST NOT trigger account-session termination or account-wide retirement. The
latter follows REQ-03-299's immediate incident exit. Uncertain authorization
suspends protected work and requires an authoritative read rather than assuming
either successful authorization or global session loss.

During account-session recovery the client MUST conceal protected rows, previews
and inspectors without destroying the same-account work retained by this section.
An operation-level denial, unavailable record, stale row version or incomplete
read MUST NOT by itself establish incident access loss. Uncertain incident
authorization requires an authoritative authorization observation. Asynchronous
failures MUST carry their originating account/session lifetime and request
generation; obsolete observations MUST NOT terminate a newer accepted session.
Late mutation acceptance remains subject to its attempt owner's receipt and
concealment rules rather than being treated as an obsolete presentation update.
Replay dispatch capability MUST belong to the retained runtime independently of
mounted surface callbacks. A presentation attachment supplies presentation
effects, not the lifetime of admitted work or its dispatch authority.

The pending work retained across session loss MUST remain associated with its
originating account within the same browser runtime. Reauthentication by that same
account preserves it. Before exposing a validated session for a different account,
the client MUST clear the previous account's protected materialization, unresolved
local drafts, and queued unsent writes. This account-replacement boundary does not
add per-account draft archives or persistence, and MUST NOT be inferred from a
failed or obsolete session observation. Directory queries and incident-creation
recovery have their own session-lifetime retention and MUST NOT inherit workbook
pending-work retention.

Before replay begins, the client MUST:

- establish a new authenticated session when required,
- re-derive current incident authorization,
- complete any HTTP re-query required by `REQ-03-096`.

Replay MUST proceed in FIFO order.

Replay MUST stop at the first non-retryable failure that requires analyst action. If that blocking failure is a same-field conflict, the blocked replay unit MUST leave the local pending queue, MUST enter the existing client-local same-field conflict queue keyed by `record_id:field_key`, and later queued units MUST remain queued behind it without being applied out of order. If the blocking failure is another terminal failure, later queued units MUST remain queued, save state MUST remain `Conflict`, and the blocking failure MUST be surfaced on the same workbook surface.

Replayed writes MUST still satisfy ordinary `base_row_version`, authorization,
and same-field conflict checks before they become authoritative incident state.
A never-dispatched row-patch unit MUST prepare its `base_row_version` from the
latest accepted committed record under REQ-03-298's authoring-baseline guards,
rather than using an older rendered snapshot. First dispatch captures the exact
operation, route, normalized payload, transaction identity and prepared base.
After dispatch, every uncertain replay MUST use that same captured request,
including its original base, even when a newer committed version becomes known.
The capture boundary ends unsent coalescing for that unit. For recordless Timeline
capture, later revisions and successor writes MUST follow §7 independently of
this immutable attempt; a later clear cannot be inferred from omitted create
fields or lost during promotion. Explicit re-key
recovery under REQ-03-302 starts a new attempt subject to current preparation;
it does not rewrite an uncertain attempt. No additional workbook tab, saved view,
or inspector workflow is required for this credential-lifecycle behavior.
Profiles: base
Verified by: AC-156, AC-157, AC-158, AC-159, AC-160, AC-161, AC-162, AC-163, AC-231, AC-376, AC-377, AC-378, AC-379, AC-380, AC-381, AC-382

**REQ-03-301**
Every new logical browser mutation that requires `client_txn_id` MUST receive a cryptographically collision-resistant identifier whose uniqueness does not depend on a component counter, wall-clock value, mount lifecycle, tab, or browser instance. The browser MUST use Web Crypto randomness and MUST fail the mutation locally with safe user-facing feedback when secure randomness is unavailable; it MUST NOT fall back to a counter, `Date.now()`, `Math.random()`, or another non-cryptographic source. An uncertain transport replay of the same logical mutation MUST retain its existing `client_txn_id`. A new identifier MUST be created only for a new logical action or for the explicit `client_txn_conflict` recovery defined by REQ-03-302.
Profiles: base
Verified by: AC-486

**REQ-03-302**
When FIFO replay halts on `client_txn_conflict`, the workbook MUST expose a same-surface, non-modal recovery panel with actions labeled exactly `Retry with a new request ID` and `Discard blocked edit`. The panel MUST be keyboard reachable, MUST NOT steal focus when it appears, MUST keep raw transaction identifiers, routes, tokens, payloads, and server internals out of visible and accessible copy, and MUST disable recovery actions while the chosen transition is being applied. The primary `Conflict` status MUST provide a keyboard-operable entry point to this panel whenever it is actionable. A terminal failure other than `client_txn_conflict` MAY expose `Discard blocked edit` but MUST NOT expose re-key retry.

Coordinated recovery presentation MUST retain a visible same-surface blocking
notice while this panel is detached. The primary status and compact recovery
entry expose its actions through explicit activation. Arrival of a blocker MUST
NOT open a panel, replace another active panel, or move focus. Detaching the
panel is presentation only and MUST NOT discard the blocking unit or alter FIFO
order. Queue overflow retains its required same-surface notice under the same
presentation rule.

Retry MUST be an atomic queue transition available only for the current FIFO blocker, only while no replay unit is in flight, and only after a definitive `client_txn_conflict`. It MUST replace `client_txn_id` in the replay unit and request payload while preserving the stable local unit identity, mutation intent, metadata, signature, original enqueue order, and every later queued unit. Replay MUST then use the ordinary dispatch path, including materializing a patch's `base_row_version` from the latest committed row version known at dispatch. A resulting structured `same_field_conflict` MUST leave the pending queue and continue into the ordinary same-field resolver required by §3.3 when the initiating recovery panel still owns the interaction. If the analyst has detached that panel or moved to newer work, the conflict MUST remain reachable through its urgent notice and explicit recovery entry without moving focus or replacing the newer presentation; re-key retry MUST NOT bypass authorization, CSRF, lifecycle, validation, optimistic-concurrency, or conflict handling.

Discard MUST issue no server mutation. It MUST remove exactly the blocking replay unit, clear that halt, reconcile the visible row to the latest committed state plus any remaining later queued intents for that row, retain all later queued units in their original order, and resume FIFO replay. Discarding a blocked create MUST remove or reset its local draft. Repeated, stale, same-ID, unsupported-error, or in-flight recovery attempts MUST fail locally without changing queue state.
Profiles: base
Verified by: AC-486

## 5. Locking policy

**REQ-03-101**
Routine inline edits MUST NOT use hard record locks. Any workbook-surface lock-backed contention behavior MUST follow the destructive-operation concurrency contract owned by Core 01 §3.3.5.0. This section defines only workbook-surface consequences of that owner contract.
Profiles: base
Verified by: AC-182, AC-187, AC-218, AC-231, AC-353

## 6. Record lifecycle

The workflow phrase:

`rough capture -> enriched -> linked -> reviewed -> superseded or rolled back`

remains a helpful summary of typical analyst progress, but for Timeline rows the current profile also defines a normative persisted lifecycle machine on `capture_state`.

For Timeline rows, `capture_state` is a system-managed persisted workflow state with the closed vocabulary `rough`, `enriched`, `reviewed`, and `superseded`.

The authoritative machine condition is determined by the persisted `capture_state` value together with the row-creation event, the explicit reviewer actions defined below, and whether the committed `change_set` contains one or more `capture-state-material` Timeline mutations as classified in §15.

The machine states mean:

- `rough`: first committed capture of a Timeline row,
- `enriched`: a Timeline row that has received at least one later `capture-state-material` mutation after creation and is not currently `reviewed` or `superseded`,
- `reviewed`: a Timeline row whose current version has been explicitly marked reviewed by an authorized reviewer action,
- `superseded`: a Timeline row that has been explicitly marked superseded for ordinary workflow by an authorized reviewer action.

Allowed lifecycle triggers are Timeline row creation, a later committed `capture-state-material` Timeline mutation, the explicit `mark-reviewed` action, the explicit `supersede` action, and rollback of a prior change.

**REQ-03-102**
A newly created Timeline row MUST persist with `capture_state='rough'`. This applies to blank-row creation, paste-created rows, and rows created with only an attached screenshot.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

**REQ-03-103**
The first committed `capture-state-material` mutation to a row whose current `capture_state` is `rough` MUST set `capture_state='enriched'` in the same committed `change_set`.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

**REQ-03-104**
The explicit review action MUST:

- be exposed only as a non-grid action from the inspector, history surface, or another reviewer-only surface that preserves the same non-grid invocation semantics,
- require current incident role `reviewer` or `admin`,
- be available only when the current `capture_state` is `rough` or `enriched`,
- set `capture_state='reviewed'` in the same committed `change_set`,
- create an attributed change that is visible through ordinary row history.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

**REQ-03-105**
Any committed `capture-state-material` mutation to a row whose current `capture_state` is `reviewed` MUST set `capture_state='enriched'` in the same committed `change_set`. A tag-only or other non-material change MUST leave `capture_state='reviewed'` unchanged.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

**REQ-03-106**
The explicit supersede action MUST:

- be exposed only as a non-grid action from the inspector, history surface, or another reviewer-only surface that preserves the same non-grid invocation semantics,
- MAY accept an optional replacement-row selection from that same inspector, history surface, or equivalent reviewer-only surface,
- require current incident role `reviewer` or `admin`,
- require a non-empty reason captured in the resulting attributed change,
- be available only when the current `capture_state` is `rough`, `enriched`, or `reviewed`,
- when a replacement row is selected and the action succeeds, surface that replacement nearby in the resulting inspector or equivalent reviewer surface,
- set `capture_state='superseded'` in the same committed `change_set`,
- when a replacement row is selected, persist the authoritative replacement relation in that same committed `change_set`,
- create an attributed change that is visible through ordinary row history, including both the `capture_state` transition and the replacement-link unit when present.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231, AC-329, AC-331

**REQ-03-107**
`superseded` is terminal for ordinary Timeline workflow. Ordinary Timeline patch, enrichment, and review actions MUST NOT mutate a row whose current `capture_state` is `superseded`. Leaving `superseded` MUST require reviewer rollback of the superseding change through row history. If the wrong replacement row was chosen, correction MUST require rollback of that superseding change and a new supersede action. The base profile defines no ordinary direct transition out of `superseded` and no ordinary direct edit path for a hidden Timeline replacement reference on a superseded row.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231, AC-331

**REQ-03-108**
`linked` is a derived milestone meaning the record has acquired one or more typed links, resolved mentions, evidence associations, or other typed relational structure. It MUST NOT be stored as a separate `capture_state` value in the current profile.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

`rolled back` is a history or reviewer action outcome, not a persisted `capture_state` value.

**REQ-03-109**
The implementation MUST NOT re-derive `capture_state` from current link counts, evidence counts, tags, or current unresolved-mention state alone. Removing all current links or evidence from an already `enriched` row MUST NOT revert it to `rough`. `timeline.has_unresolved_mentions` remains a separate derived field from current unresolved mention rows and MUST NOT override `capture_state`.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

**REQ-03-109a — Unrecognized persisted capture state**
A persisted `capture_state` outside the closed vocabulary (`rough`, `enriched`, `reviewed`, `superseded`) is a storage invariant failure, not a lifecycle condition, and it is distinct from any transition the machine disallows. A request that would read that row's machine condition or transition it MUST fail closed with `error.code='internal_error'` under REQ-01-229, MUST commit nothing, and MUST NOT report `illegal_transition`. Only transitions from a recognized state that the machine disallows use `illegal_transition` with complete REQ-01-231 details.
Profiles: base
Verified by: AC-313

**REQ-03-110**
Normalization MUST add structure without erasing the original observed input.
Profiles: base
Verified by: AC-107, AC-108, AC-109, AC-110, AC-111, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-191, AC-192, AC-193, AC-194, AC-195, AC-196, AC-197, AC-198, AC-199, AC-231

## 7. Timeline creation workflow

**REQ-03-111**
Typing into the blank trailing timeline row MUST create a real record as soon as one non-empty user-entered value exists.

Recordless capture MUST obey the following transitions, together with
REQ-03-099/100/298/300 and Core 01 REQ-01-057/069/070:

| Boundary | Required retained state and transition |
| --- | --- |
| Before qualifying capture | Retain raw authoring without admitting an unauthorized or nonqualifying create. |
| Queued, never dispatched | Coalesce eligible authoring within the existing FIFO boundaries; retain field/context revisions and explicit clear intent. |
| Dispatched or uncertain | Preserve the exact captured request and transaction identity; retain later authoring separately. |
| Create accepted | Bind the original draft to the accepted record independently of mounted controls; settle only captured authoring revisions. |
| Successor admitted | Patch only owned field changes or collection actions against the accepted record using current version and authoring-baseline guards. |
| Rejected or discarded | Preserve newer, unrelated and admission-refused authoring. Dependents of an unaccepted create MUST NOT dispatch as standalone creates. Explicit recovery resolves their target. |
| Detached or authority changed | Apply REQ-03-100/299 retention, concealment, suspension and retirement independently of presentation. |

Every native edit, including replacement, paste, deletion, composition and an
equal-valued newer gesture, MUST publish its authoring revision before save
planning. Neither older rendered values nor acknowledgements may overwrite newer
authoring. Grid and inspector revisions remain independent. Create-field omission
MUST NOT erase a later explicit clear. Canceling presentation cannot undo a
dispatched create. Successful capture leaves exactly one fresh trailing draft;
identity handoff preserves active editing, selection and composition, while focus
continuation yields to newer user intent. Remounting MUST NOT reuse unresolved
draft identities or reconstruct unknown drafts from stale callback keys. These
guarantees add no durable, reload or cross-tab draft storage.
Profiles: base
Verified by: AC-001, AC-002, AC-125, AC-191, AC-193, AC-231

**REQ-03-112**
A timeline row MUST be persistable with:

- only one non-empty user-entered value, or
- only an attached screenshot.
Profiles: base
Verified by: AC-001, AC-002, AC-125, AC-191, AC-193, AC-231

**REQ-03-113**
At row creation time, the system MUST support:

- nullable `occurred_at`,
- summary text,
- raw mention tokens for host and identity references,
- raw indicator-bearing text in summary, details, source text, or other contract-declared fields without requiring dedicated IOC columns.
Profiles: base
Verified by: AC-001, AC-002, AC-125, AC-191, AC-193, AC-231

**REQ-03-114**
The system MUST NOT block row creation on missing canonical host, identity, or indicator records.
Profiles: base
Verified by: AC-001, AC-002, AC-125, AC-191, AC-193, AC-231

**REQ-03-115**
Indicator capture from supported source fields is enrichment. Row creation MUST preserve raw field text and MUST NOT require immediate indicator extraction, resolution, or canonical indicator selection.
Profiles: base
Verified by: AC-001, AC-002, AC-125, AC-191, AC-193, AC-231

## 8. Evidence attachment workflow

### 8.1 Two-step upload

**REQ-03-116**
Binary Evidence work MUST use slot creation and later explicit finalization.
Attaching to an existing Evidence record remains the two-step route flow:

1. create a pending blob slot for one intended upload by sending `incident_id`, `client_txn_id`, `byte_size`, and optional `filename_hint`, `content_type_hint`, and `sha256_hex`, and receive an opaque upload target plus `accepted_contract`,
2. after upload, finalize against the selected Evidence record.

Creating a new blob-backed Evidence row in one visible workbook flow MUST use:

1. open a client-local Evidence draft with no authoritative `record_id` or
   `row_version`,
2. create one pending blob slot,
3. upload bytes through the returned opaque capability without creating a row,
   association, projection, available state, or collaboration event,
4. call the generic Evidence row-create route with authored fields and optional
   `evidence.initial_object_blob_id`,
5. finalize the blob and atomically commit the first Evidence row and all
   structured effects.

Before step 5 succeeds, the draft and selected file MUST remain client-local
and retryable. They MUST NOT be queryable, collaborative, searchable,
saved-view state, revision history, export, backup, portability, or other
authoritative incident state.
Profiles: base
Verified by: AC-004, AC-102, AC-103, AC-128, AC-154, AC-155, AC-231, AC-521, AC-524

**REQ-03-117**
When exposed over the public HTTP surface, slot creation MUST use `POST /api/v1/object-blobs`. In the base profile, the returned `upload_target.href` MUST be an opaque same-origin `PUT /api/v1/object-uploads/{upload_token}` capability; clients MUST treat it as an opaque URL, MUST honor returned upload target `method` and `headers`, and MUST NOT parse, replace, persist, or infer bucket names, storage keys, presigned-object-store query parameters, or object-store hostnames from it. After transfer, the client MUST admit `POST /api/v1/object-blobs/{object_blob_id}/verify` and observe its Common Job; only successful verification permits finalization. Existing-record finalization MUST use `POST /api/v1/evidence-records/{record_id}/attach-blob`. New-record finalization MUST use `POST /api/v1/incidents/{incident_id}/views/cartulary.view.evidence.v1/rows` with optional non-null `evidence.initial_object_blob_id`; no Evidence-specific row-create route is permitted. The client MUST treat returned `accepted_contract` as the server-approved upload contract and MUST NOT reconstruct that contract from stale local state after an uncertain network boundary. When finalization targets an existing evidence record, the client MUST send `object_blob_id`, `base_row_version`, and `client_txn_id`, MUST treat the action as record-scoped optimistic finalization rather than as a blind blob mutation, and, if it cannot tell whether attach succeeded, MUST replay the same normalized attach request with the same `client_txn_id`. When finalization creates a new row, an uncertain response MUST be retried with the same normalized generic row-create request and `client_txn_id`; a definitive `client_txn_conflict` requires the ordinary retry-with-new-ID workflow rather than silently changing the blob or field set under the old key.

A successful selected-row evidence attachment or screenshot-only Timeline create MUST keep the active Timeline workbook surface mounted. The refreshed Timeline row MUST render through ordinary workbook mutation application, replay, or refresh behavior, including projection-backed evidence fields such as `timeline.evidence_count` and `timeline.has_evidence`; clients MUST NOT satisfy this workflow by navigating away from the workbook surface or by replacing it with an evidence-only surface.
Profiles: base
Verified by: AC-004, AC-102, AC-103, AC-128, AC-154, AC-155, AC-231, AC-521, AC-524

**REQ-03-118**
If the client does not know whether blob-slot creation succeeded, it MUST replay the same normalized create request with the same `client_txn_id`. In the base profile, the upload target expires 60 minutes after issuance and the pending blob slot expires 24 hours after creation. The pending slot is a single-upload lease. If replay returns the original slot after target expiry, the client MUST request a fresh slot with a new `client_txn_id` rather than attempt same-slot upload-target refresh. The base profile MUST NOT require same-slot upload-target refresh or resumable upload semantics.
Profiles: base
Verified by: AC-004, AC-102, AC-103, AC-128, AC-154, AC-155, AC-231

**REQ-03-119**
The system MUST NOT leave fake attached evidence rows for incomplete uploads. The UI MUST surface expired-slot replay and terminal upload-contract failure as states that require a fresh slot rather than silently attaching evidence anyway.
Profiles: base
Verified by: AC-004, AC-102, AC-103, AC-128, AC-154, AC-155, AC-231

For existing-Evidence attachment, file-backed Evidence associated with Timeline,
and file/screenshot-only Timeline creation, the browser MUST retain the selected
file, original source identity, required authored values, captured attempts and
complete accepted receipts independently of mounted presentation within the
current account/incident browser runtime. REQ-03-100 and REQ-03-299 govern
suspension, concealment and retirement. This retention does not imply reload,
crash, cross-tab or persistent browser storage. Replacement requires explicit
handling of unfinished work; discard MUST NOT delete accepted records or treat
an uncertain dispatched mutation as a proven rollback.

After an uncertain byte-transfer response, explicit recovery MUST attempt the
existing finalization route first; the browser MUST NOT replay the single-upload
PUT. An uncertain finalization retains its exact request and transaction ID.
A definitive `blob_pending` finalization rejection MAY offer a fresh slot with
a new slot transaction ID and the retained file. No fresh upload or creation
may replace an unresolved finalization attempt. Authorization denial requires
the existing authority recovery and MUST NOT authorize fresh-slot retry.
Target expiry or an issuing-session change makes an unused target unusable;
it does not itself invalidate successfully transferred bytes for later
currently authorized finalization before pending-slot expiry.

Multiple-file picker, drop or clipboard input MUST be rejected together before
slot creation, preserve existing work, and report `Choose one file at a time.`
The current workflow creates no bulk-upload command. A zero-byte file remains
eligible under Core 01 REQ-01-243. Accepted hints use REQ-01-244 normalization.

Timeline file gestures MUST capture one explicit semantic source before starting
attachment work. A row-local drop or file paste targets that committed row or
retained creation draft without requiring prior selection. A background work-area
gesture MAY use the current unambiguous eligible active grid target; without one,
the client MUST report a local instruction to select a row or draft and MUST NOT
start an upload. Inspector selection, display text, visual row positions and
vendor coordinates MUST NOT supply a substitute source. A known unavailable
source MUST NOT fall through to another source.

A picker MUST retain its invoking source through chooser completion. Cancellation
starts no operation, and source replacement or presentation detachment MUST NOT
retarget the selected file. Before its first upload, the client MUST verify the
captured source's availability through the existing incident-bound read or
retained draft owner, independently of current filters and mounted rows. An
unavailable or unverifiable original starts no upload. This admission check MUST
NOT submit unrelated scalar or collection authoring. One gesture admits at most
one file operation. Section 11.1 owns file/image precedence over text paste;
sections 7 and 13 continue to own raw authoring, composition, caret/selection,
draft promotion and focus. Attachment initiation MUST NOT force Inspector opening
or allow late outcomes to take focus from newer work.

Timeline file transfer MUST NOT occupy the autosave mutation queue. Before an
undispatched association, the client MUST coordinate earlier source writes,
verify the original source through an incident-bound authoritative read, and
honor its accepted version floor. A committed source edit or presentation
detachment withdraws linking readiness until renewed local review; neither
changes the retained source. Current selection, filters and mounted rows MUST
NOT establish source availability. Ordinary first input during a pending file
upload retains ordinary creation semantics. The file workflow MUST follow the
same local draft's accepted promotion, and the two paths MUST share one
Timeline creation identity so that either completion order creates one row.

Acceptance MUST be retained before presentation effects. A later link failure
MUST preserve the accepted Evidence without another upload or Evidence create.
A failed refresh after acceptance MUST retain read-only reconciliation work
across presentation detachment. Blob transfer, finalization and association
MUST NOT implicitly change Evidence custody; omitted initial lifecycle remains
`requested` under Core 02 §13.1.

### 8.2 Pending evidence without blob

**REQ-03-120**
The evidence model MUST also support requested or pending evidence records with no blob yet attached, followed later by receipt, availability, custody, and optional blob attachment.
Profiles: base
Verified by: AC-015, AC-102, AC-154, AC-155, AC-231

### 8.3 Blob and evidence lifecycle bridge

Cartulary defines two linked but separate lifecycle machines for evidence attachment:

- blob upload, authoritative on `object_blobs.upload_state`,
- evidence custody and availability, authoritative on `evidence_records.lifecycle_state` plus custody events.

The blob-upload machine uses the exact `object_blobs.upload_state` tokens `pending`, `available`, `failed`, and `quarantined`.

The evidence machine uses the exact `evidence_records.lifecycle_state` tokens `requested`, `pending_receipt`, `received`, `available`, `quarantined`, and `released`.

Core 02 §13 owns the lifecycle state sets, legal transitions, bridge-derived outcomes, quarantine-entry semantics, and recovery rules for these machines. This subsection owns workbook-surface consequences only.

**REQ-03-121**
The required workbook-surface bridge behavior is:

- a `pending` blob slot MUST NOT by itself create or imply an attached evidence row,
- an evidence record whose linked blob or evidence lifecycle state makes preview or download unavailable under Core 02 §13 MUST render inline as blocked rather than navigating away,
- if Core 02 §13.1 requires a linked-blob quarantine to drive the evidence row to `lifecycle_state='quarantined'`, the workbook surface MUST show that exact state rather than a paraphrased non-available fallback,
- requested or pending evidence with no blob remains valid and MUST continue to support later receipt, custody, and optional blob linkage.
Profiles: base
Verified by: AC-015, AC-016, AC-103, AC-107, AC-108, AC-109, AC-110, AC-111, AC-128, AC-154, AC-155, AC-231, AC-313

**REQ-03-122**
Abandoned pending uploads and terminal upload-contract mismatches MUST fail closed. A blob slot left in `pending` without successful finalization, or failed because declared size or expected SHA-256 did not match observed bytes, MUST NOT increment row evidence counts, MUST NOT show as attached, and MUST remain eligible only for retry, timeout handling, or administrative cleanup. A content-type mismatch against advisory `content_type_hint` alone MUST update observed metadata and preview policy and MUST NOT by itself fail the slot. Filename mismatch alone MUST NOT be a terminal finalization failure in the base profile.
Profiles: base
Verified by: AC-015, AC-016, AC-103, AC-107, AC-108, AC-109, AC-110, AC-111, AC-128, AC-154, AC-155, AC-231, AC-313

**REQ-03-123**
A pending blob slot that reaches `pending_expires_at` without successful finalization MUST transition to `upload_state='failed'` with `terminal_reason='pending_timeout'`. Timeout MUST NOT create a distinct blob lifecycle state.
Profiles: base
Verified by: AC-015, AC-016, AC-103, AC-107, AC-108, AC-109, AC-110, AC-111, AC-128, AC-154, AC-155, AC-231, AC-313

**REQ-03-124**
The client MUST complete the background verification Job in Core 01 REQ-01-452a before finalization. An uncertain verification admission MUST replay the same captured request and client transaction ID. A definitive failed or canceled Job requires an explicit new verification action; it MUST NOT automatically retry to success. Missing verification is effect-free `blob_pending`; it does not exhaust a finalization retry budget. Terminal byte-size or expected-hash mismatch requires a fresh blob slot. The nonmodal progress surface MUST expose the admitted Job and cancellation while retaining grid editability. Active verification progress and cancellation MUST remain visible when attachment recovery details are collapsed and the inspector is closed; opening those surfaces MUST NOT be a prerequisite. A local cancellation intent MUST prevent automatic finalization even when the worker has already succeeded before cancellation reaches the server. A later explicit Resume may consume that successful verification.
Profiles: base
Verified by: AC-015, AC-016, AC-103, AC-107, AC-108, AC-109, AC-110, AC-111, AC-128, AC-154, AC-155, AC-231, AC-313

**REQ-03-125**
Pending-blob timeout handling and orphaned unattached-blob cleanup MUST run as background cleanup work at least every 15 minutes. Any blob slot still in `pending` after `pending_expires_at` MUST be marked `failed` by the next cleanup sweep. Orphaned object bytes for a failed unattached blob slot MUST be deleted within 1 hour of terminal failure. Failed unattached slot metadata MUST remain queryable for at least 7 days, after which it MAY be hard-deleted automatically or by administrative action.
Profiles: base
Verified by: AC-015, AC-016, AC-103, AC-107, AC-108, AC-109, AC-110, AC-111, AC-128, AC-154, AC-155, AC-231, AC-313

**REQ-03-126**
If the system detects an inconsistent blob-versus-evidence state or a create-contract-versus-observed-byte mismatch state that has not yet been repaired, it MUST block preview and download and surface the row as inconsistent until explicit repair or re-finalization completes.
Profiles: base
Verified by: AC-015, AC-016, AC-103, AC-107, AC-108, AC-109, AC-110, AC-111, AC-128, AC-154, AC-155, AC-231, AC-313

**REQ-03-327**
The explicit repair of REQ-03-126 is the corrective action of Core 02
REQ-02-196a, and it uses features the inspector already has. It is an ordinary
`evidence.lifecycle_state` edit under `details.update` whose resulting state
satisfies the bridge, or re-finalization: an `evidence.attach_blob` attachment
whose resulting state satisfies the bridge. The Evidence section MUST show the
inconsistent state of REQ-03-126 and name the lifecycle edit. The current
profile defines no repair command.
Profiles: base
Verified by: AC-639

### 8.4 Evidence access

Core 01 §16 owns the evidence-access handle wire contract. This subsection owns workbook-surface invocation, layout, and blocked-state behavior only.

**REQ-03-127**
Evidence preview MUST open without forcing a full-page navigation away from the grid. A bottom or side preview is acceptable. When preview is unavailable because the server returns `unsupported_preview` or another blocked evidence-access state, the grid or inspector MUST remain in place and surface that state inline rather than silently falling back to download or navigating away.
Profiles: base
Verified by: AC-053, AC-054, AC-103, AC-128, AC-231, AC-252, AC-255

**REQ-03-128**
Workbook preview and download affordances MUST invoke the Core 01 evidence-access handle contract. Clients MUST treat returned `href` values as opaque same-origin URLs and MUST NOT synthesize object-store URLs or parse handle tokens. Handle issuance intentionally does not send `client_txn_id`, and each successful issuance call mints a fresh handle rather than using issuance idempotency.
Profiles: base
Verified by: AC-053, AC-054, AC-103, AC-128, AC-231, AC-252, AC-253, AC-254

## 9. Mention resolution workflow

**REQ-03-129**
The inspector MUST support:

- resolving a selected unresolved mention to an existing entity,
- dismissing a selected mention,
- restoring a dismissed mention to unresolved state.
The current profile MAY expose a separate explicit host-or-identity create flow seeded from a selected mention, but that flow MUST use the ordinary entity-create or create-or-upsert contract and then resolve the mention to the resulting existing `record_id`; it MUST NOT be implemented as omitted-target `resolve_item` behavior.
Profiles: base
Verified by: AC-006, AC-019, AC-020, AC-021, AC-188, AC-189, AC-190, AC-221, AC-222, AC-223, AC-224, AC-225, AC-231

**REQ-03-130**
Resolving a selected mention, and any explicit create flow seeded from a selected mention, MUST preserve the raw mention.
Profiles: base
Verified by: AC-006, AC-019, AC-020, AC-021, AC-188, AC-189, AC-190, AC-221, AC-222, AC-223, AC-224, AC-225, AC-231

**REQ-03-131**
If an explicit create flow is seeded from a selected mention, it MUST create or upsert exactly one entity by default and resolve only the selected mention unless the user later invokes an explicit bulk action.
Profiles: base
Verified by: AC-006, AC-019, AC-020, AC-021, AC-188, AC-189, AC-190, AC-221, AC-222, AC-223, AC-224, AC-225, AC-231

**REQ-03-132**
Dismissing a selected mention MUST create a new attributed change, preserve the raw mention and source-bound mention identity, set `resolution_status='dismissed'`, clear any current resolution metadata, and remove or tombstone any corresponding active resolved `record_link` in the same `change_set`.
Profiles: base
Verified by: AC-006, AC-019, AC-020, AC-021, AC-188, AC-189, AC-190, AC-221, AC-222, AC-223, AC-224, AC-225, AC-231

**REQ-03-133**
Dismissed mentions MUST NOT remain in the default unresolved resolution queue, MUST NOT contribute to `timeline.has_unresolved_mentions`, and MUST NOT appear in the active relationship collection value for the row. They MAY remain visible through history and a secondary dismissed-mentions section or toggle in the inspector.
Profiles: base
Verified by: AC-006, AC-019, AC-020, AC-021, AC-188, AC-189, AC-190, AC-221, AC-222, AC-223, AC-224, AC-225, AC-231

**REQ-03-134**
Restoring a dismissed mention MUST create a new attributed change that returns the mention to `unresolved`, preserves the raw mention unchanged, and leaves resolution metadata empty. Ordinary restore MUST NOT silently relink to any prior resolved entity; exact pre-dismiss state recovery belongs to reviewer rollback.
Profiles: base
Verified by: AC-006, AC-019, AC-020, AC-021, AC-188, AC-189, AC-190, AC-221, AC-222, AC-223, AC-224, AC-225, AC-231

**REQ-03-310**
Candidate discovery uses Core 01 REQ-01-676 independently of the active grid.
The Timeline read owner retains one accepted page of at most 100 candidates, at
most ten previous cursor checkpoints and a separate minimal selected observation.
Previous refetches a retained checkpoint; Next follows the accepted continuation;
Restart begins a cursor-free chain. Results preserve server order.

Typing searches after 250ms of settled input; IME composition defers dispatch.
Editing search invalidates selection and aborts the old read. Request, search and
authority identity fence results. Paging and recoverable read errors retain a
selection for the same search and authority. Restart marks prior observations
stale until revalidated; stale observations never authorize resolution. Retry
repeats the captured failed read; invalid continuation offers Restart. Selection
never submits; Resolve/Correct target remains explicit and server-validated.
These observations remain memory-local and follow REQ-03-299/100 authority loss.
The chooser owns only popup/keyboard presentation, supports manual acceptance and
active-descendant navigation, preserves native editing, and dismisses with Escape
before outer inspector handling.
Profiles: base
Verified by: AC-570

### 9.1 Source-bound indicator workflow

**REQ-03-135**
The implementation MUST provide a same-surface enrichment flow, ordinarily the inspector, that supports:

- linking a selected raw source value or text span in a supported field to an existing indicator,
- creating a canonical indicator from a selected source-bound observation,
- dismissing or marking a selected source-bound observation as non-indicator,
- viewing observation provenance and current lifecycle intervals for the selected indicator.
Profiles: base
Verified by: AC-017, AC-072, AC-073, AC-074, AC-075, AC-076, AC-077, AC-078, AC-079, AC-231

**REQ-03-136**
Indicator capture from Timeline, Notes, Evidence, and other supported source fields MUST preserve the raw source field unchanged. It MUST NOT require dedicated IOC columns on non-indicator sheets.
Profiles: base
Verified by: AC-017, AC-072, AC-073, AC-074, AC-075, AC-076, AC-077, AC-078, AC-079, AC-231

**REQ-03-137**
Direct-create canonical reuse follows Core 01 REQ-01-331. The client MUST display
the returned canonical value and MUST NOT infer record insertion from `201` or
observation resolution from a canonical-create receipt. Creating from a
persisted observation and subsequently resolving it use independent operations
and receipts. Resolution requires explicit analyst activation after validated
create acceptance.

Direct row creation on the Indicators system view MUST create canonical indicator records. Grid edits to an existing indicator row MUST be limited to the fields that the active `view_schema` declares writable for existing indicator rows. In the base profile, `cartulary.view.indicators.v1` declares no writable fields for existing indicator rows. The exact identity-defining immutable field set for an existing indicator row is `indicator.indicator_type`, `indicator.value_kind`, `indicator.display_value`, `indicator.normalized_value`, and, when populated and used by the canonical dedupe key, `indicator.hash_algorithm` plus `indicator.hash_value`. `indicator.stix_pattern` and `indicator.defanged_value` remain create-only in this view but MUST NOT be treated as identity-defining. Observation creation from a source field MUST remain distinct from canonical indicator creation even when both happen in one analyst action.
Profiles: base
Verified by: AC-017, AC-072, AC-073, AC-074, AC-075, AC-076, AC-077, AC-078, AC-079, AC-231

**REQ-03-306**
The Indicator Inspector MUST bind `indicator.observations.pivot` to the real
Indicator observation collection route and `indicator.lifecycle.read` to the
real state-interval collection route. It MUST expose
`indicator.lifecycle.manage` to current incident editors and bind it to the
state-interval append route. Timeline MUST bind
`indicator.observations.manage` to the source-record observation collection
and create route rather than to generic record patch. These changes are
additive to `cartulary.view.indicators.v1` and
`cartulary.view.timeline.v2`; they do not change either `view_schema_id`.

The client handler registry MUST resolve the complete
`(feature_group_key, panel_id, route_binding.kind, route_binding.owner,
route_binding.action_key)` tuple defined by Core 01 REQ-01-617. Exact
Indicator tuples MUST resolve before generic feature families and MUST NOT
fall back to generic record patch. A tuple with an unknown or mismatched
member has no registered handler and is omitted.

The client MUST use the selected row's stable `record_id` and current
`row_version`, MUST preserve the selected source text and byte-span boundaries,
and MUST render loading, empty, error, paging, transition, and retry states in
the same Inspector shell. A feature whose route kind has no registered client
handler MUST be omitted under the existing `unsupported_feature` behavior; it
MUST NOT render an inert button. Success refreshes every returned affected
record by stable ID without changing selection based on row position.
Profiles: base
Verified by: AC-532

## 10. Reviewer history and rollback workflow

### 10.1 Reviewer lens

**REQ-03-138**
The history experience MUST remain row-centric.
Profiles: base
Verified by: AC-007, AC-231

**REQ-03-285**
When a row history surface is rendered inside the inspector, the inspector's Details, Relationships, Evidence, History, Workflow, and row-local action sections MUST share one active `record_id` subject. If the active saved row changes while the inspector is open, every panel MUST retarget to the new active `record_id` or clear before showing new content. The History section MUST render a loading or error state for the new target until its history response is accepted and MUST NOT continue displaying history items, rollback previews, delete or restore confirmations, or row-local history actions from the previously active row. A deleted-row restore surface MAY remain bound to the deleted row only while no different live saved row is active.
Profiles: base
Verified by: AC-007, AC-215, AC-231

### 10.2 Minimum history presentation

#### Explicit Timeline batch review

Timeline clear, clipboard table paste, fill-down and multi-row tag assignment
MUST expose factual outcomes through the existing Recovery presentation. Requested
targets, returned records, original receipt conflicts, currently unresolved
conflicts and read reconciliation are separate facts. Receipt rows MUST NOT be
described as the complete affected-record inventory of a change set or used to
infer changed-cell counts. Empty acknowledged receipts with conflicts mean no
batch changes committed; empty receipts without conflicts mean no changes were
needed. Failed follow-up reads MUST NOT erase acknowledgement or permit write
retry in place of read recovery. Completion remains passive and MUST NOT change
selection, move focus, interrupt typing or open a panel.

For an acknowledged material Timeline batch with a change-set identifier,
Recovery MUST offer explicit selection of a returned record and Review this
change. This is a read locator, not rollback authorization. Recovery History has
its own explicit record subject, independently of the Inspector's canonical
subject under REQ-03-285. Opening, switching and closing review MUST preserve
unrelated authoring and the grid query, selection and Inspector context. A row
outside the loaded query window MUST remain addressable directly through its
record History; review MUST NOT silently alter the query or load its remainder.

Only the explicitly selected record may initiate review History reads. Current
History supplies the subject's current version, deletion state and legal actions;
receipt values remain historical observations. The requested change-set identity
MUST remain fixed while browsing. Every matching loaded logical item is identified
by structured change-set identity; a match MUST NOT be represented as complete
change-set membership or a manufactured single-entry selector. Lookup permits
at most three page reads per explicit activation within the existing bounded
observation lifetime and offers Continue, Retry, Restart and Cancel. An unfinished
or paused lookup MUST NOT be reported as absence. Terminal absence requires
exhausted server continuation.

Active batch review retains at most three response pages and bounded continuation
bookkeeping; discarded earlier pages require an explicit restart. Only the active
minimal locator, small presentation context and this browsing state may outlive
receipt pruning. Completed receipts and affected-record inventories MUST NOT be
copied or pinned for navigation. Newer completion MUST NOT replace an open review.
Closing or detaching review releases disposable reads and review state; admitted
History actions retain their existing independent owner lifetime. REQ-03-100/299
govern concealment and retirement across authority changes.

Review MUST submit no mutation until an existing History action is explicitly
chosen and confirmed. REQ-03-140/144 and Core 01 §3.3.5.0 continue to govern action
metadata, permission, selectors, concurrency and replay. Whole-change-set reversal
MUST identify that it reverses all reversible entries, potentially affecting
records beyond the displayed row and receipt list. A reversal MUST NOT invalidate
the original batch acknowledgement or silently resolve its outstanding conflicts.

**REQ-03-139**
In the base profile, the history panel for a selected row MUST show:

- actor,
- timestamp,
- operation,
- diff summary expanded to field, link, mention, tag, evidence-entry, and capture-state-transition units.

The panel MUST render the typed semantic units supplied under Core 01
REQ-01-052A, including admitted record/merge, entity-identifier and Indicator
events. It MUST NOT reconstruct deltas from display strings or current projected
rows. Attribution remains visible when no friendly actor name is available;
the attributed identifier is then labelled explicitly. Event disclosure and
corrective-action placement follow design §12.7 without changing the legal
action selectors below.
Profiles: base
Verified by: AC-007, AC-215, AC-231

**REQ-03-140**
The history surface MUST receive enough structured metadata from `GET /api/v1/records/{record_id}/history` to render only legal reviewer actions without client-side inference from visible text. At minimum, each displayed logical history item MUST expose `change_set_id`, `reversible`, `available_rollback_actions[]`, optional `history_entry_ref` when the item maps to exactly one reversible mutation target, and `revision_no` when whole-row restore is legal.
Profiles: base
Verified by: AC-007, AC-215, AC-231

### 10.3 Rollback granularity

**REQ-03-141**
The reviewer UI MUST allow rollback of a single logical history entry when that entry maps to one reversible mutation target, including:

- one scalar field edit,
- one link add or remove,
- one tag add or remove,
- one mention resolve, dismiss, or restore,
- one auto-resolution or auto-match,
- one evidence attach or detach association.
Profiles: base
Verified by: AC-010, AC-011, AC-012, AC-215, AC-216, AC-217, AC-218, AC-231, AC-474

**REQ-03-294**
The reviewer UI MUST treat one `indicator_observation` create or resolution mutation and one `indicator_state_interval` create mutation as single-entry rollback candidates only when the selected row-history item exposes a current `history_entry_ref` and `available_rollback_actions[]` permits `history_entry`. The same logical target MAY appear in the history of more than one affected first-class record, but the client MUST submit only the opaque selector returned for the active record history and MUST NOT infer observation, interval, source-record, or Indicator storage identity from diff text.
Profiles: base
Verified by: AC-474

**REQ-03-142**
The UI MUST also expose:

- whole-row restore,
- whole-change-set rollback,
Profiles: base
Verified by: AC-010, AC-011, AC-012, AC-215, AC-216, AC-217, AC-218, AC-231

as secondary actions for destructive or multi-target changes.

Arbitrary user-selected subsets of fields from historical snapshots are not required in the base profile.

### 10.4 Rollback semantics

**REQ-03-143**
Rollback MUST create a new attributed revision. It MUST NOT rewrite prior history in place.
Profiles: base
Verified by: AC-216, AC-217, AC-218, AC-231

**REQ-03-144**
The reviewer client MUST choose rollback scope only from the selectors and action metadata returned by `GET /api/v1/records/{record_id}/history`. It MUST NOT infer legal rollback scope from visible labels, diff text, or storage-specific identifiers.
Profiles: base
Verified by: AC-216, AC-217, AC-218, AC-231

## 11. Clipboard paste and import workflows

### 11.1 Clipboard paste

**REQ-03-145**
Clipboard paste is base-profile functionality and MUST remain part of the base workbook interaction surface.
Profiles: base
Verified by: AC-003, AC-231

**REQ-03-146**
Clipboard paste alone does not satisfy the Import Extension Profile and MUST NOT be used to claim file-based structured import support.
Profiles: base, import
Verified by: AC-003, AC-231, AC-232

**REQ-03-147**
Pasting TSV or CSV into the timeline sheet MUST create or update multiple rows starting from the selected cell.
Profiles: base, import
Verified by: AC-003, AC-231, AC-232

Default interactive Ctrl+V tabular dispatch MUST require a tab, newline, carriage
return, an explicit CSV/TSV representation, or a supported HTML table. A
single-line `text/plain` payload, including commas or quotes, MUST be scalar by
default. Multiline or tab-containing plain text MUST use TSV semantics; commas
are literal. Explicit CSV remains supported. Empty plain text is a no-op.

Clipboard representation precedence is Cartulary-marked HTML, external HTML
table, `text/tab-separated-values`, `text/csv`, then `text/plain`. An absent
representation or HTML without a table permits fallback. A selected malformed,
oversized, unknown-version, or unsupported table MUST fail locally without
falling back, changing selection, or submitting a mutation. Active editors keep
native caret/selection clipboard behavior; Evidence file/image routing takes
precedence over grid text handling where its owner applies.

The Timeline blank row MUST expose a recordless table-insertion cell distinct
from its native editor. Escape in an empty blank-row scalar editor focuses that
cell; Enter from the insertion cell returns to the native editor. A nonempty
draft retains its existing Escape behavior. Table paste at the insertion cell
creates one new record for each decoded row, using the current visible writable
column order or the admitted header mapping. It MUST NOT overwrite existing
records, fabricate a record identity, or join a committed-cell range. Scalar
text at this target prompts the user to enter the editor and makes no mutation.
Grouping, read-only state, lost access, stale target mappings, and unavailable
creation authority prohibit insertion. Active editors continue to use native
paste, including multiline text. This insertion path shares the ordinary
clipboard batch admission, authorization, conflict and evidence boundaries.

Cartulary grid copy MUST offer `text/html` and a usable `text/plain` fallback
using owner-approved copy presentation only. The HTML table marker is
`data-cartulary-clipboard="1"`; its scalar/table intent is
`data-cartulary-clipboard-intent="scalar"` for 1×1, otherwise `"table"`.
It carries no source identifiers or write authority. Marked cells prefix one
apostrophe when their value starts with an apostrophe or a formula-leading
character from Core 04 REQ-04-053. Only this validated representation reverses
that escape. Plain text neutralizes formula-leading characters, emits a raw
scalar presentation for 1×1, and quoted TSV for ranges. Empty range cells MUST
be quoted. Stripped metadata cannot guarantee exact scalar/table intent or
reversal of export neutralization; unmarked apostrophes MUST remain literal.

HTML extraction MUST be inert and MUST never insert imported nodes or fetch
resources. It admits one rectangular table, ordinary text wrappers, and `br`
line breaks; nested/multiple tables, merged cells, active content, and
unsupported cell content MUST be rejected. Formatting and formula metadata
grant no interpretation or mutation authority. A one-cell HTML table is scalar;
explicit CSV/TSV remains table input. Cartulary copies always carry data-only
header intent, even when their values resemble Timeline headers.

CSV and TSV fields MUST use strict whole-field quoting and doubled-quote
escaping. Delimiters and line endings inside quotes are data and MUST be
preserved. Outside quotes, CRLF, LF, and CR delimit records. One final record
separator terminates its record; additional separators represent empty records.
Empty table bytes are invalid; `""` encodes one empty cell. Clipboard rows MUST
have equal nonzero width. Missing cells MUST NOT be padded or confused with
explicit empty values. Explicit empty strings reach the destination's ordinary
clear/required-value contract. Parsing MUST NOT trim, Unicode-normalize, or
coerce scalar strings. Field normalization remains source-owned.

Browser planning MUST use the same decoded geometry and header interpretation
as the captured explicit-format server request. Before destination selection or
mutation admission, enforce 500 destination rows, 64 columns, and the Core 04
8 MiB representation/text bound. One additional source row is allowed only for
an exact recognized Timeline header. Rejected input MUST produce accessible
local feedback without dirtying cells. One native event is one delivery;
separate gestures remain distinct even when their content is equal. Uncertain
retry MUST reuse the captured request and identity without rereading or
reinterpreting the clipboard. Acknowledged refresh recovery performs reads only.

When clipboard paste updates existing rows through `record` targets, every target MUST belong to the addressed incident and the active addressed workbook surface. Target ownership and visibility MUST be validated before any row-version comparison, conflict construction, batch commit, or response row serialization. A paste containing a missing, foreign-incident, wrong-surface, wrong-type, or deleted record target MUST fail closed as one rejected batch rather than partially committing other targets.

**REQ-03-148**
Known columns MUST map directly.
Profiles: base
Verified by: AC-003, AC-231

**REQ-03-149**
Unknown columns MUST be preserved as bounded, normalized source-provenance
entries or in an owner-authorized `custom_attrs` surface.
For Timeline clipboard paste, a source-provenance value, identity, count or
identity-collision failure under Core01 REQ-01-699 MUST reject the complete
request with400 `invalid_mutation_payload`, `details.field=clipboard_text` and
`details.reason_code=invalid_value`. It MUST leave source, envelopes, provenance,
projections, revisions, receipts and publication effects unchanged. Diagnostics
MUST NOT expose raw source values, SQL errors or storage selectors. Existing
exact receipt replay still precedes fresh provenance admission; infrastructure
failures MUST NOT be mislabeled as invalid clipboard input.
Profiles: base
Verified by: AC-003, AC-231

**REQ-03-150**
Host and identity text from pasted cells MUST follow the same `entity_binding_mode` contract as interactive edits.
Profiles: base
Verified by: AC-003, AC-231

When the active workbook sheet is Hosts or Identities, tabular clipboard paste MUST use `entity_binding_mode='entity_origin'` through the shared tabular-ingest contract. The server remains responsible for exact-match reuse and stub creation for those entity-origin rows.

**REQ-03-151**
Successful non-conflicting writes from one paste action MUST appear as:

- one visible `change_set`,
- ordered mutation entries,
- one row revision per affected record.
Profiles: base
Verified by: AC-003, AC-231

**REQ-03-152**
Any same-field conflicts arising from that paste MUST remain outside that committed batch until explicitly resolved. Each later same-field conflict resolution MUST create its own attributed `change_set`.
Profiles: base
Verified by: AC-003, AC-231

**REQ-03-308**
Timeline exact-header recognition MUST derive its ordered header labels and
field keys from the fields of `cartulary.view.timeline.v2`, in schema order,
for which `default_hidden=false` and `grid_editable=true`. A derived label
authorizes exact-header recognition only. It MUST NOT define source identity,
source-field ownership, create or patch write authority, or permission to
mutate a hidden or non-editable field.
Profiles: base
Verified by: AC-545

### 11.2 Import Extension Profile

File-based structured import beyond clipboard paste belongs to the **Import Extension Profile**.

**REQ-03-309 — Browser Import interruption and recovery**

Workbook Import and source-specific Import workflows MUST distinguish temporary
readiness loss from definitive loss of eligibility. Presentation detachment,
unresolved discovery, transport interruption, or unresolved authorization MUST
pause dispatch and observation and conceal protected presentation while retaining
permitted local drafts, captured uncertain requests, and acknowledged receipts in
the same account, incident and session lifetime. Returning current authority and
availability restores review only: affected resource observations and previews
remain stale until explicitly refreshed. Rebinding MUST NOT restart observation,
resend a write, or repeat an acknowledged command. An explicit user action MAY
resume bounded observation or recover the original captured request under its
owner's replay contract. Observation following a newly admitted explicit action
may continue under the existing bounded job contract.

An in-time canonical Job response to the first submission of an explicit Import
action supplies the initial observation for its progress and cancellation
affordance. A replayed or late acknowledgement supplies identity only until a
current Job read succeeds. An explicit cancellation MUST read the current Job
and verify monotonicity, current eligibility and cancelability before sending
the captured cancel request; admission never guarantees that cancellation will
win a completion race. This does not apply to narrow owner admission references,
which contain no execution facts.

Write-role reduction or incident closure MUST retain permitted copyable drafts
and receipts while prohibiting disallowed writes. Confirmed incident-access
loss, withdrawal of a required claim, unsupported profile, a current protocol
defect requiring clearing under EXT-REQ-212, session termination, account
replacement, or incident replacement MUST fence old callbacks and clear protected
Import state. Clearing local state MUST NOT implicitly cancel a server job.
Stale responses MUST NOT restore content, retire a newer lifetime, or initiate
recovery. Retention is memory-local only and creates no cross-session archive,
reload guarantee, or Core pending-queue membership. Profile-specific mapping,
approval, preview, receipt and handoff requirements continue to apply.
Profiles: import, network_flow_activity
Verified by: AC-262; source-profile Import recovery acceptance criteria

#### 11.2.1 Assistant boundary

**REQ-03-153**
If implemented, the file-based import path MUST be exposed as a **Phase 2 Workbook Import Assistant** for structured onboarding of CSV and XLSX sources.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

Clipboard paste remains the base hot-path ingest surface. File-based workbook import remains an extension-profile capability.

**REQ-03-154**
The assistant MUST be the only application surface that knows about workbook discovery, sheet heuristics, Excel tables, named ranges, parser quirks, previewing, and workbook downgrade warnings.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-155**
The file-based import path MUST be isolated behind the dedicated `imports` module defined by Core 01.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-156**
The view-schema file-import path MUST use the same stable tabular-ingest contract and shared mapping engine as clipboard-driven structured ingest, including the same `entity_binding_mode` contract. Analytical imports use their target owner's source inspection, interpretation and mapping contract and MUST NOT depend on generic Workbook parsing or this kernel.

The shared engine is `cartulary.tabular_mapping_kernel.v1`, the pure
view-target planning contract defined by Core 01 REQ-01-474. File import and
clipboard paste MUST each adapt parser-neutral source columns and scalar cells
into that kernel and MUST consume the same deterministic column-plan,
transform, empty-value, unknown-value, ordering, and common-provenance result.
`tabular_row_plan_v1` remains the clipboard lifecycle envelope and delegates
its shared mapping work to the kernel; Imports retains its session, unit,
approved-mapping, apply, and owner-create envelopes. Neither adapter may
reimplement a current-profile transform or unknown-value policy beside the
kernel.

CSV and TSV parsing, including delimiter selection, quote handling, embedded
line breaks, raw header extraction, row width, and cell classification, MUST
complete before kernel invocation. XLSX discovery and scalar extraction MUST
also complete inside Imports before invocation. Parser libraries, parser DTOs,
formula objects, cached-value mechanics, workbook locators, and source paths
MUST NOT cross the kernel boundary. Hostile or malformed parser input fails in
the owning adapter; a well-formed parser-neutral plan that violates the kernel
contract fails in the kernel before any owner request is produced.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-157**
Each candidate unit MUST support operator preview, mapping, select, and skip before any apply step.

For CSV, selecting a target chooses its interpretation after source admission.
The Workbook preview derives generic columns and rows read-only; approval
materializes the generic projection and mapping atomically. The Network Flow
workflow MUST obtain header descriptors through its registered source-inspection
operation, then perform owner mapping preview and approval. It MUST NOT request
generic preview as a prerequisite or fallback. A failed generic preview MUST
leave analytical inspection and mapping available for the same source. The UI
MUST show unavailable row/rectangle metadata honestly and MUST NOT fabricate
counts. Browser source-identity comparisons use immutable source identity facts,
not metadata that appears after generic interpretation. Superseded inspection or
preview results MUST NOT replace newer mapping choices; existing authorization,
claim, cancellation and uncertain-write recovery rules continue to apply.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-158**
The assistant MUST prioritize mappings for timeline, systems or hosts, accounts or identities, indicators, evidence tracker, and VERIS-like summaries when present.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-159**
The import path MUST preserve unknown columns in normalized source provenance
or owner-authorized `custom_attrs`.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-160**
The import path MUST determine `mention_origin` versus `entity_origin` from contracts rather than sheet labels alone.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

**REQ-03-161**
The import path MUST avoid auto-resolution of imported host or account aliases during ingest.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-067, AC-232

#### 11.2.2 `import_session`

**REQ-03-162**
An `import_session` MUST be the durable, audit-visible coordinator for one uploaded source file and one operator-driven import workflow.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232

**REQ-03-163**
An `import_session` MUST persist, at minimum:

- `import_session_id`,
- `incident_id`,
- `created_by_user_id`,
- `created_at`,
- `source_file_kind` with closed values `csv` or `xlsx`,
- `original_filename`,
- `source_content_sha256`,
- `parser_profile_id`, fixed to `cartulary.import.workbook.v2` for the current profile,
- `parser_version`, fixed to `workbook_import_adapter_v2` for the current profile,
- `assistant_profile`, fixed to `workbook_import_v1` for the current profile,
- `session_status`,
- `selected_unit_ids[]`,
- `blocking_diagnostics[]`,
- `nonblocking_warning_codes[]`.

`selected_unit_ids[]` MUST be a persisted deduplicated session-local list. When serialized it MUST default to `[]` when empty and MUST be ordered in the deterministic apply order defined by REQ-03-186.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232

**REQ-03-164**
`session_status` MUST use the closed vocabulary `created`, `discovered`, `mapped`, `ready_to_apply`, `applying`, `partially_applied`, `applied`, `failed`, and `canceled`, with these meanings:

- `created`: the upload was accepted and discovery is not yet complete;
- `discovered`: discovery completed and no apply is active;
- `mapped`: at least one unit has an approved mapping, but the session is not yet `ready_to_apply`;
- `ready_to_apply`: the persisted selected set is non-empty and every selected unit is `ready`;
- `applying`, `partially_applied`, `applied`, `failed`, and `canceled`: durable apply-lifecycle states.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232

**REQ-03-165**
`source_content_sha256` MUST be computed from the exact uploaded file bytes, not from a parsed or normalized representation.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232

**REQ-03-166**
`parser_version` MUST identify the stable behavior version of the import adapter profile. It MUST NOT be limited to a raw parser-library semantic version.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232

**REQ-03-167**
`nonblocking_warning_codes[]` MUST use the same closed vocabulary as `import_unit.warning_codes[]` and MAY aggregate source-level warnings that do not block preview or apply.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232

**REQ-03-168**
Discovery and preview MUST be read-only against incident state. Preview MUST expose inert display data only and MUST NOT advance lifecycle state by itself. Apply MUST execute as a background job and MUST NOT block ordinary workbook editing. Background owner work, including import apply and Network Flow table import, MUST hold incident-scoped exclusive locks only while it publishes its result, never across its bulk work. The same bound applies to deployment-global locks a final import transaction holds, such as Revisions sequence exclusion and Reference Pack registry rows: bulk computation MUST NOT run while they are held. Ordinary reads of incident configuration, such as the Timeline time-conversion profile, MUST take shared locks. History-order allocation follows Core 02 REQ-02-213 and does not serialize a transaction's owner work. Background jobs of one owner MAY serialize with each other in an incident, as Network Flow imports do on their participant's serialization key, when that serialization blocks no ordinary editing. An operation that changes the incident row itself, such as a lifecycle or metadata edit, or that takes the incident's exclusive publication lock, MAY wait for an in-progress apply unit's shared incident admission.
Profiles: import
Verified by: AC-027, AC-063, AC-064, AC-232, AC-613

#### 11.2.3 `import_unit`

**REQ-03-169**
An `import_unit` MUST identify one explicit candidate source unit selected from an `import_session`. A CSV unit identifies original file bytes before any target interprets them; discovery success does not imply successful generic parsing or analytical validation.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-170**
An `import_unit` MUST persist, at minimum:

- `import_unit_id`,
- `import_session_id`,
- `locator_kind`,
- `locator`,
- `source_rect_a1`,
- `header_row_ref`,
- `data_start_row_ref`,
- `inferred_row_count`,
- `inferred_column_count`,
- `warning_codes[]`,
- optional `mapping_fingerprint`,
- an approved mapping plan, or an equivalent structured realization sufficient to reconstruct the exact Core 01 §17.2 `approved_mapping` object,
- `unit_status`.

For a source-only CSV unit, `source_rect_a1`, `header_row_ref`,
`data_start_row_ref`, `inferred_row_count`, and `inferred_column_count` MUST all
be null. Once a generic Workbook projection is materialized, they MUST all be
non-null. Existing projections remain usable; analytical approval/apply does
not require or materialize one. Null means unavailable interpretation, never
zero records. XLSX discovery retains non-null metadata. This adopted amendment follows
Core 00 §1.4 and the exact Core 01 REQ-01-474 resource contract.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-171**
`locator_kind` MUST use the closed runtime vocabulary `csv_file`, `xlsx_used_range`, `xlsx_table`, `xlsx_named_range`, and `operator_region`. A released OpenAPI projection MAY retain `xlsx_region` only as a read-compatible transport enum value; runtime state MUST NOT use it.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-172**
`unit_status` MUST use the closed vocabulary `discovered`, `selected`, `mapped`, `ready`, `applying`, `applied`, `skipped`, `rejected`, and `failed`, with these meanings:

- `discovered`: no approved mapping exists and the unit is not selected;
- `selected`: the unit is in `selected_unit_ids[]` and no approved mapping exists;
- `mapped`: an approved mapping exists but readiness checks still fail;
- `ready`: an approved mapping exists and all readiness checks pass;
- `skipped`: the unit is explicitly excluded from persisted selection and retains any prior approved mapping;
- `applying`, `applied`, `rejected`, and `failed`: durable processing states.

Re-selecting a skipped unit MUST recompute `unit_status` from current durable mapping state back to `selected`, `mapped`, or `ready` rather than creating a new mapping plan.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-173**
The semantic identity of an `import_unit` MUST be the tuple `source_content_sha256 + canonical_locator + parser_version`. If the implementation stores one derived key for that identity, it MUST compute that key as the SHA-256 of the canonical JSON serialization of `{source_content_sha256, locator, parser_version}`.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-174**
The current profile MUST use the following canonical locator shapes:

- `csv_file`: one trivial single-unit locator bound to the uploaded file,
- `xlsx_used_range`: `{sheet_name, rect_a1}`,
- `xlsx_table`: `{sheet_name, table_name, rect_a1}`,
- `xlsx_named_range`: `{defined_name, sheet_name, rect_a1}`,
- `operator_region`: `{sheet_name, rect_a1}`.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-175**
The locator MUST be a canonical contract object. It MUST NOT rely on display labels or UI-only wording.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-176**
When non-null, `source_rect_a1` MUST identify the deterministic rectangular extent of the generic tabular interpretation. For `csv_file`, it covers the full generic parsed rectangle and is null until that projection is materialized. It MUST NOT govern an analytical target's interpretation or source identity.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-177**
When generic tabular metadata is present, `header_row_ref` MUST be a deterministic 1-based row reference within `source_rect_a1`. Analytical mapping references are validated against the target owner's interpretation independently of that optional metadata.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

**REQ-03-178**
`mapping_fingerprint` MAY be absent while `unit_status` is `discovered` or `selected`. The approved mapping plan or equivalent structured realization MAY be absent until mapping approval. Once a mapping is approved, both the approved mapping plan and `mapping_fingerprint` MUST be persisted and used for duplicate-apply detection.
Profiles: import
Verified by: AC-027, AC-028, AC-029, AC-063, AC-064, AC-065, AC-066, AC-232

#### 11.2.4 Discovery and batch semantics

**REQ-03-179**
Whole-workbook import MUST mean an orchestrated batch of explicit `import_unit` objects discovered from one uploaded workbook. It MUST follow this flow:

1. upload one XLSX file and create one `import_session`,
2. discover candidate `import_unit` objects,
3. allow operator preview, approve mapping, and select or skip per unit,
4. validate duplicate-apply and overlap constraints,
5. apply the persisted selected set in deterministic order,
6. record one session outcome and one apply outcome per unit.

Preview rows MUST be returned in source order and capped to 50 data rows. Select and skip actions MUST recompute `session_status` immediately from the persisted selected set and current unit states.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-180**
Whole-workbook import MUST NOT mean preserving workbook object identity, formula behavior, chart behavior, pivot behavior, protection behavior, merged-cell layout behavior, or general XLSX semantics outside the assistant.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-181**
The current profile MUST support discovery of:

- parser-resolved non-empty used ranges,
- Excel tables using their current rectangular extent only,
- named ranges only when they are static, single-sheet, and single-rectangle,
- operator-selected rectangular regions from a sheet preview.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-181a**
An operator-selected region MUST be created through
`POST /api/v1/import-sessions/{import_session_id}/units/{base_unit_id}/regions` after previewing the
worksheet used-range unit. The browser MUST submit the exact one-based inclusive rectangle and
MUST use the returned durable `operator_region` unit for later mapping, selection, and apply. A
browser-local rectangle MUST NOT be treated as a durable unit, and creation of the region MUST NOT
select it or approve a mapping implicitly.
Profiles: import
Verified by: AC-264B

**REQ-03-182**
Dynamic named-range formulas, external references, and multi-area named ranges MUST be rejected as unsupported.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-183**
Table filters, sorts, styles, hidden states, and other presentation metadata MUST NOT change imported semantics.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-184**
A whole-workbook batch MUST remain unit-atomic rather than session-atomic. Each applied unit MUST yield its own `change_set`. The session MAY end in `partially_applied`.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-185**
The persisted selected set for one batch MUST have disjoint source-cell coverage. Overlapping units MAY be previewed, but they MUST NOT be jointly applied until the operator reduces the persisted selection to a disjoint set.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-186**
The default apply order for the persisted selected set MUST be deterministic: workbook sheet order, then top-left rectangle position, with operator-added regions ordered by explicit session sequence when their rectangles would otherwise compare equal.
Profiles: import
Verified by: AC-027, AC-064, AC-065, AC-066, AC-232

**REQ-03-293**
`apply_import_session(import_session_id, request)` MUST use this deterministic algorithm:

1. Resolve the session and freeze `selected_unit_ids` at apply admission.
2. Reject if the session is terminal or already applying.
3. Reject if any selected unit is not ready.
4. Reject if selected units overlap in source-cell coverage.
5. Reject duplicate apply of `(import_unit_id, mapping_fingerprint, incident_id)`. Exact committed replay returns the original result; intentional re-import requires a new import session.
6. Order units by workbook sheet order, top-left rectangle position, then explicit operator-added region sequence.
7. For each selected unit, re-read the approved mapping; revalidate the exact view-schema or analytical selector against the import-target registry; rederive current actor, incident, claim, target, facade, source, and mapping authority inside the unit transaction; and dispatch exactly once through the registered source-owner create facade or analytical binding.
8. For a view-schema unit, build row plans in source-row order and apply parser extraction, transform, target-field normalization, and target unknown-column policy behind the owner facade. For an analytical unit, supply only the Core binding's semantic contexts and the target-owned approved mapping.
9. Commit the selected owner effects, required revision/projection/audit or durable obligation, apply journal, immutable owner result, source and mapping fingerprints, idempotency success, durable unit outcome, recovery fact, and transaction participants atomically, or commit none of them.
10. After all frozen selected units have durable outcomes, run the idempotent finalizer to derive `session_status` as `applied`, `partially_applied`, `failed`, or `canceled` and publish the common-job result without creating an owner resource.

One unit MUST either commit one complete owner effect set plus its import completion facts or commit
no authoritative owner mutation. The batch remains unit-atomic rather than session-atomic; a
session MAY finish `partially_applied` when different selected units have different terminal
outcomes.
Profiles: import
Verified by: AC-463, AC-464, AC-466, AC-467

#### 11.2.5 `mapping_fingerprint` and duplicate-apply detection

**REQ-03-187**
`mapping_fingerprint` MUST be the deterministic identity of the operator-approved header-to-field plan for one `import_unit`. It MUST be derived from the same fully closed approved mapping plan that backs the exact Core 01 §17.2 read-side `approved_mapping` object rather than from a lossy summary.
Profiles: import
Verified by: AC-065, AC-232

**REQ-03-188**
For view-schema targets, the current profile closes the mapping-plan registries and entry semantics as follows. Analytical mappings instead use their target owner's descriptor, mapping and fingerprint rules; the Core transport echoes are checked against that owner-derived result.

- `unknown_column_policy` MUST use exactly `preserve_raw_capture`, `preserve_custom_attrs`, or `reject_if_unmapped`;
- `transform_id` MUST use exactly `null`, `trim_v1`, `collapse_whitespace_v1`, `lowercase_v1`, or `split_delimited_v1`;
- `empty_value_policy` MUST use exactly `omit_field` or `write_null`.

The fingerprint input MUST include, at minimum:

- `mapping_contract_version`,
- `target_view_schema_id`,
- `header_row_ref`,
- `data_start_row_ref`,
- `unknown_column_policy`,
- one exhaustive ordered entry per discovered source column containing `source_column_ordinal`, `source_header_text`, `field_key`, `entity_binding_mode`, and any declared `transform_id`, `transform_options`, or `empty_value_policy`.

For the current profile:

- `source_columns[]` MUST be exhaustive over discovered source columns;
- `source_header_text` MUST be the raw imported header text or `null`;
- `field_key = null` means intentionally unmapped;
- `entity_binding_mode = null` is required for unmapped columns and non-entity targets;
- duplicate non-null target `field_key` values are invalid;
- transform execution order is parser extraction, then optional mapping transform, then target-field normalization;
- `split_delimited_v1` is the only transform that MAY use non-empty options, and those options are limited to `delimiter`, `trim_items`, and `drop_empty_items`;
- `delimiter` for `split_delimited_v1` MUST be one of `,`, `;`, `|`, `\n`, or `\t`;
- omitted `trim_items` and omitted `drop_empty_items` for
  `split_delimited_v1` each mean `false`; version 1 MUST NOT treat omission as
  `true` or make the default context-dependent;
- all current-profile transforms other than `split_delimited_v1` MUST use `transform_options = {}`;
- `preserve_raw_capture` is the compatibility name for targets whose
  authoritative record model supports normalized source provenance;
- `preserve_custom_attrs` is legal only when the target view allows `custom_attrs`;
- `reject_if_unmapped` blocks `ready` while any source column is intentionally unmapped;
- `write_null` blocks `ready` when the target field is not clearable;
- `formula_cached_value_missing` remains a `ready` blocker under the closed warning vocabulary in §11.2.6.

When `target_view_schema_id='cartulary.view.timeline.v2'` and
`unknown_column_policy='preserve_raw_capture'`, every intentionally unmapped
source cell applied to a Timeline row MUST be persisted as one bounded
`timeline_source_provenance` row. Each entry carries the source identity hash,
row and column ordinal natural key, import-session and unit identity, mapping
fingerprint, source file kind and content hash, parser profile and version,
locator and source rectangle, scalar header JSON, raw value, and cell kind.
Preview-only import tables are not sufficient provenance for applied Timeline
rows.
Profiles: import
Verified by: AC-065, AC-232

**REQ-03-189**
For a view-schema mapping, `header_row_ref` and `data_start_row_ref` MUST use the same 1-based row coordinate system within its generic `source_rect_a1`. Analytical mapping references instead follow the target owner's source interpretation and MUST NOT require a generic rectangle on the durable unit.
Profiles: import
Verified by: AC-065, AC-232

**REQ-03-190**
The implementation MUST serialize that fully closed mapping plan canonically, with lexicographically sorted object keys, normalized option objects, and source columns ordered by `source_column_ordinal`, then hash the result as lower-hex SHA-256. The persisted approved mapping plan or equivalent structured realization MUST be sufficient to reconstruct the exact Core 01 §17.2 `approved_mapping` object and recompute the same `mapping_fingerprint` deterministically, without lossy normalization, inference from display labels, or dependence on non-authoritative UI state.

Kernel extraction MUST preserve these version-1 canonical bytes. In
particular, an omitted optional split boolean remains omitted in the persisted
file approved-mapping object even though kernel evaluation supplies its
normative `false` meaning. Clipboard canonicalization remains independently
defined by `tabular_row_plan_v1`; common kernel results MUST NOT cause either
envelope to serialize fields owned only by the other lifecycle.
Profiles: import
Verified by: AC-065, AC-232

**REQ-03-191**
Visible labels MUST NOT affect `mapping_fingerprint` except through the raw imported `source_header_text`.
Profiles: import
Verified by: AC-065, AC-232

**REQ-03-192**
The assistant MUST compare the fully closed mapping plan when evaluating the
`(import_unit_id, mapping_fingerprint, incident_id)` tuple for duplicate-apply detection. It MUST
block a non-replay attempt after that tuple commits and explain that intentional re-import starts a
new import session. An exact replay of the original committed `client_txn_id` and normalized
request MUST return the immutable original result without creating another unit outcome.
Profiles: import
Verified by: AC-065, AC-232

#### 11.2.6 Closed warning vocabulary and workbook downgrade semantics

**REQ-03-193**
`warning_code[]` MUST use only the following closed vocabulary in the current profile:

- `formula_inert`,
- `formula_cached_value_missing`,
- `merged_layout_downgraded`,
- `comments_metadata_only`,
- `pivot_ignored`,
- `chart_ignored`,
- `external_links_ignored`,
- `sheet_protection_metadata_only`,
- `workbook_protection_metadata_only`,
- `filtered_or_hidden_state_ignored`.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-194**
Hard failures MUST be reported through normal job diagnostics rather than `warning_code[]`.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-195**
Formula cells and other spreadsheet active content MUST be treated as inert input. The implementation MUST NOT execute workbook formulas, macros or VBA, workbook automation, or external links as live logic during preview or apply.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-196**
Encrypted or password-protected files that cannot be parsed MUST be rejected before discovery.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-197**
If a stored cached value exists for a formula cell, preview and import MAY use that inert cached value and MUST emit `formula_inert`. If no cached value exists for a mapped formula cell, the unit MUST NOT enter `ready` until the operator excludes or remaps the affected column, and `formula_cached_value_missing` MUST be emitted.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-198**
Merged cells MUST use only the upper-left anchor value for deterministic rectangular import. Covered cells MUST otherwise be treated as empty, and the unit MUST emit `merged_layout_downgraded`.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-199**
Comments or notes MUST be preserved only as source metadata and MUST emit `comments_metadata_only` when encountered.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-200**
Pivot tables, charts, and external links MUST NOT be interpreted as executable or live workbook logic and MUST emit `pivot_ignored`, `chart_ignored`, or `external_links_ignored` when encountered.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-201**
Workbook or sheet protection that does not block parsing MUST be treated only as source metadata and MUST emit `workbook_protection_metadata_only` or `sheet_protection_metadata_only` as applicable.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-202**
Hidden rows, hidden columns, and active filters MUST NOT change imported semantics in the current profile and MUST emit `filtered_or_hidden_state_ignored` when encountered.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-203**
Unsupported workbook features MUST be downgraded with one or more declared `warning_code[]` values, preserved only as raw source metadata, or rejected as unsupported.
Profiles: import
Verified by: AC-063, AC-067, AC-232

**REQ-03-204**
XLSX inputs MUST be staged and parsed as hostile archive content consistent with Core 04.
Profiles: import
Verified by: AC-063, AC-067, AC-232

## 12. Auto-resolution policy

### 12.1 Allowed scope

**REQ-03-276**
Auto-resolution eligibility is owned by this section. In the current profile, visible Timeline v2 cells remain source-preserving strings. The system MAY offer or commit host, identity, indicator, MITRE, or data-source suggestions only through inspector-side actions or hidden action fields whose stable `field_key` is declared by Core 01. Eligible hidden action field writes are limited to interactive workbook mutations submitted by a signed-in user from the live workbook surface, including user-initiated clipboard paste. File-based import apply, machine-applied Timeline writes, background jobs, service-to-service writes, and replay of a previously committed imported or machine-applied write are not interactive for this policy. Such suggestions or resolutions MUST NOT rewrite the source visible cell string. No workflow is eligible for auto-resolution based on visible labels.
Profiles: base
Verified by: AC-205, AC-231, AC-388, AC-392, AC-393

### 12.2 Required confidence conditions

`auto_resolution_confidence = 100` applies only when all of the requirements in this subsection are satisfied.

**REQ-03-277**
For auto-resolution comparison, the system MUST derive one exact comparison value named `auto_resolution_candidate_text`. This value is derived only and MUST NOT by itself require persisted source-model state in the current profile. The system MUST derive it from the JSON-decoded submitted `raw_text` by applying `mention_token_text_v1` normalization and then locale-independent Unicode case folding for comparison only. Exact alias equality for auto-resolution MUST compare `auto_resolution_candidate_text` to candidate alias text after applying that same `mention_token_text_v1` normalization and the same locale-independent Unicode case folding for comparison only. This comparison substrate MUST NOT alter authoritative alias storage or alias dedupe semantics.
A fresh automatic binding MUST select exactly one eligible same-incident Host
or Identity record from current non-deleted alias rows using this comparison.
Multiple matching aliases on the same record count as one candidate; matches on
different records are ambiguous. Before binding the mention or creating its
resolved Link, the operation MUST admit the selected target through a Records-
owned transaction-scoped `FOR NO KEY UPDATE` envelope lock and recheck its
non-deletion, type, incident and `stub`/`canonical` source eligibility. After any
wait it MUST reread current eligible aliases and require that the same admitted
record remains the sole exact candidate. If the target is ineligible, or the match
is absent, changed to another record, or ambiguous, the operation MUST take the
ordinary unresolved path in REQ-03-205. It MUST NOT switch to an unprotected
replacement candidate. Database or infrastructure failures MUST abort rather than
masquerade as absence. Exact committed replay precedes fresh matching and retains
the original resolved or unresolved result. This decision is evaluated at the
protected admission read; subsequent alias changes govern later requests and do
not retroactively rewrite committed mention provenance or source text.
For interactive Timeline creation, patching, and coordinated clipboard/bulk writes,
candidate decisions MUST be frozen for every submitted token across the complete
request before acquiring its reference-envelope set.
Initially absent or ambiguous matches MUST remain unresolved for that request,
even if a candidate becomes unique during a wait on another target. Initially
unique matches MUST still pass the same-target post-wait checks above; preparing
one token MUST NOT defer another token's initial selection until after a wait for
reference locks.
Profiles: base
Verified by: AC-205, AC-231, AC-388, AC-389, AC-390, AC-391

**REQ-03-278**
The current-profile uncertainty suppressor grammar is closed. Auto-resolution MUST NOT occur when either of the following is true after deriving `auto_resolution_candidate_text` under REQ-03-277:

- the submitted token contains ASCII `?` or ASCII `~` anywhere,
- the submitted token contains one or more whole whitespace-delimited suppressor tokens from exactly this lexical set: `maybe`, `prob`, `probably`, `approx`, `approximately`.
Profiles: base
Verified by: AC-231, AC-389, AC-390

**REQ-03-279**
Auto-resolution MUST NOT depend on punctuation stripping, parenthetical stripping, duplicate-punctuation collapse, token deletion, transliteration, stemming, fuzzy matching, or any locale- or language-specific uncertainty lexicon in the current profile. If exact alias equality would require any such rewrite, the token is not eligible for auto-resolution.
Profiles: base
Verified by: AC-231, AC-391

**REQ-03-205**
Anything below 100 MAY drive ranking or suggestions. The system MUST take the ordinary unresolved path whenever any required condition in this subsection is not satisfied, any suppressor match occurs, or exact alias equality would require a forbidden rewrite. In that case the system MUST create or preserve the corresponding `entity_mention` with `resolution_status='unresolved'`, MUST leave `resolved_record_id=null`, MUST create no active resolved `record_link`, MUST emit no `provenance='auto_match'`, and MUST show no auto-resolution disclosure. Suggestions or ranking MAY still be shown, but they MUST remain non-mutating.
Profiles: base
Verified by: AC-205, AC-231, AC-389, AC-390, AC-391

### 12.3 Required write effects

**REQ-03-206**
When auto-resolution occurs, the system MUST still insert an `entity_mentions` row for the typed token with:

- `resolution_status='resolved'`,
- `resolved_record_id` set to the chosen record.
Profiles: base
Verified by: AC-205, AC-231

**REQ-03-207**
The corresponding `record_links` row MUST use:

- `provenance='auto_match'`,
- `confidence=100`.
Profiles: base
Verified by: AC-205, AC-231

### 12.4 Allowed and forbidden workflows

The current profile's allowed workflows are fixed by REQ-03-276.

**REQ-03-208**
Auto-resolution MUST NOT occur in:

- the inspector’s explicit resolve flow,
- Hosts or Identities alias-edit cells,
- merge or dedupe workflows,
- file-based import through the Import Extension Profile,
- machine-applied Timeline create, patch, or paste operations,
- background jobs,
- asynchronous enrichment or cleanup,
- any workflow that would create a new canonical host or identity or edit alias rows without explicit confirmation.
Profiles: base, import
Verified by: AC-205, AC-231, AC-232, AC-392, AC-393

### 12.5 Disclosure and undo

**REQ-03-209**
The UI MUST NOT silently auto-resolve.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-210**
When auto-resolution occurs, the current sheet MUST show an immediate non-modal disclosure on the same surface that includes:

- the raw token,
- the canonical target,
- the matched alias text,
- direct `Undo`,
- direct `Review`.

The disclosure lifecycle is bound to the current auto-resolved mention state. Activating `Review` MUST NOT by itself dismiss the disclosure. The disclosure MUST remain visible until the user successfully corrects the target, successfully reverts the mention to unresolved state, or a refreshed row proves that the same source-bound mention is no longer an auto-resolved resolved reference.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-211**
For batch paste, the disclosure MUST also include the number of tokens auto-resolved in that visible change set.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-212**
The resolved chip or cell MUST remain inspectably marked as auto-resolved.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-213**
Row history MUST preserve:

- raw token,
- matched alias text,
- confidence,
- mutation source.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-214**
`Undo` from the immediate disclosure MUST:

- restore the raw unresolved token,
- remove the auto-created link,
- preserve focus,
- preserve scroll position.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-215**
After the immediate disclosure expires, the user MUST still be able to choose `Revert to unresolved` from the chip context or row history in no more than two actions.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

**REQ-03-216**
That later correction MUST be a new attributed revision.
Profiles: base
Verified by: AC-006, AC-188, AC-189, AC-190, AC-205, AC-231

## 13. Keyboard and editing contract

### 13.1 Grid editing

**REQ-03-217**
Selecting a cell and typing MUST edit it immediately.
On Timeline, eligible printable entry edits only the active cell and retains a
valid completed multi-cell range under §13.4. Unmodified `F2` MUST enter the
active cell's existing authorized direct-value editor without replacing its
current or retained value, placing a collapsed caret at the end where supported.
Profiles: base
Verified by: AC-005, AC-043, AC-231

**REQ-03-300**
One stationary unmodified primary pointer click on a committed cell whose active view contract declares `grid_editable=true` and whose direct-value editor is authorized MUST create exactly one edit session on release, focus that editor's declared primary control, and place a collapsed caret immediately after the existing scalar text without selecting that text. No artificial click delay or double-click requirement is permitted. A subsequent click inside the same editor MAY reposition its caret, but double-click MUST NOT create a second edit transition, duplicate presence publication, or duplicate mutation dispatch. Timeline range gestures follow §13.4 and MUST NOT also activate that cell's editor.

A pointer click on a read-only, derived, unauthorized, lifecycle-blocked, collection-valued, or otherwise non-grid-editable cell MUST preserve ordinary cell or row selection without creating an editor. Recordless create-draft controls remain immediately editable. Their authoring,
identity handoff and native composition MUST follow §7 and REQ-03-298 independently
of mounted controls; capture MUST NOT reset newer input or steal newer focus
intent. Buttons, checkboxes, relationship chips, overflow controls, collection-token controls, and other owner-declared embedded actions MUST execute only their declared action and MUST NOT activate a parent scalar editor.

Moving from an active editor to another cell or outside focus MUST use one deduplicated commit transition. The destination MAY open only after acceptance. Validation, same-field conflict, stale-target, authorization, and other rejection outcomes MUST retain the exact local draft, semantic target, and focusable original editor. `Escape` MUST cancel the draft and return focus to the same semantic cell anchor. Eligible Timeline keyboard entry, rejection and editor cancellation retain a still-valid completed range under §13.4; editor cancellation MUST NOT also collapse that range. Authority loss remains subject to REQ-03-299/100.
Profiles: base
Verified by: AC-485

**REQ-03-218**
Editor-owned departure uses Enter to commit and move vertically and Tab to
commit and move horizontally, subject to the local-key exceptions below.
On Timeline without a valid completed multi-cell range, `Enter` and `Shift+Enter` in grid navigation mode MUST move to the
next and previous visible row respectively, preserving the field. `Tab` and
`Shift+Tab` MUST move between visible data fields and wrap across rows. At the
outer Tab boundary, focus MUST leave for the adjacent shell region. The trailing
creation draft participates when creation is authorized; navigation alone MUST
NOT create an empty record. In edit mode, these keys MUST commit once and perform
the same movement only after acceptance. Rejection MUST retain the exact draft
and original focusable editor. Arrow keys in an editor retain caret ownership.
With a valid completed multi-cell range, Timeline uses §13.4's cyclic traversal
for grid navigation and accepted editor departure. Multiline `Shift+Enter` MUST
insert a newline without committing or traversing. Existing correction-action
access via `Alt+ArrowDown` MUST remain available from the primary editor,
including a closed native select; an open native picker retains dismissal.
Native select `Enter` MUST
remain native; `Tab`/`Shift+Tab` or explicit Commit controls depart through the
existing acceptance gate. Native option navigation and picker dismissal, nested
reference/collection controls and IME composition retain local ownership. No
grid command may interpret a composition event as entry, commit, cancellation
or traversal. This Timeline decision does not change another surface's outer
navigation policy.
Profiles: base
Verified by: AC-005, AC-043, AC-231

**REQ-03-219**
Relationship cells MUST accept raw typing and MUST NOT require picker-first interaction.

Timeline Host reference, Identity reference and Tag token controls are collection
authoring, not direct-value scalar editors. Ordinary committed collection-cell
selection MUST NOT activate token authoring. The explicit Add control MUST
remain pointer- and keyboard-operable and focus raw token entry without another
confirmation step. Recordless collection inputs remain immediately usable.

Collection raw drafts MUST follow REQ-03-298's memory-local authority lifetime,
semantic target retention and authoring-revision settlement rules. Grid and
Inspector collection authoring are independent: entry, acknowledgement or
cancellation in one context MUST NOT overwrite or clear another context's draft.
Detaching presentation retains authorized work; reattachment alone MUST NOT
activate a retained grid editor or restore obsolete focus. A newer committed row
version alone MUST NOT replace an active token input or disturb its raw text,
caret, selection or composition. Accepted submissions retire only their captured
authoring revisions; later text and composition remain owned by the current
authoring session.

Collection Enter/Tab departure and its resulting blur MUST share one logical
commit and settlement outcome under REQ-03-035/218. Inspection and owner-declared
focus borrowing MUST NOT submit token text. Composition and native popup keys
retain local ownership. Outside those higher-priority contexts, Escape MUST
cancel only the current context's unsubmitted token draft, without submitting,
closing the Inspector or collapsing a valid range in the same action. Grid focus
returns to the original semantic cell; Inspector focus returns to that visible
collection group; recordless entry retains its immediate empty input. Escape
MUST NOT retract an admitted or uncertain mutation or discard another field's
work. Its later outcome MUST NOT reopen or refocus the detached presentation.
Profiles: base
Verified by: AC-005, AC-043, AC-231

**REQ-03-281**
When a visible edit to a field bound to `direct_scalar_contract_id=timestamp_instant_v1` fails local validation or authoritative save, the client MUST keep the analyst's typed text as unsaved local state in the active editor, MUST NOT render that typed text as authoritative committed row state, MUST NOT silently coerce it to another persisted value, MUST NOT treat the empty string as an authoritative clear, and MUST require explicit correction, discard, or explicit JSON `null` clear when the bound field declares `clearable=true`. For a bound field that declares `clearable=false`, an attempted clear MUST fail closed and the visible local state MUST remain unsaved until corrected or discarded.
Profiles: base
Verified by: AC-231, AC-354

This requirement defines workbook-surface editing consequences only. Core 01 §18A continues to own lexical, normalization, equality, and authoritative clear semantics for `timestamp_instant_v1`.

**REQ-03-280**
Current-profile manual link actions are scoreless. The workbook MUST NOT require analyst entry of numeric link confidence for ordinary manual linking, and any unsupported attempt to supply one is a validation error rather than a silent downgrade.
Profiles: base
Verified by: AC-394, AC-395, AC-396, AC-231

### 13.2 Required keyboard actions

**REQ-03-220**
The base profile MUST support:

- Arrow keys to move selection,
- Enter and Shift+Enter row navigation,
- Timeline `F2` direct-value edit entry and §13.4 range traversal/exit,
- unmodified Timeline `Delete` and an accessible `Clear contents` action under §13.3,
- `Ctrl+V` for paste,
- `Ctrl+D` or `Cmd+D` for fill-down across a selected valid one-column vertical range,
- `Ctrl+K` for quick link or resolve on the current cell,
- `Space` to preview linked evidence for the selected row,
- `Alt+H` to open history for the selected row,
- `Esc` to close the inspector and return focus to the prior cell, after
  higher-priority local cancellation and §13.4's grid-owned range collapse.
Profiles: base
Verified by: AC-005, AC-231, AC-600

Application shortcut consumption MUST use the exhaustive matrix below. `Grid navigation owns focus` means the semantic grid cell is active and no editor, menu, popover, dialog, or inspector control owns the keyboard event.

| Shortcut | Preconditions | Required result | Unavailable-target result |
| --- | --- | --- | --- |
| `Ctrl+F` or `Cmd+F` | Timeline, Hosts or Identities grid navigation owns focus, or that surface’s Find owns the event. | Open or refocus `Find in loaded rows` under §13.5. | Outside this context, preserve browser/editor/control ownership without consuming the event. |
| `Ctrl+K` or `Cmd+K` | Grid navigation owns focus; the selected committed cell exposes an owner-declared link or resolve capability. | Open that cell's same-surface link or resolve control. | No application action; visible text MUST NOT be used to infer capability. |
| `Space` | Grid navigation owns focus; the selected committed row exposes an Evidence inspector group. | Open the inspector explicitly at Evidence. When exactly one previewable evidence item exists, open it; otherwise focus the Evidence list or its empty state. | No inspector action; browser scrolling is prevented only when the grid consumes the command. |
| `Alt+H` | Grid navigation owns focus; the selected committed row exposes a History inspector group. | Open the inspector explicitly at History. | No application action for group rows, draft rows, no-row state, or unavailable History. |

An editor, menu, popover, dialog, or inspector control MUST retain its ordinary keyboard ownership. An unavailable application shortcut MUST NOT call `preventDefault` or `stopPropagation`.

### 13.3 Bulk editing

**REQ-03-221**
The implementation MUST support:

- multi-cell paste,
- fill-down,
- multi-row tag assignment.
Profiles: base
Verified by: AC-003, AC-040, AC-231

**REQ-03-222**
Bulk edits are mutation batches. They MUST NOT rely on hidden macro semantics.
Profiles: base
Verified by: AC-003, AC-040, AC-231

The current base-profile explicit bulk command vocabulary is:

- `fill_down_v1`: copies one submitted source value for one writable non-collection field into explicit stable row targets identified by `record_id` and `base_row_version`;
- `multi_row_tag_assignment_v1`: applies one submitted tag label to explicit stable Timeline row targets through the `timeline.tags` collection contract.
- `clear_cells_v1`: assigns authoritative null to the explicitly named eligible operational text fields on explicit stable Timeline record targets under Core 01 §3.3.5.

Each command MUST commit as one attributable batch when all accepted target mutations commit, MUST record one visible `change_set` for the committed non-conflicting portion, and MUST reject presentation-only, group-row, vendor-coordinate, row-index-only, missing, deleted, wrong-surface, wrong-type, or foreign-incident targets. Bulk target ownership and visibility MUST be validated before row-version comparison, conflict construction, batch commit, or response row serialization. Later expansion MAY add additional explicit command kinds, but MUST NOT reinterpret these command identifiers.

The fill affordance MUST appear only for a selected writable non-collection committed cell in navigation mode and MUST expose the label `Drag to fill this value`. Pointer drag and `Ctrl+D` or `Cmd+D` MUST construct the same semantic `fill_down_v1` intent from stable record identifiers and current row versions. Keyboard fill uses the top cell of the selected range as source and every remaining committed row as an explicit target. Vendor-provided double-click fill-to-end behavior MUST be suppressed and MUST dispatch no mutation.

#### Selected Timeline cell clearing

When Timeline grid navigation owns focus, unmodified Delete MUST invoke
`clear_cells_v1` for the selected committed cell or completed contiguous rectangle.
The accessible `Clear contents` action MUST invoke the same planner. This is an
explicit mutation command and does not require a confirmation form. It MUST NOT
be implemented by empty-string fill, clipboard paste or independent PATCH loops.
Native editors, text selections, nested controls, menus and IME retain Delete;
Backspace retains active-cell empty-editor entry and its existing range retirement.

Capture exactly the ordered visible committed membership at activation, including
virtualized records and records in expanded groups. Headers, collapsed records,
hidden fields and recordless drafts are not members. The planner MUST reject the
whole selection before admission if any captured member is stale, unsupported,
unauthorized, lifecycle-blocked, derived, collection-valued or not writable,
grid-editable and clearable. It MUST provide a local accessible explanation without
protected-content disclosure. It MUST NOT skip members, load pages, expand groups,
create/delete records or remove columns. Server visibility means current
authorization, not a browser's presentation configuration.

Unsubmitted conflicting grid or Inspector drafts MUST require explicit resolution
before clear admission; activation MUST NOT submit, discard or overwrite them.
Borrowing action focus MUST NOT blur-submit unrelated authoring. Previously
admitted writes remain captured predecessors under the retained batch owner;
accepted predecessors may advance only undispatched bases. Later overlapping
writes MUST NOT overtake an admitted clear. Selection changes cannot retarget it.
Duplicate delivery of one event and held-key repetition MUST NOT create duplicate
attempts; deliberate later actions remain distinct.

Preserve the completed range and active cell while their exact semantic membership
remains valid. Do not open/retarget Inspector or alter record-checkbox selection.
Existing accepted-query and membership invalidation rules apply. Pending values
MUST NOT be painted as authoritative nulls. Feedback MUST distinguish admission
rejection, pending, uncertain, partial acceptance, conflicts-only, no-op,
acknowledgement and refresh-required states. Every unresolved cell conflict and
committed result remains available through existing recovery owners. Null and
empty text MUST be distinguishable in comparison and correction controls.

After dispatch, retain exact request bytes, transaction identity, actor, incident
and semantic targets independently of presentation attachment. Uncertain retry
reuses that attempt unchanged; correction/new actions use existing new-request
rules. Acknowledgement survives detachment and refresh failure; acknowledged
recovery performs reads only. Newer interaction cancels obsolete focus intentions,
never authoritative settlement. REQ-03-100/299 govern concealment and retirement.

### 13.4 Timeline contiguous cell selection

The main Timeline MUST support primary-pointer drag and Shift-click selection
using the same contiguous cell range as Shift+Arrow. A stationary click retains
REQ-03-300. Once movement crosses the design-owned CSS-pixel tolerance on either
axis, the gesture remains a range drag even if it returns to its origin. It MUST
NOT open an editor, move data, create records, or dispatch fill. Native editor
text selection and embedded actions, including buttons, links, chips, checkboxes,
reference popups, header sizing/reorder and fill handles, retain their owners.

A range has a stable surface, anchor record/field and endpoint record/field.
Shift-click or Shift-drag extends the valid completed range's anchor, otherwise
the valid active cell, otherwise establishes the destination as anchor. Extension
intent is sampled at pointer-down; Shift changes during that gesture MUST NOT
re-anchor or clear selection. Unsupported modifier/button combinations MUST NOT
start a range; adding them cancels a tentative gesture. Completed selection MUST
survive pointer and modifier release. Completion moves active-cell focus to the
endpoint, but subsequent traversal MUST keep active cell and range geometry
distinct. Shift+Arrow extends from the current active cell while retaining the
original range anchor and making its destination the new endpoint; this MAY
shrink the rectangle. Completion and traversal MUST NOT retarget or open the
inspector or change bulk record-checkbox selection. Ordinary stationary clicks
retain their existing row-inspection behavior.

Range membership consists of visible committed records and visible data fields
in presentation order. Selection MAY cross expanded group headers, which are
skipped; omission of expanded records from a range between its endpoints is not
permitted. Collapsed records, group/structural rows, recordless drafts and hidden
fields MUST NOT be members. Readable read-only cells can participate without
gaining mutation capability. Grouped fill remains unavailable. Copy and eligible
fill use existing representation and admission owners; a rectangle grants no
new bulk operation or mutation authority.

Tentative gesture, completed selection, active-cell focus, inspector context,
and editor authoring MUST have separate lifetimes. Leaving an editor uses the
existing deduplicated acceptance gate. While acceptance is pending, the client
MUST retain editor focus and exact draft, distinguish the proposed range as
tentative, and suspend gesture edge scrolling. It MUST NOT publish that range
as accepted. Rejection retains the original focusable editor. Acceptance may
complete only the latest still-current gesture whose semantic destination and
captured membership remain valid. Superseding selection/focus intent MUST NOT
discard an earlier write's authoritative outcome or another authoring revision.

Release outside the grid completes an admitted drag at its last valid bounded
endpoint. A stationary release outside its originating cell MUST NOT edit it.
Escape during a tentative gesture, pointer cancellation, unexpected lost
capture, window interruption, detachment, or authority transition cancels the
gesture and restores the previous still-valid selection. This Escape consumes
only the tentative gesture and MUST NOT discard an editor draft; outside that
gesture the ordinary Escape hierarchy applies. Cleanup MUST stop capture,
listeners and scrolling, and a compatibility click from a handled gesture MUST
NOT create another selection or edit transition.

Edge scrolling MUST remain inside the grid's loaded window and owned scrollport,
with bounded work per animation frame and virtualization enabled. It MUST NOT
fetch pages, expand groups, scroll the document or select unloaded records.
The gesture captures its eligible record/field membership at initiation and
resolves endpoints against current presentation geometry. A data update MUST NOT
silently substitute members. Completed ranges survive value/version-only updates
and outside-range appends when their exact ordered members remain unchanged;
otherwise they invalidate. Accepted query/sheet scope or grouping-key changes
invalidate ranges. Pending or failed query replacements retain selection under
the still-accepted presentation. Ordinary replacement navigation, stationary
selection or edit entry other than the eligible keyboard entry below replaces/clears the range; a canceled tentative gesture
does not restore members that have become invalid or unauthorized.

#### Retained range keyboard entry

When Timeline grid navigation owns focus and a valid completed range contains
more than one cell, `Tab` MUST visit its members in row-major presentation order
and `Enter` in column-major presentation order. `Shift` reverses the corresponding
order. Passing the last member wraps to the first; reverse movement wraps from
first to last. The current active member determines the next destination,
independently of anchor/endpoints and selection direction. These keys MUST NOT
alter selection geometry, fetch rows, expand groups or enter the creation draft.
For `A1 B1 / A2 B2`, Tab cycles `A1, B1, A2, B2, A1` and Enter cycles
`A1, A2, B1, B2, A1`. Completion at B2 initially keeps B2 active.

Eligible printable input and unmodified `F2` MUST edit only the active cell's
authorized direct value while retaining the still-valid rectangle. Readable read-only cells
remain traversable without acquiring edit rights. Assigned application shortcuts
under REQ-03-220, including Space evidence preview, retain priority; F2 permits
native leading-whitespace entry. Delete invokes only the explicit selected-cell
clear command in §13.3; Backspace preserves its existing single-cell empty-editor
and range-retirement semantics. Selection alone MUST NOT mutate or imply fill-all
or another multi-record mutation. Ordinary
stationary clicks retain REQ-03-300's replacement and single-click editing.

Editor departure MUST capture its semantic destination and selection disposition
against the accepted presentation before awaiting the existing deduplicated
acceptance gate. Only the latest still-current intent may move after acceptance;
repeated pending keys replace that destination rather than accumulating skipped
cells or submitting again. Revalidate exact ordered range membership, destination,
accepted scope and authority before movement. A compatible value/version update
or append outside the range may preserve that destination. Membership or scope
invalidation cancels movement without discarding an authoritative write outcome,
newer authoring or existing recovery. Rejection keeps the exact draft, original
eligible focusable editor and still-valid range. Explicit Commit saves without
inventing a movement intent. Editor focus MUST NOT silently select an Inspector
subject; explicit pointer inspection retains its owner.

Higher-priority popup, tentative-gesture and editor cancellation keep Escape
ownership. When grid navigation owns focus and a completed multi-cell range
exists, Escape MUST collapse it to the active cell and consume that action.
Subsequent Escape follows the existing Inspector/shell hierarchy. No-range and
one-cell navigation preserve REQ-03-218, including authorized trailing-draft
participation and outer Tab exit. Find focus borrowing and explicit replacement
navigation preserve §13.5's selection consequences. Other consumers require
explicit adoption of this keyboard capability.

### 13.5 Workbook Find in loaded rows

Timeline, Hosts and Identities MUST expose a local `Find in loaded rows` interaction. It searches only
authorized committed cell presentation in the current accepted loaded query
window, including eligible rows and columns outside the mounted viewport. It
MUST exclude hidden fields, collapsed records, structural/group rows, recordless
drafts, out-of-query creation pins and inaccessible content. A cell with local
authoring or a pending edit remains searchable by its last committed value;
uncommitted values MUST NOT become search text. Readable read-only cells remain
eligible without acquiring mutation rights.

Source owners MUST provide readable value fragments using the same committed
presentation semantics as the renderer, before visual clipping. Scalar,
timestamp, number, boolean and Evidence-summary formatting MUST agree with that
presentation. Timeline collection search includes only the displayed summary item
label, not overflow-only labels or overflow counts. The displayed summary item is
the first served item (REQ-01-067). Hosts and Identities search
each actually displayed readable collection item as an independent fragment,
including alias chips and readable reusable-identifier labels. Entity display
names and primary values follow their renderer’s committed fallback precedence;
an internal record-identity fallback is not searchable. Declared readable entity
identifier fields remain eligible; technical row identity/version fields do not. Internal identifiers, arbitrary JSON,
hidden metadata, action/DOM labels and empty/unavailable placeholders MUST NOT
be searched. Fragments match independently; concatenation MUST NOT invent a
match across separate displayed values.

Matching MUST be literal substring comparison. Both operands normalize to NFC;
case-insensitive comparison, the default, then uses locale-independent Unicode
lowercasing followed by NFC. `Match case` omits lowercasing. Whitespace,
punctuation and accents remain significant. No trimming, full case folding,
transliteration, regular expressions, wildcard or fuzzy syntax is defined.
This local interaction MUST NOT reinterpret Core 01's `full_text` predicate,
fetch pages, change query membership, modify saved configuration or create a
server-search capability.

Each matching cell counts once, regardless of occurrences or matching fragments.
Traversal follows current presented record order and visible field order.
Opening captures the semantic origin. Before a current match exists, Next and
Previous search inclusively from that eligible origin in their respective
directions; without an eligible origin they use the first and last match.
Subsequent navigation moves one matching cell and wraps with concise feedback.
Empty input has no matches and prompts for text. Zero results MUST explicitly
describe the loaded-row scope and MUST NOT imply absence across the incident.

Typing, changing case mode and source recomputation MUST NOT navigate, alter a
completed range or bulk selection, or retarget the inspector. Retain the current
match by semantic identity only while it remains eligible and matching; otherwise
clear its current ordinal without initiating focus movement. The next explicit
navigation uses the eligible active cell, otherwise its directional boundary.
Query replacement, page append/eviction, sorting, grouping/collapse, visible
field changes, saved-view replacement, accepted value updates and deletion MUST
recompute against current accepted presentation, never a requested-but-unaccepted
query. Current term and surviving match remain within the active view schema, including
same-schema saved-view replacement.

Opening or refocusing Find MAY borrow focus from unfinished authoring
without submitting, discarding or copying the draft. This narrow exception uses
REQ-03-298's retained owner; it creates no second draft store. Explicit movement
to a match MUST pass the existing deduplicated editor-departure acceptance gate
under REQ-03-099/218/300. Pending acceptance retains the original accessible
editor; rejection preserves its exact draft. Find owns no mutation payload,
retry, transaction identity or write settlement. Recordless authoring remains
retained, and Find navigation MUST NOT create a record. Ordinary Entity inspector
scalar and alias drafts remain explicitly submitted under §2.3A: borrowing focus
and navigating matches MUST NOT submit them or retarget their inspector subject.
Only an active Grid Adapter editor uses its existing departure acceptance gate
on Hosts and Identities. Timeline retains its source-owned collection and
inspector departure settlement.

Successful navigation reveals and focuses the semantic cell in navigation mode,
without opening its editor, and collapses the Find panel while retaining the
search. It uses ordinary semantic cell navigation to replace the completed range
with the destination cell without changing inspector or bulk-checkbox context.
Ctrl/Cmd+F or the Find entry reopens that search. Explicit Close or Escape within
Find clears it and restores the last admitted match, or the borrowed editor/origin
when no movement succeeded, subject to design's fallback ladder. Outside
dismissal and newer interactions collapse the panel without restoring focus.
Editors and nested controls retain their existing keys; Enter/Shift+Enter inside
Find request Next/Previous except during input composition.

Computation and destinations MUST be fenced by incident/session authority,
surface/configuration, accepted window, presented membership, search input and
interaction generation. Closing, replacement or a newer interaction cancels
pending destinations, never authoritative settlement. Value-only updates require
recomputation and final target revalidation; an editor's own acceptance permits
movement only to a still-current matching destination. Obsolete completion MUST
NOT change results or focus. Matching MUST retain virtualization, use bounded
cooperative work and retain no permanent index or duplicate query-row store.

Leaving the active view schema retires Find. Authority suspension/loss MUST immediately retire
its protected term, results and pending work under REQ-03-299/100, independently
of retained authoring. Ordinary query failure preserves searches over permitted
authorized stale rows with accurate feedback. Find MUST NOT persist search
history or log terms or searched contents. Surfaces other than Timeline, Hosts
and Identities require their own
adopted capability; shared mechanics alone do not enable Find there.

Acceptance requires exact scoped counts/order, stable offscreen targets,
deterministic case/Unicode behavior, no Find-issued reads/writes or layout/query
changes, draft-preserving opening, acceptance-gated movement, stale-work rejection,
safe dismissal/authority retirement, accessible feedback and production-renderer
spreadsheet regression evidence.

## 14. Sorting, filtering, and grouping

### 14.1 Sort and filter behavior

**REQ-03-223**
Column-header sort and inline filter chips MUST apply without leaving the sheet. A visible column header MAY initiate sorting only when the active `view_schema` declares that field sortable. Header sort MUST use `header_sort_field_key` when the field registry declares it and otherwise the visible field's own `field_key`. Visible collection or relationship columns not present in the active schema's `sort_fields` MUST NOT initiate a sort. The client MUST treat discovery `fields[]`, `sort_fields`, `filter_fields`, `synthetic_filter_predicates[]`, and `grouping_fields` as the authoritative source of field identity and capability.
Profiles: base
Verified by: AC-013, AC-014, AC-044, AC-047, AC-124, AC-184, AC-185, AC-231, AC-363

**REQ-03-224**
Sorting and filtering MUST apply to underlying rows before grouping is computed. Clearing a user sort override MUST return the surface to schema default sort only, represented by omitted `sort` on `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/query` and by canonical persisted `query_json.sort=[]` when the state is saved in a saved view. Clearing grouping MUST persist omitted `query_json.group_by`; the client MUST NOT persist JSON `null` for that state. When the server returns canonicalized `meta.query`, the client MUST treat that canonical query contract as authoritative for rendered filter chips, restored saved-view state, and cursor continuation. For workbook surface queries triggered by sort, filter, group, surface, cursor, or refresh state, the client MUST render only the latest applicable query result for the active incident, surface, and query identity. Older in-flight query results and query errors that have been superseded by a newer applicable query MUST NOT replace rendered rows, clear rendered rows, change visible query errors, or drive access-loss handling. Even when a query result is still latest for the active query identity, it MUST NOT overwrite a locally accepted newer committed row for the same `record_id`; if a full query response is older than the client's accepted row-version high-water mark for any returned row, the client MUST preserve the newer local committed row state and refresh through the same HTTP query route to recover canonical sort, filter, and grouping placement. The client MUST NOT preserve caller-entered order for set-like `values[]`, MUST NOT preserve case-only variants of `prefix.value` as authoritative state, and MUST NOT re-tokenize `full_text` independently of the server contract.

A bounded latest query result MAY omit locally created committed rows that
fall outside its returned window. For the same incident, surface, and query
identity, the client MUST retain the most recent local creation operation's
committed rows as one bounded presentation block immediately before the blank
row. A single create pins one row; a paste pins only its newly created rows,
in receipt order. Updated existing rows MUST NOT become creation pins. This
temporary presentation block is an explicit exception to canonical query
placement; it does not change the query or server ordering. Rows already in the
query result MUST appear only once and retain their newest accepted versions.
The next local creation operation replaces the block; incident, surface, query
identity, or access changes clear it. A late response to an earlier gesture
MUST NOT replace a newer creation block or publish into a changed scope.

After accepted paste creation, the client MUST reveal the end of the created
block while preserving input focus, so a block that fits the viewport is
visible together. This presentation effect MUST be cancelled if the user has
moved focus or scrolled since the gesture, changed scope, or lost access. It
MUST NOT retry the mutation, alter density, resize the viewport, open the
inspector, or traverse result rows to manufacture a timing observation. The
pin preserves accepted records through stable paint without accumulating
earlier creates into an unbounded client-side result union.
Profiles: base
Verified by: AC-013, AC-014, AC-043, AC-044, AC-047, AC-124, AC-184, AC-185, AC-231, AC-360, AC-363

### 14.2 Grouping boundary

Grouping is a presentation-only transform over the current filtered result set for any workbook surface whose active `view_schema` declares `grouping_fields`.

**REQ-03-225**
Grouping MUST NOT create, delete, or mutate:

- source records,
- projection rows,
- links,
- tags.
Profiles: base
Verified by: AC-024, AC-025, AC-026, AC-231, AC-364

### 14.3 Allowed grouping keys

**REQ-03-226**
A workbook surface whose active `view_schema` declares `grouping_fields` MUST support `Group: None` plus exactly one active grouping key in the base profile. The grouping control MUST offer exactly `Group: None` plus the active surface's declared `grouping_fields` in the canonical order returned by the active `view_schema`. It MUST NOT offer undeclared keys, visible-label aliases, or implementation-defined extras.
Profiles: base
Verified by: AC-024, AC-025, AC-026, AC-231, AC-364

**REQ-03-227**
For any workbook surface whose active `view_schema` declares non-empty `grouping_fields`, the active grouping key MUST be stored as a stable contract value in `query_json.group_by`, not as a visible label. `Group: None` is represented by omitted `group_by` on the public query route and omitted `query_json.group_by` in saved views. The UI MUST NOT send explicit `null` for that state.
Profiles: base
Verified by: AC-024, AC-025, AC-026, AC-231, AC-360

For Timeline sheets, the allowed grouping keys are exactly:

- `timeline.date_entered_sort_day`,
- `timeline.activity_time_pair_state`,
- `timeline.capture_state`,
- `timeline.has_evidence`,
- `timeline.has_unresolved_mentions`.

The base-profile Timeline whitelist is frozen at these five keys for the current profile. No additional Timeline grouping key is permitted in the base profile.

**REQ-03-228**
`timeline.event_type` MUST NOT be exposed as a base-profile grouping key.
Profiles: base
Verified by: AC-024, AC-025, AC-026, AC-231

Grouping by arbitrary custom columns, formulas, ad hoc expressions, or visible labels is out of scope for current conformance. For Timeline sheets, grouping by visible source-text fields such as Activity Synopsis, MITRE, Device/Object, IP Address, RAW Activity, or Data Source is also out of scope.

### 14.4 Grouping value rules

**REQ-03-229**
Grouping keys MUST be scalar contract-backed values. Unless the active `view_schema` explicitly overrides group-order behavior, grouped workbook surfaces sort groups by the grouping key's normal sort comparator in ascending order with null buckets last. In the current profile, no grouped surface other than Timeline defines a group-order override. The current row sort applies unchanged within each group.
Profiles: base
Verified by: AC-024, AC-025, AC-026, AC-231, AC-364

**REQ-03-230**
Timeline group order overrides the generic rule in REQ-03-229 and MUST be deterministic:

- `timeline.date_entered_sort_day` sorts by bucket value descending, with null buckets last,
- `timeline.activity_time_pair_state` sorts `paired_generated`, `paired_user_preserved`, `paired_mismatch`, `conversion_unavailable`, `disabled`, `empty`,
- `timeline.capture_state` sorts `rough`, `enriched`, `reviewed`, `superseded`,
- `timeline.has_evidence` and `timeline.has_unresolved_mentions` sort `true` then `false`.
Profiles: base
Verified by: AC-024, AC-025, AC-026, AC-231

### 14.5 Group-header behavior

**REQ-03-231**
A grouped workbook surface whose active `view_schema` declares `grouping_fields` MUST expose exactly one derived group-header level. When grouping is active, the grid MUST expose `role="treegrid"`. Every visible derived group header MUST be a parent `role="row"` with `aria-level="1"` and row-level `aria-expanded="true"` or `aria-expanded="false"` matching the client-local expansion state. For the latest applicable query result rendered in one workbook surface, each visible grouping bucket derived from committed rows MUST have at most one visible group header.
Profiles: base
Verified by: AC-025, AC-026, AC-231, AC-364

**REQ-03-232**
Group headers are derived UI rows only. They MUST be derived solely from committed rows in the latest applicable query result, the active `group_by` key, and the corresponding `group_values[group_by]` bucket for those grouped rows. Local draft rows, create affordances, loading rows, and other recordless UI affordances MUST NOT create grouping buckets, join grouping buckets, or generate group headers. Group headers MUST NOT use manual labels, client heuristics that invent new buckets, subtotal rows, summary rows, spacer rows, or other synthetic rows. They:

- MUST NOT have a `record_id`,
- MUST NOT accept inline edits,
- MUST NOT accept paste targets,
- MUST NOT appear in exports,
- MUST NOT appear in revision history,
- MUST NOT become mutation targets.

Every visible group header MUST preserve its bucket label for accessible-name computation and MUST expose exactly one visible keyboard-operable expand/collapse toggle. Record rows, draft rows, loading rows, summary rows, and other non-parent rows MUST NOT acquire `aria-expanded` solely because grouping is active.
Profiles: base
Verified by: AC-025, AC-026, AC-231, AC-364

The allowed group operations are:

- expand group,
- collapse group,
- expand all,
- collapse all,
- `Group: None`.

### 14.6 Edit movement across groups

A row MAY move between visible groups only when an edit changes the grouped field value.

**REQ-03-233**
Dragging a row between groups MUST NOT be a write path.
Profiles: base
Verified by: AC-026, AC-047, AC-231, AC-364

### 14.7 Collaborative state boundary

**REQ-03-234**
Transient expand and collapse state SHOULD remain client-local and MUST NOT be broadcast as collaborative state.
Profiles: base
Verified by: AC-047, AC-231, AC-364

**REQ-03-235**
Saved views MAY persist the default grouping key in `query_json.group_by` when the active `view_schema` declares `grouping_fields`. They MUST NOT persist another user’s live open or closed state.
Profiles: base
Verified by: AC-047, AC-231, AC-364

### 14.8 Grouping non-goals

The following are non-goals in the base profile:

- manual row-range grouping or ungrouping,
- nested outline depth greater than 1,
- subtotal, summary, or spacer rows inserted into the grid,
- pivot-style aggregation inside the timeline sheet,
- merged cells,
- indent-based hierarchy,
- parent and child tree rows.

### 14.9 Bounded workbook browsing

Main Timeline, Hosts, Identities, Assessments and registered generic workbook
surfaces MUST expose the Core query route's continuation through a moving window
of at most three response pages, with requested page limit `100`. This limit is
per response, not a cap on matching records. Loading a fourth page MUST evict the
oldest page. Cross-page record overlap permitted by the live-keyset contract MUST
be reconciled by stable identity and committed version, not rejected as evidence
of an immutable-snapshot violation. Unknown total counts and global record
ordinals MUST NOT be invented.

The work area MUST expose keyboard-operable `Load more`, `Earlier rows` and
`Refresh` controls. Refresh remains visible; a continuation control MAY be omitted
when no corresponding continuation exists, provided an explicitly activated
control remains present while pending or focused, and becomes available again
when its continuation exists. An exhausted focused control remains focusable but
unavailable until focus departs. Loading requires explicit activation; scrolling and ordinary
grid navigation MUST NOT prefetch pages. The client MUST retain at most twenty
earlier producing-request checkpoints. `Earlier rows` re-fetches the immediately
preceding retained checkpoint into a replacement window, retiring its old forward
descendants. Older evicted positions beyond that bound require explicit Refresh.
Refresh and REQ-03-275 pagination recovery MUST discard the chain and start
without a cursor. Invalid-cursor recovery permits at most one automatic restart
per logical read, sharing a budget of at most two automatic recovery attempts
with committed-version freshness retries. Exhaustion retains an eligible accepted
result and offers local read recovery; it MUST NOT loop.

User-authored query overrides, server-canonical effective query and the accepted
window with its producing requests MUST remain distinct. Rows and their canonical
metadata MUST be admitted together under the current incident, surface, query,
request and authority lifetime. Pending or failed replacements MUST retain prior
authorized rows under their accepted chips, sorting and grouping. Requested
changes remain explicitly unapplied with Retry and Revert. Canonical response
adoption MUST NOT itself dispatch a query or add server default-sort tails or
technical tie-breakers to authored saved-view overrides.

Hosts and Identities MUST have independent browsing and error lifetimes. Loaded
Entity query pages MUST NOT be treated as a complete reference registry. Sheet
departure releases passive query payloads and retains bounded request checkpoints
and semantic anchors. Surface restoration within the same authorized workbook
runtime MUST re-fetch one page near the prior anchor; explicit Return follows
§2.5.5, including locator fallback and the same bounded recovery budget.
An authority boundary invalidates protected browsing state,
including cursor checkpoints, under REQ-03-299/100.

Explicit browsing actions MAY detach an invalid or unsubmitted editor while
retaining its exact authoring state; they MUST NOT submit or discard that state.
Ordinary cell navigation still follows REQ-03-218/300's acceptance gates. Timeline's
trailing creation draft remains after loaded committed rows; navigation alone
MUST NOT create a record. The single creation pin retains exactly REQ-03-224's
lifetime. Page eviction MUST NOT retarget or discard drafts, captured operations,
receipts, or independently retained inspector subjects. Passive query observations
are window-scoped and MUST NOT accumulate in retained-operation stores merely
because records were browsed. Original-source capabilities and required version
floors survive independently of query membership; absence is not deletion or
authorization loss.

For a located window, §2.5.4 supplies its ordinary producing request.
Live changes that can alter query placement MUST reconcile through the query
owner by re-reading at most the current three-page window from its producing
request. Reconciliation stages its result before publication and coalesces pending
invalidations. It MUST NOT fetch an unbounded remainder. Where possible, preserve
the semantic anchor and owned scrolling. Explicit browse controls retain focus
during loading. A removed anchor falls back to the first surviving committed row
in the same eligible field, then the existing empty-grid fallback; a late result
MUST NOT steal focus from a newer interaction. Restoring a sheet or window does
not itself reopen a retained editor.

## 15. Timeline read and write contract

Implementation note: executable ownership for Timeline source semantics, Workbook
admission, Tabular Ingest planning, Projections storage, and Collaboration
sequencing lives in the machine owner catalogs. Internally, Workbook admits the
public operation, Tabular Ingest produces immutable `tabular_row_plan_v1` input
for clipboard paste, and Timeline applies an exact `owner_batch_apply_v1`
operation in the initiating transaction. Fill-down and multi-row tag assignment
remain distinct operations and do not masquerade as clipboard paste. These names
describe implementation-support boundaries and do not add domain vocabulary.

**REQ-03-236**
The Timeline sheet MUST read from `timeline_grid_projection` or an equivalent projection.
Profiles: base
Verified by: AC-119, AC-120, AC-124, AC-125, AC-188, AC-189, AC-190, AC-191, AC-192, AC-193, AC-231

**REQ-03-237**
When exposed over the public HTTP surface, Timeline reads MUST use the view-shaped query route `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/query`. New Timeline rows MUST use `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/rows`. Ordinary individual updates MUST use `PATCH /api/v1/records/{record_id}` with `view_schema_id`, `base_row_version`, `client_txn_id`, and `changes[]` keyed by `field_key`; explicitly adopted batches and actions use their Core 01 §3.3.5 routes. Group headers remain client-local presentation state and MUST NOT appear as writable API rows.
Profiles: base
Verified by: AC-119, AC-120, AC-124, AC-125, AC-188, AC-189, AC-190, AC-191, AC-192, AC-193, AC-231

**REQ-03-238**
The implementation MUST preserve the following Timeline v2 write-back semantics:
Profiles: base
Verified by: AC-119, AC-120, AC-124, AC-125, AC-188, AC-189, AC-190, AC-191, AC-192, AC-193, AC-231

| Timeline field or column | Read model | Required write-back behavior |
| --- | --- | --- |
| Date Entered | `date_entered_text` | update `timeline_events.date_entered_text` only |
| Analyst | `analyst_text` | update `timeline_events.analyst_text` only |
| MITRE | `mitre_stage_text` | update `timeline_events.mitre_stage_text` only |
| Device/Object | `device_object_text` | update `timeline_events.device_object_text` only |
| IP Address | `ip_address_text` | update `timeline_events.ip_address_text` only |
| Activity Date (UTC) | `activity_utc_text` | update `timeline_events.activity_utc_text`; fixed-offset conversion MAY generate `activity_local_text` only under Core 01 §7.4.1 |
| Activity Date (Local Time) | `activity_local_text` | update `timeline_events.activity_local_text`; fixed-offset conversion MAY generate `activity_utc_text` only under Core 01 §7.4.1 |
| RAW Activity | `raw_activity_text` | update `timeline_events.raw_activity_text` only and render as inert escaped text |
| Activity Synopsis | `activity_synopsis_text` | update `timeline_events.activity_synopsis_text` only |
| Data Source | `data_source_text` | update `timeline_events.data_source_text` only |
| Inspector mentions, tags, evidence, MITRE/entity/indicator/link suggestions | hidden action fields or derived/link records | create or update inspector-side state without rewriting any visible Timeline v2 cell string |


For the lifecycle machine in §6, the current Timeline write surfaces and row-anchored mutation types are classified as follows:

- `capture-state-material`: any committed change to one of the ten visible Timeline v2 operational fields, Timeline-row evidence attach or detach, and row-anchored source-bound MITRE/entity/indicator observation create, link, dismiss, or equivalent typed-link mutation initiated from the row or its inspector.
- not `capture-state-material`: hidden tag edits, generated conversion-pair updates that only fill a server-generated paired Activity Date value, explicit `mark-reviewed` or `supersede` lifecycle actions, selection, focus, presence, sort, filter, grouping, projection rebuild, and idempotent no-op retry.

Duplicate additions to `timeline.attached_evidence_ids` MUST coalesce with the
existing active membership. An addition that produces no Link mutation MUST NOT
be treated as evidence attach/detach or as a capture-state-material change. An
ordinary Timeline record patch (including an applied conflict-resolution patch)
that produces no effective source or collection mutation MUST fail with `400`,
`error.code=invalid_mutation_payload`, `error.details.field=changes`, and
`error.details.reason_code=no_effective_change`, without changing source,
version, capture state, projections, history, successful idempotency results or
Collaboration publication. Effective companion edits retain their own material
classification; a duplicate attachment MUST NOT make a tag-only edit material.
Ordered actions that actually create or delete memberships remain mutations even
when the final membership equals its initial value. Batch no-row outcomes retain
their separately specified batch receipt semantics.

An effective `clear_cells_v1` assignment is a material operational-field change;
an already-null assignment is not. Clearing source text MUST NOT manufacture
mention, observation, link, tag or Evidence removal. Date clearing and later
conversion follow Core 01 §7.4.1, including explicit-null conflict resolution.

**REQ-03-239**
Any future Timeline writable `field_key`, dedicated Timeline action route, or row-anchored mutation surface MUST declare whether it is `capture-state-material` before it can claim base-profile conformance.
Profiles: base
Verified by: AC-119, AC-120, AC-124, AC-125, AC-188, AC-189, AC-190, AC-191, AC-192, AC-193, AC-231

Core 01 §7.4.1 fixes the authoritative Timeline `view_schema_id`, ordered field set, hidden technical fields, default sort tuple, filter whitelist, and grouping whitelist for the base profile.

**REQ-03-240**
Reads MAY be denormalized. Write-back MUST remain intent-aware and contract-driven.
Profiles: base
Verified by: AC-119, AC-120, AC-124, AC-125, AC-188, AC-189, AC-190, AC-191, AC-192, AC-193, AC-231

**REQ-03-241**
Timeline v2 visible fields remain raw source-preserving text fields. When the implementation supports MITRE, entity, data-source, or indicator capture from such a field, write-back MUST preserve the raw cell text and create or update source-bound derived records, suggestions, links, or `indicator_observation` rows separately. It MUST NOT rewrite the raw field to a canonical chip, indicator label, MITRE object, URL, formula result, or entity reference.
Profiles: base
Verified by: AC-119, AC-120, AC-124, AC-125, AC-188, AC-189, AC-190, AC-191, AC-192, AC-193, AC-231

## 16. Entity, evidence, and inspector surfaces

### 16.1 Entity and evidence sheets

**REQ-03-242**
Hosts, Identities, and Evidence sheets MUST remain workbook-shaped peer sheets backed by their own projections.
Profiles: base
Verified by: AC-015, AC-045, AC-097, AC-098, AC-099, AC-100, AC-112, AC-116, AC-117, AC-118, AC-231

**REQ-03-243**
Canonical fields such as `display_name`, `hostname`, `upn`, host `location`, `os_platform`, `business_owner`, `criticality`, `containment_status`, identity `privilege_level`, `mfa_state`, `reset_status`, and evidence `title`, `requested_at`, `received_at`, `storage_ref`, `collector_party_text`, and `source_party_text` MUST be inline-editable where appropriate.
Profiles: base
Verified by: AC-015, AC-045, AC-097, AC-098, AC-099, AC-100, AC-112, AC-116, AC-117, AC-118, AC-231

**REQ-03-244**
Alias cells MUST behave like chip editors.
Profiles: base
Verified by: AC-015, AC-045, AC-097, AC-098, AC-099, AC-100, AC-112, AC-116, AC-117, AC-118, AC-231

**REQ-03-245**
Relationship-derived or machine-derived columns such as linked-event counts, evidence counts, blob-upload state, preview handles, and last-updated markers MUST be read-only and navigable.
Profiles: base
Verified by: AC-015, AC-045, AC-097, AC-098, AC-099, AC-100, AC-112, AC-116, AC-117, AC-118, AC-231

**REQ-03-246**
Entity normalization-state fields with exact token values `stub` and `canonical` MUST be projection-backed and read-only in-grid in the base profile. The current profile defines no normalization transition (Core 02 REQ-02-274). A `stub -> canonical` transition that a later amendment defines MUST be an explicit flow and MUST NOT be an ordinary cell edit on the Hosts or Identities sheet.
Profiles: base
Verified by: AC-015, AC-045, AC-097, AC-098, AC-099, AC-100, AC-112, AC-116, AC-117, AC-118, AC-231

### 16.2 Inspector

**REQ-03-247**
The inspector is the Record destination of the auxiliary attachment in §2.5.1;
the two terms name the same surface. The inspector MUST:

- remain a non-blocking drawer rather than the default primary capture surface,
- expose the details, relationships, evidence, history, and workflow panels that the active view schema declares,
- keep the main grid visible while open,
- support mention resolution, dismissal, and restore, indicator observation linking, entity and indicator creation, party create or link or clear flows for requester, collector, source, audience, or attendee fields, indicator lifecycle inspection or editing, evidence inspection, and rollback,
- for view schemas that declare hidden writable fields, operate against the same canonical full-row state already delivered by query or row-refresh success and MUST NOT depend on an unstated generic record-read fetch to expose or clear those fields,
- preserve the distinction between raw mention lineage and current canonical links,
- preserve the distinction between raw indicator observation lineage and current canonical indicator links and lifecycle windows.
Profiles: base
Verified by: AC-006, AC-020, AC-023, AC-072, AC-073, AC-074, AC-075, AC-186, AC-187, AC-209, AC-210, AC-231, AC-278, AC-279, AC-366

**REQ-03-248**
The inspector is the enrichment surface. It MUST NOT be required for the common path of timeline row creation and editing.
Profiles: base
Verified by: AC-006, AC-020, AC-023, AC-072, AC-073, AC-074, AC-075, AC-186, AC-187, AC-209, AC-210, AC-231

**REQ-03-248a — Linked Evidence metadata window**
The Timeline Evidence inspector MUST present the total number of live linked
Evidence records separately from the attached-file count. It MUST preserve
the served collection order (REQ-01-067) and expose a five-record window with
keyboard-operable Previous and Next controls when more records exist. Opening
on a new source observation starts at the first window. Each window MUST read
current metadata through REQ-01-328a and show the Evidence label, lifecycle,
attachment state and preview eligibility without minting handles. A metadata
read failure MUST leave the grid usable and provide an explicit local retry;
no automatic retry or optimistic access eligibility is permitted. Loading,
failure and unavailable metadata MUST keep file-access actions disabled.

Source, window, session or incident changes MUST invalidate pending metadata
and prevent late responses from rendering or restoring access controls. The
inspector's metadata lifetime does not cancel or replace independently owned
attachment operations. Actual preview and download remain explicit actions
through the existing handle admission and redemption contracts. A negative
preview-only eligibility result MUST NOT hide an otherwise eligible download.
Profiles: base
Verified by: AC-045, AC-097, AC-231, AC-603

**REQ-03-284**
When a compact Timeline relationship cell cannot show every active relationship item inline, the compact overflow indicator MUST be keyboard and pointer reachable and MUST provide a same-surface path to inspect the hidden relationship items in the row's Relationships inspector context. The compact overflow indicator MUST NOT become relationship authority; authoritative relationship and mention state remains the source-backed collection value and inspector actions defined by Core 01 and Core 02.
Profiles: base
Verified by: AC-006, AC-188, AC-190, AC-205, AC-231

**REQ-03-249**
For authorized users, the inspector MUST support explicit host and identity merge initiation. Merge MUST NOT be a bulk grid action in the base profile. The merge UI MUST require explicit survivor and loser selection and a final destructive-action confirmation that identifies both `record_id` values before submission. Before submission, that confirmation MUST show a deterministic plan derived from the currently loaded survivor and loser state, including exact-match identifiers that will be promoted into empty survivor canonical fields, exact-match identifiers that will be preserved on the survivor as additional active `exact_match_reuse` values, suggestion-only aliases that will be copied, and a statement that `provenance_only` values remain preserved on the historical loser and do not affect future reuse. When the selected host or identity has active secondary `exact_match_reuse` values, the inspector MUST show them in a read-only reusable-identifier section that is visually distinct from ordinary aliases. If merge submission fails with `error.code='merge_precondition_failed'` and `error.details.reason_code='carry_forward_identifier_collision'`, the same inspector flow MUST display the returned `identifier_class`, `normalized_value`, and `blocking_record_id`.
Profiles: base
Verified by: AC-006, AC-020, AC-023, AC-072, AC-073, AC-074, AC-075, AC-186, AC-187, AC-209, AC-210, AC-231

**REQ-03-272**
When the inspector clears a writable direct-reference scalar, it MUST use the ordinary record patch route `PATCH /api/v1/records/{record_id}` with a direct-write change entry keyed by the affected `field_key` and `value=null`. It MUST NOT use a bespoke action route for that clear, and it MUST NOT implicitly rewrite sibling source-preserving text fields.
Profiles: base
Verified by: AC-315, AC-318

**REQ-03-320**
This requirement gives interaction meaning to keys in the Core 01 §7.4.1A key
table. No key adds a role gate, record lock, or approval step beyond the
registry's `minimum_incident_role`.

- `details.update` is the single binding for ordinary existing-row submission
  under §2.3A on every surface that carries it. It adds no behavior to that
  contract. It covers every writable field the inspector presents for ordinary
  editing, including collection fields, Host and Identity aliases, and the
  party assignments of REQ-03-287a. When the binding is absent or disabled,
  Details stays readable and offers no submission.
- `relationships.manage` is the same ordinary submission for the four Timeline
  relationship collections that Core 01 §7.4.1A names.
- A state or planning field without a dedicated key is edited as an ordinary
  field under `details.update`. This includes Decision status, Finding state,
  Lesson closure state, Handoff acknowledgement, and the next-check and
  next-report fields. The current profile defines no acknowledge, close, or
  reopen command, and such an edit does not complete, close, or reassign any
  linked record.
- On Timeline, `evidence.preview_handle`, `evidence.download_handle`, and
  `evidence.attach_blob` target the linked Evidence item the analyst activated
  in the Evidence window of REQ-03-248a. The selected Timeline record is never
  the route target.
- `indicator.observations.manage` on Notes and Evidence offers the observation
  flow of REQ-03-135 for the source fields that Core 02 REQ-02-264 admits on
  those records. It adds no source field and no route.

Each party-pair key is one authoring flow that offers the five named actions of
REQ-03-268 for its pair. A mode is offered only when the row's current pair
values make it meaningful.

| Mode | Requires | Change |
| --- | --- | --- |
| `Create party from text` | Non-empty pair text | Creates a Party from the text and sets the pair's reference. The text is unchanged. |
| `Link existing party` | Nothing further | Sets the pair's reference to the chosen Party. The text is unchanged. |
| `Clear party link` | A linked Party | The REQ-03-274 patch that nulls only the reference. |
| `Clear party text` | Non-empty pair text | The REQ-03-274 patch that clears only the text. |
| `Clear both` | Either value present | One REQ-03-274 patch with both changes, after explicit confirmation. |

The Parties surface carries no party-pair key. A pair is changed from the
surface that owns its fields: Evidence for collector and source, Task Requests
for requester.

Mention resolution is exposed only for `timeline.host_refs` and
`timeline.identity_refs`, the fields the mention route supports in the Base
profile. No other surface exposes it.

REQ-03-305 also applies to `create_related.assessment` invoked from a selected
host or identity. That draft seeds only the subject reference and subject
type, and success preserves the selected host or identity.
Profiles: base
Verified by: AC-619, AC-623

**REQ-03-321**
Eligible record-context entries under Core 01 REQ-01-711 render as command rows in the `Open in` group
of the Workflow section under REQ-03-319, each with an outcome description that
names its destination. They render only for a selected saved row and never in
`no_row_selected`.

Algorithm: `open_record_context_entry(entry, subject)`.

1. Capture the origin under §2.5.5 and the seed: the selected record
   identifier, or the field value, read once.
2. Re-evaluate eligibility under Core 01 REQ-01-711. If it no longer holds,
   remove the entry and do nothing else.
3. Open the named destination: the incident control, or the extension
   workspace through ordinary sheet selection. Activation reserves no
   availability generation. The destination's first route request reserves the
   next one under REQ-03-303.
4. Hand the seed to the destination owner. The owner validates it, applies it
   to its own existing inputs, and owns every later read, write, error, and
   focus destination.
5. If the seed does not resolve, the owner shows its ordinary empty state for
   that seed. It MUST NOT silently broaden the scope.
6. On success push one Return origin. Return restores the originating surface,
   record anchor, and Record destination under §2.5.5.

A field-value seed is held in memory for one activation. It MUST NOT be
written to any URL path, query, or fragment, including a request URL, nor to
history state, web storage, a saved view, a workbook preference, a Return
origin, a log, or telemetry. A selected-record-identifier seed reaches the
destination only as the row's owner contract admits it under Core 01
REQ-01-711. Either seed is bound to the incident in which it was captured and
is discarded when that incident is no longer active or the destination is
unavailable. A seeded arrival issues only read requests; any mutation needs a
further explicit user action. Return into an extension workspace restores its
root only.

Opening Record, changing selection, or rendering an entry MUST NOT call a
profile route, start profile polling, or load profile data. A destination that
replaces the Record presentation MUST detach it without retiring owner work,
and its dismissal MUST leave the originating query, selected record, and scroll
position unchanged. A profile MUST NOT contribute attention, notices, counts, or
read regions to the Record destination.

Incident-scoped work has no record-context entry. Importing a file, creating a
snapshot or report, incident export, pack administration, and membership
administration stay in incident controls or deployment administration.

Each eligible entry contributes one command in the Follow up family under the
REQ-03-319 derivation, and Commands MUST NOT hold a separate registry of
profile entries. Imported-record provenance navigation under REQ-03-324 is the
`committed_sources_for_record` entry. The Details panel MUST NOT present it.
Profiles: base, import, network_flow_activity
Verified by: AC-624, AC-625, AC-626, AC-627, AC-644, AC-647

**REQ-03-322**
This requirement governs how the three two-record inspector flows choose their
second record. It changes no route contract.

In each flow the selected record has a fixed role, and the analyst cannot swap
roles inside the flow. The second record is chosen from a closed list and is
never typed as an identifier. No flow creates the second record. Submission
requires an explicit review step that names both records by label, record
identifier, and version. A newer known version of either record, a changed
reason, or changed authority invalidates the review. Each flow requires
`reviewer` or `admin`, is unavailable in a closed incident, and leaves the
originally selected record selected on success.

| Flow | Selected record | Second record | Candidate list | Reason |
| --- | --- | --- | --- | --- |
| `entity.merge` | Survivor | Loser; required | A paged, searchable read of Core 01 REQ-01-676 for the selected record's entity type, independent of the working query. The selected record is omitted. The chosen candidate's current row is read once through the Core 01 REQ-01-680 locator on its base surface with no filter. A candidate that the locator reports unavailable cannot be chosen. | Required; defaults to `Merge duplicate entity` |
| `timeline.supersede` | Superseded row | Replacement; optional, and `No replacement` is the default | A paged read of the Timeline base surface under its default query, independent of the working query. The selected row is omitted. A row that is in another incident, already superseded, or in an invalid state is listed and cannot be chosen. | Required; non-empty; at most 4096 characters |
| `decision.supersede` | Superseded Decision | Superseding Decision; required | A paged read of the Decisions base surface, independent of the working query. The selected Decision, and every Decision whose status is neither `approved` nor `executed`, is listed and cannot be chosen. | Required; non-empty |

The merge review additionally shows the merge plan: identifier outcomes,
aliases to copy, duplicate aliases, provenance-only values, and a dependency
summary. A merge is unavailable while either participant holds an unsaved
draft. To merge in the other direction, the analyst selects the other record
first. For `entity.merge`, the survivor stays selected, which is that flow's
`retarget_selected_row` outcome.
Profiles: base
Verified by: AC-628, AC-635

**REQ-03-323**
This requirement closes permissions that name no key and no route, so that the
current profile stays closed. Each item is recorded in Appendix E as a future
candidate, and each needs its own owner amendment before a client may offer it.

In the current profile:

- No inspector command changes an entity normalization state. The
  `stub -> canonical` transition has no key and no route, and Core 02
  REQ-02-274 requires an amendment before one is defined.
- No command resolves sibling mentions in bulk. Core 02 REQ-02-038 keeps bulk
  resolution a separate explicit action, and no owner defines one.
- No hidden action field and no inspector command carries a MITRE or
  data-source suggestion. REQ-03-276 admits such a suggestion only through a
  field that Core 01 declares, and Core 01 declares none.
- No inspector command records an Evidence custody event.
  `evidence.lifecycle_state` is edited as an ordinary field under
  `details.update`.
- No command writes a created record's identifier into a field of the
  selected record, except the Timeline evidence collection under Core 01
  REQ-01-713.

A client MUST NOT offer any of these as an inspector command, a Commands entry,
or a private presentation region.
Profiles: base
Verified by: AC-619, AC-640

**REQ-03-325**
The Relationships section presents `relationships.referenced_by` as one
region, collapsed by default, with two headings: `Referenced by` for incoming
items and `Linked from this record` for outgoing items.

Opening Record, changing selection, scrolling, and choosing the section MUST
NOT request the read. Expanding the region is the request. While the region
stays expanded, the client reads a newly selected record once selection has
been stable for 250 ms. A retarget, collapse, or close aborts the earlier
read, and a response for an earlier subject MUST be discarded.

The client requests `limit=25`, retains at most 100 items for one subject, and
follows `next_cursor` only on explicit activation. Expansion state is held in
memory for the browser runtime. It is not saved-view state, a workbook
preference, or URL state.

The region shows no count and no attention mark, issues no automatic retry,
and subscribes to no change feed. A `record_changed` for the subject, or an
accepted create whose receipt names the subject as source or anchor, marks the
listing stale and offers `Refresh`. Results MUST NOT take focus.

The region MUST NOT be presented as a complete inventory. It names the Show
related commands that reach what it omits, and an empty result reads as no
listed references, not as no relationships. Each item opens through
`relationships.open_record` and pushes one Return origin. An item without a
`view_schema_id` is shown as unavailable and cannot be opened. The region is
unavailable for a soft-deleted record and available in a closed incident.

Under REQ-03-319 the key contributes one Inspect command, which opens Record
on Relationships with the region expanded.
Profiles: base
Verified by: AC-630, AC-632

### 16.3 Compromise-assessment surfaces

**REQ-03-250**
Interactive assessment-entry surfaces MUST keep `assessment_state` separate from operational-response actions such as containment, isolation, disablement, credential reset, or monitoring.
Profiles: base
Verified by: AC-018, AC-080, AC-081, AC-082, AC-083, AC-084, AC-121, AC-231

**REQ-03-251**
Interactive assessment-entry surfaces MUST expose confidence by default as `unset`, `low`, `medium`, or `high`. They MAY additionally expose an exact integer `confidence_score` in the range `0..100` as a secondary control.
Profiles: base
Verified by: AC-018, AC-080, AC-081, AC-082, AC-083, AC-084, AC-121, AC-231

**REQ-03-252**
When the band-first path is used, the implementation MUST persist canonical default scores of `25` for `low`, `55` for `medium`, and `85` for `high`. `unset` MUST persist `confidence_score=NULL`. A band-first control MUST write `confidence_score`; `confidence_band` remains derived.
Profiles: base
Verified by: AC-018, AC-080, AC-081, AC-082, AC-083, AC-084, AC-121, AC-231

**REQ-03-253**
Workbook filtering on compromise-assessment surfaces MUST treat `assessment_state` and `confidence_band` as separate fields.
Profiles: base
Verified by: AC-018, AC-080, AC-081, AC-082, AC-083, AC-084, AC-121, AC-231

**REQ-03-254**
The base-profile Assessments view is append-only for semantic assessment fields. Creating a row or equivalent entry MUST append a new assessment record. In-place grid, inspector, bulk, conflict-resolution, or direct API edits to an existing assessment row MUST NOT overwrite `subject_ref`, `subject_type`, `assessment_state`, `confidence_score`, `rationale`, `assessor`, `assessed_at`, or supporting-link semantics; correction or continuation flows MUST append a new assessment record instead.
Profiles: base
Verified by: AC-018, AC-080, AC-081, AC-082, AC-083, AC-084, AC-121, AC-231, AC-518, AC-519

**REQ-03-304**
The current-profile assessment support picker MUST discover interactive
candidates only by querying `cartulary.view.timeline.v2` through the existing
generic view-query route and its existing pagination, ordering, filtering, and
authorization defaults. It MUST NOT add a search route, fan out across every
view, read storage directly, or make external requests.

At the query-hook boundary, Timeline rows MUST be reduced to an
assessment-owned candidate containing only stable `record_id` identity and
display text. Candidate identity MUST never be row index, visible position,
timestamp, or label. Sorting, filtering, refreshing, rerendering, or
virtualization MUST NOT retarget an already selected record ID. Closing or
cancelling the picker MUST mutate neither the draft nor persisted state.
Submission-time backend validation remains authoritative for target
admissibility.

Readable existing non-Timeline support references returned by the assessment
row MUST remain visible and MUST NOT be discarded, converted, or implicitly
copied merely because the interactive picker discovers Timeline candidates
only.
Profiles: base
Verified by: AC-519, AC-520

**REQ-03-305**
Invoking `create_related.assessment` from a selected assessment MUST open a
fresh assessment draft in the same workbook shell. The draft MUST seed only
the selected row's `assessment.subject_ref` and `assessment.subject_type`.
It MUST NOT copy assessment state, confidence score or band, rationale,
assessor, assessed time, support references, or any other value. A valid
assessment state and non-empty rationale remain required, and the workflow
MUST create no automatic `supersedes` or assessment-private succession
relation.

Cancellation MUST commit nothing and preserve the original selected
assessment. Submission failure MUST keep the same shell, the original
selection, and the editable follow-on draft while invalidating the failed
pending action. Success MUST append a distinct assessment, refresh rows, and
preserve the original selection and its unchanged history. The create route
MUST re-evaluate current incident membership, minimum `editor` role, and every
support target at submission; stale or newly hidden targets and lost authority
MUST fail without retargeting, draft loss, partial state, or disclosure.
Profiles: base
Verified by: AC-519, AC-520

### 16.4 Analyst-work coordination surfaces

**REQ-03-255**
Task requests and decisions MUST remain workbook surfaces rather than separate application modules. In the base profile, the required `Task Requests` and `Decisions` surfaces MUST be the contract-backed system views identified canonically by `cartulary.view.task_requests.v1` and `cartulary.view.decisions.v1`. An implementation MAY additionally expose one or more implementation-owned `scope='system'` saved views over either schema as additive convenience presets. Any such saved view is a distinct saved-view object, MUST NOT be required for conformance, MUST NOT replace the canonical public identity of the required base surface, and MUST NOT be the only discoverable, openable, or startup-targetable surface for that schema.
Profiles: base
Verified by: AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-231

**REQ-03-256**
From a selected row, the analyst MUST be able to create each related record that Core 01 §7.4.1A declares for the active surface, and to create, link or clear a party reference where that surface carries a party-pair key, without leaving the workbook flow. When that flow pre-seeds linked-record, decision, support, or party-reference context from the selected record, those preseeded references MUST remain editable context and MUST NOT by themselves satisfy the target surface's minimum create signal.

For every contextual Task Request, Decision, or Finding action declared by Core
01 §7.4.1A, the client MUST retain the draft, original source identity and raw target
values independently of inspector or source-surface attachment within the same
account/incident browser runtime. Navigation MUST NOT replace or discard that
work. Submission MUST first coordinate earlier source writes, then verify the
source through an authoritative owner read and revalidate current authority and
creation capability. Source-write settlement, source verification and mounted
presentation refresh are distinct obligations. Verification MUST NOT require a
mounted originating grid or another mutation owner's row materialization.

Source reads MUST preserve the accepted per-record version high-water mark.
Changed source state withdraws submission readiness until reviewed without
replacing target values; unavailable or incompletely verified source state blocks
fresh submission. The client MUST recheck the reviewed source and operation
lifetime before dispatch. This interaction requirement adds no source version
token to the target creation request and does not replace server-side validation.
Unmounted views retain presentation refresh debt. An accepted creation receipt
survives detachment and refresh failure; refresh recovery MUST issue reads only.
Uncertain creation replay retains its existing immutable attempt and transaction
identity under the ordinary create contract. REQ-03-100 and REQ-03-299 govern
suspension, concealment and retirement; no persistent draft archive is introduced.
Profiles: base
Verified by: AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-231, AC-278, AC-279, AC-636

**REQ-03-273**
If the active task surface exposes decision-link clearing, that flow MUST use the ordinary record patch route `PATCH /api/v1/records/{record_id}` with one direct-write change for `task.decision_record_id` set by `value=null`. It MUST remain same-surface and MUST NOT require a bespoke decision-link action route.
Profiles: base
Verified by: AC-315, AC-319

**REQ-03-257**
Routine timeline row creation and editing MUST NOT require task, decision, owner, approver, challenge, or checklist fields on the timeline sheet itself.
Profiles: base
Verified by: AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-231

**REQ-03-258**
The 15 contextual coordination actions in Core 01 §7.4.1A MUST retain one editable
coordination draft per account/incident browser runtime independently of presentation
attachment. Original origin, editable source, raw target values, readiness and
dispatched attempts are distinct. Replacement authoring requires explicit discard.
Source editing and clearing follow that owner contract without changing target
values. Navigation or source changes invalidate stale readiness, not retained work.
Attempts capture exact operation, route, request bytes, client transaction ID, actor,
incident and reviewed source before dispatch; only unchanged uncertain attempts may
replay. Acceptance survives detachment and refresh-only recovery MUST issue no
creation write. Existing account/incident suspension, concealment and retirement
rules apply; no persistent browser storage or cross-account draft archive is added.

Reference-picker changes remain local staging until explicit Apply. Cancel or
Escape MUST discard that staging without changing the parent draft's exact
reference identities or persisted state, and MUST restore focus to the invoking
control. Reopening initializes staging from the retained parent draft. Candidate
loading is independent of retained selection; a late response from a dismissed
picker MUST NOT mutate the draft or reclaim focus.

Communications logs, handoffs, status reviews, and lesson artifacts MUST remain explicit workbook-native actions. The implementation MAY assist creation from the inspector or a coordination view, but it MUST NOT require creation of those artifacts during ordinary row capture or ordinary grid editing, and it MUST NOT interrupt ordinary grid editing to solicit them.
Profiles: base
Verified by: AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-231, AC-637

**REQ-03-326**
A contextual Evidence create under Core 01 REQ-01-713 retains one editable
draft under the REQ-03-258 rules for retention, source editing, readiness, and
replay. The anchor is shown by label and surface before submission, and the
analyst MAY clear it. The command is `New evidence`. The commit is labelled
`Create evidence and link` when an anchor is present and `Create evidence`
when it is cleared. The client issues exactly one write, and the originally
selected record stays selected on success. Inline Evidence creation in the
Evidence grid is unchanged and sends no anchor.
Profiles: base
Verified by: AC-633, AC-634

**REQ-03-259**
Saved views over task requests, decisions, and coordination artifacts, including implementation-owned `scope='system'` saved views, MUST support owner queues, blocked-work views, due or next-checkpoint views, workstream views, requester, source-party, or audience views where applicable, external-ticket lookup, and no-owner gap detection where applicable. When the implementation exposes findings, investigative queries, or forensic keywords as workbook surfaces, those surfaces MUST use the same workbook-native queue, filter, and grouping model rather than a separate application module. Findings and hypotheses share `cartulary.view.findings.v1`; the current profile defines no separate hypothesis module or `cartulary.view.hypotheses.v1` workbook surface.
Profiles: base
Verified by: AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-231, AC-279, AC-281, AC-282, AC-283, AC-284, AC-285, AC-286, AC-287

**REQ-03-260**
Promoting recurrent coordination or evidence-management fields MUST NOT add them as mandatory Timeline columns or move them into inspector-only JSON payloads.
Profiles: base
Verified by: AC-085, AC-086, AC-087, AC-088, AC-089, AC-090, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144, AC-145, AC-231

## 17. Authorship and attribution in the UI

**REQ-03-261**
The workbook MUST surface authorship with low friction.
Profiles: base
Verified by: AC-007, AC-231

**REQ-03-262**
At minimum:

- the row must expose last editor and relative update time,
- history must be reachable in one click or one shortcut,
- the system MUST preserve end-to-end attribution across current records, change sets, revisions, links, tags, blob metadata, and evidence metadata.
Profiles: base
Verified by: AC-007, AC-231

## 18. Excel-like feel versus intentional differences

### 18.1 Excel-like behaviors

**REQ-03-263**
The implementation MUST preserve the following spreadsheet-like behaviors:

- tabular grid,
- direct typing,
- paste,
- fill-down,
- keyboard navigation,
- flexible sorting and filtering.
Profiles: base
Verified by: AC-005, AC-043, AC-231

### 18.2 Intentional differences

**REQ-03-264**
The implementation MUST intentionally differ from a raw spreadsheet in the following ways:

- relationship cells render canonical or unresolved chips rather than remaining raw delimited strings forever,
- evidence is attached object state rather than path text inside a cell,
- history and rollback are built in,
- formulas, macros, and merged cells are not part of the model.
Profiles: base
Verified by: AC-090, AC-231

## 19. Interaction invariants

**REQ-03-265**
A conformant implementation MUST preserve all of the following:

1. the primary capture path remains in the grid,
2. same-field concurrent edits never silently overwrite,
3. low-friction row creation survives incomplete information, but zero-field create is reserved to surfaces whose active `view_schema` explicitly allows it,
4. non-Timeline surfaces commit only after their active `view_schema` minimum create signal is satisfied after create-time normalization,
5. a rejected non-Timeline create leaves no partial record row, no misleading projection row, and no misleading live-update event,
6. destructive operations stay explicit and attributed,
7. grouping remains presentation-only,
8. grouped surfaces still mutate underlying rows by `record_id` and `row_version`,
9. auto-resolution stays tightly bounded and reversible,
10. the inspector enriches work but does not replace the grid,
11. unresolved same-field conflict drafts remain client-local until explicit resolution,
12. analyst-work coordination remains workbook-native without adding required coordination fields to the routine timeline hot path.
Profiles: base
Verified by: AC-231, AC-281, AC-282, AC-283, AC-284, AC-285, AC-286, AC-287


## 20. Parties system-view and linking flows

**REQ-03-266**
The Parties surface MUST remain a workbook-native contract-backed system view. It MUST NOT require a new built-in tab in the base profile.
Profiles: base
Verified by: AC-231, AC-277

**REQ-03-267**
Ordinary text entry into requester, collector, source, or audience text fields MUST NOT auto-create or auto-link a `party` record. The base profile does not define a separate Communications Log attendee text field; attendee semantics on that surface are represented by supplemental party-reference collections.
Profiles: base
Verified by: AC-231, AC-279

**REQ-03-268**
Where the active surface exposes requester, collector, source, or audience text/ref pair semantics, the inspector or Parties view MUST support explicit `Create party from text`, `Link existing party`, `Clear party link`, `Clear party text`, and `Clear both` actions. Where the active surface exposes audience or attendee supplemental party-reference collection semantics, the implementation MUST support explicit same-surface link and clear actions for those references without replacing required source-preserving audience text. The implementation MAY expose those actions through any same-surface command set that preserves their distinct behavior and non-destructive defaults.
Profiles: base
Verified by: AC-231, AC-278, AC-279

**REQ-03-269**
`Clear party text` MUST preserve any linked `party_id`. `Clear party link` MUST preserve any source-preserving party text. `Clear both` MUST clear both.
Profiles: base
Verified by: AC-231, AC-278

**REQ-03-274**
`Clear party link` MUST send `PATCH /api/v1/records/{record_id}` with only the corresponding hidden `*_party_id` field changed through direct-write `value=null`. `Clear party text` MUST clear only the text field. `Clear both` MUST send one patch containing both field changes so the resulting round-trip state is explicit and atomic.
Profiles: base
Verified by: AC-315, AC-318

**REQ-03-270**
Task Requests and Evidence MUST remain text-first on the grid. Party linking is same-surface enrichment from the inspector or Parties view and MUST NOT block row creation, row commit, or later text editing.
Profiles: base
Verified by: AC-231, AC-278, AC-279

**REQ-03-271**
Party create, link, unlink, and clear actions MUST keep the main grid or Parties view visible and preserve the originating row context, focus target, and scroll position when the action completes.
Profiles: base
Verified by: AC-231, AC-278, AC-279

## 21. Coordinated extension-availability lifecycle

Companion adoption is recorded by human owner review. Executable Extensions inputs contain only typed operational facts and dependencies under Extensions §1.1, without an owner-document manifest.

**REQ-03-303**
For each `(client_instance_id, incident_id)`, the client MUST maintain a cryptographically random 256-bit `extension_availability_epoch_id` and an unsigned 64-bit generation. One linearizable local operation reserves each next generation before workbook startup, before an extension route request, and upon current-authorization invalidation; concurrent reservations return distinct strictly increasing generations. Only a response tagged with the exact current epoch/generation may affect extension state. On a reservation at maximum generation, that same atomic operation creates a new epoch, resets to `1`, and clears only incident-local extension state. Unknown or capability-bearing facts are never executed.

Missing or malformed availability, support mismatch, secure-randomness failure, staleness, authorization loss, and capability activation failure MUST hide extensions and clear their authoritative cache, derived cache, cursors, pending requests, queued extension mutations, optimistic extension mutations, and extension drafts as allocated by the owner cleanup matrix. These events MUST preserve Base caches, Base in-flight requests, the Base pending queue, Base optimistic state, Base drafts, `client_instance_id`, and the Core WebSocket resume identity. An open unavailable extension workspace runs the ordinary Base fallback. No protocol defect starts an automatic retry loop.
Profiles: base
Verified by: EXT-AC-156, EXT-AC-157

## 22. Committed-source investigation

**REQ-03-324**
The claimed Import profile MUST expose an incident-scoped list and detail view of
committed sources to editor, reviewer and admin roles, including closed incidents.
The presentation uses Core 01 REQ-01-685 reads, bounded pages and explicit retry;
closing it aborts observation and releases protected presentation state. Access
withdrawal conceals metadata and download controls. Source text renders inertly.

The detail identifies the original filename, size and digest, original actor and
commit time, parser and mapping identity, and source locator. Original attribution
MUST NOT be replaced with a destination administrator or a current display name.
A deliberate download obtains the original bytes through the authorized content
route. Current edited values remain distinguishable from original source values.

Network Flow tables and imported-record provenance navigate using the successful
application identity. From a selected workbook record, imported-record
provenance is reached only through the `committed_sources_for_record`
record-context entry of REQ-03-321. A shared content digest MUST NOT select between separate
applications. Drawer dismissal restores the initiating keyboard focus when the
invoker remains attached. When source inspection replaces a record inspector,
dismissal focuses the active workbook surface without changing its query, selected
record or scroll position. The source presentation does not depend on the lifetime
of Import sessions or jobs.
Profiles: import
Verified by: AC-626, AC-629
