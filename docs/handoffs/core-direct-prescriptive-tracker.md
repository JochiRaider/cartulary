# Core direct and prescriptive wording tracker

Status: plan written on 2026-12-14. Units D-1 and D-2a were adopted and
applied the same day, and Q-D1 is answered. Unit D-3 was adopted in all
four parts and applied on 2026-12-14, and Q-D3 is answered. Unit D-4 was
adopted in all four parts and applied the same day. D-4e, a rewording of one sentence of
REQ-03-275, was adopted and applied the same day. Parts D-2b, D-2c and
D-2d were adopted and applied the same day. Unit D-6 was adopted in all
three parts and applied the same day, and Q-D4 is answered. Parts D-7a
and D-7b were adopted and applied the same day, and Q-D5 is answered;
Part D-7c was adopted for eight criteria and applied the same day;
three more criteria wait on Q-D6. Unit D-5 is an inventory and is not
adopted.

This file plans the fourth finding of the 2026-12-13 review of Core 00 to
Core 05 against `docs/research/nlspec-spec.md`: the prescribed voice is
direct, authoritative and prescriptive. The standard says a requirement
"has the same binding force as a type signature" and that a specification
is written "for the implementer who disagrees with you".

The finding mostly holds in the Core's favor. The Core uses MUST or MUST
NOT 7,305 times and SHOULD or SHOULD NOT 20 times, and hedge words are
rare. The lapses are of four kinds: it is unsaid what binds, a few
requirements are slogans, some sentences instruct without a subject, and
some criteria list topics.

## Rules for this plan

1. No unit changes what a conformant implementation does unless the unit
   says so under "effect on meaning".
2. A key word changes case only where the sentence states an obligation. A
   condition or a description keeps its lowercase word.
3. A slogan is removed only when a requirement beside it states the rule
   that can be tested. Otherwise it is reported.
4. A SHOULD becomes MUST or MAY only on the owner's ruling for that use.
5. A new requirement identifier takes its profiles and its verifying
   criteria from criteria that already test its text. Where none does,
   that is reported.
6. Replaced text is quoted in Appendix J.
7. No unit changes a typed contract, a test or a subsystem NLSpec.

## What the review cited, checked against the files today

| Cited | Today |
| --- | --- |
| "grid first and forms second" | Present, Core 03 REQ-03-001 |
| "surface authorship with low friction" | Present, Core 03 REQ-03-261 |
| "prefer operational simplicity over distributed architectural purity" | Present, Core 04 REQ-04-065 |
| 428 MUST-bearing prose lines outside any requirement | 511 lines in 300 passages; this count includes table rows and list items |
| 30 requirements with no key word | 31 |
| Lowercase "must" 123 times, mixed with MUST in one list | 120 times; the list is Core 03 REQ-03-262 |
| "Retire incompatible sessions…" | Gone; an earlier unit removed it |
| "Install roots only for…" | Present, Core 04 §14 |
| AC-570 and AC-571 as topic lists | Present |

## What was measured

All counts are from a script over Core 00 to Core 05, outside fenced
blocks. A "passage" is one paragraph, list item or table row.

| Measure | Count |
| --- | --- |
| MUST | 5,546 |
| MUST NOT | 1,759 |
| MAY | 443 |
| SHOULD and SHOULD NOT | 20, of which 4 are in the definitions of REQ-00-001 and REQ-00-002 |
| RECOMMENDED | 1 |
| Numbered requirements | 1,576 blocks |
| Numbered requirements with no key word | 31 |
| Passages outside any requirement or criterion that hold a key word | 300, in 95 sections |
| Key words in those passages | 687: MUST 418, MUST NOT 197, MAY 66, SHOULD 6 |
| Of those passages, in a section with no numbered requirement | 85, in 23 sections |
| Lowercase "must" and "must not" | 120, in 45 requirements, criteria and sections |
| Slogan and hedge words | 56 matches; 8 slogan sentences and 19 hedges on reading, see D-3 |
| Sentences that begin with an instruction verb | 122 matches; about 60 are instructions, see D-6 |
| Criteria that begin a list of topics | 17 matches; 9 on a first reading, see D-7 |

## Units

| Unit | What it does | Size | State |
| --- | --- | --- | --- |
| D-1 | States once what binds | 1 new requirement in Core 00 §3 | Adopted 2026-12-14 |
| D-2 | Lowercase "must" where it states an obligation | 120 uses in 45 places | D-2a adopted 2026-12-14 (2 uses); D-2b to D-2d adopted 2026-12-14 (90 uses); 28 uses stay |
| D-3 | Slogans and hedges | 8 slogan sentences, 19 hedges | Adopted 2026-12-14 in four parts; 4 hedges not drafted |
| D-4 | SHOULD and RECOMMENDED | 17 uses | Adopted 2026-12-14 in four parts; 3 uses kept |
| D-5 | Rules outside any numbered requirement | 300 passages | Inventory; needs Q-D2 |
| D-6 | Instructions with no subject, and instructions to a person | 93 instructions, 9 sentences that bind a person | Adopted 2026-12-14 in three parts; 3 sentences not drafted |
| D-7 | Criteria that list topics | 12 criteria, and 8 uses of lowercase "must" | D-7a, D-7b and D-7c (8 criteria) adopted 2026-12-14; 3 criteria not drafted, Q-D6 |

## D-1. What binds

Adopted on 2026-12-14 and applied as drafted; see "Adoption record for
D-1 and D-2a". The text below is the draft as approved.

Core 00 REQ-00-001 says the key words "are normative". REQ-00-003 says a
conformant implementation "MUST satisfy all requirements in" Core 00 to
Core 04. Neither says what a requirement is. Three readings are possible:

- **Every statement binds.** A key word gives a statement its kind, and a
  numbered requirement gives it an identifier.
- **Only a sentence with a key word binds.** Then 31 numbered requirements
  bind nothing. REQ-01-585, which defines the two incident lifecycle
  states, is one of them.
- **Only a numbered requirement binds.** Then 300 passages holding 687 key
  words bind nothing.

Only the first reading leaves today's text meaning what it says. It is
also the standard's: a declarative sentence there "has the same binding
force as a type signature".

Proposed, as a new requirement in Core 00 §3 after REQ-00-002:

> **REQ-00-084**
> Every statement in Core 00 to Core 05 binds, within the scope of its
> document, whether or not it uses a key word and whether or not it stands
> inside a numbered requirement. A declarative sentence states what a
> conformant implementation does or what a term means. A key word gives a
> statement the kind that REQ-00-002 defines; it adds no binding force. A
> numbered requirement gives a statement an identifier, its profiles and
> its verifying criteria; it adds no binding force either. Lowercase
> "must", "should" and "may" keep their ordinary meaning. A statement does
> not bind only where the text marks it as an example, as rationale or as
> non-normative.
> Profiles: base
> Verified by: profile gate

Effect on meaning: none under the first reading. The requirement rules out
the other two. It adds one requirement identifier.

What D-1 settles with no further change:

- The 31 numbered requirements with no key word bind as written. They are
  definitions and closed sets (REQ-01-585, REQ-05-007), route contracts in
  declarative form (REQ-01-676, REQ-01-652), registry rows held as lists
  (REQ-01-499, REQ-01-501, REQ-02-133, REQ-02-252) and statements of scope
  (REQ-04-066, REQ-03-320, REQ-03-322).
- A lowercase "must" in a binding statement is an obligation or a
  condition as its sentence reads. Unit D-2 still makes the case uniform.

What D-1 does not settle:

- Passages outside a numbered requirement bind but have no profile and no
  verifying criterion. Appendix F traces none of them. That is unit D-5.
- REQ-00-002 defines SHOULD as "a strong default whose exceptions must
  remain compatible with the rest of this core". It does not say who may
  take an exception or how one is recorded. That is unit D-4.

## D-2. Lowercase "must"

D-2a was adopted on 2026-12-14. Parts D-2b, D-2c and D-2d were drafted the
same day and adopted at the maintainer's "Adopt all three"; see "Adoption
record for D-2b to D-2d". The text below is the draft as approved, so
"today" in its tables means the text before the adoption.

After D-2a the Core holds 118 uses of lowercase "must" outside code
spans: Core 00 5, Core 01 30, Core 02 8, Core 04 75. Each was read in its
whole sentence and sorted by one test.

A use changes to the key word when both hold:

- it stands in a main clause, and
- its subject is the product, a part of it, data the product accepts or
  produces, or the conformance evidence that Core 04 defines.

A use stays as it is when it stands in a definition of the key words, in
a subordinate clause or a list of conditions, or in an acceptance
criterion, or when it binds a person or another outside party.

By that test 90 uses change and 28 stay. Every change is one word on one
line, so no line is rewrapped. Six become "MUST NOT". One becomes "MUST
never", a form the Core already used ten times. The draft first said
seven; that count had left out Core 03.

Effect on meaning of all three parts: none. Under REQ-00-084 a key word
gives a statement its kind and adds no binding force.

### D-2a. The list the review cited

Adopted on 2026-12-14 and applied as drafted.

Core 03 REQ-03-262 mixes both cases in one list of three obligations.

| Today | Proposed |
| --- | --- |
| "- the row must expose last editor and relative update time," | "- the row MUST expose last editor and relative update time," |
| "- history must be reachable in one click or one shortcut," | "- history MUST be reachable in one click or one shortcut," |

Effect on meaning: none under D-1. AC-007 already tests that the history
"is visible in one click or one shortcut".

### D-2b. Rules of the product

35 uses in 35 places: Core 00 1, Core 01 23, Core 02 3 and Core 04 8.
Each states what the product does or a rule it enforces on what it
accepts.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 00 §5 | "Core 04. It must not promote flow tables" | "Core 04. It MUST NOT promote flow tables" |
| Core 01 §3.3.4 | "`field_key` must be one declared sortable" | "`field_key` MUST be one declared sortable" |
| Core 01 §3.3.4.2 | "Caller must be able to see" | "Caller MUST be able to see" |
| Core 01 §3.3.6.2 | "is inconsistent and must fail closed until repaired." | "is inconsistent and MUST fail closed until repaired." |
| Core 01 REQ-01-615 | "action. Server routes must re-derive authorization and validate" | "action. Server routes MUST re-derive authorization and validate" |
| Core 01 §7.4.1A | "`inspector_config_v1` the implementation must materialize complete" | "`inspector_config_v1` the implementation MUST materialize complete" |
| Core 01 §7.4.1A | "is not implemented must be omitted from `GET /api/v1/view-schemas`," | "is not implemented MUST be omitted from `GET /api/v1/view-schemas`," |
| Core 01 §7.4.1A | "its feature groups must also be omitted. A" | "its feature groups MUST also be omitted. A" |
| Core 01 §7.4.1A | "Such a group must be omitted from every" | "Such a group MUST be omitted from every" |
| Core 01 §7.4.1A | "evidence preview, it must remain declared and use" | "evidence preview, it MUST remain declared and use" |
| Core 01 §10.5 | "Status and scopes must be explicit;" | "Status and scopes MUST be explicit;" |
| Core 01 REQ-01-648 | "must not require a Recovery" | "MUST NOT require a Recovery" |
| Core 01 REQ-01-679 | "and codec identities must" | "and codec identities MUST" |
| Core 01 REQ-01-446 | "present recognized section must satisfy its closed schema" | "present recognized section MUST satisfy its closed schema" |
| Core 01 REQ-01-692 | "publication; the coordinator must roll back" | "publication; the coordinator MUST roll back" |
| Core 01 REQ-01-701 | "each change set must still contain exactly `1..N`." | "each change set MUST still contain exactly `1..N`." |
| Core 01 REQ-01-452a | "and declared size must agree, and an explicit" | "and declared size MUST agree, and an explicit" |
| Core 01 REQ-01-452a | "expected SHA-256 must match. Successful verification atomically" | "expected SHA-256 MUST match. Successful verification atomically" |
| Core 01 REQ-01-620c | "and lease renewal must remain available. Bounded" | "and lease renewal MUST remain available. Bounded" |
| Core 01 §20 | "Required `provider_key`; must resolve to configured `oidc`" | "Required `provider_key`; MUST resolve to configured `oidc`" |
| Core 01 REQ-01-634 | "human submitter and must match the local private" | "human submitter and MUST match the local private" |
| Core 01 REQ-01-685 | "empty. Every binding must reference an admitted" | "empty. Every binding MUST reference an admitted" |
| Core 01 REQ-01-685 | "every such member must be referenced, and each" | "every such member MUST be referenced, and each" |
| Core 01 REQ-01-685 | "and mapping fingerprints must validate before publication." | "and mapping fingerprints MUST validate before publication." |
| Core 02 REQ-02-074 | "algorithm registry; Indicators must not implement competing algorithms." | "algorithm registry; Indicators MUST NOT implement competing algorithms." |
| Core 02 REQ-02-074 | "explicit reset and must never be silently rekeyed" | "explicit reset and MUST never be silently rekeyed" |
| Core 02 REQ-02-265 | "or its tuple must change. A version-only" | "or its tuple MUST change. A version-only" |
| Core 04 REQ-04-113 | "strings and must resolve to the selected" | "strings and MUST resolve to the selected" |
| Core 04 REQ-04-046a | "`recipient_partition_refs[]` must resolve to snapshot Parties" | "`recipient_partition_refs[]` MUST resolve to snapshot Parties" |
| Core 04 REQ-04-046a | "Rendering must run inside a boundary" | "Rendering MUST run inside a boundary" |
| Core 04 §4.4 | "and self-diagnostic failure must not change product responses" | "and self-diagnostic failure MUST NOT change product responses" |
| Core 04 REQ-04-153 | "identity must map explicitly to the" | "identity MUST map explicitly to the" |
| Core 04 §12.3.5 | "matching private key must be valid for server" | "matching private key MUST be valid for server" |
| Core 04 §12.3.5 | "End-entity TLS certificates must be non-CA identities permitting" | "End-entity TLS certificates MUST be non-CA identities permitting" |
| Core 04 REQ-04-145 | "is non-normative but must preserve session identity. This" | "is non-normative but MUST preserve session identity. This" |

