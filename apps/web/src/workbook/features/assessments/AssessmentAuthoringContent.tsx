import { assessmentCreateControlTestId } from "@cartulary/ui-contracts";
import type { ViewContract } from "@cartulary/view-contracts";
import { Button, FieldLabelText } from "../../../shared/controls/controls";
import {
  workbookFormInputStyle as inputStyle,
  workbookFormFieldStackStyle as labelStyle,
  workbookFormActionsStyle,
} from "../../components/workbookFormStyles";
import { relatedCreationFlow } from "../../inspector/inspectorCapabilityResolver";
import { workbookInspectorCreateCommitLabel } from "../../inspector/presentation/workbookInspectorPresentationModel";
import { isAssessmentConfidenceBand } from "../../models/assessmentWorkbookModel";
import { enumValuesFor } from "../../models/genericWorkbookModel";
import {
  AssessmentSubjectPicker,
  AssessmentSupportPicker,
} from "./AssessmentDiscovery";
import type { AssessmentCandidateReadPort } from "./assessmentCandidatePort";
import type { useAssessmentCreationController } from "./useAssessmentCreationController";

/**
 * The one retained assessment draft, wherever its inspector attaches: no
 * draft, a retained draft to resume or discard, or the attached form. The
 * owner keeps intent, dispatch and receipts; this renders them.
 */
