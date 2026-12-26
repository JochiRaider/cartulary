import {
  cartularyControlLayerCssText,
  cartularyDefaultThemeId,
  cartularyDesignThemeCssText,
} from "@cartulary/ui-contracts";
import { StrictMode } from "react";
import { dataTableCssText } from "../shared/dataTable";
import { App, type CartularyReadingProfile } from "./App";

type AppRootProps = {
  readonly authNavigation?:
    | import("./authenticationModel").EnterpriseAuthNavigation
    | undefined;
  readonly readingProfile?: CartularyReadingProfile | undefined;
};

export function AppRoot({
  readingProfile = "default",
  authNavigation,
}: AppRootProps = {}) {
  return (
    <StrictMode>
      <style>{cartularyDesignThemeCssText}</style>
      <style>{cartularyControlLayerCssText}</style>
      <style>{dataTableCssText}</style>
      <style>
        {`
          :root {
            --ct-app-viewport-block-size: 100vh;
          }

          @supports (height: 100dvh) {
            :root {
              --ct-app-viewport-block-size: 100dvh;
            }
          }

          html,
          body,
          #root {
            block-size: 100%;
            min-height: 100%;
            margin: 0;
          }

          body {
            background: var(--ct-colors-canvas);
          }

          #root {
            min-height: 100%;
          }

          .cartulary-grid :where(button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])) {
            scroll-margin-block-start: var(--cartulary-grid-scroll-margin-block-start);
            scroll-margin-block-end: var(--cartulary-grid-scroll-margin-block-end);
          }

          .cartulary-shell :where(button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])):focus {
            outline: var(--ct-component-focus-ring-border);
            outline-offset: var(--ct-component-focus-ring-offset);
          }

          .cartulary-mention-resolve-select:focus {
            outline: var(--ct-component-focus-ring-border);
            outline-offset: var(--ct-component-focus-ring-offset);
            box-shadow: 0 0 0 1px var(--ct-colors-hairline-focus);
          }
        `}
      </style>
      <App
        authNavigation={authNavigation}
        readingProfile={readingProfile}
        themeId={cartularyDefaultThemeId}
      />
    </StrictMode>
  );
}