One more case fix, found while checking the result. REQ-01-679 writes the
key word in mixed case, the only such place in the Core:

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-679 | "Transfer storage MUST not overlap target" | "Transfer storage MUST NOT overlap target" |

Notes:

- Core 00 §5 binds a document, the Network Flow NLSpec. The sentences
  beside it bind documents with "MUST NOT" already.
- Four rows stand in table cells: Core 01 §3.3.4, §3.3.4.2, §3.3.6.2 and
  §20. The cell in §3.3.6.2 describes the reason code
  `evidence_inconsistent`.
- REQ-02-074 holds the one "MUST never".

### D-2c. Validation and authorization rules in two requirements

24 uses in 21 rows: 14 in REQ-04-163 and 10 in REQ-04-105A. REQ-04-163
already writes MUST nine times and REQ-04-105A seven times.

- REQ-04-163 states what provider metadata, SAML responses and object
  store settings have to satisfy; the product rejects what fails.
- REQ-04-105A's table column is headed "Additional rule". Three of its
  cells stand twice word for word, so one row covers both places.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 04 REQ-04-163 | "and JWKS endpoints must match the configured endpoints." | "and JWKS endpoints MUST match the configured endpoints." |
| Core 04 REQ-04-163 | "moduli must be odd with an" | "moduli MUST be odd with an" |
| Core 04 REQ-04-163 | "must be odd and within" | "MUST be odd and within" |
| Core 04 REQ-04-163 | "SAML signing certificates must be current and have" | "SAML signing certificates MUST be current and have" |
| Core 04 REQ-04-163 | "security-sensitive singleton elements must be unambiguous; assertion elements" | "security-sensitive singleton elements MUST be unambiguous; assertion elements" |
| Core 04 REQ-04-163 | "must use the SAML assertion" | "MUST use the SAML assertion" |
| Core 04 REQ-04-163 | "signature validation. Trust must cover either the complete" | "signature validation. Trust MUST cover either the complete" |
| Core 04 REQ-04-163 | "configured subject identity must be present." | "configured subject identity MUST be present." |
| Core 04 REQ-04-163 | "confirmation request IDs must both equal the outstanding" | "confirmation request IDs MUST both equal the outstanding" |
| Core 04 REQ-04-163 | "Destination and Recipient must equal the derived ACS" | "Destination and Recipient MUST equal the derived ACS" |
| Core 04 REQ-04-163 | "restrictions must admit the configured SP," | "restrictions MUST admit the configured SP," |
| Core 04 REQ-04-163 | "attribute-based subject must have exactly one nonempty" | "attribute-based subject MUST have exactly one nonempty" |
| Core 04 REQ-04-163 | "16 bytes. `SECURE` must be" | "16 bytes. `SECURE` MUST be" |
| Core 04 REQ-04-163 | "requests. Declared lengths must match the" | "requests. Declared lengths MUST match the" |
| Core 04 REQ-04-105A, 2 cells | "Extension must be claimed." | "Extension MUST be claimed." |
| Core 04 REQ-04-105A | "Tables must be active unless a" | "Tables MUST be active unless a" |
| Core 04 REQ-04-105A, 2 cells | "Every table in scope must be active, visible, and in the addressed incident." | "Every table in scope MUST be active, visible, and in the addressed incident." |
| Core 04 REQ-04-105A | "The graph selector must be reauthorized and every" | "The graph selector MUST be reauthorized and every" |
| Core 04 REQ-04-105A | "table in scope must remain active, visible, and" | "table in scope MUST remain active, visible, and" |
| Core 04 REQ-04-105A, 2 cells | "The table must be active, visible, in the addressed incident, and at the requested version." | "The table MUST be active, visible, in the addressed incident, and at the requested version." |
| Core 04 REQ-04-105A | "Core indicator target must be visible in the" | "Core indicator target MUST be visible in the" |

### D-2d. Measurement and conformance evidence

31 uses: 28 in REQ-04-158, one in REQ-04-166, one in Core 04 §12.3.5 and
one in §15. Each states what a measured workload, its driver or the
qualification evidence has to show.

REQ-04-158 already writes MUST 14 times for the same kinds of statement,
such as "Elapsed time ends on the second qualifying frame and MUST be at
or below 1,000 ms" and "The driver MUST NOT resize". The lowercase uses
beside them carry no different meaning.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 04 REQ-04-166 | "must all complete with p95" | "MUST all complete with p95" |
| Core 04 REQ-04-158 | "Each elapsed interval must be" | "Each elapsed interval MUST be" |
| Core 04 REQ-04-158 | "observation must be at or below" | "observation MUST be at or below" |
| Core 04 REQ-04-158 | "outside timing and must succeed. Refresh selects exactly" | "outside timing and MUST succeed. Refresh selects exactly" |
| Core 04 REQ-04-158 | "must satisfy these conditions on" | "MUST satisfy these conditions on" |
| Core 04 REQ-04-158 | "companion document, but must" | "companion document, but MUST" |
| Core 04 REQ-04-158 | "The complete state must hold on two consecutive" | "The complete state MUST hold on two consecutive" |
| Core 04 REQ-04-158 | "Job progress area must fit in the prepared" | "Job progress area MUST fit in the prepared" |
| Core 04 REQ-04-158 | "Apply must execute through its ordinary" | "Apply MUST execute through its ordinary" |
| Core 04 REQ-04-158 | "ordinary mutation response must independently" | "ordinary mutation response MUST independently" |
| Core 04 REQ-04-158 | "The saved target must advance exactly one version" | "The saved target MUST advance exactly one version" |
| Core 04 REQ-04-158 | "revision. Row cells must intersect the clipped grid" | "revision. Row cells MUST intersect the clipped grid" |
| Core 04 REQ-04-158 | "actor and timestamp must intersect the clipped inspector" | "actor and timestamp MUST intersect the clipped inspector" |
| Core 04 REQ-04-158 | "values and version must qualify on two" | "values and version MUST qualify on two" |
| Core 04 REQ-04-158 | "ordinary history/query reads must" | "ordinary history/query reads MUST" |
| Core 04 REQ-04-158 | "a surface change must" | "a surface change MUST" |
| Core 04 REQ-04-158 | "and cell indicators must remain bound to the" | "and cell indicators MUST remain bound to the" |
| Core 04 REQ-04-158 | "The target indicator must be absent before the" | "The target indicator MUST be absent before the" |
| Core 04 REQ-04-158 | "24 remote analysts must be" | "24 remote analysts MUST be" |
| Core 04 REQ-04-158 | "Both time origins must remain unchanged throughout the" | "Both time origins MUST remain unchanged throughout the" |
| Core 04 REQ-04-158 | "order. Each item must display its exact" | "order. Each item MUST display its exact" |
| Core 04 REQ-04-158 | "obtained expected bindings must match on both frames." | "obtained expected bindings MUST match on both frames." |
| Core 04 REQ-04-158 | "required content must intersect the clipped inspector" | "required content MUST intersect the clipped inspector" |
| Core 04 REQ-04-158 | "accepted filter state must change even though the" | "accepted filter state MUST change even though the" |
| Core 04 REQ-04-158 | "committed member rows must be rendered." | "committed member rows MUST be rendered." |
| Core 04 REQ-04-158 | "visible committed row must match its expected record" | "visible committed row MUST match its expected record" |
| Core 04 REQ-04-158 | "default committed viewport must be ready before the" | "default committed viewport MUST be ready before the" |
| Core 04 REQ-04-158 | "must retain independent applicability and" | "MUST retain independent applicability and" |
| Core 04 REQ-04-158 | "assurance dispositions, and must not" | "assurance dispositions, and MUST NOT" |
| Core 04 §12.3.5 | "positive execution evidence must still exercise complete certificate" | "positive execution evidence MUST still exercise complete certificate" |
| Core 04 §15 | "harness-owned deployments and must not reset live environments." | "harness-owned deployments and MUST NOT reset live environments." |

### Uses that stay

28 uses, none changed by this unit.

Definitions of the key words, 2:

- Core 00 REQ-00-002: "…**SHOULD / SHOULD NOT** indicates a strong default whose exceptions must remain compatible with the rest of this core."
- Core 00 REQ-00-084: "Lowercase "must", "should" and "may" keep their ordinary meaning."

Subordinate clauses, a table heading and one list of conditions, 10:

- Core 01 §3.3.6.1, 2 uses: "…evidence attach finalization when object bytes or metadata must be verified, preview-handle or download-handle issuance when object bytes or metadata must be verified…"
- Core 01 §3.3.6.2, a table heading: "Condition that must hold"
- Core 01 REQ-01-560: "…workbook-query, membership, user, or history routes because those routes must re-derive authorization at request time."
- Core 02 REQ-02-094: "- it must survive handoff or status review,"
- Core 02 REQ-02-094: "- it must be queryable as a queue, board, or owner workload…"
- Core 02 REQ-02-094: "- it must explain or justify an operational action later,"
- Core 02 REQ-02-094: "- it must link multiple records as one durable unit of work."
- Core 04 REQ-04-113: "No Recovery operation leaves scratch that another operation must find or remove."
- Core 04 REQ-04-074: "A configured filesystem root that must be writable for its declared role but is not writable…"

A person or another outside party, or no actor named, 8. These go with
unit D-6:

- Core 00 §5.2: "For corpus maintenance, every contract-owner matrix row must populate `Requirement ID`, `Profiles`, and `Verified…"
- Core 00 §5.2: "Non-owner sections and appendices must either describe local consequences, realization examples,…"
- Core 01 §3.3.6.1: "…conflicts with an existing membership for the same `(incident_id, user_id)` and must be expressed as a patch instead."
- Core 01 REQ-01-635: "The operator must preserve historical receipts, bundles, and full backups…"
- Core 01 REQ-01-701: "…legacy-native aliases; history without the required provenance must be recreated."
- Core 02 REQ-02-265: "Partial Mention history must be discarded and regenerated from reset state; no…"
- Core 04 REQ-04-163: "The caller must transmit the returned required headers."
- Core 04 §12.3.5: "…DNS identities, trust roots and distinct private keys; renewal must finish before expiry."

