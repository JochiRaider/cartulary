import {
  systemViewSwitcherGroupTestId,
  systemViewSwitcherMenuTestId,
  systemViewSwitcherOptionTestId,
  systemViewSwitcherTriggerTestId,
} from "@cartulary/ui-contracts";
import { useLayoutEffect, useRef, useState } from "react";
import { Button, MenuItem } from "../../shared/controls/controls";
import {
  menuSurface,
  useMenuFocusInView,
  useMenuRoomAbove,
  useMenuScrollCut,
} from "../../shared/menuRoom";
import { useRegisteredOverlayNavigation } from "../../shared/useRegisteredOverlayNavigation";
import { workbookFocusLandmarkId } from "../../shared/workbookFocusLandmarks";
import { listSystemWorkbookSurfaceGroups } from "../models/workbookSurfaceRegistry";
import { workbookTypography } from "./workbookFormStyles";

const systemWorkbookSurfaceGroups = listSystemWorkbookSurfaceGroups();
const systemViewSwitcherEntries = systemWorkbookSurfaceGroups.flatMap((group) =>
  group.entries.map((entry) => ({
    contract: entry.contract,
    groupToken: group.token,
    viewSchemaId: entry.viewSchemaId,
  })),
);

/** One extension workspace under Extensions in More views. */
export interface SystemViewExtensionEntry {
  readonly id: string;
  readonly label: string;
  readonly testId: string;
  readonly selected: boolean;
  readonly open: () => void;
}

export function SystemViewSwitcher({
  activeViewSchemaId,
  disabled,
  onSelect,
  extensions,
}: {
  readonly extensions: readonly SystemViewExtensionEntry[];
  readonly activeViewSchemaId: string;
  readonly disabled: boolean;
  readonly onSelect: (viewSchemaId: string) => void;
}) {
  const [isOpen, setIsOpen] = useState(false);
  useLayoutEffect(() => {
    if (disabled) setIsOpen(false);
  }, [disabled]);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const room = useMenuRoomAbove(menuRef, triggerRef, isOpen);
  useMenuFocusInView(menuRef, isOpen);
  const surface = menuSurface(
    useMenuScrollCut(menuRef, isOpen),
    "var(--ct-elevation-popover)",
  );
  const activeSystemEntryIndex = systemViewSwitcherEntries.findIndex(
    (entry) => entry.viewSchemaId === activeViewSchemaId,
  );
  const activeSystemEntry =
    activeSystemEntryIndex === -1
      ? null
      : (systemViewSwitcherEntries[activeSystemEntryIndex] ?? null);
  const navigation = useRegisteredOverlayNavigation({
    initialItemKey: activeSystemEntry?.viewSchemaId ?? null,
    isOpen,
    itemKeys: [
      ...systemViewSwitcherEntries.map((entry) => entry.viewSchemaId),
      ...extensions.map((extension) => extension.id),
    ],
    onRequestClose: () => setIsOpen(false),
    subjectKey: "system-view-switcher",
    triggerRef,
  });

  const openMenu = () => {
    navigation.prepareOpen(activeSystemEntry?.viewSchemaId ?? null);
    setIsOpen(true);
  };

  const selectOption = (viewSchemaId: string) => {
    navigation.close({ restoreTriggerFocus: false });
    onSelect(viewSchemaId);
  };

  return (
    <fieldset
      disabled={disabled}
      aria-label="System view switcher"
      data-grid-editor-external-action="true"
      style={systemViewSwitcherStyle}
      onBlur={navigation.onOverlayBlur}
    >
      <Button
        tone="quiet"
        ref={triggerRef}
        aria-controls={isOpen ? systemViewSwitcherMenuTestId() : undefined}
        aria-expanded={isOpen}
        aria-haspopup="menu"
        aria-label="More views"
        id={workbookFocusLandmarkId("moreViews")}
        data-active={activeSystemEntry === null ? "false" : "true"}
        data-testid={systemViewSwitcherTriggerTestId()}
        data-view-schema-id={activeSystemEntry?.viewSchemaId ?? ""}
        style={systemViewSwitcherTriggerStyle}
        title={disabled ? "Incident access is being checked." : undefined}
        onClick={() => {
          if (isOpen) {
            navigation.close({ restoreTriggerFocus: false });
            return;
          }
          openMenu();
        }}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            openMenu();
          }
          if (event.key === "Escape" && isOpen) {
            event.preventDefault();
            event.stopPropagation();
            navigation.close({ restoreTriggerFocus: true });
          }
        }}
      >
        <span style={systemViewSwitcherTriggerLabelStyle}>More views</span>
      </Button>
      {isOpen ? (
        <div
          data-testid={systemViewSwitcherMenuTestId()}
          id={systemViewSwitcherMenuTestId()}
          ref={menuRef}
          role="menu"
          data-cut-end={surface["data-cut-end"]}
          data-cut-start={surface["data-cut-start"]}
          style={{
            ...systemViewSwitcherMenuStyle,
            ...surface.style,
            maxBlockSize: room ?? undefined,
          }}
          tabIndex={-1}
          onKeyDown={(event) => {
            if (event.defaultPrevented || navigation.activeKey === null) return;
            navigation.onItemKeyDown(event, navigation.activeKey);
          }}
        >
          {systemWorkbookSurfaceGroups.map((group) => (
            <fieldset
              key={group.token}
              aria-label={group.label}
              data-testid={systemViewSwitcherGroupTestId(group.token)}
              style={systemViewSwitcherGroupStyle}
            >
              <legend style={systemViewSwitcherGroupLabelStyle}>
                {group.label}
              </legend>
              {group.entries.map((entry) => {
                const isSelected = entry.viewSchemaId === activeViewSchemaId;
                return (
                  <MenuItem
                    key={entry.viewSchemaId}
                    ref={navigation.registerItem(entry.viewSchemaId)}
                    aria-checked={isSelected}
                    data-testid={systemViewSwitcherOptionTestId(
                      group.token,
                      entry.viewSchemaId,
                    )}
                    data-view-schema-id={entry.viewSchemaId}
                    role="menuitemradio"
                    tabIndex={navigation.tabIndexFor(entry.viewSchemaId)}
                    onMouseDown={(event) => {
                      event.preventDefault();
                    }}
                    onClick={() => {
                      selectOption(entry.viewSchemaId);
                    }}
                    onKeyDown={(event) => {
                      navigation.onItemKeyDown(event, entry.viewSchemaId);
                    }}
                  >
                    {entry.contract.title}
                  </MenuItem>
                );
              })}
            </fieldset>
          ))}
          {extensions.length > 0 ? (
            <fieldset
              aria-label="Extensions"
              style={systemViewSwitcherGroupStyle}
            >
              <legend style={systemViewSwitcherGroupLabelStyle}>
                Extensions
              </legend>
              {extensions.map((extension) => (
                <MenuItem
                  key={extension.id}
                  role="menuitemradio"
                  aria-checked={extension.selected}
                  data-testid={extension.testId}
                  ref={navigation.registerItem(extension.id)}
                  tabIndex={navigation.tabIndexFor(extension.id)}
                  onClick={() => {
                    navigation.close({ restoreTriggerFocus: false });
                    extension.open();
                  }}
                  onKeyDown={(event) =>
                    navigation.onItemKeyDown(event, extension.id)
                  }
                >
                  {extension.label}
                </MenuItem>
              ))}
            </fieldset>
          ) : null}
        </div>
      ) : null}
    </fieldset>
  );
}

