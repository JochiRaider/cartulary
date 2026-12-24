import {
  draftRowCreateButtonTestId,
  timelineDraftEvidenceAttachSectionTestId,
  timelineDraftEvidenceFileInputTestId,
} from "@cartulary/ui-contracts";
import type { CSSProperties, MouseEvent as ReactMouseEvent } from "react";
import { IconButton } from "../../../shared/controls/controls";
import { Icon } from "../../../shared/controls/icons";
import { useEvidenceFilePicker } from "../../features/evidence/EvidenceAttachmentEntry";
import type { TimelineFileSource } from "../../features/evidence/timelineFileOperation";
import { captureTimelineFileSource } from "../models/timelineEvidenceAttachmentPlan";
import type { WorkbookRow } from "../models/timelineRowModel";

export function DraftRowCreateButton({
  onCreate,
  onFilesSelected,
  row,
}: {
  readonly onCreate: (row: WorkbookRow) => void;
  readonly onFilesSelected?: (
    source: TimelineFileSource,
    files: readonly File[],
  ) => void;
  readonly row: WorkbookRow;
}) {
  const source = captureTimelineFileSource(row);
  const picker = useEvidenceFilePicker(
    (files) => onFilesSelected?.(source, files),
    row.pendingSignature !== null,
  );
  const handleCreateClick = (event: ReactMouseEvent<HTMLButtonElement>) => {
    if (event.currentTarget.disabled || event.button !== 0) return;
    event.stopPropagation();
    onCreate(row);
  };
  const openDraftEvidencePicker = (
    event: ReactMouseEvent<HTMLButtonElement>,
  ) => {
    if (event.currentTarget.disabled) return;
    event.preventDefault();
    event.stopPropagation();
    picker.open();
  };

  return (
    <span
      data-testid={timelineDraftEvidenceAttachSectionTestId()}
      style={draftRowActionsStyle}
    >
      <IconButton
        label="Create timeline row"
        data-testid={draftRowCreateButtonTestId()}
        disabled={row.pendingSignature !== null}
        style={draftRowCreateButtonStyle}
        onClick={handleCreateClick}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            // Keep gutter keys out of grid navigation; native activation clicks.
            event.stopPropagation();
          }
        }}
        onMouseDown={(event) => {
          // Preserve authoring focus so blur cannot submit before activation.
          event.preventDefault();
          event.stopPropagation();
        }}
        onMouseUp={(event) => {
          if (event.button === 0) return;
          // Native middle-release paste targets the authoring control kept focused.
          event.preventDefault();
          event.stopPropagation();
        }}
      >
        <Icon id="add_row" size={12} />
      </IconButton>
      {onFilesSelected ? (
        <>
          <IconButton
            data-grid-editor-external-action="true"
            label="Attach evidence to draft timeline row"
            disabled={row.pendingSignature !== null}
            style={draftRowCreateButtonStyle}
            onClick={openDraftEvidencePicker}
            onMouseDown={(event) => {
              event.preventDefault();
              event.stopPropagation();
            }}
          >
            <Icon id="evidence_attach" size={12} />
          </IconButton>
          <input
            ref={picker.input}
            aria-label="Attach evidence to draft timeline row"
            data-testid={timelineDraftEvidenceFileInputTestId()}
            disabled={row.pendingSignature !== null}
            style={{ display: "none" }}
            type="file"
            accept="image/*,.txt,.pdf,text/plain,application/pdf"
            onClick={picker.capture}
          />
        </>
      ) : null}
    </span>
  );
}

// Layout only: both gutter controls are squares of the draft row's height.
const draftRowCreateButtonStyle = {
  inlineSize: "1.4rem",
  blockSize: "1.4rem",
  minInlineSize: "1.4rem",
  minBlockSize: 0,
};

const draftRowActionsStyle = {
  display: "inline-grid",
  gridTemplateColumns: "repeat(2, 1.4rem)",
  gap: "0.2rem",
  alignItems: "center",
  justifyContent: "center",
} satisfies CSSProperties;
