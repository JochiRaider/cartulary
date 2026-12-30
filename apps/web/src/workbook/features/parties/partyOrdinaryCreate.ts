import type { OrdinaryCreateContribution } from "../ordinary/ordinaryCreateContract";
import { prepareOrdinaryCreateFields } from "../ordinary/prepareOrdinaryCreateFields";
/** Exact email/external-reference reuse and cross-key conflicts remain server owned. */
export const partyOrdinaryCreate: OrdinaryCreateContribution = {
  views: ["cartulary.view.parties.v1"],
  prepare: (contract, values, id) =>
    prepareOrdinaryCreateFields(contract, values, id),
};
