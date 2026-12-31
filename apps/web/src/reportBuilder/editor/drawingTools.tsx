// The ribbon's drawing tools while a flowchart is edited as a drawing (Design
// §13.2): add box, add group, connect, label, shape, color, line and delete
// act on the focused box, group or arrow, each as one change; the step and dim
// tools, given as children, act on the selection. Shape sets a box's shape or
// gives it one icon of the deck icon list (Report Composition REQ-RC-119),
// each listed by its glyph and its name, or takes its icon away. Connect
// offers an arrow
// from the first selected box to the second, then lists the other boxes, the
// keyboard path for dragging from a box's connector.
// Arrange automatically takes away every hand placement of the block; Done
// leaves drawing editing. A tool that cannot act on the focused part stays
// listed and is announced as unavailable.

import {
  type ArrowColor,
  type BoxColor,
  type DeckIconName,
  deckIconNames,
  type FlowArrow,
  type Flowchart,
  type FlowHead,
  type FlowLineStyle,
  type FlowShape,
} from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";

import type { ReactNode } from "react";
import { FieldGroup } from "../../shared/controls/controls";
import { MenuButton, type MenuEntry } from "../../shared/controls/MenuButton";
import { DeckIconGlyph } from "./DeckIconGlyph";
import type { DrawingAction } from "./drawingEdits";
import type { DrawingPart } from "./drawingGeometry";
import { ToolButton } from "./ToolButton";

const shapeNames: Readonly<Record<FlowShape, string>> = {
  round: "Rounded rectangle",
  square: "Rectangle",
  stadium: "Pill",
  subroutine: "Rectangle with side bars",
  cylinder: "Cylinder",
  circle: "Circle",
  doublecircle: "Double circle",
  diamond: "Diamond",
  hexagon: "Hexagon",
  lean_right: "Parallelogram",
  lean_left: "Parallelogram leaning left",
  trapezoid: "Trapezoid",
  inv_trapezoid: "Upside-down trapezoid",
  odd: "Flag",
};

// What each icon of the deck icon list is called in the Shape menu.
const iconNames: Readonly<Record<DeckIconName, string>> = {
  server: "Server icon",
  workstation: "Workstation icon",
  laptop: "Laptop icon",
  phone: "Phone icon",
  printer: "Printer icon",
  camera: "Camera icon",
  container: "Container icon",
  controller: "Controller icon",
  storage: "Storage icon",
  usb: "USB icon",
  internet: "Internet icon",
  cloud: "Cloud icon",
  firewall: "Firewall icon",
  router: "Router icon",
  switch: "Switch icon",
  wifi: "Wi-Fi icon",
  vpn: "VPN icon",
  user: "User icon",
  group: "Group icon",
  admin: "Admin icon",
  "service-account": "Service account icon",
  attacker: "Attacker icon",
  mail: "Mail icon",
  database: "Database icon",
  file: "File icon",
  folder: "Folder icon",
  backup: "Backup icon",
  web: "Web icon",
  api: "API icon",
  chat: "Chat icon",
  key: "Key icon",
  lock: "Lock icon",
  certificate: "Certificate icon",
  shield: "Shield icon",
  alert: "Alert icon",
  script: "Script icon",
  terminal: "Terminal icon",
  malware: "Malware icon",
  "command-and-control": "Command and control icon",
  building: "Building icon",
};

const boxColorNames: Readonly<Record<BoxColor, string>> = {
  red: "Red",
  blue: "Blue",
  navy: "Navy",
  grey: "Grey",
  dashed: "Dashed outline",
};

const arrowColorNames: Readonly<Record<ArrowColor, string>> = {
  red: "Red",
  blue: "Blue",
  navy: "Navy",
  grey: "Grey",
};

/** A name table's entries, in its order, with their keys' type. */
const entries = <K extends string>(names: Readonly<Record<K, string>>) =>
  Object.entries(names) as [K, string][];

/** A box's name in menus: its label, or its ID when it has none. */
export const boxName = (chart: Flowchart, id: string) => {
  const label = chart.boxes.find((box) => box.id === id)?.label ?? "";
  const shown = label.replaceAll("\n", " ").trim();
  return shown === "" ? id : shown;
};

