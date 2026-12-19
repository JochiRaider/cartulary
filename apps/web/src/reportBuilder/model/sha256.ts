// SHA-256 as lowercase hex, the form a deck document keeps: a source's
// `text_sha256` over the UTF-8 of copied text and an image block's
// `file_sha256` over a file's bytes.
export async function sha256Hex(data: Uint8Array | string): Promise<string> {
  const bytes =
    typeof data === "string" ? new TextEncoder().encode(data) : data;
  const digest = await crypto.subtle.digest(
    "SHA-256",
    bytes as Uint8Array<ArrayBuffer>,
  );
  return Array.from(new Uint8Array(digest), (byte) =>
    byte.toString(16).padStart(2, "0"),
  ).join("");
}
