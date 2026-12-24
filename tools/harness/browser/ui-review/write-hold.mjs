// A write hold delays delivery only. Chromium pauses each response of the page
// before the page receives it, in a session that belongs to the hold, and the
// hold continues that same response later. Nothing is re-issued or rebuilt, so
// no request or response is fabricated, altered, dropped or reordered.
export const holdBounds = Object.freeze({ responses: 64, duration: 120000 });
const reads = new Set(["GET", "HEAD", "OPTIONS"]);

export class WriteHold {
  constructor({ origin, bounds = holdBounds }) {
    this.origin = origin; this.bounds = bounds;
    this.held = false;
    this.queue = []; this.order = Promise.resolve(); this.timer = null; this.session = null;
  }
  get withheld() { return this.queue.length; }
  async start(context, page) {
    if (this.held) return;
    await this.order;
    const session = await context.newCDPSession(page);
    this.session = session; this.held = true;
    session.on("Fetch.requestPaused", (event) => this.arrived(session, event));
    try { await session.send("Fetch.enable", { patterns: [{ urlPattern: "*", requestStage: "Response" }] }); }
    catch (cause) { this.held = false; this.session = null; throw cause; }
    this.timer = setTimeout(() => void this.end(), this.bounds.duration);
    this.timer.unref();
  }
  arrived(session, { requestId, request }) {
    // A response whose request the page has cancelled has nowhere to go.
    const deliver = () => session.send("Fetch.continueRequest", { requestId }).catch(() => {});
    if (reads.has(request.method) || new URL(request.url).origin !== this.origin) { void deliver(); return; }
    if (!this.held) { this.order = this.order.then(deliver); return; }
    this.queue.push(deliver);
    // One response past the bound ends the hold, so the bound never costs a response or its place.
    if (this.withheld > this.bounds.responses) void this.end();
  }
  // Delivers every withheld response in arrival order, then stops pausing.
  end() {
    if (!this.held) return this.order;
    this.held = false; clearTimeout(this.timer);
    const session = this.session; this.session = null;
    for (const deliver of this.queue.splice(0)) this.order = this.order.then(deliver);
    // Chromium continues by itself a response that is paused when pausing stops.
    this.order = this.order.then(async () => {
      await session.send("Fetch.disable").catch(() => {});
      await session.detach().catch(() => {});
    });
    return this.order;
  }
}
