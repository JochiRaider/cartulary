import {
  type Color,
  colors,
  type ImageBlock,
  type Slide,
} from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { useId, useState } from "react";
import { useBuilder } from "../builderContext";
import type { DeckEdit } from "../model/DeckController";
import {
  setImageAlt,
  setImageBadge,
  setImageCaption,
  setImageCrop,
} from "../model/deckEdits";
import {
  type ImageViewState,
  type SlideViewReport,
  withheldImageMessages,
} from "../view/slideViewController";
import { BlockPreview } from "./BlockPreview";
import { addCover, newCover, removeCover, setCover } from "./blockEdits";
import { ImageAreaFields } from "./ImageAreaFields";
import { onGrid, useImageGrid, wholeImage } from "./imageGrid";
import { colorNames } from "./imageParts";
import { useImageAdoption } from "./useImageAdoption";

const cropTestIds = {
  x: reportBuilderTestId("crop-x"),
  y: reportBuilderTestId("crop-y"),
  w: reportBuilderTestId("crop-width"),
  h: reportBuilderTestId("crop-height"),
};

/**
 * The drawer's view of an image: its own drawing once that has settled,
 * else the slide's.
 */
function imageState(
  own: SlideViewReport | null,
  slide: SlideViewReport | null,
  blockId: string,
): ImageViewState | null {
  const mine = own?.images.get(blockId);
  if (mine && mine.state !== "loading") return mine;
  return slide?.images.get(blockId) ?? mine ?? null;
}

type ImageControlsProps = {
  readonly slide: Slide;
  readonly block: ImageBlock;
  readonly report: SlideViewReport | null;
  readonly edit: (edit: DeckEdit) => boolean;
  readonly notice: (message: string) => void;
  readonly onReplaceImage: (blockId: string) => void;
};

/**
 * An image block's evidence record, words, crop and covers (design §13.2;
 * Report Composition §10). The picture shows the crop and covers applied;
 * a file Evidence does not show is replaced by Evidence's reason.
 */
export function ImageControls(props: ImageControlsProps) {
  const { slide, block, report, onReplaceImage, edit } = props;
  const adopt = useImageAdoption(edit);
  const { slideView } = useBuilder();
  const blockId = block.block_id;
  const body = block.image;
  const [ownReport, setOwnReport] = useState<SlideViewReport | null>(null);
  const state = imageState(ownReport, report, blockId);
  const withheld = state?.state === "withheld" ? state.reason : null;
  return (
    <div className="rb-block-section">
      <BlockPreview
        block={block}
        hidden={withheld !== null}
        label={body.alt === "" ? "Image" : body.alt}
        onReport={setOwnReport}
        slideId={slide.slide_id}
        testId={reportBuilderTestId("image-drawing")}
      />
      {withheld !== null ? (
        <p className="rb-caution">
          Image withheld. {withheldImageMessages[withheld]}
        </p>
      ) : null}
      {withheld === "temporary" ? (
        <button
          className="rb-button"
          type="button"
          onClick={() =>
            slideView.images.forget(new Set([body.evidence_record_id]))
          }
        >
          Retry image
        </button>
      ) : null}
      {state?.state === "withheld" && state.reason === "file_changed" ? (
        <div className="rb-toolbar">
          <button
            className="rb-button"
            data-testid={reportBuilderTestId("image-use-new-file")}
            onClick={() => void adopt(block, state.fileSha256)}
            type="button"
          >
            Use the new file
          </button>
        </div>
      ) : null}
      <div className="rb-block-field">
        <span className="rb-muted">Evidence record</span>
        <span className="rb-block-record">{body.evidence_record_id}</span>
      </div>
      <div className="rb-toolbar">
        <button
          className="rb-button"
          onClick={() => onReplaceImage(blockId)}
          type="button"
        >
          Replace image
        </button>
      </div>
      <ImageWords {...props} />
      <ImageAreas {...props} />
    </div>
  );
}

