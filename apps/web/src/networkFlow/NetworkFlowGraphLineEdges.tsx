import type { CSSProperties } from "react";
import { MenuItem } from "../shared/controls/controls";
import { dataTableTechnicalCellClassName } from "../shared/dataTable";
import type { GraphDrawingLine } from "./graphDrawing/graphDrawingModel";
import {
  graphScalar,
  graphTableClassName,
} from "./NetworkFlowExplorationLists";
import type { NetworkFlowGraphSelector } from "./networkFlowClient";

/**
 * The edges that one line of the drawing stands for, each with its Select
 * control (Design §13.1). A host's drawer shows it for a pressed line of
 * several edges.
 */
export function NetworkFlowGraphLineEdges({
  line,
  temporal,
  onSelect,
}: {
  readonly line: GraphDrawingLine;
  /** Whether the edges' row counts are those of one bucket. */
  readonly temporal: boolean;
  readonly onSelect: (selector: NetworkFlowGraphSelector) => void;
}) {
  return (
    <div style={lineEdgesStyle}>
      <table className={graphTableClassName}>
        <thead>
          <tr>
            <th>Edge</th>
            <th>{temporal ? "Bucket rows" : "Query-wide rows"}</th>
            <th>Select</th>
          </tr>
        </thead>
        <tbody>
          {line.edges.map((entry) => (
            <tr key={entry.object.edge_id}>
              <td className={dataTableTechnicalCellClassName}>{entry.label}</td>
              <td className={dataTableTechnicalCellClassName}>
                {graphScalar(entry.object.properties.flow_row_count)}
              </td>
              <td>
                <MenuItem
                  aria-label={`Select edge ${entry.label}`}
                  onClick={() => onSelect(entry.selector)}
                >
                  Select edge
                </MenuItem>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

const lineEdgesStyle = {
  minBlockSize: 0,
  minInlineSize: 0,
  overflow: "auto",
} satisfies CSSProperties;
