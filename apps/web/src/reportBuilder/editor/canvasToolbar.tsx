// The canvas's tools in the ribbon (Design §13.2): insert a block, and the
// keyboard path for every canvas drag, as Block, Column and Row menus and a
// height choice for the selected block or the row the analyst works in.
// Moves that cannot go further stay focusable and do nothing, so focus is not
// lost at an edge; adds and deletes past a deck limit are refused by the edit
// with its reason.

import type { Slide } from "@cartulary/slide-kit";
import {
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderRowTestId,
  reportBuilderTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import { type ReactNode, useId } from "react";
import { FieldGroup, FieldLabel } from "../../shared/controls/controls";
import { MenuButton, type MenuItem } from "../MenuButton";
import type { BlockPlace } from "../model/deckEdits";
import {
  type BlockMove,
  blockMoveTarget,
  type ColumnPlace,
  columnResize,
} from "./canvasPlaces";
import { DimToggle, StepMenu, StepNavigation } from "./stepTools";
import { ToolButton } from "./ToolButton";

const shares = Array.from({ length: 12 }, (_, index) => index + 1);

/** A height: automatic, or a share from 1 to 12. */
function ShareSelect({
  label,
  testId,
  value,
  onChange,
}: {
  readonly label: string;
  readonly testId: StableTestId;
  readonly value: number | null;
  readonly onChange: (height: number | null) => void;
}) {
  const id = useId();
  return (
    <span className="rb-canvas-field">
      <FieldLabel htmlFor={id} row="command">
        {label}
      </FieldLabel>
      <select
        className="rb-select"
        data-testid={testId}
        id={id}
        onChange={(event) =>
          onChange(
            event.target.value === "auto" ? null : Number(event.target.value),
          )
        }
        value={value === null ? "auto" : String(value)}
      >
        <option value="auto">Automatic</option>
        {shares.map((share) => (
          <option key={share} value={String(share)}>
            {share}
          </option>
        ))}
      </select>
    </span>
  );
}

export type RowAction = "add" | "delete" | "move-earlier" | "move-later";
export type ColumnAction = RowAction | "grow" | "shrink";
export type InsertKind = "text" | "diagram" | "image";

interface CanvasToolsProps {
  readonly slide: Slide;
  readonly writable: boolean;
  /** The column the row and column menus act on. */
  readonly column: ColumnPlace;
  readonly block: { readonly id: string; readonly place: BlockPlace } | null;
  readonly steps: number;
  readonly shownStep: number;
  readonly onInsert: (kind: InsertKind) => void;
  readonly onRow: (action: RowAction) => void;
  readonly onRowHeight: (height: number | null) => void;
  readonly onColumn: (action: ColumnAction) => void;
  readonly onBlock: (action: BlockMove | "delete") => void;
  readonly onBlockHeight: (height: number | null) => void;
  /** Opens the drawer on the selected block's controls. */
  readonly onEditBlock: () => void;
  /**
   * Starts drawing editing of the selected diagram; null when no diagram is
   * selected. Unavailable while the drawing editor cannot read it.
   */
  readonly drawing: {
    readonly available: boolean;
    readonly onEdit: () => void;
  } | null;
  readonly onStep: (step: number) => void;
  /** Sets the selected block's step; 0 shows it always. */
  readonly onBlockStep: (step: number) => void;
  readonly onBlockDim: (dimmed: boolean) => void;
  /** More tools for the selected block, after Step and Dim. */
  readonly children?: ReactNode;
}

const blockMoveLabels: Readonly<Record<BlockMove, string>> = {
  "move-earlier": "Move up",
  "move-later": "Move down",
  "move-previous-column": "To previous column",
  "move-next-column": "To next column",
  "move-previous-row": "To row above",
  "move-next-row": "To row below",
};

export function CanvasTools({
  slide,
  writable,
  column,
  block,
  steps,
  shownStep,
  onInsert,
  onRow,
  onRowHeight,
  onColumn,
  onBlock,
  onBlockHeight,
  onEditBlock,
  drawing,
  onStep,
  onBlockStep,
  onBlockDim,
  children,
}: CanvasToolsProps) {
  const row = slide.rows[column.row];
  const width = row?.columns[column.column]?.width;
  const rowNumber = column.row + 1;
  const columnNumber = column.column + 1;
  const selected = block
    ? slide.rows[block.place.row]?.columns[block.place.column]?.blocks[
        block.place.index
      ]
    : undefined;
  const stepTools = (
    <StepNavigation onStep={onStep} shownStep={shownStep} steps={steps} />
  );
  if (!writable || !row || width === undefined) return stepTools;
  const rowId = (action: RowAction | "size") =>
    reportBuilderRowTestId(slide.slide_id, rowNumber, action);
  const columnId = (action: ColumnAction) =>
    reportBuilderColumnTestId(slide.slide_id, rowNumber, columnNumber, action);
  const blockItems: MenuItem[] =
    block && selected
      ? [
          ...(Object.keys(blockMoveLabels) as BlockMove[]).map((move) => ({
            key: move,
            label: blockMoveLabels[move],
            enabled: blockMoveTarget(slide, block.place, move) !== null,
            testId: reportBuilderBlockTestId(block.id, move),
            onSelect: () => onBlock(move),
          })),
          {
            key: "delete",
            label: "Delete block",
            testId: reportBuilderBlockTestId(block.id, "delete"),
            onSelect: () => onBlock("delete"),
          },
        ]
      : [];
  const columnItems: MenuItem[] = [
    {
      key: "shrink",
      label: "Narrower",
      enabled: columnResize(slide, column, -1) !== null,
      testId: columnId("shrink"),
      onSelect: () => onColumn("shrink"),
    },
    {
      key: "grow",
      label: "Wider",
      enabled: columnResize(slide, column, 1) !== null,
      testId: columnId("grow"),
      onSelect: () => onColumn("grow"),
    },
    {
      key: "move-earlier",
      label: "Move left",
      enabled: column.column > 0,
      testId: columnId("move-earlier"),
      onSelect: () => onColumn("move-earlier"),
    },
    {
      key: "move-later",
      label: "Move right",
      enabled: column.column < row.columns.length - 1,
      testId: columnId("move-later"),
      onSelect: () => onColumn("move-later"),
    },
    {
      key: "add",
      label: "Add column",
      testId: columnId("add"),
      onSelect: () => onColumn("add"),
    },
    {
      key: "delete",
      label: "Delete column",
      testId: columnId("delete"),
      onSelect: () => onColumn("delete"),
    },
  ];
  const rowItems: MenuItem[] = [
    {
      key: "move-earlier",
      label: "Move up",
      enabled: column.row > 0,
      testId: rowId("move-earlier"),
      onSelect: () => onRow("move-earlier"),
    },
    {
      key: "move-later",
      label: "Move down",
      enabled: column.row < slide.rows.length - 1,
      testId: rowId("move-later"),
      onSelect: () => onRow("move-later"),
    },
    {
      key: "add",
      label: "Add row",
      testId: rowId("add"),
      onSelect: () => onRow("add"),
    },
    {
      key: "delete",
      label: "Delete row",
      testId: rowId("delete"),
      onSelect: () => onRow("delete"),
    },
  ];
  return (
    <>
      <FieldGroup aria-label="Insert" className="rb-ribbon-group">
        <ToolButton
          icon="text"
          label="Text"
          onPress={() => onInsert("text")}
          testId={reportBuilderTestId("block-add-text")}
        />
        <ToolButton
          icon="diagram"
          label="Diagram"
          onPress={() => onInsert("diagram")}
          testId={reportBuilderTestId("block-add-diagram")}
        />
        <ToolButton
          icon="image"
          label="Image"
          onPress={() => onInsert("image")}
          testId={reportBuilderTestId("block-add-image")}
        />
      </FieldGroup>
      <FieldGroup aria-label="Arrange" className="rb-ribbon-group">
        <MenuButton
          enabled={blockItems.length > 0}
          icon="slide_block"
          items={blockItems}
          label="Block"
          menuLabel="Selected block"
          testId={reportBuilderTestId("block-menu")}
        />
        <MenuButton
          icon="slide_column"
          items={columnItems}
          label="Column"
          menuLabel={`Column ${columnNumber} of ${row.columns.length}, ${width}/12 wide`}
          testId={reportBuilderTestId("column-menu")}
        />
        <MenuButton
          icon="slide_row"
          items={rowItems}
          label="Row"
          menuLabel={`Row ${rowNumber} of ${slide.rows.length}`}
          testId={reportBuilderTestId("row-menu")}
        />
        {block && selected ? (
          <ShareSelect
            label="Block height"
            onChange={onBlockHeight}
            testId={reportBuilderBlockTestId(block.id, "height")}
            value={selected.height}
          />
        ) : (
          <ShareSelect
            label="Row height"
            onChange={onRowHeight}
            testId={rowId("size")}
            value={row.height}
          />
        )}
        <ToolButton
          enabled={block !== null}
          icon="edit_block"
          label="Edit block"
          onPress={onEditBlock}
          testId={reportBuilderTestId("block-open")}
        />
        {drawing === null ? null : (
          <ToolButton
            enabled={drawing.available}
            icon="edit_drawing"
            label="Edit drawing"
            onPress={drawing.onEdit}
            testId={reportBuilderTestId("drawing-edit")}
          />
        )}
      </FieldGroup>
      <FieldGroup aria-label="Steps and dimming" className="rb-ribbon-group">
        <StepMenu
          current={selected?.step ?? null}
          enabled={selected !== undefined}
          onChoose={onBlockStep}
          slide={slide}
          subject="the selected block"
          testId={reportBuilderTestId("step-menu")}
        />
        <DimToggle
          enabled={selected !== undefined}
          onToggle={() => onBlockDim(!(selected?.dimmed ?? false))}
          pressed={selected?.dimmed ?? false}
          testId={reportBuilderTestId("dim")}
        />
      </FieldGroup>
      {children}
      {stepTools}
    </>
  );
}
