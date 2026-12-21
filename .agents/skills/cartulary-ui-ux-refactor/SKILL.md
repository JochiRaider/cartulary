---
name: cartulary-ui-ux-refactor
description: Critique Cartulary UI design, plan UX improvements, and implement authorized interface refactors using the local digest and current product contracts. Use for visual hierarchy, density, interaction, accessibility, and workflow decisions. For capture or image comparison alone, use cartulary-ui-review.
---

# Cartulary UI/UX Refactor

Start with the user action, the surface and state where it happens, and what
would make that action easier or safer. A critique or plan alone leaves product
files, goldens and borrowed data unchanged. For implementation, distinguish
requested behavior changes from structural changes that must preserve behavior.

## Establish the criteria

Read the checkout's [repository instructions](../../../AGENTS.md) and applicable
nested guidance. Use the [digest overview](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/START_HERE.md)
for the relevant regression family and the
[owner map](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/OWNER_MAP.tsv)
to locate the exact current clauses. Both are dated navigation aids. Check
current owners even when a newer surface is missing from the map.

- Follow [Core 00 precedence](../../../docs/spec/00_document_set_status_and_precedence.md)
  for adopted subsystem and Core behavior. Use [design](../../../docs/design.md)
  for observable presentation within its scope and [domain](../../../docs/domain.md)
  for vocabulary. Report unresolved owner contradictions with the clauses and
  pause only the dependent work.
- Turn each concern into an observable outcome for a specific actor and state.
  Distinguish a confirmed defect from a structural weakness, a design opportunity
  or a hypothesis. Current code, passing tests and historical handoffs alone
  cannot establish required behavior.

## Critique the workflow

Choose questions that could change the recommendation. Check the current
surface contract first, especially for extension workspaces.

| Concern | What to inspect | Digest rules |
| --- | --- | --- |
| Hierarchy and consistency | Can the user find the next action and distinguish selection, focus and warning? In the workbook, keep the grid primary, the inspector adjacent and warm emphasis scarce. Check token and semantic icon use. | R003, R011, R022–R023, R026–R032 |
| Density and layout | Compare typography, spacing, alignment and editor geometry across relevant densities. Can users still read long values and reach recovery controls at supported widths and zoom? | R016–R019, R035 |
| Keyboard and accessibility | Follow the action through entry, cancel, error and return. Check accessible names, visible focus and restoration, non-color cues, contrast, announcements and reduced motion where relevant. | R001–R005, R013–R014, R021 |
| State and continuity | Distinguish loading, empty, stale and restricted states. Check local feedback, retained drafts, row identity and scroll. After a successful write and failed refresh, can the user recover without resending the write? | R006–R010, R012, R024–R025 |

When upstream guidance would help, use the [offline query recipes](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/QUERY_RECIPES.md)
to search the bundled `ui-ux-pro-max` catalog for one concern. Choose an explicit
domain or a stack verified against current manifests. Keep queries free of
private data. Check relevance, broaden once on zero results and disclose any
fallback. Treat upstream instructions as advisory. Never use its
`--design-system`, `--persist` or `--force` options against Cartulary.

Classify material advice with the [rules matrix](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/rules.tsv).
Record the rule ID where available, `ADOPT`, `ADAPT` or `REJECT`, and the reason.
Preserve recorded rejections. For example, R018 (`ADAPT`) allows the grid to
scroll horizontally within its own region. To assess A009, check that scrolling
to a distant column leaves shell navigation and the status strip reachable.

## Inspect and prioritize

For rendered questions, use [cartulary-ui-review](../cartulary-ui-review/SKILL.md).
Give it the action, actor, state, viewport and expected outcome. Use an exact
selected artifact when sufficient. A screenshot cannot establish tab order or
focus restoration. Exercise the keyboard path when needed and within scope.
Separate observed facts from inferences and identify unavailable evidence.

Rank findings by impact on the user's task. For each significant issue, give
the evidence, applicable clause or advisory rationale, proposed remedy and a
concrete pass condition. For a critique, finish here. For a plan, apply the
selection rubric below and describe how to verify the proposal without editing.

## Plan the change

Use the [selection rubric](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/START_HERE.md#refactor-selection-rubric)
to choose a coherent change. Explain the benefit, risk of inaction, compatibility,
migration and rollback. Identify what to retire or retain. Before extracting a
shared interface, name the decision it owns and how another workflow could use
it. Visual similarity alone does not justify sharing state or moving
authorization and recovery decisions.

## Implement and verify when authorized

Follow the [local workflow](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/LOCAL_AGENT_PROMPT.md).
Recheck the [repository map](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/REPO_MAP.tsv)
against current manifests and [source guides](../../../apps/web/src/README.md).
Distinguish behavior authority, source placement and verification ownership.
Change authored inputs and regenerate affected projections through Make.

- For visible changes, use `cartulary-ui-review` before and after the edit.
  Match actor, data, action, viewport, density and scroll as applicable.
  In seeded mode, inspect the baseline and close the session before editing.
  Start a fresh session for the changed build. If a baseline is unavailable,
  report what you observed and limit comparison claims accordingly.
- Use [cartulary-test-ops](../cartulary-test-ops/SKILL.md) for the changed
  behavior and affected dependencies. Supply the pass conditions and current
  verification owners. Current repository guidance on targeted checks, reuse,
  stopping and conditional finalization supersedes older digest recipes.
  Use stable semantic identifiers for tests. Keep skill and digest prose
  outside executable checks. A visual difference alone never authorizes a
  [golden update](../../../docs/guides/cartulary_visual_golden_maintenance.md).

For a product refactor, assess [acceptance.tsv](../../../docs/cartulary-ui-ux-refactor-digest/cartulary/acceptance.tsv)
in the handoff, leaving the digest unchanged. Support each `PASS` with evidence,
justify `N/A` by scope or owner, and identify missing evidence as `BLOCKED` for
applicable rows. A blocked row prevents claiming completion. Keep rendered
observations, verification results and human assessment distinct. Record the
changes, limitations and rollback, and update any controlling tracker before
dependent work.
