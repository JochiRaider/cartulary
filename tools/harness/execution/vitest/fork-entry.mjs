// The process one Vitest file runs in (G128). Vitest's own fork entry is not
// public; this one wires the same IPC channel into the public worker
// interface (`vitest/worker`), so the pool owns the process it starts. Its
// one argument is the URL of `vitest/worker`, which the adapter resolves,
// since no Vitest is installed where the harness lives.
//
// After the file runs, the fork reports to the pool, on the same channel, the
// modules Vite's module runner evaluated for it (G115): the pool holds the
// file to its closure by them.
import { modulesMessage } from "./messages.mjs";

const workerURL = process.argv[2];
if (!process.send || !workerURL) throw new Error("a Vitest fork needs its IPC channel and the worker module");
// Store globals in case tests overwrite them.
const exit = process.exit.bind(process);
const send = process.send.bind(process);
const on = process.on.bind(process);
const off = process.off.bind(process);
const removeAllListeners = process.removeAllListeners.bind(process);
// A message that arrives before the worker is ready waits for it.
const queued = [];
const hold = (message) => queued.push(message);
on("message", hold);
const onError = (error) => {
  if (error?.code === "ERR_IPC_CHANNEL_CLOSED" || error?.code === "EPIPE") exit(1);
};
on("error", onError);

const { init, runBaseTests, setupEnvironment } = await import(workerURL);
let runner = null;

// evaluated are the absolute paths of the modules the runner evaluated.
function evaluated() {
  const files = new Set();
  for (const node of runner?.evaluatedModules?.idToModuleMap?.values() ?? []) {
    if (typeof node.file === "string" && node.file.startsWith("/")) files.add(node.file);
  }
  return [...files];
}

async function execute(method, state, traces) {
  try {
    await runBaseTests(method, state, traces);
  } finally {
    process.exit = exit;
    send({ [modulesMessage]: true, observed: runner !== null, modules: evaluated() });
  }
}

init({
  post: (value) => send(value),
  on: (callback) => {
    off("message", hold);
    on("message", callback);
    for (const message of queued.splice(0)) callback(message);
  },
  off: (callback) => off("message", callback),
  teardown: () => {
    removeAllListeners("message");
    off("error", onError);
  },
  runTests: (state, traces) => execute("run", state, traces),
  collectTests: (state, traces) => execute("collect", state, traces),
  setup: setupEnvironment,
  onModuleRunner: (moduleRunner) => { runner = moduleRunner; },
});
