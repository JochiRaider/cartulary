import { cartularyDesignPresentation } from "./generated/design-presentation";
import {
  type CartularyDefaultThemeId,
  type CartularyDesignTokenVarName,
  cartularyDefaultThemeId,
  cartularyDesignTokenVars,
  cartularyDesignThemeCssText as themeTokenCssText,
} from "./generated/design-tokens";

export {
  type CartularyDefaultThemeId,
  type CartularyDesignTokenVarName,
  cartularyDefaultThemeId,
  cartularyDesignTokenVars,
} from "./generated/design-tokens";

/**
 * The CSS colour scheme each theme declares (Design §3.8). It is not a token:
 * it tells the browser which native controls, scrollbars and form widgets to
 * draw for the theme.
 */
export const cartularyThemeColorSchemes = {
  dark_graphite: "dark",
} as const satisfies Record<CartularyDefaultThemeId, "dark" | "light">;

/**
 * A theme's token variables, then its colour scheme and the accent of native
 * checked, selected and progress indicators, on the document root and on any
 * subtree that names the theme. A subtree that presents foreign content, such
 * as the evidence preview frame, may declare a scheme of its own.
 */
export const cartularyDesignThemeCssText = `${themeTokenCssText}\n${(
  Object.keys(cartularyThemeColorSchemes) as CartularyDefaultThemeId[]
)
  .map(
    (themeId) =>
      `${themeId === cartularyDefaultThemeId ? ":root,\n" : ""}[data-cartulary-theme="${themeId}"] {\n  color-scheme: ${cartularyThemeColorSchemes[themeId]};\n  accent-color: var(--ct-colors-accent);\n}`,
  )
  .join("\n")}\n`;

export type WorkbookGridDensity = "compact" | "default" | "comfortable";

export type CartularyDesignTokenReference =
  `var(${CartularyDesignTokenVarName})`;

export function cartularyDesignTokenReference(
  name: CartularyDesignTokenVarName,
): CartularyDesignTokenReference {
  return `var(${name})`;
}

type TypeRoleOf<Name> = Name extends `--ct-typography-${infer Role}-fontFamily`
  ? Role
  : never;
/** A text role of Design §6.2. */
export type CartularyTypeRole = TypeRoleOf<CartularyDesignTokenVarName>;

const typeRoleMembers = [
  "fontFamily",
  "fontSize",
  "fontWeight",
  "lineHeight",
  "letterSpacing",
] as const;

/**
 * A text role whole, as members of a style object. A text takes its role here
 * or from `cartularyTypeRoleCssText`, never member by member: a part of a role
 * is another role, without a name.
 */
export function cartularyTypeRoleStyle(
  role: CartularyTypeRole,
): Readonly<
  Record<(typeof typeRoleMembers)[number], CartularyDesignTokenReference>
> {
  const member = (name: (typeof typeRoleMembers)[number]) =>
    cartularyDesignTokenReference(`--ct-typography-${role}-${name}`);
  return {
    fontFamily: member("fontFamily"),
    fontSize: member("fontSize"),
    fontWeight: member("fontWeight"),
    lineHeight: member("lineHeight"),
    letterSpacing: member("letterSpacing"),
  };
}

/** A text role whole, as the declarations of a stylesheet's rule. */
export function cartularyTypeRoleCssText(role: CartularyTypeRole): string {
  const style = cartularyTypeRoleStyle(role);
  return typeRoleMembers
    .map(
      (name) =>
        `  ${name.replace(/[A-Z]/gu, (letter) => `-${letter.toLowerCase()}`)}: ${style[name]};`,
    )
    .join("\n");
}

export type WorkbookGridDensityMetrics = {
  readonly cellPaddingBlockCssPx: number;
  readonly cellPaddingInlineCssPx: number;
  readonly fontSizeCssPx: number;
  readonly lineHeight: number;
  /** Width of the boundary a row draws along its lower edge, inside its height. */
  readonly rowBoundaryCssPx: number;
  readonly rowHeightCssPx: number;
};

export function workbookGridDensityMetrics(
  density: WorkbookGridDensity,
): WorkbookGridDensityMetrics {
  const prefix = `--ct-density-${density}` as const;
  const padding = cartularyDesignTokenVars[`${prefix}-cellPadding`];
  const paddingMatch = /^(0|[1-9]\d*)px (0|[1-9]\d*)px$/.exec(padding);
  if (paddingMatch === null) {
    throw new Error(
      `Invalid grid density cell-padding token ${prefix}-cellPadding: ${padding}`,
    );
  }
  return {
    cellPaddingBlockCssPx: Number(paddingMatch[1]),
    cellPaddingInlineCssPx: Number(paddingMatch[2]),
    fontSizeCssPx: fixedDensityMetricPx(`${prefix}-fontSize`),
    lineHeight: unitlessDensityMetric(`${prefix}-lineHeight`),
    rowBoundaryCssPx: gridRowBoundaryCssPx(),
    rowHeightCssPx: fixedDensityMetricPx(`${prefix}-rowHeight`),
  };
}

/** A grid row draws the hairline border along its lower edge. */
function gridRowBoundaryCssPx(): number {
  const token = cartularyDesignTokenVars["--ct-border-hairline"];
  const match = /^(0|[1-9]\d*)px solid /.exec(token);
  if (match === null) {
    throw new Error(
      `Invalid grid row boundary token --ct-border-hairline: ${token}`,
    );
  }
  return Number(match[1]);
}