Acceptance criteria, 8. Of 675 criterion lines 13 use MUST and 6 use
lowercase "must"; the others state their condition in the indicative.
Rewording these six lines belongs with unit D-7:

- Core 04 AC-122: "…`indicator.normalized_value` when required by type-specific normalization must be present or derivable deterministically; `indicator.hash_algorithm`…"
- Core 04 AC-414: "Safe observations must not be represented as receipts for uncertain writes."
- Core 04 AC-152: "…`display_name` is validated under `display_name_line_v1`, so it must remain non-empty after Unicode NFC normalization and…"
- Core 04 AC-152: "…`display_name` is validated under `display_name_line_v1`, so it must remain non-empty after Unicode NFC normalization and…"
- Core 04 AC-135: "…reconcile row application by `record_id` plus `row_version`, must perform HTTP resynchronization rather than guessed…"
- Core 04 AC-175: "…`display_name` is validated under `display_name_line_v1`, so it must remain non-empty after Unicode NFC normalization and…"
- Core 04 AC-175: "…`display_name` is validated under `display_name_line_v1`, so it must remain non-empty after Unicode NFC normalization and…"
- Core 04 AC-544: "…its soft-deleted tables and retired declarations; its presence must not trigger this generic guard."

Judgement calls among the uses that stay:

- REQ-04-163 "The caller must transmit the returned required headers."
  The text does not say whether the caller is a part of the product.
- REQ-01-701 and REQ-02-265 say history "must be recreated" and "must be
  discarded and regenerated". Neither names who does it.

After D-2b to D-2d the Core holds 28 uses of lowercase "must".

### Adoption record for D-2b to D-2d

Applied on 2026-12-14 to the working tree; the change is not committed.

- 88 rows applied as drafted: 90 uses of lowercase "must" written as the
  key word, and "MUST not" written "MUST NOT" in Core 01 REQ-01-679.
- Changed lines: 1 in Core 00, 21 in Core 01, 2 in Core 02 and 61 in
  Core 04. Core 03 and Core 05 held no lowercase "must".
- Appendix J: a 2026-12-14 "Adopt all three" paragraph in §J.1 that names
  D-2b to D-2d, with the 88 replaced texts listed after it, and the row
  "Key word case" in §J.2. Thirty earlier rows that record a change to
  one of the requirements or sections touched name the new row in their
  "later records" cell.

Exit checks, all met:

- Each of the four files has the same number of lines and differs from
  its earlier text in 97 words only: 90 "must" and 7 "not", each changed
  in case alone.
- No heading, declaration, trailer or Claim line changed, and Appendix F
  is byte for byte the same.
- The 28 uses of lowercase "must" that remain are exactly the ones
  listed under "Uses that stay".
- The Core holds no "MUST not". MUST is written 7,402 times, where it was
  written 7,312 times.
- `make lint-markdown` passes on 143 files: requirements 1632, criteria
  681, findings 0.

## D-3. Slogans and hedges

Drafted on 2026-12-14 in four parts. All four were adopted and applied the
same day; see "Adoption record for D-3". The text below is the draft as
approved.

### What was read

All eight slogan sentences, with the requirements beside them and the
criteria their trailers name, and all 19 hedges in their full sentences.
The nineteenth, in Core 03 §14.9, was found while checking this draft.

Three of the slogans are design principles of Appendix A §3, restated in
the Core as requirements:

| Appendix A §3 "Design principles" | Core |
| --- | --- |
| "Grid first, forms second." | Core 03 REQ-03-001 |
| "Views may be denormalized; source data may not be sloppy." | Core 03 REQ-03-003, in other words |
| "Operational simplicity beats architectural purity." | Core 04 REQ-04-065 |

Appendix A is where the standard puts rationale, so removing the Core
copies loses no principle from the document set.

### D-3a. Slogan words removed in place

Four sentences change and no identifier changes.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 03 REQ-03-002 | "- low-friction row creation," | "- inline row creation," |
| Core 03 REQ-03-265 | "3. low-friction row creation survives incomplete information, but zero-field create is reserved to surfaces whose active `view_schema` explicitly allows it," | "3. row creation accepts incomplete information, but zero-field create is reserved to surfaces whose active `view_schema` explicitly allows it," |
| Core 02 REQ-02-002 | "The domain model MUST preserve low-friction rough capture while enabling" | "The domain model MUST preserve rough capture while enabling" |
| Core 04 REQ-04-039 | "Security choices MUST NOT add friction to the primary capture path. MFA belongs at login and session establishment, not during routine row creation or evidence preview." | "Routine row creation and evidence preview MUST NOT require a second factor. An MFA requirement is enforced at login and session establishment." |

Effect on meaning:

- REQ-03-002, REQ-03-265 and REQ-02-002: none that can be tested.
  "Low-friction" names no measure. What makes row creation quick is
  stated by AC-001, AC-002 and AC-043.
- REQ-04-039: its first sentence goes; it named no test. Its second
  sentence gains a key word and keeps its scope, routine row creation and
  evidence preview.

### D-3b. Slogan requirements removed

Four requirement identifiers retire. Each of the three sub-parts can be
adopted alone.

**D-3b1. Core 03 §1: REQ-03-001 and REQ-03-003 are removed with their
trailers.**

| Removed | What states the rule |
| --- | --- |
| "Cartulary MUST be **grid first and forms second**." | REQ-03-002: "The primary interaction surface MUST be a workbook-like grid with:". REQ-03-265 item 10: "the inspector enriches work but does not replace the grid". REQ-03-292 step 4: "Opening the inspector MUST never be required before ordinary row creation, inline edit, paste, correction, or rough capture." |
| "The implementation MUST preserve the spreadsheet mental model at the view layer while keeping source data relational and auditable underneath." | REQ-03-263: "The implementation MUST preserve the following spreadsheet-like behaviors:". REQ-03-264: "The implementation MUST intentionally differ from a raw spreadsheet in the following ways:". Core 02 REQ-02-001 separates "authoritative source state from denormalized workbook projections". |

REQ-03-002 carries the same trailer as both, so AC-001, AC-002, AC-005
and AC-043 keep a requirement in §1.

One line of `docs/design.md` names the two as owners and changes with
them:

| Today | Proposed |
| --- | --- |
| "Owner: `03_workbook_interaction_collaboration_and_workflows.md` §1, REQ-03-001 through REQ-03-003; `domain.md` §3." | "Owner: `03_workbook_interaction_collaboration_and_workflows.md` REQ-03-002, REQ-03-263 and REQ-03-264; `02_domain_model_schema_and_history.md` REQ-02-001; `domain.md` §3." |

That line is labelled "Core restatement" and restates the sentence of
REQ-03-003. After the unit it summarizes the four requirements it names;
its label and wording are the design document's own and are not changed.

**D-3b2. Core 03 §17: REQ-03-261 is removed with its trailer, and the
lead-in of REQ-03-262 changes.**

| Where | Today | Proposed |
| --- | --- | --- |
| REQ-03-261 | "The workbook MUST surface authorship with low friction." | Removed |
| REQ-03-262, first line | "At minimum:" | "The workbook surfaces authorship as follows:" |

REQ-03-262 states the three rules and is verified by AC-007, as
REQ-03-261 is. Its lead-in "At minimum:" continues the removed sentence,
so it is reworded with it.

**D-3b3. Core 04 §11: REQ-04-065 is removed with its trailer.** The
section keeps its heading and number. Its text becomes two paragraphs:

> Core 01 REQ-01-001 to REQ-01-003 state the base deployment topology,
> and REQ-04-054 states the recommended disconnected deployment.
>
> Rationale: The smallest useful deployment is intentionally not the
> absolute minimum number of containers. It is the minimum that keeps
> binary evidence handling sane and portable while preserving
> collaboration, authentication, and auditable source-of-truth behavior.

The second paragraph is the section's present paragraph with the word
"Rationale:" before it. Under REQ-00-084 that mark makes it non-binding;
today it binds by default. It would be the first paragraph the Core marks
this way. The other form moves the paragraph to Appendix A §3.

Effect on meaning of D-3b: four statements stop binding. None named a
test. The lint removes four rows from Appendix F and the four identifiers
from the rows of AC-001, AC-002, AC-005, AC-007, AC-043 and AC-164 to
AC-169; each of those criteria keeps other requirements. The requirement
count falls from 1,636 to 1,632.

### D-3c. Hedge words dropped

Seven sentences lose one word and nothing else.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 03 REQ-03-089 | "in an appropriate secondary detail surface" | "in a secondary detail surface" |
| Core 03 REQ-03-036 | "the patch MUST apply normally." | "the patch MUST apply." |
| Core 03 REQ-03-083 | "- non-conflicting cells MUST commit normally," | "- non-conflicting cells MUST commit," |
| Core 01 REQ-01-305 | "so a corrected source may be retried normally." | "so a corrected source may be retried." |
| Core 04 AC-375 | "succeeds normally against current live state" | "succeeds against current live state" |
| Core 04 AC-165 | "the imported incident opens normally after projection rebuild" | "the imported incident opens after projection rebuild" |
| Core 04 AC-399 | "opens at least one incident normally," | "opens at least one incident," |

Effect on meaning: none. In each sentence the word names no state that
the sentence without it leaves out.

### D-3d. Hedges replaced by the condition they hide

Eight sentences change. In each, another statement of the Core already
gives the condition.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-690 | "including an explicit no-production-consumer disposition where appropriate." | "including an explicit no-production-consumer disposition when the family has no production consumer." |
| Core 03 REQ-03-320 | "A mode is offered only when the row's current pair values make it meaningful." | "A mode is offered only when the row's current pair values meet its Requires cell in the table below." |
| Core 03 §2.3A, `complete_mutating_action` step 1 | "preserve selected row, grid scroll, and focus where possible." | "preserve selected row, grid scroll, and focus as REQ-03-283 requires." |
| Core 03 §14.9 | "Where possible, preserve the semantic anchor and owned scrolling." | "Preserve the semantic anchor and owned scrolling while the anchor survives." |
| Core 04 REQ-04-126 | "terminate pending administrative requests where possible, and navigate to `/`." | "abort pending administrative requests, discard the response of any that still completes, and navigate to `/`." |
| Core 04 AC-441 | "rejects or cancels pending administrative requests where possible," | "aborts pending administrative requests and discards the response of any that still completes," |
| Core 04 AC-337 | "it does not auto-issue a session and the user must log in normally afterward;" | "it does not auto-issue a session, and the user obtains a session only by a later login;" |
| Core 04 AC-131 | "without any inbound frame or timely `pong`." | "without any inbound frame." |

Where each condition comes from:

- REQ-01-690: the disposition's own name says when it applies.
- REQ-03-320: the table that follows the sentence has a "Requires" column
  with one condition for each mode.
- §2.3A step 1: REQ-03-283 says the client "MUST preserve the selected
  `record_id`, restore the owned grid scroll position, and restore focus
  to a deterministic same-surface continuity target", and gives the
  fallback when the original editor is gone. It names "other row-local
  inspector actions" in its scope.
- §14.9: the sentences after it give the fallback for "A removed anchor",
  so the anchor surviving is the condition. The sentence stays an
  instruction without a subject, which unit D-6 lists.
- REQ-04-126 and AC-441: a request the server has already answered cannot
  be aborted. The requirement's next sentence forbids a "previously loaded
  response, or hidden client state" from preserving access, so the
  response is discarded. This part adds words the Core does not hold
  today. I read one administrative controller of the client: it aborts
  its pending read and ignores a result that arrives after the abort. I
  did not read the others.
- AC-337: the sentence also loses the lowercase "must" that bound a
  person, which unit D-6 lists.
- AC-131: REQ-01-276 says "The server MUST consider the connection dead
  after 45 seconds without any inbound frame." A `pong` is an inbound
  frame, and no requirement gives the server a second deadline for it.

### Hedges not drafted

- **REQ-03-243, "MUST be inline-editable where appropriate".** Two
  readings. Under the first, the named fields are editable where
  REQ-03-298 offers grid editing, "for fields whose discovery entry
  declares `grid_editable=true`"; the sentence then repeats REQ-03-298.
  Under the second, the named fields must be declared editable on Hosts,
  Identities and Evidence, and "where appropriate" hides which of them.
  The owner rules.
