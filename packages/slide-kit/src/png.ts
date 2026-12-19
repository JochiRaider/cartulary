// The pixel size of a PNG, from its signature and IHDR chunk. Anything else
// is not an image the kit draws.

const signature = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];

export function pngSize(
  bytes: Uint8Array,
): { width: number; height: number } | null {
  if (bytes.byteLength < 33) return null;
  for (let index = 0; index < signature.length; index += 1)
    if (bytes[index] !== signature[index]) return null;
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  // IHDR is the first chunk: length 13, type "IHDR".
  if (
    view.getUint32(8) !== 13 ||
    String.fromCharCode(...bytes.subarray(12, 16)) !== "IHDR"
  )
    return null;
  const width = view.getUint32(16);
  const height = view.getUint32(20);
  if (width < 1 || height < 1 || width > 0x7fffffff || height > 0x7fffffff)
    return null;
  return { width, height };
}