export function workbookGridRowHeightPx(density: WorkbookGridDensity): number {
  return workbookGridDensityMetrics(density).rowHeightCssPx;
}

function fixedDensityMetricPx(
  tokenName:
    | `--ct-density-${WorkbookGridDensity}-fontSize`
    | `--ct-density-${WorkbookGridDensity}-rowHeight`,
): number {
  const token = cartularyDesignTokenVars[tokenName];
  const match = /^(0|[1-9]\d*)px$/.exec(token);
  if (match === null) {
    throw new Error(`Invalid fixed grid density token ${tokenName}: ${token}`);
  }
  return Number(match[1]);
}

function unitlessDensityMetric(
  tokenName: `--ct-density-${WorkbookGridDensity}-lineHeight`,
): number {
  const token = cartularyDesignTokenVars[tokenName];
  if (!/^(?:0|[1-9]\d*)(?:\.\d+)?$/.test(token)) {
    throw new Error(
      `Invalid grid density line-height token ${tokenName}: ${token}`,
    );
  }
  const value = Number(token);
  if (!Number.isFinite(value) || value <= 0) {
    throw new Error(
      `Invalid grid density line-height token ${tokenName}: ${token}`,
    );
  }
  return value;
}

type FixedLayoutMetricToken =
  | "--ct-layout-baseMinHeight"
  | "--ct-layout-baseMinWidth"
  | "--ct-layout-compactMinHeight"
  | "--ct-layout-compactMinWidth"
  | "--ct-layout-inspectorDefaultWidth"
  | "--ct-layout-inspectorMinWidth"
  | "--ct-layout-narrowMinWidth";

export type WorkbookLayoutMetrics = {
  readonly baseMinHeightCssPx: number;
  readonly baseMinWidthCssPx: number;
  readonly compactMinHeightCssPx: number;
  readonly compactMinWidthCssPx: number;
  readonly inspectorDefaultWidthCssPx: number;
  readonly inspectorEffectiveMaxWidthCssPx: number;
  readonly inspectorMinWidthCssPx: number;
  readonly narrowMinWidthCssPx: number;
};

export function workbookLayoutMetrics(
  viewportWidthCssPx: number,
): WorkbookLayoutMetrics {
  const inspectorMinWidthCssPx = fixedLayoutMetricPx(
    "--ct-layout-inspectorMinWidth",
  );
  const inspectorMaximum = minPxVwLayoutMetric("--ct-layout-inspectorMaxWidth");
  const finiteViewportWidth = Number.isFinite(viewportWidthCssPx)
    ? Math.max(0, viewportWidthCssPx)
    : 0;
  const inspectorEffectiveMaxWidthCssPx = Math.max(
    inspectorMinWidthCssPx,
    Math.min(
      inspectorMaximum.maximumCssPx,
      finiteViewportWidth -
        cartularyDesignPresentation.workbookWorkbench.grid_minimum_width_px,
      (finiteViewportWidth * inspectorMaximum.viewportWidthPercent) / 100,
    ),
  );
  return {
    baseMinHeightCssPx: fixedLayoutMetricPx("--ct-layout-baseMinHeight"),
    baseMinWidthCssPx: fixedLayoutMetricPx("--ct-layout-baseMinWidth"),
    compactMinHeightCssPx: fixedLayoutMetricPx("--ct-layout-compactMinHeight"),
    compactMinWidthCssPx: fixedLayoutMetricPx("--ct-layout-compactMinWidth"),
    inspectorDefaultWidthCssPx: clamp(
      fixedLayoutMetricPx("--ct-layout-inspectorDefaultWidth"),
      inspectorMinWidthCssPx,
      inspectorEffectiveMaxWidthCssPx,
    ),
    inspectorEffectiveMaxWidthCssPx,
    inspectorMinWidthCssPx,
    narrowMinWidthCssPx: fixedLayoutMetricPx("--ct-layout-narrowMinWidth"),
  };
}

function fixedLayoutMetricPx(tokenName: FixedLayoutMetricToken): number {
  const token = cartularyDesignTokenVars[tokenName];
  const match = /^(0|[1-9]\d*)(?:\.(\d+))?px$/.exec(token);
  if (match === null) {
    throw new Error(`Invalid css_px_length_v1 token ${tokenName}: ${token}`);
  }
  const value = Number(token.slice(0, -2));
  if (!Number.isFinite(value) || value < 0 || value > 9999) {
    throw new Error(`Invalid css_px_length_v1 token ${tokenName}: ${token}`);
  }
  return value;
}

function minPxVwLayoutMetric(tokenName: "--ct-layout-inspectorMaxWidth"): {
  readonly maximumCssPx: number;
  readonly viewportWidthPercent: number;
} {
  const token = cartularyDesignTokenVars[tokenName];
  const match = /^min\(((?:0|[1-9]\d*)(?:\.\d+)?)px, ([1-9]\d?|100)vw\)$/.exec(
    token,
  );
  if (match === null) {
    throw new Error(`Invalid css_min_px_vw_v1 token ${tokenName}: ${token}`);
  }
  const maximumCssPx = Number(match[1]);
  const viewportWidthPercent = Number(match[2]);
  if (maximumCssPx > 9999) {
    throw new Error(`Invalid css_min_px_vw_v1 token ${tokenName}: ${token}`);
  }
  return { maximumCssPx, viewportWidthPercent };
}

function clamp(value: number, minimum: number, maximum: number): number {
  return Math.min(maximum, Math.max(minimum, value));
}
