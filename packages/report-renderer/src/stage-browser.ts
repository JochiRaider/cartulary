import path from "node:path";

import { chromium } from "playwright-chromium";

import browserProfile from "./browser-profile.json" with { type: "json" };
import { RenderFailure } from "./failure.ts";

// Launches the stage's browser from the installed profile. Called only after
// the outer supervisor installed the private namespaces and runtime mounts.
export async function launchStageBrowser(workDirectory: string) {
  return chromium
    .launch({
      chromiumSandbox: false,
      // No driver-injected defaults or random profile paths enter the actual
      // browser argv. Production workDirectory is always /work; direct adapter
      // tests use their explicit disposable directory outside qualification.
      ignoreDefaultArgs: true,
      args: browserProfile.browser_launch_args.map((argument) =>
        argument === "--user-data-dir=/work/browser-profile"
          ? `--user-data-dir=${path.join(workDirectory, "browser-profile")}`
          : argument,
      ),
      ...(process.env.CARTULARY_RENDER_CHROMIUM
        ? { executablePath: process.env.CARTULARY_RENDER_CHROMIUM }
        : {}),
    })
    .catch((error: unknown) => {
      const message = error instanceof Error ? error.message : "";
      const reason = message.includes("error while loading shared libraries")
        ? "stage_browser_library_missing"
        : message.includes("chrome_crashpad_handler")
          ? "stage_browser_crashpad_failed"
          : message.includes("Operation not permitted")
            ? "stage_browser_operation_denied"
            : "stage_browser_launch_failed";
      throw new RenderFailure("security_sandbox_violation", reason);
    });
}
