# reportBuilder/view/

[Report builder / parent](../README.md)

The live slide view (Report Composition REQ-RC-141; design §13.2). The browser
draws each slide with the slide kit's `drawSlide`, the drawing the export's
renderer prints, into a shadow root at 1280 by 720 pixels and scales the
result to fit its region. [SlideView.tsx](SlideView.tsx) is the React surface;
[slideViewController.ts](slideViewController.ts) does the work without React.

A view is the canvas or a thumbnail of the slide rail. A thumbnail draws
nothing until its region first comes into view and keeps its drawing when the
region leaves it. A thumbnail draws its first slide at once and waits for
300 ms of quiet before drawing later text edits. Image edits bypass the delay
so covers change with the canvas. Only the canvas reports to the editor.

Diagrams are drawn only in the diagram frame (Core 04 REQ-04-046e): one
`<iframe sandbox="allow-scripts">` per open builder, loaded by URL from
`/assets/report-builder/diagram-frame.html`. The web build bundles
[diagramFrameScript.ts](diagramFrameScript.ts) with the pinned Mermaid and the
kit's drawer into that one self-contained document, under a policy that
admits only its own script by hash and no request, a font's among them
(`apps/web/vite.config.ts`). The document holds no font. The builder page
reads each deck font file from the web build once
([deckFontFiles.ts](../../services/deckFontFiles.ts)), declares its own
faces from the bytes, and sends each frame that becomes ready the files of
the deck's sans family by message, before any diagram
([diagramFrameProtocol.ts](diagramFrameProtocol.ts)). The frame's script
hands those bytes to the kit, which declares the faces, and a diagram asked
for earlier waits until they have loaded. The slide kit names the files for
both sides. A page that cannot read a file asks the frame for nothing, and
its slides say that the deck's fonts are missing. The frame's response headers, its
sandboxing policy among them, are authored once in that file; the build emits
them beside the frame as `diagram-frame.headers.json`, and the preview server
and the Go server (`internal/platform/httpapi`) send exactly that file's
headers with the frame. The Go server refuses a build that holds the frame
without valid headers. Nothing of the frame or Mermaid is in
the application's bundle. The page posts `{ request, blockID, body }` and takes
`{ request, result, line }` back only from that frame's window with the opaque
origin `null`; the frame takes requests only from its parent and draws one
diagram at a time. Every drawing passes the kit's deck SVG admission
(`admitDeckSVG`) before the page shows it. The frame carries Mermaid's chunk
for each deck diagram type and the one parser grammar a deck type reads, the
pie chart's; `vite.config.ts` lists both and fails the build when Mermaid no
longer has one of them. That parser is built on a language server library.
The [Mermaid patch](../../../../../packages/report-renderer/patches/mermaid@12.2.0.patch)
removes one notification type from it, which nothing here sends and whose
method name the telemetry boundary refuses in a built browser bundle
(`make test-slice OPERATION=harness.otel_conformance`). A Mermaid upgrade
carries that hunk to the new parser chunk.

The page keeps the last 256 drawings the frame made, by block, Mermaid text,
positions and reveals (a drawing is deterministic for those, REQ-RC-113, and
its SVG ids come from the block), and answers a view that asks for one again
without asking the frame, still in the order the views asked. Only what the
frame answered is kept: the refusal that stands for a frame that navigated,
timed out or closed is not. When a frame navigates, every text it was asked to
draw is refused and its kept drawings are dropped; a refused text is never
answered from them.

A diagram is drawn when it first appears and again 250 ms after its text stops
changing. Text that does not parse keeps the last good drawing on the slide and
reports the fault with the line Mermaid stopped at. Diagrams whose smallest
text is below 10 px on the slide are reported and never blocked (REQ-RC-114).

An image is read through Evidence's preview only: a preview handle for its
record, withheld unless the handle's incident is the deck's, redeemed into the
file's bytes, read in its stored pixel grid with the Exif orientation taken
out, cropped and covered in opaque black on a canvas, and given to the slide
as PNG bytes (REQ-RC-120 to REQ-RC-122, REQ-RC-126). The slide never receives
the original. The image is drawn only when the handle names the block's
`file_sha256` and the bytes have it; a record whose file was replaced since
is withheld with the new file's SHA-256, and a file Evidence names no SHA-256
for is withheld. Anything Evidence will not preview, and any file the export
would refuse, is drawn as a withheld placeholder with the reason.

Each open builder owns an in-memory image store for one user and incident.
A new paint asks Evidence for an inline preview handle even when the file
is cached. Only an approved handle for the same record and digest can reuse
verified source bytes. Concurrent readers share a redemption. The crop controls
use the same source grid. Its least-recently-used cache holds up to 32 MiB of
verified files. The selected block keeps one decoded bitmap and its verified
dimensions until deselection or invalidation. Even after source byte eviction,
a matching fresh handle allows a crop or cover repaint from that bitmap.
Cropped and covered PNGs have a separate 96 MiB budget.

