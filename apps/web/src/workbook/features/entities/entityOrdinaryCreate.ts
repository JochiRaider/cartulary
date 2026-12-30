import type { EntityRecordWriteBoundary } from "../../mutations/entityRecordWriteBoundary";
import type { OrdinaryCreateContribution } from "../ordinary/ordinaryCreateContract";
import { prepareOrdinaryCreateFields } from "../ordinary/prepareOrdinaryCreateFields";
export const entityOrdinaryCreate: OrdinaryCreateContribution = {
  views: ["cartulary.view.hosts.v1", "cartulary.view.identities.v1"],
  prepare: (contract, values, id) =>
    prepareOrdinaryCreateFields(contract, values, id),
};

export function createEntityOrdinaryCreate(
  writes: EntityRecordWriteBoundary,
): OrdinaryCreateContribution {
  return {
    ...entityOrdinaryCreate,
    accepted: (row) => writes.acceptVersion(row.record_id, row.row_version),
    reserve: (contract) =>
      writes.begin({
        recordIds: [],
        unknownEntityType:
          contract.viewSchemaId === "cartulary.view.hosts.v1"
            ? "host"
            : "identity",
      }),
  };
}
