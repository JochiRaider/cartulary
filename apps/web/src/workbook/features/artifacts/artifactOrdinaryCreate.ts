import type { OrdinaryCreateContribution } from "../ordinary/ordinaryCreateContract";
import { prepareOrdinaryCreateFields } from "../ordinary/prepareOrdinaryCreateFields";
export const artifactOrdinaryCreate: OrdinaryCreateContribution = {
  views: ["findings", "investigative_queries", "forensic_keywords"].map(
    (name) => `cartulary.view.${name}.v1`,
  ),
  prepare: (contract, values, id) =>
    prepareOrdinaryCreateFields(contract, values, id),
};
