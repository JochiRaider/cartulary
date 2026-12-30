import { Buffer } from "node:buffer";
import { createHash } from "node:crypto";
import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import {
  authTestId,
  cartularyDefaultThemeId,
  landingAdminShellTestId,
  workbookShellReadyTestId,
} from "@cartulary/ui-contracts";
import { timelineViewSchemaId } from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { test } from "@playwright/test";
import { visualPreferences } from "../auth/visualPreferences";
import { settledAlternative } from "../runtime/settledAlternative";
import { settledAttribute } from "../runtime/settledRead";
import { attestedVisualRendererProfile } from "../runtime/visualRenderer";
import { assertMetadataCaptureIdentity } from "./metadataNormalization";
import { assertVisualPresentation, type VisualPresentation } from "./profile";

type FrontendVisualFixture = {
  capture_profiles: Record<
    string,
    {
      viewport_css_px: string;
      device_scale_factor: number;
      browser_zoom_percent: number;
      theme_id: string;
      density_id: string | null;
      surface_kind: string;
    }
  >;
  blocked_reason: string;
  capture_scope: { kind: string; selector?: string };
  design_contract_id?: string;
  dynamic_masks: string[];
  fixture_id: string;
  fixture_title: string;
  focus_state: Record<string, unknown>;
  editor_state: Record<string, unknown>;
  golden_artifacts: string[];
  golden_filename: string;
  inspector_state: Record<string, unknown>;
  no_dynamic_regions: boolean;
  catalog_row_ids: string[];
  playwright_scenario_title: string;
  replacement_fixture_id: string;
  scroll_normalization: { kind: string; anchor?: string; reason?: string };
  seed_id: string;
  status: string;
};

type FrontendVisualFixtureRegistry = {
  fixtures: FrontendVisualFixture[];
  owner_id: string;
  schema_id: string;
  verification_id: string;
};

function findRepoRoot(): string {
  let candidate = process.cwd();
  while (true) {
    if (
      existsSync(
        path.join(candidate, "tools", "frontend_visual_fixture_registry.json"),
      )
    ) {
      return candidate;
    }
    const parent = path.dirname(candidate);
    if (parent === candidate) {
      throw new Error(
        "could not find tools/frontend_visual_fixture_registry.json",
      );
    }
    candidate = parent;
  }
}

function repoPath(relativePath: string): string {
  return path.join(findRepoRoot(), relativePath);
}

function loadFrontendVisualFixtureRegistry(): FrontendVisualFixtureRegistry {
  return JSON.parse(
    readFileSync(
      repoPath("tools/frontend_visual_fixture_registry.json"),
      "utf8",
    ),
  ) as FrontendVisualFixtureRegistry;
}

export type VisualCaptureSurface = "workbook_shell" | "application_shell";

/**
 * The application surface a capture shows. Capture support serves workbook
 * captures and application-shell captures (sign-in, the incident directory,
 * deployment administration); the page settles on exactly one of them.
 */
export async function visualCaptureSurface(
  page: Page,
): Promise<VisualCaptureSurface> {
  const workbook = page.getByTestId(workbookShellReadyTestId());
  const applicationShell = page
    .getByTestId(authTestId("shell"))
    .or(page.getByTestId(landingAdminShellTestId("shell")));
  return (await settledAlternative(
    workbook,
    applicationShell,
    "shared_step_entry",
  )) === "primary"
    ? "workbook_shell"
    : "application_shell";
}

