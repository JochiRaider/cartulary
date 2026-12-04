// In-memory document sets for the spec-trace tests. Nothing here reads the
// repository's docs/ tree.

const core00 = `# Core 00

## 3. Normative language

**REQ-00-001**

A bare declaration.

Profiles: base
Verified by: AC-001

**REQ-00-002 — A titled declaration**

Profiles: base, import
Verified by: AC-001..AC-003

**REQ-00-002.1**

A dotted identifier.

Profiles: import
Verified by: AC-003, EXT-AC-001

**REQ-00-003** A bold identifier followed by text.

Profiles: base
Verified by: profile gate

\`\`\`text
**REQ-00-999**
Profiles: nothing
\`\`\`

### 3.1 Contract owners

| Contract family | Requirement ID | Profiles | Verified by |
| --- | --- | --- | --- |
| Example family | REQ-00-004 | base | AC-002 |
`;

const core04Adopted = `# Core 04

## 9. Conformance criteria

### 9.0 Profile claim manifests

#### 9.0.1 Base claim manifest

Definition of Done:

- requirement selector: \`profile:base\`
- criterion selector: \`claim:base\`
- **AC-100**: A Base claim passes when every selected requirement is implemented.
  - Claim: \`base\`

#### 9.0.2 Import claim manifest

Definition of Done:

- prerequisite claim: Base
- additional requirement selector: \`profile:import\`
- criterion selector: \`claim:import\`
- **AC-101**: An Import claim passes when a Base claim passes.
  - Claim: \`import\`

### 9.1 Base criteria

- **AC-001**: The first criterion.
  - Claim: \`base\`
- **AC-002**: The second criterion.
  - Claim: \`base\`
- **AC-002A**: A lettered criterion inside a range.
  - Claim: \`base\`
- **AC-003**: The third criterion.
  - Claim: \`import\`
`;

const extensions = `# Extensions

| Criterion | Statement |
| --- | --- |
| \`EXT-AC-001\` | A subsystem criterion. |
`;

const appendixWithMarkers = `# Appendix F

## F.4 Requirement-to-verification navigation

<!-- spec-trace:F.4 begin -->
<!-- spec-trace:F.4 end -->

## F.5 Acceptance-criterion reverse navigation

<!-- spec-trace:F.5 begin -->
<!-- spec-trace:F.5 end -->

## F.6 Profile and companion claim Definition-of-Done navigation

<!-- spec-trace:F.6 begin -->
<!-- spec-trace:F.6 end -->
`;

function document(path, kind, label, text) {
  return { path, kind, label, text };
}

// adoptedSet is a document set in the adopted form: trailers carry every
// statement, each criterion has one Claim line, and Appendix F has markers.
export function adoptedSet({ core00Text = core00, core04Text = core04Adopted, appendix = appendixWithMarkers } = {}) {
  return [
    document("docs/spec/00_core.md", "core", "Core 00", core00Text),
    document("docs/spec/04_core.md", "core", "Core 04", core04Text),
    document("docs/extensions-nlspec.md", "subsystem", "extensions-nlspec.md", extensions),
    document("docs/spec/F_matrix.md", "appendix_f", "Appendix F", appendix),
  ];
}

export const fixtures = Object.freeze({ core00, core04Adopted, appendixWithMarkers });