- **AC-296, "the appropriate `reason_code`".** REQ-04-077 lists the
  codes. No requirement says which root failure takes which. The
  validator today answers a path that is not absolute with
  `path_not_absolute`; a NUL, a leading `~`, a `$` and a `.` or `..`
  segment with `path_forbidden_segment`; and an overlap with
  `path_overlap`. I did not read where `path_not_writable` is raised.
  Writing that mapping into the Core states a rule from code, so it is
  the owner's call.
- **REQ-03-275 "Where practical" and REQ-03-099 "When the platform
  permits".** Each stands with a SHOULD and is listed in unit D-4.

### Found while reading for D-3

- AC-001 tests row creation "with no modal and no required form". No
  requirement states that for row creation. The nearest are REQ-03-292
  step 4, on the inspector, and Appendix A §3.
- REQ-04-039 is verified by "profile gate" only. No criterion tests that
  row creation or evidence preview asks for no second factor.
- REQ-04-065 names AC-164 to AC-169 in its trailer. They are the incident
  export and import criteria, and none tests the shape of a deployment.
- REQ-02-002, after D-3a, is still a summary of Core 02 with no criterion
  of its own.
- The field list of REQ-03-243 begins "such as", which the fifth finding
  covers.

### Exit checks for D-3

- Each "today" text exists exactly once in the requirement, criterion or
  section named, and no "proposed" text is present already.
- After D-3a: "low-friction" and "add friction" appear in no Core file.
- After D-3b: no maintained document outside Appendix J and the handoff
  files names REQ-03-001, REQ-03-003, REQ-03-261 or REQ-04-065, and the
  lint reports 1,632 requirements and 0 findings.
- After D-3c and D-3d: "normally" remains in no Core sentence, and
  "where possible" and "where appropriate" remain only in REQ-03-243.
- Every other identifier, heading, trailer and Claim line is unchanged.

## D-4. SHOULD and RECOMMENDED

Drafted on 2026-12-14 in four parts. All four were adopted and applied the
same day; see "Adoption record for D-4". The text below is the draft as
approved. Under rule 4 each row was a ruling for the owner; the "Proposed"
column was my recommendation.

### What was read

All 17 sentences with the text around them, the criteria their trailers
name, and for each sentence about behavior the source that implements it.
Sixteen use SHOULD and one uses RECOMMENDED, which Core 00 REQ-00-001 does
not define.

Six of the 17 stand outside any numbered requirement: Core 01 §2.1A
(two), Core 02 §4.4 and §4.5, and Core 03 §3.3.1 and §3.3.2. The first
inventory classed REQ-01-383 and REQ-03-082 as modeling guidance. Reading
them moved both, and the tables below replace that inventory.

### D-4a. SHOULD becomes MUST

Seven sentences. In each, the implementation already does what the
sentence asks, without exception.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-464 | "The actual header SHOULD include both an ASCII-safe `filename=` parameter and a Unicode-preserving `filename*=` parameter." | "The actual header MUST include both an ASCII-safe `filename=` parameter and a Unicode-preserving `filename*=` parameter." |
| Core 04 REQ-04-028 | "the error details SHOULD identify `required_capability='deployment_admin'` when the route family is denied for that reason." | "the error details MUST identify `required_capability='deployment_admin'` when the route family is denied for that reason." |
| Core 03 REQ-03-099 | "When the platform permits, the client SHOULD warn before unload while the local pending queue is non-empty or unresolved same-field local drafts exist." | "The client MUST request the browser's unload warning while the local pending queue is non-empty or unresolved same-field local drafts exist. Whether the warning appears is the browser's decision." |
| Core 03 §3.3.1 | "When same-cell presence is available before the conflict occurs, the UI SHOULD show a hint equivalent to another analyst actively editing the field." | "When same-cell presence is available before the conflict occurs, the UI MUST show a hint that another analyst is editing the field." |
| Core 03 §3.3.2 | "The resolver SHOULD open with a message equivalent to: `This field changed before your edit was saved. Review the saved value and your unsaved value.`" | "The resolver MUST open with a message that says the field changed before the analyst's edit was saved, for example: `This field changed before your edit was saved. Review the saved value and your unsaved value.` The wording is not prescribed." |
| Core 03 REQ-03-082 | "Conflict analytics SHOULD be limited to field identifier, timing, actors, and chosen outcome." | "Conflict analytics MUST be limited to field identifier, timing, actors, and chosen outcome." |
| Core 03 REQ-03-234 | "Transient expand and collapse state SHOULD remain client-local and MUST NOT be broadcast as collaborative state." | "Transient expand and collapse state MUST remain client-local and MUST NOT be broadcast as collaborative state." |

What each rests on:

- REQ-01-464: AC-256 already tests it as a rule, "each disposition header
  includes both `filename=` and `filename*=` parameters", and the Evidence
  module writes both.
- REQ-04-028: the one place that denies a deployment-admin route for this
  reason always sets the member. No criterion names
  `required_capability`, the typed API contract does not declare it, and
  the browser client does not read it.
- REQ-03-099: the workbook client asks for the warning exactly while the
  pending queue is non-empty or an unresolved conflict exists. A browser
  decides whether to show it, which is what "When the platform permits"
  stood for. No criterion tests it.
- §3.3.1: the grid surfaces hand other sessions' editing presence for a
  cell to the cell editor. I did not read the component that draws it. No
  criterion tests the hint.
- §3.3.2: the resolver opens with "The saved value changed before your
  edit reached the server. Nothing will be chosen automatically." That
  states the fact the proposed sentence requires. The example keeps the
  Core's wording and, under REQ-00-084, does not bind. No criterion tests
  the message.
- REQ-03-082: the implementation records no conflict analytics, so the
  limit binds nothing that exists today.
- REQ-03-234: Core 01 REQ-01-253 already calls "expand or collapse state
  for grouped rows" client-local UI state and forbids broadcasting it,
  and no route stores it.

Effect on meaning: each sentence moves from a strong default to a rule.
An implementation that used an exception stops conforming; the present
one uses none.

### D-4b. SHOULD or RECOMMENDED becomes MAY or a plain statement

Four sentences. None asks for behavior that another party can observe.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-383 | "Template bundles SHOULD reuse the same integrity-verification and activation machinery as reference packs when that machinery is available." | "Template bundles MAY reuse the integrity-verification and activation machinery of reference packs." |
| Core 01 REQ-01-574 | "is the RECOMMENDED realization." | "is one conformant realization." |
| Core 02 §4.4 | "A field SHOULD remain flexible when it is low-frequency, framework-specific, integration-specific, presentation-only, or better modeled as a typed link or child record." | "Rationale: A field stays flexible when it is low-frequency, framework-specific, integration-specific, presentation-only, or better modeled as a typed link or child record." |
| Core 02 §4.5 | "The following SHOULD remain flexible or separately modeled unless a later profile standardizes them:" | "The following are not first-class fields of the base profile. They remain flexible or separately modeled unless a profile standardizes them:" |

What each rests on:

- REQ-01-383: which machinery a bundle reuses is a matter no client,
  operator or artifact observes, so REQ-00-082 leaves it to the
  implementation. The requirement's other sentence keeps its MUST.
- REQ-01-574: RECOMMENDED is not a key word of the Core. The next
  sentence already says when "Another mechanism is conformant".
- §4.4: the sentence explains where the promotion rule of REQ-02-012
  stops. It guides whoever extends the model and binds no implementation,
  so it is marked as rationale.
- §4.5: none of the nine field names the list gives, such as `asn` or
  `pin`, appears anywhere else in Core 00 to Core 05.

Effect on meaning: REQ-01-383 and REQ-01-574 stop recommending. §4.4
stops binding. §4.5 becomes a statement of fact about the base profile.

### D-4c. SHOULD replaced by a definite rule

Two sentences.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-556 | "Across one complete live cursor chain, the server SHOULD avoid duplicate rows where the route's deterministic ordering and continuation position make that possible." | "Across one complete live cursor chain, a row appears twice only when an intervening committed change moved it after the continuation position, as REQ-01-555 allows." |
| Core 03 REQ-03-275 | "Where practical, that restart SHOULD preserve the same workbook surface, focus target, and viewport anchor rather than forcing full-page navigation." | "That restart MUST stay on the same workbook surface and MUST NOT force full-page navigation. It MUST keep the focus target and viewport anchor when the restarted window still holds the anchored row." |

- REQ-01-556 adds no rule. REQ-01-555 requires "a deterministic
  continuation position derived from the declared route ordering", and
  its table admits a row on continuation only when it "falls after" that
  position. Core 03 §14.9 already tells the client to reconcile the
  overlap this permits.
- REQ-03-275 adds words the Core does not hold today. "Where practical"
  stood for the case in which the anchored row is not in the restarted
  window. I did not read the client's restart path, so I do not know that
  it keeps focus and anchor in the other case. The requirement is
  verified by "profile gate" only.

### D-4d. SHOULD kept

Three sentences stay SHOULD. Each binds a practice outside the product,
which is the use REQ-00-002 defines the word for. One of them is two
sentences today and becomes one.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 §2.1A | "New migration files SHOULD use behavior- or owner-shaped names instead of historical phase-shaped names. A future phase may add migrations, but production schema names and migration filenames SHOULD describe the durable owner behavior rather than an implementation phase label." | "Migration filenames and production schema names SHOULD describe the durable owner behavior rather than an implementation phase. The migration-history evidence reports a phase-shaped filename above the immutable-through version as the warning `future_phase_shaped_filename` (Table 2.1A-B)." |
| Core 01 REQ-01-596 | "Deployment tooling SHOULD invoke `operator backup prune` after each successful `operator backup create`." | Unchanged |
| Core 04 REQ-04-108 | "Backup credentials SHOULD be scoped so that the application's object-storage credentials can neither read nor change backup storage." | Unchanged |

- §2.1A: the two sentences say one thing, and the first speaks of
  "historical" names. Table 2.1A-B already gives the exception its
  consequence, a warning and not a failure, which matches SHOULD.
- REQ-01-596: the packaged deployment runs `backup create` and
  `restore-verify` on timers and never runs `backup prune`. The
  repository's own tooling therefore takes the exception. Whether the
  sentence becomes MUST, with the packaged timer changed to match, is the
  owner's call and is not drafted.
- REQ-04-108: the product checks what it can see. The sentences before it
  require the two bindings to differ in reference, in endpoint and bucket,
  and in access key. What a credential may reach is the operator's policy.

### After D-4

Three SHOULD remain outside the definitions, down from 16, and no
RECOMMENDED. D-4a and D-4c also settle the two hedges that unit D-3 left
to this unit, "When the platform permits" and "Where practical".

### Exit checks for D-4

- Each "today" text exists exactly once in the requirement or section
  named, and no "proposed" text is present already.
- After all four parts: SHOULD appears in REQ-00-001, REQ-00-002, Core 01
  §2.1A, REQ-01-596 and REQ-04-108 only, and RECOMMENDED nowhere.
- Every identifier, heading, trailer and Claim line is unchanged.

## D-5. Rules outside any numbered requirement

300 passages in 95 sections hold a key word and stand outside every
numbered requirement and criterion: 219 paragraphs, 49 table rows and 32
list items. By document: Core 01 132, Core 03 82, Core 02 41, Core 04 34,
Core 00 10, Core 05 1.

Under D-1 they bind. They have no profile and no verifying criterion, so
Appendix F traces none of them and no criterion can cite them.

The largest groups:

| Section | Passages | Numbered requirements in the section |
| --- | --- | --- |
| Core 01 §3.3.6.1 Canonical public error-code registry | 29 | Some |
| Core 01 §3.3.9.1 Job resource contract | 20 | None |
| Core 03 §2.3A Inspector workflow interaction semantics | 19 | Some |
| Core 01 §2.1A Schema ownership and migration history policy | 9 | Some |
| Core 03 §11.1 Clipboard paste | 9 | Some |
| Core 03 §13.5 Workbook Find in loaded rows | 8 | None |
| Core 02 §6.3 Required binding behavior by context | 7 | None |
| Core 03 §8.1 Two-step upload | 7 | Some |
| Core 04 §9.2 Import Extension Profile criteria | 7 | None |
| Core 03 §13.4 Timeline contiguous cell selection | 6 | None |

