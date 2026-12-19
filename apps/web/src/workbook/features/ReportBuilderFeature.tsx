import {
  ReportBuilderWorkspace,
  type ReportBuilderWorkspaceProps,
} from "../../reportBuilder/ReportBuilderWorkspace";

/** Loaded only when the authorized Report builder workspace is selected. */
export function ReportBuilderFeature(props: ReportBuilderWorkspaceProps) {
  return <ReportBuilderWorkspace {...props} />;
}
