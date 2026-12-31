// The ribbon's tools for the selected image (Design §13.2): Highlight, Arrow,
// Label and Cover. A pointer click turns a tool on, and a drag across the
// picture then draws it; from the keyboard a tool adds its part, focused, in
// the middle of the image. Color, Step and Delete act on the selected mark
// or cover. Escape on a tool that is on turns it off. While the image is not
// drawn, every tool stays listed and is announced as unavailable.

import { colors, type ImageBody, type Slide } from "@cartulary/slide-kit";
import {
  reportBuilderTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import { FieldGroup } from "../../shared/controls/controls";
import type { IconId } from "../../shared/controls/icons";

import { MenuButton, type MenuEntry } from "../../shared/controls/MenuButton";
import {
  colorNames,
  type ImagePart,
  type ImageTool,
  partName,
  toolNames,
} from "./imageParts";
import { StepMenu } from "./stepTools";
import { ToolButton, ToolToggle } from "./ToolButton";

const toolTestIds: Readonly<Record<ImageTool, StableTestId>> = {
  box: reportBuilderTestId("image-highlight"),
  arrow: reportBuilderTestId("image-arrow"),
  label: reportBuilderTestId("image-label"),
  cover: reportBuilderTestId("image-cover"),
};

const toolIcons: Readonly<Record<ImageTool, IconId>> = {
  box: "highlight",
  arrow: "arrow_mark",
  label: "label",
  cover: "cover",
};

const tools: readonly ImageTool[] = ["box", "arrow", "label", "cover"];

export function ImageTools({
  available = true,
  slide,
  body,
  part,
  tool,
  onTool,
  onAdd,
  onColor,
  onStep,
  onDelete,
}: {
  /**
   * False while the image is loading or withheld: the tools are announced as
   * unavailable, and the caller's handlers do nothing.
   */
  readonly available?: boolean;
  readonly slide: Slide;
  readonly body: ImageBody;
  /** The selected mark or cover, which Color, Step and Delete act on. */
  readonly part: ImagePart | null;
  /** The tool a drag across the picture draws with, if any. */
  readonly tool: ImageTool | null;
  readonly onTool: (tool: ImageTool | null) => void;
  /** Adds a part in the middle of the image, from the keyboard. */
  readonly onAdd: (tool: ImageTool) => void;
  readonly onColor: (color: (typeof colors)[number]) => void;
  readonly onStep: (step: number) => void;
  readonly onDelete: () => void;
}) {
  const mark = part?.kind === "mark" ? body.marks[part.index] : undefined;
  const colorItems: MenuEntry[] = colors.map((color) => ({
    key: color,
    label: colorNames[color],
    checked: mark?.color === color,
    onSelect: () => onColor(color),
  }));
  const subject = part === null ? "the selected mark" : partName(body, part);
  return (
    <FieldGroup aria-label="Marks and covers" className="rb-ribbon-group">
      {tools.map((each) => (
        <ToolToggle
          enabled={available}
          icon={toolIcons[each]}
          key={each}
          label={toolNames[each]}
          pressed={tool === each}
          testId={toolTestIds[each]}
          onClick={(event) => {
            // A keyboard press reports no pointer clicks.
            if (event.detail === 0) onAdd(each);
            else onTool(tool === each ? null : each);
          }}
          onKeyDown={(event) => {
            if (event.key !== "Escape" || tool !== each) return;
            event.preventDefault();
            event.stopPropagation();
            onTool(null);
          }}
        />
      ))}
      <MenuButton
        enabled={mark !== undefined}
        icon="color"
        items={colorItems}
        label="Color"
        menuLabel={`Color of ${subject}`}
        testId={reportBuilderTestId("image-color")}
      />
      <StepMenu
        current={mark?.step ?? null}
        enabled={mark !== undefined}
        onChoose={onStep}
        slide={slide}
        subject={subject}
        testId={reportBuilderTestId("image-step")}
      />
      <ToolButton
        enabled={part !== null}
        icon="delete"
        label="Delete"
        onPress={onDelete}
        testId={reportBuilderTestId("image-delete")}
      />
    </FieldGroup>
  );
}