Giving a passage an identifier needs its profiles and its verifying
criteria (rule 5), so this unit is large and goes section by section.
Earlier plans met the same gap in Core 04 §14 to §16 and Core 01
§3.3.9.3.

## D-6. Instructions

Drafted on 2026-12-14 in three parts and adopted the same day at the
maintainer's "Adopt all three"; see "Adoption record for D-6". The text
below is the draft as approved, so "today" means the text before the
adoption.

### What was read

A sentence is an instruction when it is in the imperative mood: it has no
subject and no key word, as in "Apply all actions atomically." Two word
lists of 300 verbs found the candidates, and each was read. A sentence
whose first word is the name of a command is not an instruction, as in
"Apply remaps both actor fields"; about three candidates in four were of
that kind.

Outside the acceptance criteria the Core holds 93 instructions:

| Kind | Count | Where |
| --- | --- | --- |
| Step of a named algorithm or an ordered list | 41 | Core 03 §2.3A 20, REQ-03-293 6, REQ-03-307 5, REQ-03-321 3; Core 01 REQ-01-682 4; Core 04 REQ-04-158 3 |
| Step of a measured workload | 17 | Core 04 REQ-04-158 16, REQ-04-166 1 |
| Instruction in the text of a requirement or section | 35 | Core 01 REQ-01-675 10, REQ-01-676 4, REQ-01-688 2, REQ-01-312 1, REQ-01-648 1, REQ-01-696 1; Core 03 §13.3.1 3, REQ-03-312 2, REQ-03-295 1, REQ-03-313 1, §13.4.1 1, §13.5 1, §14.9 1; Core 04 REQ-04-163 2, §14 2, REQ-04-153 1, §15 1 |

The count is a floor. A verb outside the two lists is missed; a third
pass over rare opening words found five more, and they are in the 93.

Ninety of the 93 name what the product does. The route, operation,
algorithm or workload that the sentence stands under is the performer.
In REQ-01-675, "GET requires `kind`" is followed by "Apply §3.3.7
(default 100, maximum 500), renew authorization on each page". Three do
not:

- "Add bounded incoming/outgoing lookup indexes without rewriting data."
  (Core 01 REQ-01-675) instructs the implementer to make a change.
- "Do not implement a replacement wire-auth protocol." (Core 04
  REQ-04-153) addresses the implementer.
- "Provision an explicitly new target; keep the prior executable and its
  data together for historical access." (Core 04 §15) addresses the
  person who operates a deployment.

Nine sentences bind a person, or name no one, with a duty word:

| Where | Sentence | Bound |
| --- | --- | --- |
| Core 01 REQ-01-679 | "the operator MUST supply `--acknowledge-stale-backup <same-backup-id>`" | Operator; the command enforces it |
| Core 01 REQ-01-288 | "authors MUST NOT repeat the override on ordinary writable fields or use `false` as a redundant declaration" | Authors of a view schema; generation enforces it |
| Core 01 §3.3.5 | "CSV callers MUST specify `csv`." | A client of the paste route |
| Core 01 REQ-01-635 | "The operator must preserve historical receipts, bundles, and full backups with their matching historical application before an explicit development reset." | Operator; nothing enforces it |
| Core 04 REQ-04-163 | "After restart the operator MUST check successful-backup age and execute due restore verification" | Operator; nothing enforces it |
| Core 04 §12.3.5 | "Operators provision the issuing CA, DNS identities, trust roots and distinct private keys; renewal must finish before expiry." | Operator; nothing enforces it |
| Core 04 REQ-04-163 | "The caller must transmit the returned required headers." | Not said |
| Core 01 REQ-01-701 | "history without the required provenance must be recreated" | Not said |
| Core 02 REQ-02-265 | "Partial Mention history must be discarded and regenerated from reset state" | Not said |

"Deployment tooling MUST invoke `operator backup create`" in Core 01
REQ-01-596 is not in the table: the packaged deployment is part of the
product. "The operator may provision a new empty target" in Core 04
REQ-04-164 grants a permission and binds no one.

### D-6a. Rules stated as an instruction to a person

Five sentences, each reworded so that the product is the subject. Each
rule is one the product already enforces.

- **Core 01 REQ-01-679.** Today: "the operator MUST supply
  `--acknowledge-stale-backup <same-backup-id>`." Proposed: "the command
  MUST require `--acknowledge-stale-backup <same-backup-id>`." The
  requirement's subject is `operator restore bundle`, and its next
  sentence gives the rejection for omission or mismatch.
- **Core 01 REQ-01-288.** Removed: the clause "authors MUST NOT repeat
  the override on ordinary writable fields or use `false` as a redundant
  declaration", with the semicolon before it becoming a full stop. The
  sentence before it already says that the member "MUST have the exact
  value `true`" and that "the field MUST have `writable=false`".
- **Core 01 §3.3.5.** Today: "CSV callers MUST specify `csv`." Proposed:
  "CSV content is read as CSV only when the request specifies `csv`." The
  sentence before it says omission and `auto` use the TSV default.
- **Core 01 REQ-01-675.** Today: "Add bounded incoming/outgoing lookup
  indexes without rewriting data." Proposed: "Incoming and outgoing
  association lookups MUST be bounded and index-backed." The requirement
  already says existing links "MUST remain valid without backfill or
  rewriting", so the last three words repeat it.
- **Core 04 REQ-04-153.** Today: "Do not implement a replacement
  wire-auth protocol." Proposed: "The implementation MUST NOT provide a
  replacement wire-auth protocol." "The implementation MUST" is the
  Core's usual form; it is written 37 times.

Effect on meaning: none. Checked against the source:

- The contract generator rejects `create_writable` with any value but
  `true`, and rejects it on a writable or read-only field.
- The Links migration creates one incoming and one outgoing paging index
  on `record_links`.

Not checked: that `operator restore bundle` rejects a stale backup with
the code REQ-01-679 names. The sentence after the reworded one states
it, and that sentence does not change.

### D-6b. How an instruction is read, stated once

REQ-00-084 says how a declarative sentence is read and is silent on an
instruction. One sentence is added to it, after "A declarative sentence
states what a conformant implementation does or what a term means.":

> An instruction, a sentence in the imperative mood, binds the performer
> that its context names: the route, operation, algorithm, measured
> workload or acceptance criterion under which it stands.

Effect on meaning: none intended. The 90 instructions that name what the
product does read as they do now, and their force is stated. No
requirement identifier is added.

The form not drafted rewords each instruction as a sentence with a
subject and a key word: "Apply all actions atomically." becomes "The POST
MUST apply all actions atomically." It suits the 35 instructions that
stand in running text and does not suit the 58 steps, where the
algorithm's lead-in names the performer once. Each of the 35 needs its
performer named from the requirement around it, which is where a
rewording can go wrong.

### D-6c. Duties of the person who operates a deployment

Q-D4 was answered by this part's adoption. Drafted in the form
recommended there: the duty
stays in the Core, names the operator as its subject and uses the key
word.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-635 | "The operator must preserve historical receipts" | "The operator MUST preserve historical receipts" |
| Core 04 §12.3.5 | "Operators provision the issuing CA, DNS identities, trust roots and distinct private keys; renewal must finish before expiry." | "Operators MUST provision the issuing CA, DNS identities, trust roots and distinct private keys, and MUST finish renewal before expiry." |
| Core 04 §15 | "Provision an explicitly new target; keep the prior executable and its data together for historical access." | "The operator MUST provision an explicitly new target and MUST keep the prior executable and its data together for historical access." |

One sentence is added to REQ-00-084, after the sentence of D-6b, or
after the sentence on a declarative sentence if D-6b is not adopted:

> A statement that binds a person who operates a deployment states a
> condition of a conformant deployment; the product does not enforce it.

The sentence of REQ-04-163 on the check after a restart already has this
form and does not change.

Effect on meaning: the three duties are the same duties. The added
sentence says what they are conditions of, which the Core does not say
today.

One thing the draft leaves as it finds it: Core 04 REQ-04-164 says "The
operator may provision a new empty target", and §15 instructs the same
act. The two differ in kind, and the draft keeps both.

### Left as they are

- The 41 steps and the 17 workload steps, read under D-6b.
- 32 instructions in running text, read under D-6b: the 35 less the
  three that D-6a and D-6c reword.
- Instructions in acceptance criteria, about 20 on the first verb list,
  such as "Open Commands from dirty, invalid and retained authoring."
  They are steps of a scenario and go with D-7.

### Found and not drafted

- **Who "the caller" is in Core 04 REQ-04-163.** "The caller must
  transmit the returned required headers." follows the rule for a direct
  presigned PUT. The text does not say whether the caller is a part of
  the product or a client of it.
- **Two duties with no one named.** Core 01 REQ-01-701 and Core 02
  REQ-02-265 say history "must be recreated" and "must be discarded and
  regenerated". Each follows a sentence that says what the product does
  not admit, so the duty may fall on whoever resets the data.
- **A condition written as a duty.** The record-history route table in
  Core 01 §3.3.4.2 says "Caller MUST be able to see the addressed
  record; otherwise" and then gives the response.
- **"Bounded" in the reworded REQ-01-675 sentence** has no stated bound.
  It belongs to the review's fifth finding.

### Adoption record for D-6

Applied on 2026-12-14 to the working tree; the change is not committed.

- D-6a: five rules reworded in Core 01 REQ-01-679, REQ-01-288, §3.3.5
  and REQ-01-675 and in Core 04 REQ-04-153.
- D-6b and D-6c: two sentences added to Core 00 REQ-00-084, in the order
  drafted. The rest of that paragraph was rewrapped; its words are the
  same.
- D-6c: three duties reworded in Core 01 REQ-01-635, Core 04 §12.3.5 and
  Core 04 §15.
- Appendix J: a 2026-12-14 "Adopt all three" paragraph in §J.1 that names
  D-6a to D-6c, with the eight replaced texts listed after it, and the
  row "Instructions and operator duties" in §J.2. The rows "What binds
  in the Core" and "Key word case" name the new row in their "later
  records" cell.

Exit checks, all met:

- Compared word for word with its earlier text, Core 00 has one
  insertion, Core 01 seven changes and Core 04 six, all of them the
  approved wordings. Core 02, Core 03 and Core 05 were not touched.
- No heading, declaration, trailer or Claim line changed, and Appendix F
  is byte for byte the same.
- No Core file and no other maintained document holds a replaced
  wording.
- Lowercase "must" is written 26 times, where it was written 28 times:
  the uses in REQ-01-635 and §12.3.5 that "Uses that stay" lists under
  D-2 are now key words. MUST is written 7,407 times.
- `make lint-markdown` passes on 143 files: requirements 1632, criteria
  681, findings 0.

Left open:

- Not checked: that `operator restore bundle` rejects a stale backup
  with the code REQ-01-679 names.
- Core 04 REQ-04-164 says the operator "may provision a new empty
  target" and §15 now says the operator MUST provision one.
- The three sentences under "Found and not drafted" that name no one or
  do not say who the caller is.

## D-7. Criteria that list topics

Drafted on 2026-12-14 in two parts, with an inventory. Parts D-7a and
D-7b were adopted the same day at the maintainer's "Adopt both"; see
"Adoption record for D-7a and D-7b". The text below is the draft as
approved, so "today" means the text before the adoption. D-7c is not
drafted.

### What was read

Core 04 §9 says "Each criterion below is a pass/fail requirement." The
standard says "Good acceptance criteria are binary." A criterion fails
that test where an item names a topic and not what has to be true of it:
AC-570's "cancellation" and "exact list-search normalization and bounds".

Core 04 holds 675 acceptance criteria. Three searches found the
candidates, and each candidate was read in full:

- the 58 criteria whose first sentence turns on "proves", "covers",
  "verifies", "exercises" or a like verb;
- every such verb anywhere in a criterion when a list with no verb
  follows it, 30 places in 25 criteria;
- the 41 criteria with a part that holds no verb.

Three forms came out of the reading, and only the first is a defect:

