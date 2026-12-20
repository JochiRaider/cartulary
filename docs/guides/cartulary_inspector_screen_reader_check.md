# Cartulary Inspector Screen Reader Check

**Status**: Implementation-support guide
**Authority**: Core 03 and Design §§7.3, 8.3A–8.5, 12.7 and 14 own inspector
behavior. This guide is a manual check of what a screen reader announces; it is
not conformance evidence and no test or gate reads it.

## Purpose

Browser rows and rendered review prove names, states, focus and Escape order
through the accessibility tree. They cannot prove what a screen reader says.
This check listens for the inspector features that depend most on
announcements: section navigation and its chooser, nested disclosures, the
Escape order, reopening at a section and confirmation dialogs. Run it at the
end of inspector work, and whenever those features change.

## Setup

- Linux reference profile, Chromium, the Orca screen reader with its default
  verbosity, and a seeded review stack started with `make ui-review`.
- Open the printed review origin in Chromium and sign in as the editor, then
  repeat the checks that name a role as the admin and the viewer. The review
  session's private access file lists the seeded accounts; use a separate
  browser profile per role.
- Open the `BROWSER-REVIEW` investigation on the Timeline surface.
- Run every check at a 1280×720 window (adjacent inspector), then repeat the
  chooser and Escape checks at a 320×640 window (overlay inspector).
- Stop the session with `make ui-review-stop` when finished.

## Checks

Record what Orca actually says. A check passes when the announcement carries
the expected name, role and state in any order and wording Orca uses.

| Id | Action | Expected announcement |
| --- | --- | --- |
| SR-1 | Arrow to a saved row's cell and activate Inspect. | The record's title as a heading, then the focused control's name and role. |
| SR-2 | Tab to the section buttons at 1280. | Each button's name; the current section is announced as current. |
| SR-3 | At 320, Tab to the section chooser. | "Sections: <current section>", a button, collapsed. |
| SR-4 | Open the chooser and choose History. | The chooser, expanded; the "Inspector sections" navigation with five buttons, the current one announced as current; after choosing, the History heading or control that receives focus, and the chooser then reads "Sections: History". |
| SR-5 | Expand Record context with Space. | Its name and "expanded"; collapsing it says "collapsed". |
| SR-6 | In History, open history, then expand an event's Event details and its Event metadata. | "Event details for <event>, <time>", expanded; then "Event metadata", expanded. |
| SR-7 | Press Escape three times without moving focus. | Event metadata, collapsed; then the event's Event details, collapsed; then the inspector closes and the cell that opened it is announced. |
| SR-8 | Choose History, close the inspector, and open the same row again. | The same section is current; at 320 the chooser reads "Sections: History". No announcement names a different section. |
| SR-9 | As admin, focus an update event's "Reverse history entry" and press Enter. | An alert dialog named "Reverse history entry confirmation" with its question; Escape closes it and returns to "Reverse history entry" without a change. |
| SR-10 | As viewer, open a saved row's inspector. | Read-only fields and relationships are announced without edit controls; unavailable actions give their reason. |
| SR-11 | Load History and press "Refresh history". | Loading and completion are announced politely once, without repeating on every key. |

## Recording a pass

Record the date, Orca and Chromium versions, the source commit and, for each
check, pass or the announcement heard. Triage each failure: compare the
accessibility tree in a rendered review against the expected name, role and
state, and fix the owner component, not the announcement text alone. Keep the
record with the work's handoff, not in this guide.