While access is pending, views can reuse only the overlap with previously
shown, already covered pixels. They apply the new covers before drawing.
The pixels come from the last picture of the block that had decoded, which
is the one before the newest while the newest decodes, so a change made in
that time still shows a picture. A draw without a picture for the block ends
that: nothing shown before a withheld or unread image is reused later.
A record change, replacement or refusal invalidates affected views even
after PNG eviction. The screenshot picker also discards its object URLs
and cancels superseded requests. Protected reads report HTTP 401 and 403
immediately and validated incident or credential denials once under the
dispatch revision. A superseded denial retries the read once. An evidence
refusal affects the record only. Suspension clears the store and
blocks reads until recovery. Closing the workspace or losing access releases
all images and cancels reads. No image is written to persistent storage.

A parse fault can keep the last drawing. A layout fault clears it, ends
drawing edits and reports `diagram_layout_failed`. See the
[slide kit](../../../../../packages/slide-kit/README.md) for engine selection.

## Files

| File | Responsibility |
| --- | --- |
| [SlideView.tsx](SlideView.tsx) | One slide at one step in a shadow root, scaled to fit its region at the slide's proportions; as the canvas it reports to its caller, as a thumbnail it draws once in view and pauses on changes. |
| [diagramDrawingCache.ts](diagramDrawingCache.ts) | The drawings the frame made, by block, text, positions and reveals, least recently used dropped first. |
| [diagramErrorLine.ts](diagramErrorLine.ts) | Maps the line Mermaid's parser names back to the line of the analyst's text. |
| [diagramFrame.ts](diagramFrame.ts) | The page's side of the frame: the sandboxed iframe, the font files sent to a frame that is ready, message filtering, one request at a time, deck SVG admission and the drawings kept. |
| [diagramFrameProtocol.ts](diagramFrameProtocol.ts) | The frame's URL, the families it draws with and its three messages (fonts, request, reply), each rebuilt from known members on receipt. |
| [diagramFrameScript.ts](diagramFrameScript.ts) | The frame's script: the kit's drawer with the pinned Mermaid and the fonts its parent sends, answering its parent only. Built into the frame document, never imported. |
| [mermaidBuild.d.ts](mermaidBuild.d.ts) | Types for the pinned Mermaid build files the frame imports. |
| [decodeImage.ts](decodeImage.ts) | Decode the stored image without color conversion. |
| [verifiedSources.ts](verifiedSources.ts) | Shared verified files, crop grids and selected bitmap lifetime. |
| [slideImageStore.ts](slideImageStore.ts) | The open builder's images: shared reads, kept results, change notices, dropping a withheld record's other images and the byte limit. |
| [slideImages.ts](slideImages.ts) | One image block's preview, incident check, stored grid, crop and covers, as PNG bytes or a withheld reason. |
| [slideViewContext.ts](slideViewContext.ts) | What an open builder shares: the frame, the deck font files read once and the faces declared from them on the page, the preview client and the image store. |
| [slideViewController.ts](slideViewController.ts) | Draws one slide at one step as the canvas or a thumbnail; diagram redraws, last good drawings, faults, image states, placeholders, an image's last pixels under its new covers while they are read, and the small-text report. |
| [storedImage.ts](storedImage.ts) | PNG, JPEG and GIF type and grid from the bytes, and the file without its Exif data. |

## Tests

| File | Responsibility |
| --- | --- |
| [SlideView.test.tsx](SlideView.test.tsx) | Shadow root drawing, fit scaling at 16:9, step changes, clearing on unmount, and thumbnails drawn once in view, without IntersectionObserver, after the pause and without reports. |
| [diagramDrawingCache.node.test.ts](diagramDrawingCache.node.test.ts) | The key, least recently used eviction and forgetting texts. |
| [diagramErrorLine.node.test.ts](diagramErrorLine.node.test.ts) | Line mapping over comment lines, leading blank lines, carriage returns and errors past the end. |
| [diagramFrame.test.ts](diagramFrame.test.ts) | Sandbox and URL, ready handshake, the font files sent once to each frame before any diagram and nothing asked when one cannot be read, one request at a time, message filtering, refusal of drawings the admission refuses, and drawings and faults answered again in order without the frame. |
| [diagramFrameProtocol.node.test.ts](diagramFrameProtocol.node.test.ts) | Writing the fonts message, and reading and refusing all three messages. |
| [slideImageStore.node.test.ts](slideImageStore.node.test.ts) | Shared reads, fresh and unavailable reads, change notices, a withheld record's other images, stopping reads and the byte limit. |
| [slideImages.test.ts](slideImages.test.ts) | Withheld reasons, incident check, crop and cover drawing and the decoded grid check. |
| [slideViewContext.test.ts](slideViewContext.test.ts) | One frame and the deck fonts from the build's files when the builder opens, each file read once for the page's faces and the frame's, no file read by a page that cannot declare faces, and an image store whose reads stop when it closes. |
| [slideViewController.test.ts](slideViewController.test.ts) | Font wait, redraw pause, last good drawing with fault line, small text, image placeholders, retries, disposal, thumbnails taking and following the canvas's images, last pixels kept under new covers only for the same grid and never once their record is withheld, and those pixels taken from the last picture that had decoded. |
| [storedImage.node.test.ts](storedImage.node.test.ts) | Grid reading, Exif removal and refused files. |