| Form | Example | Criteria |
| --- | --- | --- |
| Topic list: names properties without their required value | AC-510 "optional locking, delete tuple, version advance" | 12 |
| Case list: names the inputs the evidence covers, with the outcome stated beside it or by its owner | AC-543 "missing, invalid, and valid cookie CSRF" | Left as they are |
| Scenario: a step, then what is true after it | AC-574 "Open Commands from dirty, invalid and retained authoring." | The 26 of §9.15, left as they are |

The count of 12 is a floor. A topic list that follows a verb outside the
searches is missed.

Corrections to the inventory this unit replaces. It named nine criteria.
Read in full, AC-541, AC-565 and AC-666 are statements, and AC-543 is a
case list whose outcomes its tables hold. Seven criteria it did not name
are topic lists: AC-535, AC-593, AC-414, AC-428, AC-542, AC-568 and
AC-562.

### D-7a. Lowercase "must" in criteria

Eight uses in six criteria, the eight that D-2 left for this unit. Each
stands in a main clause and binds the product or data it accepts, so
each is written as the key word, as D-2 did elsewhere. Thirteen
criterion lines already use MUST.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 04 AC-122 | "when required by type-specific normalization must be present or derivable deterministically" | "when required by type-specific normalization MUST be present or derivable deterministically" |
| Core 04 AC-414 | "Safe observations must not be represented" | "Safe observations MUST NOT be represented" |
| Core 04 AC-152 and AC-175, 2 places | "so it must remain non-empty after Unicode NFC normalization" | "so it MUST remain non-empty after Unicode NFC normalization" |
| Core 04 AC-152 | "non-empty `layout_json` must satisfy the closed layout grammar" | "non-empty `layout_json` MUST satisfy the closed layout grammar" |
| Core 04 AC-135 | "must perform HTTP resynchronization" | "MUST perform HTTP resynchronization" |
| Core 04 AC-175 | "so it must be a non-null JSON string" | "so it MUST be a non-null JSON string" |
| Core 04 AC-544 | "its presence must not trigger this generic guard" | "its presence MUST NOT trigger this generic guard" |

Effect on meaning: none; under REQ-00-084 a key word adds no force.
After it the Core holds 18 uses of lowercase "must".

The form not drafted writes each as a plain statement, as most criteria
are written. Seven of the eight allow it. AC-135 does not without a
rewrite: its "must perform" stands in a list that "clients can" governs,
so dropping the word would turn a duty into an ability.

### D-7b. AC-570 written as statements

AC-570 is the criterion the review cited. It verifies Core 01
REQ-01-676, Core 03 REQ-03-310 and Core 04 REQ-04-162, and every
statement below is taken from one of the three.

Today:

> Entity discovery proves all declared name, alias and identifier
> sources beyond the first unsearched page; exact list-search
> normalization and bounds; exclusion of concealed, deleted, merged and
> provenance-only sources; actor/incident/type/search/limit cursor
> isolation; per-page admission after authority replacement; bounded
> batches and browser retention; cancellation; no
> mutation/revision/collaboration side effects or raw-search telemetry.
> Combobox evidence covers IME, manual selection, stale/late results,
> Previous, Next, Retry, Restart and Escape without implicit resolution.

Proposed:

> Entity discovery evidence proves that a search finds a candidate
> through every declared name, alias and identifier source, including a
> candidate beyond the first page of an unsearched read; that search
> applies the `list_search_v1` normalization and bounds of Core 01
> REQ-01-581 to REQ-01-583; that concealed, deleted, merged and
> provenance-only sources are excluded; that a cursor replayed under
> another actor, incident, entity type, canonical search or effective
> limit is rejected; that every request, including a continuation, is
> authorized again, so a page requested after the actor's authority is
> replaced is admitted or refused under the new authority; that the
> server reads its sources in bounded keyset batches and stops at limit
> + 1 matches or exhaustion; that the browser retains one accepted page
> of at most 100 candidates and at most ten previous cursor checkpoints;
> that cancelling a request ends its read; and that the read emits no
> record mutation, revision or collaboration event and adds no raw
> search value to telemetry. Combobox evidence proves that IME
> composition defers dispatch; that selection is manual and never
> submits; that a stale or late result is not applied and never
> authorizes resolution; that Previous refetches a retained checkpoint,
> Next follows the accepted continuation, Retry repeats the captured
> failed read and Restart begins a cursor-free chain; and that Escape
> dismisses the chooser before outer inspector handling.

Where each statement comes from:

| Topic today | Statement | Source |
| --- | --- | --- |
| "all declared name, alias and identifier sources beyond the first unsearched page" | A search finds a candidate through every declared source. | REQ-01-676: "Search unions display name, active aliases and active preserved identifiers" |
| "exact list-search normalization and bounds" | Search applies the normalization and bounds of REQ-01-581 to REQ-01-583. | REQ-01-676: "It uses `list_search_v1`, including REQ-01-581–583 normalization" |
| "exclusion of concealed, deleted, merged and provenance-only sources" | Those sources are excluded. | The same words, as a clause |
| "actor/incident/type/search/limit cursor isolation" | A cursor replayed under another of the five is rejected. | REQ-01-676: "Cursors bind actor, incident, entity type, canonical search, effective limit and ordering." |
| "per-page admission after authority replacement" | Every request is authorized again. | REQ-04-162: "Each request, including continuation, MUST reauthorize" |
| "bounded batches and browser retention" | Bounded keyset batches that stop at limit + 1; one page of at most 100 and ten checkpoints. | REQ-01-676: "stop at limit + 1 matches or exhaustion"; REQ-03-310: "at most ten previous cursor checkpoints" |
| "cancellation" | Cancelling a request ends its read. | REQ-01-676: "Respect cancellation" |
| "no mutation/revision/collaboration side effects or raw-search telemetry" | The read emits none and adds no raw search value to telemetry. | REQ-01-676: "add no raw search values to telemetry" |
| "IME, manual selection, stale/late results, Previous, Next, Retry, Restart and Escape without implicit resolution" | Five statements, one for each control or case. | REQ-03-310: "IME composition defers dispatch", "Selection never submits", "stale observations never authorize resolution", "Retry repeats the captured failed read", "dismisses with Escape before outer inspector handling" |

Effect on meaning: no rule is added; each statement is one the three
requirements already make. The criterion itself now says what its
evidence has to show, so evidence that passed on a looser reading of a
topic could fail it. Two readings are mine and could be wrong:

- "bounds" is read as the bounds of list search in REQ-01-581 to
  REQ-01-583, and not as the page limits of 100 and 500.
- "cancellation" is read as the server ending a cancelled read. The
  browser also aborts an old read when the search is edited
  (REQ-03-310); the draft does not state that.

The criterion grows from 582 characters to 1,457, and it repeats
words of its requirements. That is the cost of a binary criterion, and
it runs against the second finding's rule of stating a fact once; Q-D5
asks which rule wins here.

### D-7c. The other topic lists

Drafted on 2026-12-14 for eight criteria, in the form the maintainer
approved for AC-570 (Q-D5, form A), and adopted the same day at the
maintainer's "Adopt all eight"; see "Adoption record for D-7c". The text
below is the draft as approved, so "today" means the text before the
adoption. Three criteria are not drafted, because no owner sentence was
found for their items; see "Not drafted".

Each draft replaces one sentence or clause, the one that lists topics,
and leaves the rest of its criterion as it is. Each statement is taken
from a sentence of a named owner, and the script that wrote this section
found every such sentence in its document before writing. No rule is
added. Together the eight criteria grow by 3,536 characters.

A correction first. The draft of D-7a and D-7b counted the opening
sentence of AC-596 as a defect. It is the step of a scenario: the three
sentences after it say what is true once the review is done. AC-596
stays as it is.

#### AC-548

Verifies REQ-01-662, REQ-04-160. Grows from 493 characters to 758.

Today:

> proves exact source order, duplicate and nil/empty behavior, identical
> caller transaction, no read after failure, and byte-equivalent
> application facts, projection inputs, and rows.

Proposed:

> proves that the reader loads mention, link and evidence facts in that
> order, returns each source's result with its order and duplicates
> unchanged and with nil kept distinct from empty, reads on the caller's
> transaction without beginning, committing, rolling back, replacing or
> detaching it, and after a failed read returns that error unchanged and
> performs no later read; and proves byte-equivalent application facts,
> projection inputs, and rows.

Source sentences checked: 4 of Core 01.

Readings and effects:

- "duplicate behavior" is read as: the reader returns the duplicates its
  source returns.
- The last item keeps its words. It is a statement already, though it
  does not say between which two things the bytes are equal.

#### AC-562

Verifies REQ-01-498, REQ-01-501, REQ-01-668, REQ-01-669. Grows from
1,134 characters to 1,171.

Today:

> prove the named Party hash, including NFC, email-case,
> notes-line-ending, and external-reference-case consequences.

Proposed:

> prove the named Party hash: equivalent NFC, email-case and
> notes-line-ending inputs hash equally, and external-reference case
> variants hash differently.

Source sentences checked: 2 of Core 01.

#### AC-535

Verifies REQ-00-068, REQ-01-655, REQ-03-307, REQ-04-151. Grows from
1,178 characters to 1,876.

Today:

> proves the strict long-flag grammar, canonical non-zero UUID rule,
> literal absolute config path rule, config discovery precedence,
> timeout default/range, help-only exception, exact v2 member
> set/order/LF, closed code/reason/exit registry, caller-cancelled
> versus timeout behavior, and post-commit delivery exception;

Proposed:

> proves that only double-dash long flags are accepted and each form
> Core 01 REQ-01-655 lists as invalid is rejected, that `--incident-id`
> is admitted only as a non-zero canonical UUID, that an explicit
> `--config` is admitted only as a literal absolute path, that omitted
> configuration is discovered from `CARTULARY_CONFIG_FILE` when nonempty
> and otherwise from `/etc/cartulary/config.toml`, that
> `--timeout-seconds` defaults to `30` and is rejected outside `1..300`,
> that `--help` is accepted only as the sole argument and then exits `0`
> and emits no result object, that every other matched invocation emits
> exactly one `cartulary.operator.collaboration_requeue_result.v2`
> object followed by LF with its nine members in the declared order,
> that every failure carries a `code`, `reason_code` and exit status of
> the closed registry, that caller cancellation reports
> `operation_cancelled` and deadline expiry reports
> `operation_timed_out`, and that a stdout write failure after commit
> exits `4` and claims no rollback;

Source sentences checked: 12 of Core 01.

Readings and effects:

- The values `30`, `1..300`, `0` and `4` and the two paths are copied
  from REQ-01-655, so they stand in two places after this change.

#### AC-428

Verifies REQ-01-573, REQ-01-593, REQ-01-594, REQ-01-595, REQ-01-596,
REQ-01-632, REQ-04-106, REQ-04-113. Grows from 3,707 characters to
4,059.

Today:

> proves timeout defaults, allowed ranges, per-verification
> `restore_verify_due` behavior, `operation_timed_out`, and exit codes
> `0`, `2`, `3`, and `4`;

Proposed:

> proves that an omitted `--timeout-seconds` resolves to the default
> Core 01 REQ-01-593 gives the operation and a supplied value outside
> the operation's allowed range is invalid, that `restore_verify_due`
> applies the resolved timeout independently to each selected
> verification, that a timeout returns `code='operation_timed_out'`,
> `reason_code='timeout_elapsed'`, `result='failed'` and exit code `4`,
> and that every result exits with the code Core 01 REQ-01-595 assigns
> it, one of `0`, `2`, `3` and `4`;

Source sentences checked: 5 of Core 01.

#### AC-414

Verifies REQ-01-025, REQ-01-168, REQ-01-580, REQ-01-608, REQ-03-030,
REQ-03-031, REQ-04-028, REQ-04-029. Grows from 2,556 characters to
3,242.

Today:

> Browser account evidence additionally proves synchronous
> authentication admission, bounded observation and secret retention,
> obsolete-continuation exclusion, independent account drafts/replay,
> query-generation pagination, sparse administrator PATCH, one-draft
> departure review and confirmed-write/failed-refresh separation under
> the browser owner contracts.

Proposed:

