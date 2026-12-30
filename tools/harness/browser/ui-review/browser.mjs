import { freeze } from "./immutable.mjs";
import { captureObservation, textSpacingAttribute, textSpacingStylesheet } from "./browser-observation.mjs";
import { chromium } from "playwright";
import { randomBytes } from "node:crypto";
import { browserReadiness } from "../../readiness/installed-readiness.mjs";
import { preparationFailure } from "./failure.mjs";
import { ReviewFailure, limits, schemaID, validate } from "./contract.mjs";
import { reviewTotp } from "../design-review-seed.mjs";
import { ownedProcess } from "./ownership.mjs";
import { readRendererAttachment } from "../renderer-attachment.mjs";
import { WriteHold } from "./write-hold.mjs";

export function browserReady() {
  try { browserReadiness(); }
  catch (cause) { throw preparationFailure(cause); }
}
function boundedText(value, maximum = 4096) {
  const bytes = Buffer.from(value);
  if (bytes.length <= maximum) return { value, truncated: false };
  let end = maximum;
  while (end > 0 && (bytes[end] & 0xc0) === 0x80) end--;
  return { value: bytes.subarray(0, end).toString("utf8"), truncated: true };
}
// A chord letter is sent as the unshifted lowercase key, as a US keyboard sends it.
const playwrightKey = (key) => key.replace(/\+([A-Z])$/u, (_match, letter) => `+${letter.toLowerCase()}`);
const unavailableAxe = (status = "unavailable") => ({ status, engine_version: null, scope: "main_document", violations: [], incomplete: [], unassessed_frames: null });
export class ReviewBrowser {
  constructor({ origin, mode, environment, actors = {}, onLost = () => {}, onOwnedResource = () => {} }) {
    this.origin = origin; this.mode = mode; this.actors = actors; this.onLost = onLost;
    this.onOwnedResource = onOwnedResource;
    this.environment = environment;
    this.epoch = 0; this.generation = 0; this.references = new Map(); this.sequence = 0; this.needsSnapshot = false; this.closing = false;
    this.channels = { console: { records: [], truncated: false }, network: { records: [], truncated: false } };
    this.hold = new WriteHold({ origin }); this.hovering = false; this.parking = Promise.resolve();
  }
  async start() {
    browserReady();
    try {
      if (this.mode === "seeded") {
        this.renderer = readRendererAttachment(this.environment);
        this.browser = await chromium.connect(this.renderer.environment.CARTULARY_VISUAL_RENDERER_WS_ENDPOINT, { exposeNetwork: "<loopback>", timeout: 30000 });
      } else {
      this.server = await chromium.launchServer({ host: "127.0.0.1", headless: true, timeout: 30000, env: { PATH: "/usr/bin:/bin", HOME: process.env.HOME ?? "/tmp", LANG: "en_US.UTF-8" } });
      this.process = ownedProcess(this.server.process().pid);
      await this.onOwnedResource({ kind: "browser_process", target: this.process });
      this.browser = await chromium.connect(this.server.wsEndpoint(), { timeout: 30000 });
      }
    }
    catch (cause) { throw new ReviewFailure("startup_failed", { cause }); }
    this.browser.on("disconnected", () => { if (!this.closing) this.onLost(new ReviewFailure("session_lost")); });
    await this.newContext();
    await this.page.goto(this.origin, { waitUntil: "domcontentloaded", timeout: 30000 });
    this.checkFault();
    return this;
  }
  async newContext() {
    await this.hold.end();
    await this.context?.close(); this.references.clear(); this.fault = null;
    // A new page has its pointer at the viewport origin.
    this.hovering = false; this.parking = Promise.resolve();
    this.context = await this.browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, locale: "en-US", colorScheme: "light", acceptDownloads: false });
    await this.context.route("**/*", async (route) => {
      const request = route.request();
      if (request.isNavigationRequest() && new URL(request.url()).origin !== this.origin) { this.fault = new ReviewFailure("navigation_boundary"); await route.abort(); }
      else await route.continue();
    });
    this.page = await this.context.newPage(); this.page.setDefaultTimeout(limits.action);
    // Playwright routes only the first URL of a server redirect chain. Chromium's
    // request-stage interception applies the same origin boundary to every hop.
    // This stays private to the pinned Playwright adapter.
    const navigation = await this.context.newCDPSession(this.page);
    // A service worker could answer for the server or send a navigation elsewhere.
    // Chromium bypasses workers itself, and only while the Network domain is on;
    // Playwright's own option is a script in every frame, which throws in a sandboxed one.
    await navigation.send("Network.enable");
    await navigation.send("Network.setBypassServiceWorker", { bypass: true });
    await navigation.send("Fetch.enable", { patterns: [{ resourceType: "Document", requestStage: "Request" }] });
    navigation.on("Fetch.requestPaused", async ({ requestId, request }) => {
      try {
        if (new URL(request.url).origin !== this.origin) {
          this.fault = new ReviewFailure("navigation_boundary");
          await navigation.send("Fetch.failRequest", { requestId, errorReason: "BlockedByClient" });
        } else await navigation.send("Fetch.continueRequest", { requestId });
      } catch { if (!this.closing) this.fault ??= new ReviewFailure("target_unavailable"); }
    });
    this.page.on("popup", (popup) => { this.fault = new ReviewFailure("target_unavailable"); void popup.close(); });
    this.page.on("dialog", () => { this.fault = new ReviewFailure("target_unavailable"); });
    this.page.on("crash", () => this.onLost(new ReviewFailure("session_lost")));
    this.page.on("framenavigated", (frame) => {
      if (frame !== this.page.mainFrame()) return;
      this.generation++; this.references.clear();
      void this.hold.end(); if (this.hovering) void this.park();
      this.channels = { console: { records: [], truncated: false }, network: { records: [], truncated: false } };
      if (frame.url() !== "about:blank" && new URL(frame.url()).origin !== this.origin) { this.fault = new ReviewFailure("navigation_boundary"); this.onLost(this.fault); }
    });
    this.page.on("console", (message) => {
      const types = { error: "error", warning: "warning", info: "info", debug: "debug", log: "info" };
      const text = boundedText(message.text());
      this.record("console", { level: types[message.type()] ?? "debug", text: text.value }, text.truncated);
    });
    this.page.on("pageerror", (error) => { const text = boundedText(error.message); this.record("console", { level: "error", text: text.value }, text.truncated); });
    this.page.on("response", (response) => { const url = boundedText(response.url()); this.record("network", { method: response.request().method(), url: url.value, status: response.status(), outcome: "response" }, url.truncated); });
    this.page.on("requestfailed", (request) => { const url = boundedText(request.url()); this.record("network", { method: request.method(), url: url.value, status: null, outcome: "failed" }, url.truncated); });
  }
  record(channel, record, truncated) {
    const collection = this.channels[channel]; collection.records.push({ sequence: ++this.sequence, ...record });
    if (collection.records.length > 200) { collection.records.shift(); collection.truncated = true; }
    collection.truncated ||= truncated;
  }
  // Parked is the viewport origin. Every pointer action but hover, a resize and a
  // navigation leave the pointer there, so no capture shows a hover nobody asked for.
  // The navigation listener parks for every navigation, the adapter's own included.
  park() { this.hovering = false; this.parking = this.page.mouse.move(0, 0).catch(() => {}); return this.parking; }
  checkFault() { if (this.fault) { const error = this.fault; this.fault = null; throw error; } }
  validateAction(request) {
    if (request.expected_epoch !== this.epoch || (request.parameters.target?.kind === "element_ref" && request.parameters.target.epoch !== this.epoch)) throw new ReviewFailure("session_mismatch");
    if (this.needsSnapshot && request.action !== "snapshot") throw new ReviewFailure("session_mismatch");
    if (request.action === "authenticate" && this.mode !== "seeded") throw new ReviewFailure("invalid_request");
    if (request.parameters.target?.kind === "element_ref") {
      const ref = this.references.get(request.parameters.target.value);
      if (!ref || ref.epoch !== this.epoch || ref.generation !== this.generation) throw new ReviewFailure("session_mismatch");
    }
  }
  async resolve(target) {
    if (target.kind === "element_ref") {
      const ref = this.references.get(target.value);
      if (target.epoch !== this.epoch || !ref || ref.epoch !== this.epoch || ref.generation !== this.generation) throw new ReviewFailure("session_mismatch");
      if (!await ref.handle.evaluate((node) => node.isConnected)) throw new ReviewFailure("target_unavailable");
      return ref.handle;
    }
    const locator = target.kind === "test_id" ? this.page.getByTestId(target.value) : this.page.getByRole(target.role, { name: target.name, exact: true });
    if (await locator.count() !== 1) throw new ReviewFailure("target_unavailable");
    const handle = await locator.elementHandle();
    if (!handle || !await handle.evaluate((node) => node.isConnected)) throw new ReviewFailure("target_unavailable");
    return handle;
  }
  async action(request) {
    this.validateAction(request);
    await this.parking;
    const { action, parameters } = request;
    let target;
    try { target = parameters.target ? await this.resolve(parameters.target) : null; }
    finally { if (action !== "snapshot") { this.epoch++; await this.clearReferences(target); } }
    try {
      // The pointer can rest on a disabled control; every other action needs an enabled one.
      if (target && (!await target.isVisible() || (action !== "hover" && !await target.isEnabled()))) throw new ReviewFailure("target_unavailable");
      switch (action) {
        case "snapshot": return await this.snapshot();
        case "navigate": await this.hold.end(); await this.page.goto(new URL(parameters.path, this.origin).href, { timeout: limits.operation, waitUntil: "domcontentloaded" }); await this.parking; break;
        case "click": await target.click({ timeout: limits.action }); await this.park(); break;
        case "hover": await target.hover({ timeout: limits.action }); this.hovering = true; break;
        case "hold_writes": if (parameters.held) await this.hold.start(this.context, this.page); else await this.hold.end(); break;
        case "fill": await target.fill(parameters.text, { timeout: limits.action }); break;
        case "select": await target.selectOption(parameters.values.map((value) => ({ value })), { timeout: limits.action }); break;
        case "focus": await target.focus(); if (!await target.evaluate((node) => document.activeElement === node)) throw new ReviewFailure("target_unavailable"); break;
        case "press": if (target) await target.press(playwrightKey(parameters.key), { timeout: limits.action }); else await this.page.keyboard.press(playwrightKey(parameters.key)); break;
        case "scroll": if (target) await target.evaluate((node, position) => { node.scrollLeft = position.x; node.scrollTop = position.y; }, parameters); else await this.page.evaluate(({ x, y }) => window.scrollTo({ left: x, top: y, behavior: "instant" }), parameters); break;
        case "zoom": await this.page.evaluate((percent) => { document.documentElement.style.zoom = `${percent}%`; }, parameters.percent); break;
        case "text_spacing": await this.page.evaluate(({ spacing, attribute, stylesheet }) => {
          const current = document.querySelector(`style[${attribute}]`);
          if (spacing === "default") { current?.remove(); return; }
          if (current) return;
          const style = document.createElement("style"); style.setAttribute(attribute, ""); style.textContent = stylesheet;
          (document.head ?? document.documentElement).append(style);
        }, { spacing: parameters.spacing, attribute: textSpacingAttribute, stylesheet: textSpacingStylesheet }); break;
        case "resize": await this.page.setViewportSize({ width: parameters.width, height: parameters.height }); await this.park(); break;
        case "authenticate": await this.authenticate(parameters.actor); break;
        default: throw new ReviewFailure("invalid_request");
      }
      this.checkFault();
      if (!target && ["scroll", "press"].includes(action)) target = (await this.page.evaluateHandle((kind) => kind === "scroll" ? document.scrollingElement : document.activeElement, action)).asElement();
      return await this.observe(target ? [{ target: parameters.target, handle: target }] : []);
    } catch (cause) {
      this.checkFault();
      if (cause instanceof ReviewFailure) throw cause;
      if (cause.name === "TimeoutError") { this.needsSnapshot = true; throw new ReviewFailure("operation_expired", { cause }); }
      throw new ReviewFailure("target_unavailable", { cause });
    } finally { if (action !== "snapshot") await target?.dispose(); }
  }
  async authenticate(actor) {
    const account = this.actors[actor]; if (!account) throw new ReviewFailure("invalid_request");
    await this.newContext();
    // The normal authentication endpoint enforces the same password/MFA policy;
    // the isolated context receives its cookies, never another actor's storage.
    const body = { username: account.email, password: account.password, ...(account.totp_setup_key ? { second_factor: { kind: "totp", assertion: { code: reviewTotp(account.totp_setup_key) } } } : {}) };
    const response = await this.context.request.post(`${this.origin}/api/v1/auth/login`, { data: body, timeout: limits.action, maxRedirects: 0 });
    if (!response.ok()) throw new ReviewFailure("target_unavailable");
    await this.page.goto(this.origin, { timeout: limits.action, waitUntil: "domcontentloaded" });
  }
  async snapshot() {
    await this.clearReferences();
    const selected = await this.page.evaluateHandle(() => {
      const result = [];
      for (const node of document.querySelectorAll('button,a[href],input,select,textarea,[role],h1,h2,h3,h4,h5,h6,[tabindex]')) {
        if (result.length === 64) break;
        const rect = node.getBoundingClientRect();
        if (rect.width > 0 && rect.height > 0 && getComputedStyle(node).visibility !== "hidden") result.push(node);
      }
      return result;
    });
    const properties = await selected.getProperties(); const observed = [...properties.values()].map((handle) => ({ handle: handle.asElement() })).filter((entry) => entry.handle);
    await selected.dispose();
    const value = await this.observe(observed, { allocate: true }); this.needsSnapshot = false; return value;
  }
  async clearReferences(except) {
    const previous = [...this.references.values()]; this.references.clear();
    await Promise.all(previous.filter((entry) => entry.handle !== except).map((entry) => entry.handle.dispose()));
  }
  async observe(entries = [], { allocate = false } = {}) {
    const elements = [];
    for (const entry of entries) {
      const id = `element-${randomBytes(16).toString("hex")}`;
      if (allocate) this.references.set(id, { handle: entry.handle, epoch: this.epoch, generation: this.generation });
      const target = entry.target ?? { kind: "element_ref", value: id, epoch: this.epoch };
      const detail = await entry.handle.evaluate((node) => {
        const rect = node.getBoundingClientRect(); const style = getComputedStyle(node);
        const x = Math.max(0, rect.x), y = Math.max(0, rect.y), right = Math.min(innerWidth, rect.right), bottom = Math.min(innerHeight, rect.bottom);
        const names = ["font-family", "font-size", "font-weight", "line-height", "color", "background-color", "padding", "gap", "overflow-x", "overflow-y"];
        return { role: node.getAttribute("role"), name: node.getAttribute("aria-label"), text: node.textContent, rect: { x: rect.x, y: rect.y, width: rect.width, height: rect.height }, visible_rect: right > x && bottom > y ? { x, y, width: right - x, height: bottom - y } : null, focused: document.activeElement === node, disabled: node.matches(":disabled") || node.getAttribute("aria-disabled") === "true", scroll: { left: node.scrollLeft, top: node.scrollTop, client_width: node.clientWidth, client_height: node.clientHeight, scroll_width: node.scrollWidth, scroll_height: node.scrollHeight }, style: Object.fromEntries(names.map((name) => [name.replaceAll("-", "_"), style.getPropertyValue(name)])), overflow_candidate: node.scrollWidth > node.clientWidth + 1 || node.scrollHeight > node.clientHeight + 1 };
      });
      const text = detail.text === null ? null : boundedText(detail.text);
      elements.push({ target, resolved_ref: id, ...detail, text: text?.value ?? null, text_truncated: text?.truncated ?? false });
    }
    const accessibility_snapshot = await this.page.locator("body").ariaSnapshot({ timeout: limits.action });
    if (Buffer.byteLength(accessibility_snapshot) > limits.snapshot) throw new ReviewFailure("observation_limit");
    const fonts = await this.page.evaluate(() => Array.from(document.fonts, ({ family, style, weight, status }) => ({ family, style, weight, status })));
    if (fonts.length > 128 || fonts.some((font) => Object.values(font).some((value) => Buffer.byteLength(value) > 1024))) throw new ReviewFailure("observation_limit");
    const axe = { ...unavailableAxe("disabled"), unassessed_frames: await this.page.locator("iframe").count() };
    return freeze(validate("observations", { schema_id: schemaID("observations"), elements, fonts, accessibility_snapshot, axe, ...structuredClone(this.channels) }));
  }
  version() { return this.browser.version(); }
  async bindDiagnostic(session, directory) {
    if (!this.renderer) return this.browser.bind(session, { host: "127.0.0.1", port: 0, workspaceDir: directory });
    const { containerPort, hostPort } = this.renderer.diagnosticBinding;
    const { endpoint } = await this.browser.bind(session, { host: "0.0.0.0", port: containerPort, workspaceDir: "/home/pwuser/review-diagnostic" });
    const url = new URL(endpoint);
    if (url.protocol !== "ws:" || url.hostname !== "0.0.0.0" || url.port !== String(containerPort) || !/^\/[A-Za-z0-9_-]+$/u.test(url.pathname) || url.search || url.hash || url.username || url.password) throw new ReviewFailure("target_unavailable");
    url.hostname = "127.0.0.1";
    url.port = String(hostPort);
    return { endpoint: url.href };
  }
  async capture(request, context, operationID, stage) {
    if (request.expected_epoch !== this.epoch || this.needsSnapshot) throw new ReviewFailure("session_mismatch");
    await this.parking;
    // Only this adapter grants driver access to its observation implementation.
    const owner = this;
    const capability = Object.freeze({ page: this.page, get epoch() { return owner.epoch; }, get generation() { return owner.generation; }, get pointer() { return owner.hovering ? "hovering" : "parked"; }, get writesHeld() { return owner.hold.held; }, resolve: (target) => owner.resolve(target), observe: (entries) => owner.observe(entries) });
    return captureObservation(capability, request, context, operationID, stage);
  }

}
