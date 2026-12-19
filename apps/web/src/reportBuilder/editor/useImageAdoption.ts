import type { ImageBlock } from "@cartulary/slide-kit";
import { useLayoutEffect, useRef } from "react";
import { useBuilder } from "../builderContext";
import type { DeckEdit } from "../model/DeckController";
import { adoptImageFile } from "../model/deckEdits";
import { withheldImageMessages } from "../view/slideViewController";

// Both commands confirm exactly the offered file. A changed decision
// updates the workspace, but needs a new choice from the analyst.
export function useImageAdoption(edit: (change: DeckEdit) => boolean) {
  const {
    slideView: { images },
    announce,
  } = useBuilder();
  const pending = useRef<{
    record: string;
    digest: string;
    controller: AbortController;
  } | null>(null);
  useLayoutEffect(() => {
    const stop = images.onInvalidate((affected) => {
      const active = pending.current;
      if (
        active &&
        affected(active.record, active.digest, active.controller.signal)
      ) {
        active.controller.abort();
        pending.current = null;
      }
    });
    return () => {
      pending.current?.controller.abort();
      pending.current = null;
      stop();
    };
  }, [images]);
  return async (block: ImageBlock, offered: string) => {
    pending.current?.controller.abort();
    const token = {
      record: block.image.evidence_record_id,
      digest: offered,
      controller: new AbortController(),
    };
    pending.current = token;
    const file = await images.currentFile(
      token.record,
      token.controller.signal,
    );
    if (pending.current !== token) return false;
    pending.current = null;
    if (file.kind === "withheld" || file.sha256 !== offered) {
      announce(
        file.kind === "withheld"
          ? withheldImageMessages[file.reason]
          : "The file changed again. Review the current image.",
        "assertive",
      );
      return false;
    }
    if (!edit((document) => adoptImageFile(document, block, offered)))
      return false;
    announce("Showing the new file under the same crop and covers", "polite");
    return true;
  };
}
