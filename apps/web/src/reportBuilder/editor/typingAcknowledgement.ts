// AC-693 times typing in a canvas text editor from the input the browser
// accepted to the first paint that shows it (Core 04
// perf.report_builder_typing_ack.v1). The editor marks that acceptance: the
// literal key "x" inserted at a collapsed caret at the end of the text,
// outside composition. The measurement marks the paint.

const typingAcknowledgementAcceptedMark =
  "cartulary.report_builder.typing_ack_accepted";

/** Marks an accepted "x"; `atEnd` says that it was typed at a collapsed
 * caret at the end of the text. */
export function markTypingAcknowledgement(input: Event, atEnd: boolean) {
  if (
    atEnd &&
    typeof InputEvent !== "undefined" &&
    input instanceof InputEvent &&
    input.inputType === "insertText" &&
    input.data === "x" &&
    !input.isComposing
  )
    performance.mark(typingAcknowledgementAcceptedMark);
}
