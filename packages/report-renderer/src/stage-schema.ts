// Finds a stage request's top-level schema_id without decoding the request,
// so the stage can hand the bytes to the one decoder for that schema. The
// decoder then checks everything, including that schema_id appears once.
// Only plain ASCII member names and values are recognized; Go writes no
// escapes in either.

const quote = 0x22;
const backslash = 0x5c;
const whitespace = new Set([0x20, 0x09, 0x0a, 0x0d]);

export function requestSchemaID(bytes: Uint8Array): string | null {
  let offset = 0;
  const skipWhitespace = () => {
    while (whitespace.has(bytes[offset] ?? -1)) offset += 1;
  };
  // Returns the offset just past a string that starts at offset.
  const stringEnd = (start: number): number => {
    let at = start + 1;
    for (;;) {
      const end = bytes.indexOf(quote, at);
      if (end === -1) return -1;
      let escapes = 0;
      while (bytes[end - 1 - escapes] === backslash) escapes += 1;
      if (escapes % 2 === 0) return end + 1;
      at = end + 1;
    }
  };
  const plain = (start: number, end: number): string | null => {
    let text = "";
    for (let index = start + 1; index < end - 1; index += 1) {
      const byte = bytes[index] ?? 0;
      if (byte < 0x20 || byte > 0x7e || byte === backslash) return null;
      text += String.fromCharCode(byte);
    }
    return text;
  };
  // Skips one value; returns false on anything malformed.
  const skipValue = (): boolean => {
    let depth = 0;
    do {
      skipWhitespace();
      const byte = bytes[offset];
      if (byte === undefined) return false;
      if (byte === quote) {
        const end = stringEnd(offset);
        if (end === -1) return false;
        offset = end;
      } else if (byte === 0x7b || byte === 0x5b) {
        depth += 1;
        offset += 1;
      } else if (byte === 0x7d || byte === 0x5d) {
        depth -= 1;
        offset += 1;
        if (depth < 0) return false;
      } else offset += 1;
    } while (depth > 0);
    return true;
  };
  skipWhitespace();
  if (bytes[offset] !== 0x7b) return null;
  offset += 1;
  for (;;) {
    skipWhitespace();
    if (bytes[offset] !== quote) return null;
    const keyEnd = stringEnd(offset);
    if (keyEnd === -1) return null;
    const key = plain(offset, keyEnd);
    offset = keyEnd;
    skipWhitespace();
    if (bytes[offset] !== 0x3a) return null;
    offset += 1;
    skipWhitespace();
    if (key === "schema_id") {
      if (bytes[offset] !== quote) return null;
      const valueEnd = stringEnd(offset);
      return valueEnd === -1 ? null : plain(offset, valueEnd);
    }
    // A scalar runs to the next comma or brace at this level.
    if (
      bytes[offset] === quote ||
      bytes[offset] === 0x7b ||
      bytes[offset] === 0x5b
    ) {
      if (!skipValue()) return null;
    } else {
      while (
        offset < bytes.length &&
        bytes[offset] !== 0x2c &&
        bytes[offset] !== 0x7d
      )
        offset += 1;
    }
    skipWhitespace();
    if (bytes[offset] !== 0x2c) return null;
    offset += 1;
  }
}
