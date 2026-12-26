import {
  type KeyboardEvent as ReactKeyboardEvent,
  type RefObject,
  useCallback,
  useEffect,
  useRef,
} from "react";
import { useWorkbookSecondaryPanel } from "../shared/WorkbookRecoveryBoundary";
import { workbookFocusLandmark } from "../shared/workbookFocusLandmarks";

const focusableSelector = [
  "a[href]",
  "summary",
  "button:not([disabled])",
  "input:not([disabled])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  "[tabindex]:not([tabindex='-1'])",
].join(",");

/**
 * Focus for a modal dialog of the workspace. It opens on `initialFocusRef`
 * when given, else on its first control. On close focus returns to the
 * control that opened it; when that control is gone it goes to
 * `fallbackFocusRef`, then to the shell's surface selector, then to the
 * incident identity.
 */
export function useNetworkFlowModalFocus<Element extends HTMLElement>(options: {
  readonly initialFocusRef?: RefObject<HTMLElement | null> | undefined;
  readonly fallbackFocusRef: RefObject<HTMLElement | null>;
  readonly onDismiss: () => void;
}) {
  const coordinated = useWorkbookSecondaryPanel(true, options.onDismiss);
  const dialogRef = useRef<Element | null>(null);
  const onDismissRef = useRef(options.onDismiss);
  onDismissRef.current = options.onDismiss;
  const { fallbackFocusRef, initialFocusRef } = options;

  useEffect(() => {
    const previouslyFocused =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null;
    const dialog = dialogRef.current;
    if (dialog === null) return;
    let mounted = true;
    queueMicrotask(() => {
      if (!mounted) return;
      const preferred = initialFocusRef?.current ?? null;
      const target =
        (preferred !== null && dialog.contains(preferred) ? preferred : null) ??
        modalFocusableElements(dialog)[0] ??
        dialog;
      if (!target.hasAttribute("tabindex") && target === dialog) {
        target.tabIndex = -1;
      }
      target.focus({ preventScroll: true });
    });
    return () => {
      mounted = false;
      queueMicrotask(() => {
        if (coordinated.current) return;
        if (
          document.querySelector(
            '[role="dialog"][aria-modal="true"], [role="alertdialog"][aria-modal="true"]',
          ) !== null
        )
          return;
        const target =
          previouslyFocused?.isConnected === true &&
          !previouslyFocused.hasAttribute("disabled")
            ? previouslyFocused
            : ([
                fallbackFocusRef.current,
                workbookFocusLandmark("moreViews"),
                workbookFocusLandmark("incidentIdentity"),
              ].find(
                (element) =>
                  element?.isConnected === true &&
                  !element.hidden &&
                  !element.hasAttribute("disabled"),
              ) ?? null);
        if (target === null) return;
        if (!target.matches(focusableSelector)) target.tabIndex = -1;
        target.focus({ preventScroll: true });
      });
    };
  }, [initialFocusRef, fallbackFocusRef, coordinated]);

  const onKeyDown = useCallback((event: ReactKeyboardEvent<Element>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      onDismissRef.current();
      return;
    }
    if (event.key !== "Tab") return;
    const dialog = dialogRef.current;
    if (dialog === null) return;
    const focusable = modalFocusableElements(dialog);
    if (focusable.length === 0) {
      event.preventDefault();
      dialog.focus({ preventScroll: true });
      return;
    }
    const first = focusable[0] as HTMLElement;
    const last = focusable.at(-1) as HTMLElement;
    if (
      event.shiftKey &&
      (document.activeElement === first ||
        !focusable.includes(document.activeElement as HTMLElement))
    ) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }, []);

  return { dialogRef, onKeyDown };
}

function modalFocusableElements(dialog: HTMLElement): HTMLElement[] {
  return Array.from(
    dialog.querySelectorAll<HTMLElement>(focusableSelector),
  ).filter(
    (element) =>
      !element.hidden &&
      element.closest('[hidden], [aria-hidden="true"]') === null &&
      (element.closest("details:not([open])") === null ||
        element.tagName === "SUMMARY") &&
      element.getAttribute("aria-hidden") !== "true" &&
      element.tabIndex >= 0,
  );
}