export async function emitVisualCaptureIntent(
  page: Page,
  captureIntent: string,
  screenshotAssertionLocation: string,
) {
  const testInfo = test.info();
  const viewport = page.viewportSize();
  if (viewport === null) {
    throw new Error(`visual capture ${captureIntent} requires a viewport`);
  }
  const surfaceKind = await visualCaptureSurface(page);
  let expectedDensity: VisualPresentation["density_id"] = null;
  if (surfaceKind === "workbook_shell") {
    const surfaceDefault =
      (await settledAttribute(
        page.getByTestId(workbookShellReadyTestId()),
        "data-active-view-schema-id",
      )) === timelineViewSchemaId
        ? "compact"
        : "default";
    expectedDensity =
      visualPreferences(page).read().density_mode ?? surfaceDefault;
  }
  const expectedTheme = cartularyDefaultThemeId;
  const browserProfile = await page.evaluate(() => {
    const zoom = Number.parseFloat(document.documentElement.style.zoom);
    return {
      browser_zoom_percent: Number.isFinite(zoom) ? Math.round(zoom) : 100,
      color_scheme: window.matchMedia("(prefers-color-scheme: dark)").matches
        ? "dark"
        : "light",
      density_id:
        document
          .querySelector("[data-cartulary-density]")
          ?.getAttribute("data-cartulary-density") ?? null,
      device_scale_factor: window.devicePixelRatio,
      reduced_motion: window.matchMedia("(prefers-reduced-motion: reduce)")
        .matches,
      theme_id:
        document
          .querySelector("[data-cartulary-theme]")
          ?.getAttribute("data-cartulary-theme") ?? null,
    };
  });
  const presentation = {
    surface_kind: surfaceKind,
    density_id: expectedDensity,
    theme_id: expectedTheme,
  };
  assertVisualPresentation(presentation, browserProfile);
  const rendererProfile = attestedVisualRendererProfile();
  const rendererProfileId =
    process.env.CARTULARY_VISUAL_RENDERER_PROFILE_ID ?? "";
  if (
    process.env.CARTULARY_VISUAL_RENDERER_ATTESTED !== "1" ||
    rendererProfileId !== rendererProfile.profile_id ||
    page.context().browser()?.version() !== rendererProfile.chromium_version
  ) {
    throw new Error("visual capture requires the attested pinned renderer");
  }
  const snapshotPath = testInfo.snapshotPath(`${captureIntent}.png`);
  const expectedGoldenPath = process.env.CARTULARY_VISUAL_SNAPSHOT_ROOT
    ? `apps/web/e2e/visual-goldens/${path.basename(snapshotPath)}`
    : path.relative(findRepoRoot(), snapshotPath).replaceAll(path.sep, "/");
  for (const fixture of loadFrontendVisualFixtureRegistry().fixtures) {
    if (!fixture.golden_artifacts.includes(expectedGoldenPath)) continue;
    const registered = fixture.capture_profiles[expectedGoldenPath];
    const observed = {
      ...browserProfile,
      surface_kind: presentation.surface_kind,
      viewport_css_px: `${viewport.width}x${viewport.height}`,
    };
    if (
      !registered ||
      Object.entries(registered).some(
        ([key, value]) => observed[key as keyof typeof observed] !== value,
      )
    ) {
      const error = new Error(
        `Registered capture profile mismatch for ${fixture.fixture_id}: ${captureIntent}`,
      );
      error.name = "CartularyVisualCaptureError";
      throw error;
    }
  }
  const testFile = path
    .relative(findRepoRoot(), testInfo.file)
    .replaceAll(path.sep, "/");
  const selected: {
    row_id: string;
    scenario_id: string;
    file: string;
    title: string;
    project_id: string;
  }[] = JSON.parse(process.env.CARTULARY_VISUAL_SELECTED_CASES ?? "[]");
  const matches = selected.filter(
    (entry) =>
      entry.file === testFile &&
      entry.title === testInfo.title &&
      entry.project_id === testInfo.project.name,
  );
  const binding = matches[0];
  if (matches.length !== 1 || !binding)
    throw new Error(
      "visual capture requires exactly one selected catalog row/scenario",
    );
  const captureId = `visual.capture.${createHash("sha256")
    .update(
      JSON.stringify([
        binding.row_id,
        binding.scenario_id,
        testInfo.project.name,
        captureIntent,
      ]),
    )
    .digest("hex")
    .slice(0, 20)}`;
  assertMetadataCaptureIdentity(captureIntent, captureId, expectedGoldenPath);
  await testInfo.attach(`cartulary-visual-capture-intent-${captureId}.json`, {
    body: Buffer.from(
      `${JSON.stringify({
        schema_id: "cartulary.frontend_visual_capture_intent.v3",
        capture_id: captureId,
        row_id: binding.row_id,
        scenario_id: binding.scenario_id,
        capture_intent: captureIntent,
        expected_golden_path: expectedGoldenPath,
        project_id: testInfo.project.name,
        renderer_profile_id: rendererProfileId,
        screenshot_assertion_location: screenshotAssertionLocation,
        capture_profile: {
          ...browserProfile,
          surface_kind: presentation.surface_kind,
          expected_density_id: expectedDensity,
          expected_theme_id: expectedTheme,
          project_id: testInfo.project.name,
          snapshot_path_template:
            "{testDir}/visual-goldens/{arg}{-snapshotSuffix}{ext}",
          snapshot_suffix: testInfo.snapshotSuffix,
          viewport_css_px: `${viewport.width}x${viewport.height}`,
        },
        test_file: path
          .relative(findRepoRoot(), testInfo.file)
          .replaceAll(path.sep, "/"),
        test_title: testInfo.title,
      })}\n`,
      "utf8",
    ),
    contentType: "application/json",
  });
  return expectedGoldenPath;
}
