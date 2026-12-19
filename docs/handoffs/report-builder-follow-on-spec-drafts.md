# Report builder follow-on specification units

Adopted 2026-12-18 under Q-5, within the scope below. Appendix J records
the adoption. The linked documents contain the controlling wording.
Core chapters and Appendix J have no independent version field.

## FU-1. Query comparison

- C1 and C2. [Core 01](../spec/01_architecture_storage_and_view_contracts.md)
  REQ-01-488 and REQ-01-310 specify default full Unicode folding and
  scalar ordering after field normalization. Enum filters use exact tokens.
- C3. REQ-01-042 and REQ-01-046 key tag members before canonicalization.
- C4. REQ-01-559 binds comparison semantics and applies sort keys on both
  sides of a continuation.
- C5. [Core 03](../spec/03_workbook_interaction_collaboration_and_workflows.md)
  REQ-03-229 breaks folded ties without merging groups. REQ-03-230 stands.
- C6. [Core 04](../spec/04_security_deployment_and_conformance.md)
  AC-696 through AC-698 cover comparison, continuation and grouping.

The subsequent [audit remediation](report-builder-follow-on-remediation-tracker.md#16-audit-remediation)
clarifies how REQ-01-042 and AC-696 preserve a folded full-text key during
serialization. Its spelling must survive the same tokenization on replay.
The input alphabet, equality rule and ordering remain unchanged.

## FU-2. Stored downloads

- C1. Core 01 REQ-01-721 separates authorization and immutable byte delivery,
  with integrity, final-piece, resource and response guarantees.
- C2. REQ-01-478b, REQ-01-685, [Reporting](../reporting-subsystem-nlspec.md)
  REQ-RPT-046pb and [Report Composition](../report-composition-nlspec.md)
  REQ-RC-136 apply the rule to all four content routes.
- C3. Core 04 AC-699 and AC-700 exercise slow, interrupted and corrupt transfers.

## FU-3. Diagrams and images

- C1. Report Composition 2.6.0 REQ-RC-112 and REQ-RC-115 retain ELK for
  unplaced flowcharts and state diagrams and dagre for hand placement.
- C2. REQ-RC-111, Table 11-B and REQ-RC-141 distinguish layout failure
  and close stale editing sessions.
- C3. REQ-RC-120 permits reuse of verified bytes under fresh authority.
- C4. [Design](../design.md) 0.10.3 prescribes local and announced text.
- C5. No change to Table 9-A. A new refusal requires review.
- C6. Reporting 2.0.1 §16 pins generated flowcharts to ELK.

Any expansion or change in behavior requires further maintainer review.