> Browser account evidence additionally proves that browser
> authentication synchronously admits at most one login, enterprise
> begin or enrollment operation per active flow; that every observation
> settles within 30 seconds; that form and flow secrets clear on
> closure, retirement, expiry or completion; that a continuation of an
> obsolete flow, operation or session lifetime publishes no state,
> callback or navigation; that the Profile and Appearance editors retain
> their drafts and dispatched attempts independently and an uncertain
> attempt is replayed only with its original transaction ID; that a
> replacement or page response is applied only when it matches the
> current actor and lifetime, query generation and request identity;
> that an administrator PATCH sends changed mutable fields only and
> never an empty edit; that the Users panel retains one reviewed draft
> and voluntary departure offers Stay, Discard and leave, and Save and
> leave; and that a confirmed write stays confirmed when its refresh
> fails, with recovery retrying the read only.

Source sentences checked: 10 of Core 01 and 1 of Core 04.

Readings and effects:

- "secret retention" is read as the rule of Core 04 REQ-04-004, and
  "independent account drafts/replay" as the rule of Core 01 REQ-01-602.
  Neither requirement names AC-414 in its `Verified by` trailer.
- The words "under the browser owner contracts" go, because each
  statement now carries its rule.

#### AC-542

Verifies REQ-01-661, REQ-04-153. Grows from 2,513 characters to 2,773.

Today:

> Manifest and catalog evidence proves exact file, object, logical
> owner, dependency, FK coverage, routine, Recovery, SQLC, and
> per-purpose access allocation.

Proposed:

> Manifest and catalog evidence proves that the applied catalog equals
> the authored machine contracts in its migration filenames, bytes,
> hashes and order, its physical object allocation and logical owners,
> its dependencies, its foreign-key coverage and its routine classes;
> that every grantable object has exactly one runtime and one Recovery
> access class; and that SQLC output has no unexplained generated
> difference.

Source sentences checked: 2 of Core 01 and 1 of Core 04.

Readings and effects:

- "Recovery" and "per-purpose access" are read together as the two
  access classes of REQ-04-153.
- "SQLC" is read as the rule that SQLC output has no unexplained
  difference. A later sentence of AC-542 already says "SQLC have no
  unexplained delta", so the item may mean something else that no
  requirement states.

#### AC-571

Verifies REQ-03-292. Grows from 507 characters to 1,450.

Today:

> Inspector evidence proves navigation-only single attention, ordered
> multiple attention, distinct saved/draft values and draft commands,
> quiet complete section navigation, commands-only Workflow states,
> semantic History heading suppression and measured scalar pairs,
> complete values at narrow and enlarged text sizes, unobscured focus
> and retained source-owner lifetimes.

Proposed:

> Inspector evidence proves that the header entry for one unfinished
> item goes to that item's original controls without resuming,
> submitting or retrying; that the entry for several items opens a
> summary ordered by admitted section, owner local order, then stable
> identity; that an unsaved change keeps the accepted value visible
> beside the draft and that Update, Close editor, Discard draft and
> value-level Clear remain distinct commands; that section navigation
> shows every admitted label complete, in one row when measured capacity
> permits and otherwise in the Sections chooser, with no abbreviation,
> shrinking, scrolling or wrapping; that a commands-only Workflow panel
> shows its admitted commands, or the owner's explanation when none is
> admitted, and no empty data region; that a single-unit History summary
> omits that unit's inner heading by identity while multiple units keep
> theirs; that known scalar pairs sit side by side only when both fit
> within two rendered lines; that at 320px reflow and at 200% text
> enlargement every value is available in full, by wrapping or a
> full-value disclosure, and no editing control, error or required
> recovery content is truncated; that focus remains visible below sticky
> chrome; and that shared presentation owns no draft store and no
> request, draft or mutation lifetime.

Source sentences checked: 15 of Design.

Readings and effects:

- Every statement comes from the design guide, which Core 00 REQ-00-077
  names as owner; the one requirement AC-571 verifies, Core 03
  REQ-03-292, states none of them. A change to the design guide would
  then leave this criterion behind.
- "unobscured focus" is read as a sentence of Design §8.3A, not §12.7.
  "retained source-owner lifetimes" is read as: shared presentation owns
  none of them.

#### AC-593

Verifies REQ-00-077, REQ-03-286, REQ-03-317. Grows from 299 characters
to 594.

Today:

> verify exact shell tiers, overlay versus adjacent focus, independent
> scrolling, resize clamps and persistent save status.

Proposed:

> verify that the shell tier is the one Design §7.4 assigns to the
> width, with equality in the higher tier; that an overlay inspector
> contains focus and an adjacent dock does not trap it; that grid
> content and inspector content scroll independently; that pointer and
> keyboard resizing of the inspector clamp to the bounds of Design §7.3;
> and that the primary save label is not truncated, moved into a menu or
> replaced.

Source sentences checked: 4 of Design and 1 of Core 03.

Readings and effects:

- "persistent save status" is read as the primary save label rule of
  Design §7.1.
- Four of the five statements come from the design guide, as for AC-571.

#### Not drafted