export function AssessmentAuthoringContent({
  creation,
  canCreate,
  contract,
  candidateReader,
  start,
}: {
  readonly creation: ReturnType<typeof useAssessmentCreationController>;
  readonly canCreate: boolean;
  /** The Assessments view contract, which owns the draft's value domains. */
  readonly contract: ViewContract;
  readonly candidateReader: AssessmentCandidateReadPort;
  /** Label of the fresh-draft command. Absent where a declared command starts it. */
  readonly start?: string | undefined;
}) {
  const { draft, isSubmitting } = creation.snapshot;
  // The commit names what the declared command opens: one authored label.
  const command = contract.inspectorConfig.featureGroups.find(
    (feature) => relatedCreationFlow(feature) === "assessment",
  );
  if (!command) throw new Error("Assessments declares no create command");
  const commit = workbookInspectorCreateCommitLabel(command.label);
  const stateOptions = enumValuesFor(contract, "assessment.assessment_state", [
    "unknown",
    "suspected",
    "confirmed",
    "disproven",
    "cleared",
  ]);
  const confidenceBandOptions = enumValuesFor(
    contract,
    "assessment.confidence_band",
    ["unset", "low", "medium", "high"],
  ).filter(isAssessmentConfidenceBand);
  return !creation.snapshot.hasDraft ? (
    start === undefined ? null : (
      <Button
        tone="secondary"
        type="button"
        disabled={!canCreate}
        onClick={creation.commands.openStandalone}
      >
        {start}
      </Button>
    )
  ) : !creation.snapshot.attached ? (
    <>
      <p>Your unfinished assessment is retained. Review it before appending.</p>
      <Button tone="secondary" type="button" onClick={creation.commands.resume}>
        Resume assessment draft
      </Button>
      <Button
        tone="secondary"
        type="button"
        disabled={isSubmitting || !canCreate}
        onClick={creation.commands.discard}
      >
        Discard assessment draft
      </Button>
    </>
  ) : (
    <>
      <p>
        Closing retains this draft. After dispatch, closing does not cancel the
        append.
      </p>
      <label style={labelStyle}>
        <FieldLabelText>Subject type</FieldLabelText>
        <select
          data-testid={assessmentCreateControlTestId("subject-type")}
          disabled={isSubmitting || !canCreate}
          style={selectStyle}
          value={draft.subjectType}
          onChange={(event) => {
            const subjectType =
              event.target.value === "identity" ? "identity" : "host";
            creation.commands.updateDraft((current) => ({
              ...current,
              subjectType,
              subjectRecordId: "",
              subjectDisplayText: "",
            }));
          }}
        >
          {enumValuesFor(contract, "assessment.subject_type", [
            "host",
            "identity",
          ]).map((value) => (
            <option key={value} value={value}>
              {value}
            </option>
          ))}
        </select>
      </label>
      <AssessmentSubjectPicker
        key={draft.subjectType}
        reader={candidateReader}
        draft={draft}
        disabled={isSubmitting || !canCreate}
        revision={creation.snapshot.candidateRevision}
        update={creation.commands.updateDraft}
      />
      <label style={labelStyle}>
        <FieldLabelText>State</FieldLabelText>
        <select
          data-testid={assessmentCreateControlTestId("state")}
          disabled={isSubmitting || !canCreate}
          style={selectStyle}
          value={draft.assessmentState}
          onChange={(event) =>
            creation.commands.updateDraft((current) => ({
              ...current,
              assessmentState: event.target.value,
            }))
          }
        >
          {stateOptions.map((value) => (
            <option key={value} value={value}>
              {value}
            </option>
          ))}
        </select>
      </label>
      <label style={labelStyle}>
        <FieldLabelText>Confidence</FieldLabelText>
        <select
          data-testid={assessmentCreateControlTestId("confidence-band")}
          disabled={isSubmitting || !canCreate}
          style={selectStyle}
          value={draft.confidenceBand}
          onChange={(event) => {
            const confidenceBand = isAssessmentConfidenceBand(
              event.target.value,
            )
              ? event.target.value
              : "unset";
            creation.commands.updateDraft((current) => ({
              ...current,
              confidenceBand,
            }));
          }}
        >
          {confidenceBandOptions.map((value) => (
            <option key={value} value={value}>
              {value}
            </option>
          ))}
        </select>
      </label>
      <label style={labelStyle}>
        <FieldLabelText>Rationale</FieldLabelText>
        <textarea
          aria-invalid={!!creation.snapshot.errors.rationale}
          aria-describedby={
            creation.snapshot.errors.rationale
              ? "assessment-error-rationale"
              : undefined
          }
          data-testid={assessmentCreateControlTestId("rationale")}
          disabled={isSubmitting || !canCreate}
          rows={4}
          style={textareaStyle}
          value={draft.rationale}
          onChange={(event) =>
            creation.commands.updateDraft((current) => ({
              ...current,
              rationale: event.target.value,
            }))
          }
        />
        {creation.snapshot.errors.rationale ? (
          <span id="assessment-error-rationale">
            {creation.snapshot.errors.rationale}
          </span>
        ) : null}
      </label>
      <label style={labelStyle}>
        <FieldLabelText>Assessed</FieldLabelText>
        <input
          aria-invalid={!!creation.snapshot.errors.assessedAt}
          aria-describedby={
            creation.snapshot.errors.assessedAt
              ? "assessment-error-assessed-at"
              : undefined
          }
          data-testid={assessmentCreateControlTestId("assessed-at")}
          disabled={isSubmitting || !canCreate}
          placeholder="RFC3339 timestamp"
          style={inputStyle}
          type="text"
          value={draft.assessedAt}
          onChange={(event) =>
            creation.commands.updateDraft((current) => ({
              ...current,
              assessedAt: event.target.value,
            }))
          }
        />
        {creation.snapshot.errors.assessedAt ? (
          <span id="assessment-error-assessed-at">
            {creation.snapshot.errors.assessedAt}
          </span>
        ) : null}
      </label>
      <AssessmentSupportPicker
        reader={candidateReader}
        draft={draft}
        disabled={isSubmitting || !canCreate}
        revision={creation.snapshot.candidateRevision}
        update={creation.commands.updateDraft}
      />
      <div style={workbookFormActionsStyle}>
        <Button
          tone="primary"
          data-testid={assessmentCreateControlTestId("submit")}
          disabled={!canCreate || isSubmitting}
          type="button"
          onClick={() => void creation.commands.submit(canCreate)}
        >
          {commit}
        </Button>
        <Button tone="secondary" onClick={creation.commands.cancel}>
          Close draft
        </Button>
        <Button
          tone="secondary"
          type="button"
          disabled={isSubmitting}
          onClick={creation.commands.discard}
        >
          Discard assessment draft
        </Button>
      </div>
    </>
  );
}

const textareaStyle = { ...inputStyle, resize: "vertical" as const };
const selectStyle = { ...inputStyle, appearance: "auto" as const };
