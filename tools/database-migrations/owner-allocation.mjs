// One authored migration-owner allocation shared by generation and validation.
export const ownersByVersion = new Map([
  [1, "database_migrations"], [2, "auth"], [3, "incidents"], [4, "recovery"],
  [5, "deployment_admin"], [6, "platform_jobs"], [7, "records"], [8, "revisions"],
  [9, "parties"], [10, "timeline"], [11, "entities"], [12, "indicators"],
  [13, "assessments"], [14, "links"], [15, "tasksdecisions"], [16, "artifacts"],
  [17, "evidence"], [18, "savedviews"], [19, "imports"], [20, "networkflow"],
  [21, "projections"], [22, "graphprojection"], [23, "reporting"],
  [24, "reportcomposition"], [25, "incidentbundles"], [26, "reference_data"],
  [27, "extensions"], [28, "audit"], [29, "collaboration"], [30, "links"],
  [31, "networkflow"], [32, "reference_data"], [33, "reference_data"],
  [34, "reference_data"], [35, "deployment_admin"], [36, "imports"],
  [37, "imports"], [38, "networkflow"], [39, "recovery"],
  [40, "recovery"], [41, "deployment_admin"], [42, "recovery"],
  [43, "deployment_admin"], [44, "entities"], [45, "parties"],
  [46, "entities"], [47, "incidentbundles"], [48, "incidentbundles"],
  [49, "incidentbundles"], [50, "reportcomposition"], [51, "reportcomposition"],
  [52, "reportcomposition"],
]);