- **AC-510**, nine items, from "supplied and generated record identity"
  to "one missing-envelope outcome". It verifies REQ-00-067, REQ-01-649
  and REQ-02-262. REQ-01-649 names the Records ports ("insert,
  current-envelope lookup, deterministic locking, version advance, and
  soft-delete-state mutation") and states no behavior for any of the
  nine items. The Records missing-envelope outcome is named only in
  AC-510 and AC-511; the one other use of the word in the Core, in
  Core 01 on Reference Pack refresh, is about something else. The
  criterion tests behavior that no requirement states.
- **AC-547**, ten items under "byte-exact parity". It verifies
  REQ-04-160, which names "one canonical value and hash encoding
  vocabulary" and does not say what the bytes are equal to. No Core
  sentence gives the Timeline encodings the items name.
- **AC-568**, six items in its sentence on persistence, from "collision
  detection" to "retry". It verifies REQ-00-076 and REQ-01-690, which
  state none of them. Their owner is the Graph Projection NLSpec, §8.
  Sentences were found there for traversal and cleanup order, and
  none for collision detection, batching, cancellation or retry of
  persistence.

Q-D6 asks what the three prove.

### Left as they are

- **Case lists.** AC-543, AC-272 and AC-597 list inputs and name the
  tables or the owner that hold each outcome. AC-563, AC-566, AC-264C
  and AC-508 say which cases their fixtures cover.
- **Scenarios.** The 26 criteria of §9.15, AC-572 to AC-597, give a step
  and then what is true after it. Their steps are instructions, which
  REQ-00-084 reads since D-6b. Three of them are also named above:
  AC-593, AC-596 and AC-597.
- **AC-048.** Its "at minimum" list belongs to the review's fifth
  finding.

### Adoption record for D-7a and D-7b

Applied on 2026-12-14 to the working tree; the change is not committed.

- D-7a: eight uses of lowercase "must" written as the key word, on the
  six lines that hold AC-122, AC-135, AC-152, AC-175, AC-414 and AC-544.
- D-7b: AC-570 replaced by the proposed text, on 20 lines where it took
  8. Its Claim line is unchanged.
- Appendix J: a 2026-12-14 "Adopt both" paragraph in §J.1 that names
  D-7a and D-7b, with the seven replaced fragments and the earlier text
  of AC-570 listed after it, and the row "Acceptance criteria wording"
  in §J.2. The rows "Key word case" and "Instructions and operator
  duties" name the new row in their "later records" cell.

Exit checks, all met:

- Core 04 differs from its earlier text in seven places: six lines where
  only the case of "must" and "not" changed, ten words in all, and the
  block of AC-570.
- No heading, declaration, trailer, criterion identifier or Claim line
  changed, and Appendix F is byte for byte the same. Core 00 to Core 03
  and Core 05 were not touched.
- No maintained document outside Appendix J and the handoff files holds
  the earlier wording of AC-570.
- Lowercase "must" is written 18 times, where it was written 26 times.
  MUST is written 7,415 times.
- `make lint-markdown` passes on 143 files: requirements 1632, criteria
  681, findings 0.

Left open:

- The two readings D-7b rests on: "bounds" as the list-search bounds,
  and "cancellation" as the server ending a cancelled read.
- Not checked: that the registered tests behind AC-570 show each of its
  fourteen statements.
- D-7c, the eleven other topic-list criteria and the opening sentence of
  AC-596.

### Adoption record for D-7c

Applied on 2026-12-14 to the working tree; the change is not committed.

- Core 04: the topic sentence or clause of AC-414, AC-428, AC-535,
  AC-542, AC-548, AC-562, AC-571 and AC-593 replaced by the proposed
  text. AC-414, AC-428, AC-535 and AC-593 each stand on one long line
  and changed in that line. In AC-542, AC-548, AC-562 and AC-571 only
  the lines that held the sentence were rewrapped, at 80 columns. Core 04
  has 5,971 lines, where it had 5,949.
- Appendix J: a 2026-12-14 "Adopt all eight" paragraph in §J.1 with the
  eight replaced texts listed after it, and the row "Acceptance criteria
  topic lists" in §J.2. No earlier row records a sentence this part
  changed, so no "later records" cell changed.

Exit checks, all met:

- The eight criteria are the only ones whose text changed, and each
  equals its earlier text with the approved sentence replaced. Every
  line outside those eight criteria is identical.
- No heading, declaration, trailer, criterion identifier or Claim line
  changed, and Appendix F is byte for byte the same. Core 00 to Core 03,
  Core 05 and the design guide were not touched.
- No tracked file outside Appendix J and the handoff files holds one of
  the eight earlier wordings.
- `make lint-markdown` passes on 143 files: requirements 1632, criteria
  681, findings 0.

One correction to the draft: the 200% and 320px figures of AC-571 come
from Design §14.1. The draft named §12.7 and §8.3A only. The Appendix J
record names all three.

Left open:

- Not checked: that the registered tests behind the eight criteria show
  each statement the criteria now make.
- AC-414 now states rules of Core 01 REQ-01-602 and Core 04 REQ-04-004,
  and neither names AC-414 in its `Verified by` trailer. No trailer was
  changed.
- AC-571 and AC-593 restate design-guide contracts, so a change to the
  design guide has to be carried into them.
- AC-510, AC-547 and AC-568 keep their topic lists (Q-D6).

## Questions for the owner

- **Q-D1. What binds?** Answered on 2026-12-14 by the adoption of D-1:
  every statement. Recommended: every statement, as unit D-1 drafts.
  The other two readings each empty part of today's text.
- **Q-D2. Do rules outside a numbered requirement take identifiers?**
  Recommended: yes, section by section, starting with the 23 sections
  that hold no numbered requirement. It adds requirements, so each batch
  needs approval.
- **Q-D3. Is a slogan requirement removed or restated?** Answered on
  2026-12-14 by the adoption of D-3b: removed. Recommended:
  remove, as part D-3b drafts: REQ-03-001, REQ-03-003, REQ-03-261 and
  REQ-04-065. Other requirements state the rule each one points at, and
  Appendix A §3 keeps three of them as design principles. Each removal
  retires an identifier.

- **Q-D4. How does the Core state a duty of the person who operates a
  deployment?** Answered on 2026-12-14 by the adoption of D-6c: form A.
  Four sentences bind the operator to something the product
  cannot enforce: keeping historical backups, checking backup age after a
  restart, provisioning certificates, and provisioning a new target.
  Form A keeps each in the Core with the operator as its subject and the
  key word, and says once that such a statement is a condition of a
  conformant deployment. Form B restates each as what the product does
  and does not do, and moves the duty to an operations guide outside the
  Core. Recommended: form A, which D-6c drafts. It loses no rule, and
  the Core already treats the operator as a party in REQ-00-082.

- **Q-D5. Does a criterion state its outcomes or point at its
  requirements?** Answered on 2026-12-14 by the adoption of D-7b: form A.
  A topic item such as AC-570's "cancellation" is not
  pass/fail. Form A writes each item as the statement it stands for,
  taken from the requirements the criterion verifies; the criterion
  grows and repeats their words. Form B replaces the list with a pointer:
  the evidence proves each rule of the requirements named. Form B states
  each fact once, and it adds nothing to the `Verified by` trailers.
  Recommended: form A, which D-7b drafts for AC-570, pointing at the
  owner for a number the owner holds.

- **Q-D6. What do AC-510, AC-547 and AC-568 prove?** Their topic items
  have no owner sentence in the Core. For AC-510 the owner would be
  Core 01 REQ-01-649, which names the Records ports and not their
  behavior. For AC-547 it is the comparand of "byte-exact parity". For
  AC-568 it is the Graph Projection NLSpec. Each needs either the rule
  stated by its owner or the item removed from the criterion. No
  recommendation: stating the rules from the code would make the code
  the source of the specification.

## What was not done

- The 63 uses of lowercase "must" outside the four large holders are not
  classified.
- No SHOULD was checked against the implementation.
- The instruction and topic-list counts rest on pattern matches read in
  part.
- The criteria of the eight slogan sentences were not read, apart from
  AC-007.

## Adoption record for D-1 and D-2a

Adopted on 2026-12-14 at the maintainer's "Adopt both", given to the
question whether to adopt D-1 and D-2a as drafted, and applied the same
day to the working tree; the change is not committed.

Applied as drafted:

- D-1: Core 00 §3 holds REQ-00-084 between REQ-00-002 and REQ-00-082,
  with the trailers `Profiles: base` and `Verified by: profile gate`.
- D-2a: two list items of Core 03 REQ-03-262 write MUST.

Recorded in Appendix J: a 2026-12-14 "Adopt both" paragraph in §J.1 that
names D-1 and D-2a, with the two replaced list items quoted after it, and
the row "What binds in the Core" in §J.2. The row "Reading of silence"
names the new row in its "later records" cell, because REQ-00-084 now
stands before REQ-00-082 in §3.

Exit checks, all met:

- Core 00 equals its earlier text with one block of 14 lines inserted.
  REQ-00-084 is the only identifier added, and no heading changed.
- Core 03 has the same number of lines and differs in lines 4489 and
  4490 only.
- Appendix F, rewritten by the lint: one new row for REQ-00-084 and new
  ranges in the base profile gate and the profile table; nothing before
  §F.4 changed.
- `make lint-markdown` passes on 143 files: requirements 1636, one more
  than before, criteria 681, findings 0.

After the units the Core holds 118 uses of lowercase "must" outside
REQ-00-084, which names the word once.

## Adoption record for D-3

Adopted on 2026-12-14 at the maintainer's "Adopt all four", given to the
question whether to adopt all four parts of D-3 including the removal of
the four requirements in D-3b. Applied the same day to the working tree;
the change is not committed.

Applied as drafted:

- D-3a: four sentences in Core 03 REQ-03-002 and REQ-03-265, Core 02
  REQ-02-002 and Core 04 REQ-04-039.
- D-3b: Core 03 REQ-03-001, REQ-03-003 and REQ-03-261 and Core 04
  REQ-04-065 removed with their trailers; the first line of REQ-03-262
  reworded; Core 04 §11 holds one reference sentence and its paragraph
  marked "Rationale:"; one owner line of `docs/design.md` changed.
- D-3c: seven sentences.
- D-3d: eight sentences.

Three sites stood in wrapped paragraphs: Core 01 REQ-01-690, Core 03
REQ-03-320 and Core 03 §14.9. Only the two lines that held each clause
were rewrapped, so §14.9 now has one short line, "retain focus".

Recorded in Appendix J: a 2026-12-14 "Adopt all four" paragraph in §J.1
that names D-3a to D-3d, with every replaced and removed text listed
after it, and the row "Slogans and hedges" in §J.2. Two earlier rows name
the new row in their "later records" cell: "What binds in the Core", for
the first line of REQ-03-262, and the 2026-10-06 Investigation workbench
amendment, for one sentence of Core 03 §14.9.

Exit checks, all met:

- Each of Core 01 to Core 04 equals its earlier text with the approved
  changes and nothing else, compared word for word: 2 changes in Core 01,
  1 in Core 02, 12 in Core 03 and 9 in Core 04.
- The four retired identifiers are the only ones removed, none is added,
  and every heading is unchanged. Trailer lines fall by six in Core 03
  and by two in Core 04, the trailers of the four removed requirements.
- `docs/design.md` differs in line 627 only.
- Appendix F, rewritten by the lint: four requirement rows are gone, and
  the rows of AC-001, AC-002, AC-005, AC-007, AC-043, AC-164 to AC-169
  and the base profile gate AC-231 no longer list them. Nothing before
  §F.4 changed.
- `make lint-markdown` passes on 143 files: requirements 1632, four fewer
  than before, criteria 681, findings 0.
- Core 00 to Core 05 hold no "low-friction", "add friction", "normally",
  "where possible" or "timely". "Where appropriate" remains once, in
  REQ-03-243, and "the appropriate" once, in AC-296; both are listed
  under "Hedges not drafted".
- No maintained document outside Appendix J and the handoff files names
  a retired identifier.

## Adoption record for D-4

Adopted on 2026-12-14 at the maintainer's "Adopt all four", given to the
question whether to adopt all four parts of D-4 as drafted. Applied the
same day to the working tree; the change is not committed.

Applied as drafted, 14 sentences, each on one line of its file:

- D-4a: Core 01 REQ-01-464; Core 04 REQ-04-028; Core 03 REQ-03-099,
  REQ-03-082 and REQ-03-234; Core 03 §3.3.1 and §3.3.2.
- D-4b: Core 01 REQ-01-383 and REQ-01-574; Core 02 §4.4 and §4.5.
- D-4c: Core 01 REQ-01-556 and Core 03 REQ-03-275.
- D-4d: the migration-name text of Core 01 §2.1A. REQ-01-596 and
  REQ-04-108 are unchanged.

Recorded in Appendix J: a 2026-12-14 "Adopt all four" paragraph in §J.1
that names D-4a to D-4d, with the 14 replaced texts listed after it, and
the row "SHOULD and RECOMMENDED rulings" in §J.2. Two earlier rows name
the new row in their "later records" cell: "Reference Data amendment
companion O-2", for another sentence of REQ-04-028, and "Core pointers at
repository files and technique rules", for other sentences of Core 01
§2.1A.

Exit checks, all met:

- Each of Core 01 to Core 04 equals its earlier text with the approved
  changes and nothing else, compared word for word, and has the same
  number of lines: 5 changed lines in Core 01, 2 in Core 02, 6 in Core 03
  and 1 in Core 04.
- Every heading, declaration, trailer and Claim line is unchanged, and
  Appendix F is byte for byte the same.
- SHOULD remains in REQ-00-001, REQ-00-002, Core 01 §2.1A, REQ-01-596
  and REQ-04-108 only. RECOMMENDED remains nowhere.
- "When the platform permits" and "Where practical" remain nowhere in
  Core 00 to Core 05.
- `make lint-markdown` passes on 143 files: requirements 1632, criteria
  681, findings 0.

Left open by the adoption:

- REQ-03-275's restart rule was checked against the client the same day;
  see "Check of REQ-03-275 against the client".
- Six of the seven D-4a rules have no criterion that tests them; only
  REQ-01-464 does, in AC-256.
- The typed API contract does not declare `required_capability`, which
  REQ-04-028 now requires in the denial details.
- The packaged deployment never runs `operator backup prune`, which
  REQ-01-596 still recommends.

## Check of REQ-03-275 against the client

Done on 2026-12-14 at the maintainer's "Check the client". It was a read
of the client source and its tests. No test was run and no file other
than this one was changed.

The sentences checked are the last two of REQ-03-275: "That restart MUST
stay on the same workbook surface and MUST NOT force full-page
navigation. It MUST keep the focus target and viewport anchor when the
restarted window still holds the anchored row."

What the client does:

- Same surface, no navigation: met. The restart happens inside the query
  browser of the surface
  (`apps/web/src/workbook/query/WorkbookQueryBrowser.ts`). An explicit
  Refresh, and one automatic retry after a pagination reason code, read
  page 1 with no cursor and replace the window. Nothing on that path
  navigates.
- Focus target: met.
  - The browse controls are marked `aria-disabled` while a read is
    pending and are never removed while focused, so the control that
    started the restart keeps focus
    (`WorkbookQueryBrowsingControls.tsx`).
  - When a grid cell holds focus, the grid selects the same cell again
    by record and field after the rows are replaced. If the row left,
    it focuses the first row in the same field
    (`packages/grid-adapter/src/SemanticDataGrid.tsx`).
- Viewport anchor: met in one case and undecided in the other.
  - When a grid cell holds focus and its row moved, the grid shifts its
    scroll offset by the same number of rows, so the row stays where it
    was on screen.
  - When a browse control holds focus, which is the case for every
    explicit Refresh, the grid leaves its scroll offset as it is. If
    rows were added or removed above the anchored row between the two
    reads, that row moves on screen.

Whether the second case breaks the rule depends on what "viewport
anchor" means. Core 00 to Core 05 use "viewport anchor" and "anchored
row" once each, both in this sentence, and define neither. "Anchored
row" entered with the D-4c wording; "viewport anchor" was in the
sentence it replaced. If the term means the grid's scroll offset, the
client meets the rule in both cases. If it means the row at a fixed
place on screen, it meets the rule only while a cell holds focus.

Tests found:

- `WorkbookQueryBrowser.node.test.ts` proves the restart reads without a
  cursor, happens at most once per read, and keeps the accepted rows
  when the restart itself fails.
- `WorkbookQueryBrowsingControls.test.tsx` proves the Refresh control
  still holds focus after a refresh.
- No test found checks the scroll position or the active cell after a
  restart. The search matched test titles and lines that name a restart
  or Refresh together with focus, scroll or anchor.

Core 03 §14.9 already states rules for a replaced window in other words:
"Preserve the semantic anchor and owned scrolling while the anchor
survives. Explicit browse controls retain focus during loading. A
removed anchor falls back to the first surviving committed row in the
same eligible field". The client's behavior above is what those three
sentences describe. They stand in the paragraph on live reconciliation,
so the text does not say outright that they cover a restart.

## D-4e. The restart sentence of REQ-03-275 (adopted)

Drafted on 2026-12-14 from the check above and adopted the same day at
the maintainer's "Adopt D-4e". One sentence changes. The text below is
the draft as approved.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 03 REQ-03-275 | "It MUST keep the focus target and viewport anchor when the restarted window still holds the anchored row." | "Across the restart, focus, the semantic anchor and owned scrolling follow §14.9." |

Effect on meaning:

- The two terms the Core does not define leave the requirement.
- The three §14.9 sentences quoted above bind a restart by name. The
  client uses one code path for every replaced window, so it already
  treats a restart that way.
- The fallback for a removed anchor now covers a restart. Today's
  sentence says nothing for that case.

Not settled by this draft: "owned scrolling" is not defined either. Core
03 uses it once, in §14.9, and REQ-03-283 writes "the owned grid scroll
position". Read as the grid's scroll offset, the client meets it in both
cases above.

The other form keeps today's sentence and adds a definition of "viewport
anchor" and "anchored row". It needs a ruling on which of the two
meanings above is intended, and it is not drafted.

### Adoption record for D-4e

Applied on 2026-12-14 to the working tree; the change is not committed.

- Core 03 REQ-03-275: the last sentence is replaced as the table above
  shows. It is line 1682 of the file, and no other line changed.
- Appendix J: an "Adopt D-4e" paragraph in §J.1 with the replaced
  sentence quoted after it, and the row "Restart sentence of REQ-03-275"
  in §J.2. The row "SHOULD and RECOMMENDED rulings" names the new row in
  its "later records" cell.

Exit checks, all met:

- Core 03 has the same number of lines and equals its earlier text with
  the one sentence replaced. Every heading, declaration and trailer is
  unchanged.
- Appendix F is byte for byte the same.
- Core 00 to Core 05 hold "viewport anchor" and "anchored row" nowhere.
- `make lint-markdown` passes on 143 files: requirements 1632, criteria
  681, findings 0.

Left open:

- "Owned scrolling" is still not defined. The client moves the scroll
  offset with the anchored row only while a grid cell holds focus.
- No test checks the scroll position or the active cell after a restart.
- REQ-03-275 is still verified by "profile gate" only.
