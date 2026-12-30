import { rmSync } from "node:fs";
import path from "node:path";

/**
 * Takes a named golden's candidate copy away just before its capture is
 * compared, so the update writes the fresh image although the golden passes
 * (TH-HARNESS-REQ-255). Only `browser-e2e-visual-update` names goldens. The
 * committed file is never touched, and a golden whose capture is not reached
 * keeps its copy.
 */
export function clearReplacedGolden(goldenPath: string) {
  const candidates = process.env.CARTULARY_VISUAL_SNAPSHOT_ROOT;
  const named = process.env.CARTULARY_VISUAL_REPLACED_GOLDENS;
  if (!candidates || !named?.split(",").includes(goldenPath)) return;
  rmSync(path.join(candidates, path.basename(goldenPath)));
}
