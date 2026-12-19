import { createServer as createHTTPServer } from "node:http";
import { createRequire } from "node:module";
import path from "node:path";

import {
  createServer,
  type resolveOptions,
  type ViteSlidevPlugin,
} from "@slidev/cli";

import type { BrowserEndpoint } from "./browser-policy.ts";

export type SlidevOptions = Awaited<ReturnType<typeof resolveOptions>>;
export type SlidevPluginOptions = NonNullable<
  Parameters<typeof ViteSlidevPlugin>[1]
>;

export interface HostResponse {
  readonly type: string;
  readonly body: Uint8Array | string;
}

export interface SlidevHost {
  // Closes Slidev's server, waits for a dependency bundle in flight, then
  // closes the endpoint. Browser contexts that use the endpoint must be
  // closed first: closing the endpoint waits for their websockets.
  close(): Promise<void>;
}

// Serves one attempt's Slidev project on the supervisor's single loopback
// endpoint. The caller owns the browser context; this host owns Slidev's
// server and the endpoint. `printPath` is the one print route the page
// loads; `route` answers the attempt's own data requests before Vite.
export async function openSlidevHost(input: {
  options: SlidevOptions;
  workDirectory: string;
  endpoint: BrowserEndpoint;
  printPath: string;
  slidev: SlidevPluginOptions;
  route?: (url: string) => HostResponse | undefined;
}): Promise<SlidevHost> {
  const { options, endpoint: declared } = input;
  let server: Awaited<ReturnType<typeof createServer>> | undefined;
  // Vite cancels a dependency bundle that is in flight when its server closes,
  // but does not wait for it: the bundler still writes under cacheDir after
  // close() has resolved, into a work directory its owner may have removed by
  // then. The bundler reports the start and the end of each write to its
  // plugins, so teardown can wait for one.
  let dependencyBundleClosed: (() => void) | undefined;
  let dependencyBundle = Promise.resolve();
  const dependencyBundleLifecycle = {
    name: "cartulary:dependency-bundle-lifecycle",
    outputOptions() {
      dependencyBundle = new Promise<void>((resolve) => {
        dependencyBundleClosed = resolve;
      });
    },
    closeBundle() {
      dependencyBundleClosed?.();
    },
  };
  const endpoint = createHTTPServer(async (request, response) => {
    if (!server) return void response.writeHead(503).end();
    if (request.method !== "GET") return void response.writeHead(405).end();
    const own = request.url ? input.route?.(request.url) : undefined;
    if (own) {
      response.writeHead(200, { "content-type": own.type }).end(own.body);
    } else if (request.url === input.printPath) {
      try {
        // Middleware hosting must apply Vite's HTML transform explicitly. It
        // installs the pinned client environment defines before Slidev starts.
        const html = await server.transformIndexHtml(
          request.url,
          options.utils.indexHtml,
        );
        response
          .writeHead(200, { "content-type": "text/html; charset=utf-8" })
          .end(html);
      } catch {
        response.writeHead(500).end();
      }
    } else server.middlewares(request, response);
  });
  const close = async () => {
    try {
      await server?.close();
    } finally {
      // The bundler reports a write within the microtasks of the call that
      // starts it. One turn of the event loop makes every write that began
      // before the close visible here; none begins after it.
      await new Promise<void>((resolve) => setImmediate(resolve));
      await dependencyBundle;
      endpoint.closeAllConnections();
      await new Promise<void>((resolve) => endpoint.close(() => resolve()));
    }
  };
  try {
    // Slidev reads its plugin options from this Vite extension. Use the
    // exported plugin's parameter type rather than weakening the config to any.
    const serverOptions: NonNullable<Parameters<typeof createServer>[1]> & {
      slidev: SlidevPluginOptions;
    } = {
      logLevel: "silent",
      cacheDir: path.join(input.workDirectory, "vite-cache"),
      // Slidev's CLI guesses global/local dependency preparation from argv.
      // Our embedded entrypoint has neither CLI shape. Resolve its required
      // CommonJS decoder from the admitted client package and explicitly
      // prepare browser interop, independent of cwd or the launch path.
      resolve: {
        alias: [
          {
            find: /^lz-string$/,
            replacement: createRequire(
              path.join(options.clientRoot, "package.json"),
            ).resolve("lz-string"),
          },
        ],
      },
      optimizeDeps: {
        include: ["lz-string"],
        needsInterop: ["lz-string"],
        rolldownOptions: { plugins: [dependencyBundleLifecycle] },
      },
      slidev: input.slidev,
      server: {
        // Vite's ordinary listen path probes wildcard addresses even with
        // strictPort. The supervisor owns the only endpoint, so use Vite as
        // middleware and bind that endpoint directly without discovery.
        middlewareMode: true,
        hmr: false,
        // Vite's client environment and Slidev's reactive print state use
        // its websocket transport even with HMR disabled. Share the exact
        // supervisor-owned HTTP endpoint; never allocate a second listener.
        ws: {
          server: endpoint,
          host: "127.0.0.1",
          port: declared.port,
          clientPort: declared.port,
        },
        host: "127.0.0.1",
        port: declared.port,
        strictPort: true,
        watch: null,
      },
    };
    server = await createServer(options, serverOptions);
    await new Promise<void>((resolve, reject) => {
      endpoint.once("error", reject);
      endpoint.listen(declared.port, "127.0.0.1", resolve);
    });
  } catch (error) {
    await close();
    throw error;
  }
  return { close };
}
