import {
  getReferenceFieldContract,
  type ViewContract,
} from "@cartulary/view-contracts";
import { WorkbookInspectorActionButton as Button } from "../../inspector/presentation/WorkbookInspectorActions";
import {
  inspectorRelatedRecords,
  type WorkbookInspectorReferenceCell,
  WorkbookInspectorRelatedRecordOpen,
} from "../../inspector/WorkbookInspectorRelatedRecordOpen";
import { genericCellLabelForCell } from "../../models/genericWorkbookModel";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";

/** Reference membership and permitted target kinds come from authored fields.
 * These controls select the existing ordinary edit owner; they never invent a
 * writable field or infer an empty relationship list from missing projection. */
export function GenericInspectorReferenceSummary({
  contract,
  row,
  evidenceOnly = false,
  canEdit,
  onEdit,
}: {
  readonly contract: ViewContract;
  readonly row: WorkbookQueryRow;
  readonly evidenceOnly?: boolean;
  readonly canEdit: boolean;
  readonly onEdit: (fieldKey: string, trigger: HTMLElement) => void;
}) {
  const fields = contract.fields.filter((field) => {
    const reference = getReferenceFieldContract(
      contract.viewSchemaId,
      field.fieldKey,
    );
    return (
      reference &&
      (!evidenceOnly || reference.targetRecordTypes.includes("evidence"))
    );
  });
  if (!fields.length)
    return (
      <p>
        {evidenceOnly
          ? "This record has no evidence reference field. Evidence linked through other records remains with those records."
          : "This record has no reference fields. Links from other records are managed on the referring record."}
      </p>
    );
  return (
    <>
      {evidenceOnly ? (
        <p>Evidence can be linked through these reference fields.</p>
      ) : null}
      <dl style={{ minInlineSize: 0 }}>
        {fields.map((field) => {
          const cell = row.cells[field.fieldKey];
          const action = field.readKind === "collection" ? "Manage" : "Edit";
          return (
            <div key={field.fieldKey} style={{ minInlineSize: 0 }}>
              <dt style={{ overflowWrap: "anywhere" }}>{field.label}</dt>
              <dd style={{ marginInlineStart: 0, overflowWrap: "anywhere" }}>
                {cell?.value === undefined
                  ? "Not available in this row."
                  : genericCellLabelForCell(
                      contract.viewSchemaId,
                      field.fieldKey,
                      cell,
                    )}
              </dd>
              <ReferenceDestinations
                contract={contract}
                field={field}
                cell={cell}
              />
              {field.patchWritable ? (
                <dd style={{ marginInlineStart: 0, minInlineSize: 0 }}>
                  <Button
                    tone="quiet"
                    disabled={!canEdit || !cell}
                    style={{ maxInlineSize: "100%", overflowWrap: "anywhere" }}
                    onClick={(event) =>
                      onEdit(field.fieldKey, event.currentTarget)
                    }
                  >
                    {action} {field.label}
                  </Button>
                </dd>
              ) : null}
            </div>
          );
        })}
      </dl>
    </>
  );
}

/** One Open control per related record of a reference field. A member
 * reference is not a record and offers none. */
function ReferenceDestinations({
  contract,
  field,
  cell,
}: {
  readonly contract: ViewContract;
  readonly field: { readonly directReferenceContractId: string | null };
  readonly cell: WorkbookInspectorReferenceCell | undefined;
}) {
  return inspectorRelatedRecords(field, cell).map((target) => (
    <dd
      key={target.recordId}
      style={{ marginInlineStart: 0, minInlineSize: 0 }}
    >
      <WorkbookInspectorRelatedRecordOpen
        config={contract.inspectorConfig}
        target={target}
      />
    </dd>
  ));
}
