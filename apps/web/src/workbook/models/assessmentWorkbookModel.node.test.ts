import { requireViewContract } from "@cartulary/view-contracts";
import { describe, expect, it } from "vitest";
import {
  assessmentColumnWidth,
  assessmentCreateErrors,
  assessmentSupportCandidate,
  buildAssessmentCreatePayload,
  confidenceScoreFromBand,
  followOnAssessmentDraft,
  initialAssessmentDraft,
  isAssessmentConfidenceBand,
} from "./assessmentWorkbookModel";
import { assessmentsViewSchemaId } from "./workbookSurfaceRegistry";

describe("assessmentWorkbookModel", () => {
  it("uses contract enum defaults for new assessment drafts", () => {
    const contract = requireViewContract(assessmentsViewSchemaId);
    expect(initialAssessmentDraft(contract)).toMatchObject({
      assessedAt: "",
      assessmentState: "unknown",
      confidenceBand: "unset",
      rationale: "",
      subjectRecordId: "",
      subjectType: "host",
      supportRecordIds: [],
    });
    expect(isAssessmentConfidenceBand("high")).toBe(true);
    expect(isAssessmentConfidenceBand("critical")).toBe(false);
  });

  it("keeps assessment column widths and support labels stable", () => {
    expect(assessmentColumnWidth("assessment.subject_ref")).toBe(300);
    expect(assessmentColumnWidth("assessment.rationale")).toBe(360);
    expect(assessmentColumnWidth("assessment.assessment_state")).toBe(180);
    expect(assessmentSupportCandidate("timeline-1", "Initial access")).toEqual({
      displayText: "Initial access",
      recordId: "timeline-1",
    });
    expect(assessmentSupportCandidate("timeline-2", "")).toEqual({
      displayText: "timeline-2",
      recordId: "timeline-2",
    });
  });

  it("owns confidence mapping and normalized create payload construction", () => {
    expect(confidenceScoreFromBand("unset")).toBeNull();
    expect(confidenceScoreFromBand("low")).toBe(25);
    expect(confidenceScoreFromBand("medium")).toBe(55);
    expect(confidenceScoreFromBand("high")).toBe(85);

    expect(
      buildAssessmentCreatePayload(
        {
          assessedAt: " 2026-04-24T12:00:00Z ",
          assessmentState: " confirmed ",
          confidenceBand: "medium",
          rationale: " Confirmed by support. ",
          subjectRecordId: " 00000000-0000-4000-8000-000000000101 ",
          subjectType: "host",
          supportRecordIds: [
            " 00000000-0000-4000-8000-000000000102 ",
            "00000000-0000-4000-8000-000000000102",
          ],
        },
        "txn-assessment-create",
      ),
    ).toEqual({
      client_txn_id: "txn-assessment-create",
      "assessment.subject_ref": "00000000-0000-4000-8000-000000000101",
      "assessment.subject_type": "host",
      "assessment.assessment_state": "confirmed",
      "assessment.confidence_score": 55,
      "assessment.rationale": "Confirmed by support.",
      "assessment.assessed_at": "2026-04-24T12:00:00Z",
      "assessment.support_refs": {
        kind: "collection_actions_v1",
        actions: [
          {
            op: "add_record_ref",
            linked_record_id: "00000000-0000-4000-8000-000000000102",
          },
        ],
      },
    });

    // The rationale is sent as its string contract normalizes it: every line
    // ending becomes LF, the text is composed, and surrounding white space of
    // any kind is cut. Inner tabs and line breaks stay.
    const judged = {
      assessedAt: "",
      assessmentState: "confirmed",
      confidenceBand: "unset" as const,
      subjectRecordId: "00000000-0000-4000-8000-000000000101",
      subjectType: "host" as const,
      supportRecordIds: [],
    };
    expect(
      buildAssessmentCreatePayload(
        {
          ...judged,
          rationale: "\u2003First\r\nSecond\rThird e\u0301\tend\u00a0\n",
        },
        "txn",
      )?.["assessment.rationale"],
    ).toBe("First\nSecond\nThird \u00e9\tend");
    // The contract counts Unicode scalar values, so the longest rationale it
    // admits is sent whole even when each value takes two UTF-16 units.
    const longest = "\u{1F50E}".repeat(16384);
    expect(
      buildAssessmentCreatePayload({ ...judged, rationale: longest }, "txn")?.[
        "assessment.rationale"
      ],
    ).toBe(longest);
  });

  it("requires deliberate subjects and validates timestamp and support boundaries without editing input", () => {
    const contract = requireViewContract(assessmentsViewSchemaId);
    const draft = {
      ...initialAssessmentDraft(contract),
      rationale: "A judgment",
    };
    expect(assessmentCreateErrors(draft).subject).toBe("Select a subject.");
    draft.subjectRecordId = "host-1";
    draft.assessedAt = "2026-04-24 12:00:00";
    expect(buildAssessmentCreatePayload(draft, "txn")).toBeNull();
    expect(draft.assessedAt).toBe("2026-04-24 12:00:00");
    draft.assessedAt = "";
    draft.supportRecordIds = Array.from(
      { length: 65 },
      (_, index) => `support-${index}`,
    );
    expect(buildAssessmentCreatePayload(draft, "txn")).toBeNull();
    draft.supportRecordIds.pop();
    expect(
      buildAssessmentCreatePayload(draft, "txn")?.["assessment.support_refs"]
        ?.actions,
    ).toHaveLength(64);
    draft.supportRecordIds = [];
    const payload = buildAssessmentCreatePayload(draft, "txn");
    expect(payload).not.toHaveProperty("assessment.assessed_at");
    expect(payload).not.toHaveProperty("assessment.assessor");
    expect(payload).not.toHaveProperty("assessment.support_refs");
    expect(
      buildAssessmentCreatePayload(draft, "txn", {
        ...contract,
        createCapable: false,
      }),
    ).toBeNull();

    // The rationale follows the string contract its field declares. Text the
    // contract refuses is reported beside the field and builds no request.
    const rationaleField = contract.fieldMap["assessment.rationale"];
    if (!rationaleField) throw new Error("Missing the rationale field.");
    expect(rationaleField.stringContractId).toBe("multiline_body_v1");
    expect(assessmentCreateErrors(draft)).toEqual({});
    for (const [rationale, message] of [
      ["\u{1F50E}".repeat(16385), "Use at most 16384 characters."],
      ["Cause\u0000unknown", "Remove unsupported control characters."],
      ["Cause\u0085unknown", "Remove unsupported control characters."],
      [" \r\n\t\u2003", "Enter a rationale."],
    ] as const) {
      const refused = { ...draft, rationale };
      expect(assessmentCreateErrors(refused)).toEqual({ rationale: message });
      expect(buildAssessmentCreatePayload(refused, "txn")).toBeNull();
      expect(refused.rationale).toBe(rationale);
    }
    // The rule comes from the contract and not from this form: another
    // declared contract applies its own limit and its own line rule, and a
    // field that declares none has no rule to send text under.
    const declaring = (stringContractId: string | null) => ({
      ...contract,
      fieldMap: {
        ...contract.fieldMap,
        "assessment.rationale": { ...rationaleField, stringContractId },
      },
    });
    const title = declaring("single_line_title_v1");
    expect(
      assessmentCreateErrors({ ...draft, rationale: "x".repeat(513) }, title)
        .rationale,
    ).toBe("Use at most 512 characters.");
    expect(
      assessmentCreateErrors({ ...draft, rationale: "One\nTwo" }, title)
        .rationale,
    ).toBe("Remove unsupported control characters.");
    expect(assessmentCreateErrors(draft, declaring(null)).rationale).toBe(
      "This text contract is unavailable.",
    );
    expect(
      buildAssessmentCreatePayload(draft, "txn", declaring(null)),
    ).toBeNull();
  });

  it("seeds follow-on drafts from subject identity only", () => {
    const contract = requireViewContract(assessmentsViewSchemaId);
    expect(
      followOnAssessmentDraft(contract, {
        record_id: "assessment-1",
        row_version: 4,
        cells: {
          "assessment.subject_ref": { value: "identity-1" },
          "assessment.subject_type": { value: "identity" },
          "assessment.assessment_state": { value: "confirmed" },
          "assessment.confidence_score": { value: 85 },
          "assessment.rationale": { value: "Old rationale" },
          "assessment.assessor": { value: "user-1" },
          "assessment.assessed_at": { value: "2026-04-24T12:00:00Z" },
          "assessment.support_refs": {
            value: {
              kind: "collection_value_v1",
              ordered: false,
              items: [{ linked_record_id: "timeline-1" }],
            },
          },
        },
      }),
    ).toEqual({
      assessedAt: "",
      assessmentState: "unknown",
      confidenceBand: "unset",
      rationale: "",
      subjectRecordId: "identity-1",
      subjectType: "identity",
      supportRecordIds: [],
    });
  });
});
