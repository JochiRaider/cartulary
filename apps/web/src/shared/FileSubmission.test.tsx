import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useRef, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { FileChooser, useFileSubmission } from "./FileSubmission";

// A form that sends its chosen file, with a command that drops the file.
function UploadForm({
  locked = false,
  onSend,
}: {
  readonly locked?: boolean;
  readonly onSend: (file: File) => void;
}) {
  const [file, setFile] = useState<File | null>(null);
  const chooser = useRef<HTMLInputElement>(null);
  const submission = useFileSubmission(file, chooser);
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        const taken = submission.take();
        if (taken !== null) onSend(taken);
      }}
    >
      <FileChooser
        submission={submission}
        file={file}
        label="Evidence bundle"
        missingMessage="Select an evidence bundle."
        describedBy="bundle-help"
        disabled={locked}
        onChoose={setFile}
      />
      <p id="bundle-help">The server validates the bundle.</p>
      <button type="submit">Send</button>
      <button type="button" onClick={() => setFile(null)}>
        Drop
      </button>
    </form>
  );
}

const chooser = () =>
  screen.getByLabelText("Evidence bundle") as HTMLInputElement;
const describedBy = (input: HTMLElement) =>
  (input.getAttribute("aria-describedby") ?? "")
    .split(" ")
    .map((id) => document.getElementById(id)?.textContent ?? "")
    .join(" | ");

afterEach(cleanup);

describe("file submission", () => {
  it("answers a submission with no file at the chooser, sends nothing, and clears the answer on a choice", () => {
    const onSend = vi.fn();
    render(<UploadForm onSend={onSend} />);
    const input = chooser();
    // Before any submission the chooser says only what it holds.
    expect(input.hasAttribute("aria-invalid")).toBe(false);
    expect(describedBy(input)).toBe(
      "No file chosen | The server validates the bundle.",
    );
    fireEvent.click(screen.getByRole("button", { name: "Send" }));
    expect(onSend).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(input);
    expect(input.getAttribute("aria-invalid")).toBe("true");
    // The message is the chooser's description and no live region.
    expect(describedBy(input)).toBe(
      "No file chosen | The server validates the bundle. | Select an evidence bundle.",
    );
    const message = screen.getByText("Select an evidence bundle.");
    expect(message.closest("[role], [aria-live]")).toBeNull();

    const file = new File(["bytes"], "case.tar");
    fireEvent.change(input, { target: { files: [file] } });
    expect(input.hasAttribute("aria-invalid")).toBe(false);
    expect(screen.queryByText("Select an evidence bundle.")).toBeNull();
    expect(describedBy(input)).toBe(
      "case.tar | The server validates the bundle.",
    );
    fireEvent.click(screen.getByRole("button", { name: "Send" }));
    expect(onSend).toHaveBeenCalledExactlyOnceWith(file);
  });

  it("shows the owner's file beside the chooser and does not repeat an old answer when the owner drops the file", () => {
    render(<UploadForm onSend={() => undefined} />);
    const input = chooser();
    fireEvent.click(screen.getByRole("button", { name: "Send" }));
    fireEvent.change(input, {
      target: { files: [new File(["bytes"], "case.tar")] },
    });
    expect(screen.getByText("case.tar")).toBeTruthy();
    // The owner lets go of the file: the name goes, the input is emptied so
    // the same file can be chosen again, and the earlier answer stays gone.
    Object.defineProperty(input, "value", {
      configurable: true,
      writable: true,
      value: "C:\\fakepath\\case.tar",
    });
    fireEvent.click(screen.getByRole("button", { name: "Drop" }));
    expect(screen.getByText("No file chosen")).toBeTruthy();
    expect(input.value).toBe("");
    expect(input.hasAttribute("aria-invalid")).toBe(false);
    expect(screen.queryByText("Select an evidence bundle.")).toBeNull();
  });

  it("is the layer's file chooser and takes the form's own reason for being unavailable", () => {
    render(<UploadForm locked onSend={() => undefined} />);
    const input = chooser();
    expect(input.type).toBe("file");
    expect(input.hasAttribute("data-ct-file-chooser")).toBe(true);
    expect(input.disabled).toBe(true);
  });
});
