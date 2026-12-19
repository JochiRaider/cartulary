import type { StoredImage } from "./storedImage";
export async function decode(stored: StoredImage) {
  const file = new Blob([stored.bytes as Uint8Array<ArrayBuffer>], {
    type: `image/${stored.type}`,
  });
  return createImageBitmap(file, { colorSpaceConversion: "none" });
}
