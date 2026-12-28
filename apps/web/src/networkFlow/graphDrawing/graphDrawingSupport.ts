let supported: boolean | null = null;

/**
 * Whether this browser supplies the graphics context a drawing needs
 * (NF-REQ-054h). It is asked once: the answer holds for the page's life.
 */
export function graphDrawingSupported(): boolean {
  if (supported !== null) return supported;
  if (typeof WebGL2RenderingContext === "undefined") {
    supported = false;
    return supported;
  }
  const context = document.createElement("canvas").getContext("webgl2");
  // The probe's context is given back at once; a page holds few of them.
  context?.getExtension("WEBGL_lose_context")?.loseContext();
  supported = context !== null;
  return supported;
}
