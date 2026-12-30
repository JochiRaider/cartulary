import { indicatorCreateTestId } from "@cartulary/ui-contracts";
import type { ViewContract } from "@cartulary/view-contracts";
import { useId, useRef, useState } from "react";
import {
  Button,
  DisclosureSummary,
  FieldGroup,
  FieldLabel,
} from "../../../shared/controls/controls";
import { GenericMutationControl } from "../../components/GenericMutationControl";
import {
  workbookFormFieldStackStyle as observationField,
  workbookFormFieldsStyle as observationStack,
  workbookFormPreservedTextStyle as observationText,
} from "../../components/workbookFormStyles";
import type { IndicatorObservation } from "../../mutations/workbookMutationCommandPorts";
import {
  indicatorCreateConstraints as constraints,
  type IndicatorCreateDraft,
  type IndicatorCreateErrors,
  indicatorCreateErrors,
  indicatorCreateTypes,
  indicatorValueKinds,
} from "./indicatorCreateModel";

const labels: Readonly<Record<string, string>> = {
  "indicator.indicator_type": "Indicator type",
  "indicator.value_kind": "Value kind",
  "indicator.display_value": "Canonical value",
  "indicator.normalized_value": "Normalized value",
  "indicator.hash_algorithm": "Hash algorithm",
  "indicator.hash_value": "Hash value",
  "indicator.defanged_value": "Defanged presentation",
  "indicator.stix_pattern": "STIX pattern",
};

export function IndicatorCanonicalAuthoring({
  observation,
  contract,
  draft,
  disabled,
  onChange,
  onSubmit,
}: {
  observation: IndicatorObservation;
  contract: ViewContract;
  draft: IndicatorCreateDraft;
  disabled: boolean;
  onChange: (key: string, value: string) => void;
  onSubmit: () => void;
}) {
  const id = useId(),
    details = useRef<HTMLDetailsElement>(null),
    form = useRef<HTMLFormElement>(null);
  const [submitted, setSubmitted] = useState(false);
  const errors: IndicatorCreateErrors = submitted
    ? indicatorCreateErrors(contract, draft.values)
    : {};
  const type = draft.values["indicator.indicator_type"] ?? "";
  const field = (key: string) => {
    const entry = contract.fieldMap[key];
    if (
      !entry?.createWritable ||
      ((constraints.hashFields as readonly string[]).includes(key) &&
        (constraints.hashForbiddenTypes as readonly string[]).includes(type))
    )
      return null;
    const values =
      key === "indicator.indicator_type"
        ? indicatorCreateTypes
        : key === "indicator.value_kind"
          ? indicatorValueKinds(type)
          : entry.enumValues;
    const errorId = `${id}-${key}-error`;
    return (
      <div key={key} style={observationField}>
        <FieldLabel htmlFor={`${id}-${key}`}>
          {labels[key] ?? entry.label}
        </FieldLabel>
        <GenericMutationControl
          field={{
            ...entry,
            enumValues: values,
            stringContractId:
              type === "text" &&
              [
                "indicator.display_value",
                "indicator.normalized_value",
                "indicator.defanged_value",
              ].includes(key)
                ? "multiline_body_v1"
                : entry.stringContractId,
          }}
          collectionMode="add"
          id={`${id}-${key}`}
          ariaLabel={labels[key] ?? entry.label}
          describedBy={errors[key] ? errorId : undefined}
          invalid={!!errors[key]}
          testId={indicatorCreateTestId("field", key)}
          value={draft.values[key] ?? ""}
          onChange={(value) => onChange(key, value)}
        />
        {errors[key] ? (
          <p id={errorId} style={observationText}>
            {errors[key]}
          </p>
        ) : null}
      </div>
    );
  };
  return (
    <form
      ref={form}
      data-testid={indicatorCreateTestId("editor")}
      aria-label="Canonical Indicator proposal"
      style={observationStack}
      onSubmit={(event) => {
        event.preventDefault();
        if (disabled) return;
        setSubmitted(true);
        const errors = indicatorCreateErrors(contract, draft.values);
        if (Object.keys(errors).length) {
          if (details.current) details.current.open = true;
          const key = Object.keys(errors)[0];
          if (key)
            form.current
              ?.querySelector<HTMLElement>(`[id="${id}-${key}"]`)
              ?.focus();
          return;
        }
        onSubmit();
      }}
    >
      <p style={observationText}>
        Original observed text: <strong>{observation.observed_text}</strong>
      </p>
      <p style={observationText}>
        Review this canonical proposal. The server checks the value and puts it
        in its standard form. Changing type clears the proposal and details.
      </p>
      <FieldGroup disabled={disabled} style={observationStack}>
        <legend>Canonical identity</legend>
        {constraints.requiredFields.map(field)}
        <details ref={details}>
          <DisclosureSummary>Additional canonical details</DisclosureSummary>
          <div style={observationStack}>
            {contract.fields
              .filter(
                (entry) =>
                  entry.createWritable &&
                  !(constraints.requiredFields as readonly string[]).includes(
                    entry.fieldKey,
                  ),
              )
              .map((entry) => field(entry.fieldKey))}
            <p style={observationText}>
              Presentation metadata starts blank. A matching Indicator is
              returned unchanged; supplied details do not enrich it.
            </p>
          </div>
        </details>
        {Object.keys(errors).length ? (
          <p role="alert">
            {errors.contract ?? "Review the indicated canonical fields."}
          </p>
        ) : null}
        <Button tone="primary" type="submit" disabled={disabled}>
          Create canonical Indicator
        </Button>
      </FieldGroup>
      <p style={observationText}>
        This makes an Indicator available. Linking this observation is a
        separate action.
      </p>
    </form>
  );
}
