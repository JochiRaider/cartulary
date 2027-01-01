import { cartularyTypeRoleStyle } from "@cartulary/ui-contracts";
import type { CSSProperties } from "react";
import {
  workbookFormFieldStackStyle,
  workbookFormFieldsStyle,
} from "../../components/workbookFormStyles";
import { workbookSurfaceGridShellStyle } from "../../layout/WorkbookSurfaceLayout";

export const timelineRowGutterWidth = 58;

export const bodyStyle = {
  ...cartularyTypeRoleStyle("ui"),
  margin: 0,
  color: "var(--ct-colors-ink-muted)",
};

export const timelineGridBodyStyle = {
  margin: 0,
  color: "var(--ct-colors-ink-muted)",
  fontSize: "var(--cartulary-grid-font-size)",
  lineHeight: "var(--cartulary-grid-line-height)",
};

export const timelineGridShellStyle = {
  ...workbookSurfaceGridShellStyle,
} satisfies CSSProperties;

export const labelStyle = {
  ...workbookFormFieldStackStyle,
  ...cartularyTypeRoleStyle("metadata"),
  color: "var(--ct-colors-ink-muted)",
};

export const inspectorSectionStyle = {
  ...workbookFormFieldsStyle,
  marginBottom: "var(--ct-spacing-sm)",
};

export const relationshipHeadingStyle = {
  ...cartularyTypeRoleStyle("section-heading"),
  margin: 0,
  color: "var(--ct-colors-ink-subtle)",
};

export const emptyInspectorRelationshipStyle = {
  ...cartularyTypeRoleStyle("ui"),
  color: "var(--ct-colors-ink-muted)",
};
