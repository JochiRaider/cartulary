# reporting/

[Source overview / parent](../README.md)

Reporting owns captured snapshot and internal-draft render commands, exact common
Job observation, cancellation, and presentation. The application adapter owns
session/profile authority and lifetime. Drawer detachment pauses local observation;
server work continues. Returning to the drawer requires explicit refresh or exact
request recovery. Replacing the account or incident retires protected state.

| File | Responsibility |
| --- | --- |
| [ReportingController.ts](ReportingController.ts) | Immutable request admission, bounded reads, monotonic Job receipts, exact cancellation, snapshot binding, and the incident's release list with files read into browser memory. |
| [ReportingController.node.test.ts](ReportingController.node.test.ts) | Uncertain replay, identity rejection, authority retirement, cancellation and bounded observation. |
| [ReportingPanel.tsx](ReportingPanel.tsx) | Nonmodal snapshot/internal-draft controls, retained Job status, and the release list with `Open` and `Download`. |

Internal drafts are not approvals or publication, and the list labels them so in
every state. `Download` saves the file from the content route. `Open` reads it
into browser memory: a PDF opens in the browser's PDF viewer, an SVG shows as an
image. A release file never loads as a document of the application's origin.
This surface does not implement report composition authoring or external
release approval.

Public transport is owned by [reportingClient](../services/reportingClient.ts).