/** The group a box added now joins: the focused group, or the box's own. */
function groupFor(chart: Flowchart, part: DrawingPart | null): string | null {
  if (part?.kind === "group") return part.id;
  if (part?.kind === "box")
    return chart.boxes.find((box) => box.id === part.id)?.group ?? null;
  return null;
}

function lineItems(
  arrow: FlowArrow | undefined,
  act: (action: DrawingAction) => void,
): MenuEntry[] {
  const style = (
    key: string,
    label: string,
    line: FlowLineStyle,
    head: FlowHead,
    bothEnds: boolean,
    reverse = false,
  ): MenuEntry => ({
    key,
    label,
    enabled: arrow !== undefined,
    onSelect: () => {
      if (arrow !== undefined)
        act({
          kind: "line",
          arrow: arrow.index,
          line,
          head,
          bothEnds,
          reverse,
        });
    },
  });
  const line = arrow?.line === "invisible" ? "solid" : (arrow?.line ?? "solid");
  const head = arrow?.head === "none" ? "arrow" : (arrow?.head ?? "arrow");
  return [
    style("solid", "Solid line", "solid", head, arrow?.bothEnds ?? false),
    style("dotted", "Dotted line", "dotted", head, arrow?.bothEnds ?? false),
    style("thick", "Thick line", "thick", head, arrow?.bothEnds ?? false),
    style("end", "Arrowhead at the end", line, "arrow", false),
    // Mermaid draws a lone arrowhead only at an arrow's end, so the arrow
    // turns around to put it at the start.
    style("start", "Arrowhead at the start", line, "arrow", false, true),
    style("both", "Arrowheads at both ends", line, "arrow", true),
    style("none", "No arrowheads", line, "none", false),
  ];
}