/** Alt text, caption and badge, each saved as it is typed. */
function ImageWords({ block, edit }: ImageControlsProps) {
  const id = useId();
  const blockId = block.block_id;
  const { alt, caption, badge } = block.image;
  // The color a badge gets once it has a label.
  const [color, setColor] = useState<Color>(badge?.color ?? "red");
  const shownColor = badge?.color ?? color;
  return (
    <>
      <div className="rb-block-field">
        <label htmlFor={`${id}-alt`}>Alt text</label>
        <input
          className="rb-input"
          id={`${id}-alt`}
          onChange={(event) =>
            edit((document) =>
              setImageAlt(document, blockId, event.target.value),
            )
          }
          type="text"
          value={alt}
        />
      </div>
      <div className="rb-block-field">
        <label htmlFor={`${id}-caption`}>Caption</label>
        <input
          className="rb-input"
          id={`${id}-caption`}
          onChange={(event) =>
            edit((document) =>
              setImageCaption(document, blockId, event.target.value),
            )
          }
          type="text"
          value={caption}
        />
      </div>
      <div className="rb-block-pair">
        <div className="rb-block-field">
          <label htmlFor={`${id}-badge`}>Badge</label>
          <input
            className="rb-input"
            id={`${id}-badge`}
            onChange={(event) => {
              const label = event.target.value;
              edit((document) =>
                setImageBadge(
                  document,
                  blockId,
                  label === "" ? null : { label, color: shownColor },
                ),
              );
            }}
            type="text"
            value={badge?.label ?? ""}
          />
        </div>
        <div className="rb-block-field">
          <label htmlFor={`${id}-badge-color`}>Badge color</label>
          <select
            className="rb-select"
            id={`${id}-badge-color`}
            onChange={(event) => {
              const next = event.target.value as Color;
              setColor(next);
              if (badge !== null)
                edit((document) =>
                  setImageBadge(document, blockId, {
                    label: badge.label,
                    color: next,
                  }),
                );
            }}
            value={shownColor}
          >
            {colors.map((option) => (
              <option key={option} value={option}>
                {colorNames[option]}
              </option>
            ))}
          </select>
        </div>
      </div>
    </>
  );
}

/** The crop and the covers, in the image's stored pixel grid. */
function ImageAreas({ block, edit, notice }: ImageControlsProps) {
  const blockId = block.block_id;
  const { crop, covers } = block.image;
  const { grid, retry } = useImageGrid(block.image);
  // Reset also clears a crop typed only in part.
  const [cropFields, setCropFields] = useState(0);
  const shownCrop = crop ?? (grid === null ? null : wholeImage(grid));
  return (
    <>
      <fieldset className="rb-block-group">
        <legend>Crop</legend>
        {retry ? (
          <button className="rb-button" type="button" onClick={retry}>
            Grid temporarily unavailable. Retry crop controls
          </button>
        ) : null}
        <ImageAreaFields
          area={shownCrop}
          grid={grid}
          key={cropFields}
          onArea={(area) =>
            edit((document) => setImageCrop(document, blockId, area))
          }
          onInvalid={notice}
          testIds={cropTestIds}
        />
        <div className="rb-toolbar">
          <button
            className="rb-button"
            data-testid={reportBuilderTestId("crop-reset")}
            onClick={() => {
              if (
                crop === null ||
                edit((document) => setImageCrop(document, blockId, null))
              )
                setCropFields((count) => count + 1);
            }}
            type="button"
          >
            Reset
          </button>
        </div>
      </fieldset>
      <fieldset className="rb-block-group">
        <legend>Covers</legend>
        {covers.length > 0 ? (
          <ol className="rb-block-covers">
            {covers.map((cover, index) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: Covers have no identity of their own; a cover is its place in the list.
              <li key={index}>
                <fieldset className="rb-block-group">
                  <legend>Cover {index + 1}</legend>
                  <ImageAreaFields
                    area={cover}
                    grid={grid}
                    onArea={(area) => edit(setCover(blockId, index, area))}
                    onInvalid={notice}
                  />
                  <div className="rb-toolbar">
                    <button
                      aria-label={`Remove cover ${index + 1}`}
                      className="rb-button rb-button--quiet"
                      onClick={() => edit(removeCover(blockId, index))}
                      type="button"
                    >
                      Remove
                    </button>
                  </div>
                </fieldset>
              </li>
            ))}
          </ol>
        ) : null}
        <div className="rb-toolbar">
          <button
            className="rb-button"
            onClick={() =>
              edit(addCover(blockId, onGrid(newCover(crop), grid)))
            }
            type="button"
          >
            Add cover
          </button>
        </div>
      </fieldset>
    </>
  );
}