const systemViewSwitcherStyle = {
  position: "relative" as const,
  minWidth: 0,
  border: 0,
  margin: 0,
  padding: 0,
};

// Layout only: the trigger fills its slot and keeps the strip's height.
const systemViewSwitcherTriggerStyle = {
  width: "100%",
  minWidth: 0,
  justifyContent: "space-between",
  gap: "0.75rem",
  minBlockSize: "var(--ct-layout-statusStripHeight)",
};

// Footer navigation yields before save status; the accessible name stays whole.
const systemViewSwitcherTriggerLabelStyle = {
  minWidth: 0,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
};

const systemViewSwitcherMenuStyle = {
  position: "absolute" as const,
  zIndex: 10,
  insetBlockEnd: "calc(100% + 0.35rem)",
  insetInlineStart: 0,
  width: "min(26rem, 80vw)",
  // The block size limit is measured: the room above the trigger.
  boxSizing: "border-box" as const,
  overflowY: "auto" as const,
  overscrollBehavior: "contain" as const,
  border: "var(--ct-border-hairline)",
  borderRadius: "var(--ct-rounded-md)",
  background: "var(--ct-colors-surface-1)",
  padding: "0.5rem",
};

const systemViewSwitcherGroupStyle = {
  display: "grid",
  gap: "0.25rem",
  padding: "0.35rem 0",
  border: 0,
  margin: 0,
  minInlineSize: 0,
};

// A group heading is low-emphasis metadata: the accent is not for headings.
const systemViewSwitcherGroupLabelStyle = {
  ...workbookTypography("metadata"),
  margin: "0.2rem 0.45rem",
  padding: 0,
  textTransform: "uppercase" as const,
  color: "var(--ct-colors-ink-subtle)",
};