export function DrawingTools({
  chart,
  part,
  selectedBoxes,
  placed,
  onAction,
  onLabel,
  onArrange,
  onDone,
  children,
}: {
  readonly chart: Flowchart;
  /** The focused box, group or arrow, which the tools act on. */
  readonly part: DrawingPart | null;
  /** The selected boxes, in the order chosen. */
  readonly selectedBoxes: readonly string[];
  /** The block has hand placements to take away. */
  readonly placed: boolean;
  readonly onAction: (action: DrawingAction) => void;
  /** Opens the part's label for typing in place. */
  readonly onLabel: (part: DrawingPart) => void;
  readonly onArrange: () => void;
  readonly onDone: () => void;
  /** Tools placed before the layout tools. */
  readonly children?: ReactNode;
}) {
  const box = part?.kind === "box" ? part.id : null;
  const arrow =
    part?.kind === "arrow"
      ? chart.arrows.find((item) => item.index === part.index)
      : undefined;
  const [first, second] = selectedBoxes;
  const selectionItems: MenuEntry[] =
    first !== undefined && second !== undefined
      ? [
          {
            key: "selection",
            label: `From ${boxName(chart, first)} to ${boxName(chart, second)}`,
            onSelect: () =>
              onAction({
                kind: "connect",
                from: first,
                to: second,
                label: "",
                copied: [],
              }),
          },
        ]
      : [];
  const connectItems: MenuEntry[] = chart.boxes
    .filter((other) => other.id !== box)
    .map((other) => ({
      key: other.id,
      label: `To ${boxName(chart, other.id)}`,
      enabled: box !== null,
      onSelect: () => {
        if (box !== null)
          onAction({
            kind: "connect",
            from: box,
            to: other.id,
            label: "",
            copied: [],
          });
      },
    }));
  const hasIcon =
    box !== null &&
    chart.boxes.some((found) => found.id === box && found.icon !== null);
  // The shapes, then the deck icon list in its own order, then No icon.
  const shapeItems: MenuEntry[] = [
    ...entries(shapeNames).map(([shape, label]) => ({
      key: shape,
      label,
      enabled: box !== null,
      onSelect: () => {
        if (box !== null) onAction({ kind: "shape", box, shape });
      },
    })),
    ...deckIconNames.map((icon) => ({
      key: `icon:${icon}`,
      label: iconNames[icon],
      glyph: <DeckIconGlyph name={icon} />,
      enabled: box !== null,
      onSelect: () => {
        if (box !== null) onAction({ kind: "icon", box, icon });
      },
    })),
    {
      key: "icon:none",
      label: "No icon",
      enabled: hasIcon,
      onSelect: () => {
        if (box !== null && hasIcon)
          onAction({ kind: "icon", box, icon: null });
      },
    },
  ];
  const colorItems: MenuEntry[] =
    arrow !== undefined
      ? [
          ...entries(arrowColorNames).map(([color, label]) => ({
            key: color,
            label,
            onSelect: () =>
              onAction({ kind: "arrow_color", arrow: arrow.index, color }),
          })),
          {
            key: "none",
            label: "No color",
            onSelect: () =>
              onAction({
                kind: "arrow_color",
                arrow: arrow.index,
                color: null,
              }),
          },
        ]
      : [
          ...entries(boxColorNames).map(([color, label]) => ({
            key: color,
            label,
            enabled: box !== null,
            onSelect: () => {
              if (box !== null) onAction({ kind: "box_color", box, color });
            },
          })),
          {
            key: "none",
            label: "No color",
            enabled: box !== null,
            onSelect: () => {
              if (box !== null)
                onAction({ kind: "box_color", box, color: null });
            },
          },
        ];
  return (
    <>
      <FieldGroup aria-label="Drawing tools" className="rb-ribbon-group">
        <ToolButton
          icon="add_box"
          label="Add box"
          onPress={() =>
            onAction({
              kind: "add_box",
              label: "New box",
              group: groupFor(chart, part),
              at: null,
              copied: [],
            })
          }
          testId={reportBuilderTestId("drawing-add-box")}
        />
        <ToolButton
          enabled={box !== null}
          icon="add_group"
          label="Add group"
          onPress={() => {
            if (box !== null) onAction({ kind: "add_group", box });
          }}
          testId={reportBuilderTestId("drawing-add-group")}
        />
        <MenuButton
          enabled={
            selectionItems.length > 0 ||
            (box !== null && connectItems.length > 0)
          }
          icon="connect"
          items={[...selectionItems, ...connectItems]}
          label="Connect"
          menuLabel={
            box === null ? "Connect" : `Connect ${boxName(chart, box)}`
          }
          testId={reportBuilderTestId("drawing-connect")}
        />
        <ToolButton
          enabled={part !== null}
          icon="label"
          label="Label"
          onPress={() => {
            if (part !== null) onLabel(part);
          }}
          testId={reportBuilderTestId("drawing-label")}
        />
        <MenuButton
          enabled={box !== null}
          icon="shape"
          items={shapeItems}
          label="Shape"
          testId={reportBuilderTestId("drawing-shape")}
        />
        <MenuButton
          enabled={box !== null || arrow !== undefined}
          icon="color"
          items={colorItems}
          label="Color"
          testId={reportBuilderTestId("drawing-color")}
        />
        <MenuButton
          enabled={arrow !== undefined}
          icon="line_style"
          items={lineItems(arrow, onAction)}
          label="Line"
          testId={reportBuilderTestId("drawing-line")}
        />
        <ToolButton
          enabled={part !== null}
          icon="delete"
          label="Delete"
          onPress={() => {
            if (part !== null) onAction({ kind: "delete", part });
          }}
          testId={reportBuilderTestId("drawing-delete")}
        />
      </FieldGroup>
      {children}
      <FieldGroup aria-label="Drawing layout" className="rb-ribbon-group">
        <ToolButton
          enabled={placed}
          icon="arrange_automatically"
          label="Arrange automatically"
          onPress={onArrange}
          testId={reportBuilderTestId("drawing-arrange")}
        />
        <ToolButton
          icon="done"
          label="Done"
          onPress={onDone}
          testId={reportBuilderTestId("drawing-done")}
        />
      </FieldGroup>
    </>
  );
}
