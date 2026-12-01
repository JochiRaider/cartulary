import { fork } from "node:child_process";
import { fileURLToPath } from "node:url";

import { modulesMessage } from "./messages.mjs";

// The pool every Vitest invocation runs its files in, one file to one fresh
// fork (G128). It implements Vitest's public PoolWorker interface and owns
// the process it starts: the harness's fork entry, over the public worker
// interface, started through the confine command when the file is held to
// its closure. No private member of Vitest is read or set.
//
// The pinned public run promise settles before isolated fork teardown, so the
// pool reports when a file's fork has stopped and how: whether the worker
// acknowledged its stop, its teardown error, and the modules it evaluated.
export const poolName = "cartulary-settled-forks";

const entry = fileURLToPath(new URL("./fork-entry.mjs", import.meta.url));

// forkModules are the harness modules a fork loads before any test code: its
// entry and what the entry imports. A held fork may always read them.
export const forkModules = [entry, fileURLToPath(new URL("./messages.mjs", import.meta.url))];
// killGrace is how long a fork may take to stop before it is killed, as
// Vitest's own fork pool allows.
const killGrace = 500;

export function settledForkPool(workerURL, beginTeardown = () => ({ finish() {} })) {
  let current;
  return {
    beginFile(launch = null) {
      if (current) throw new Error("previous Vitest file has not settled");
      const workers = [];
      workers.launch = launch;
      current = workers;
      return async () => {
        if (workers.length !== 1) throw new Error("Vitest file requires exactly one isolated fork");
        const result = await workers[0];
        if (!result.acknowledged || result.terminationError) throw new Error("Vitest fork termination is uncertain");
        current = undefined;
        return result;
      };
    },
    policy: {
      name: poolName,
      createPoolWorker(options) {
        if (!current) throw new Error("Vitest fork has no selected file owner");
        let settle;
        current.push(new Promise((resolve) => { settle = resolve; }));
        return new SettledFork(options, workerURL, current.launch, settle, beginTeardown);
      },
    },
  };
}

class SettledFork {
  name = poolName;
  cacheFs = true;
  #child;
  #delivered = new Map();
  #result = { acknowledged: false, teardownError: null, terminationError: null, observed: false, modules: [] };

  constructor(options, workerURL, launch, settle, beginTeardown) {
    this.env = options.env;
    this.execArgv = options.execArgv ?? [];
    this.stdout = options.project.vitest.logger.outputStream;
    this.stderr = options.project.vitest.logger.errorStream;
    this.workerURL = workerURL;
    this.launch = launch;
    this.settle = settle;
    this.beginTeardown = beginTeardown;
  }

  #fork() {
    if (!this.#child) throw new Error("The Vitest fork was torn down or never started");
    return this.#child;
  }

  // Vitest listens to its worker's messages; the harness's own never reach it.
  on(event, callback) {
    const delivered = event === "message" ? (message) => { if (!message?.[modulesMessage]) callback(message); } : callback;
    this.#delivered.set(callback, delivered);
    this.#fork().on(event, delivered);
  }

  off(event, callback) {
    this.#fork().off(event, this.#delivered.get(callback) ?? callback);
    this.#delivered.delete(callback);
  }

  send(message) {
    this.#fork().send(message);
  }

  deserialize(data) {
    return data;
  }

  async start() {
    try {
      const options = { env: this.env, stdio: "pipe", serialization: "advanced" };
      this.#child = this.launch
        ? fork(entry, [this.workerURL], { ...options, execPath: this.launch.execPath, execArgv: [...this.launch.execArgv, ...this.execArgv] })
        : fork(entry, [this.workerURL], { ...options, execArgv: this.execArgv });
      for (const [stream, sink] of [[this.#child.stdout, this.stdout], [this.#child.stderr, this.stderr]]) {
        if (!stream) continue;
        sink.setMaxListeners(1 + sink.getMaxListeners());
        stream.pipe(sink);
      }
      this.#child.on("message", (message) => {
        if (message?.[modulesMessage]) {
          this.#result.observed = message.observed === true;
          this.#result.modules = Array.isArray(message.modules) ? message.modules.filter((file) => typeof file === "string") : [];
        } else if (message?.__vitest_worker_response__ && message.type === "stopped") {
          this.#result.acknowledged = true;
          this.#result.teardownError = message.error ?? null;
        }
      });
    } catch (error) {
      this.#result.terminationError = error;
      this.settle(this.#result);
      throw error;
    }
  }

  async stop() {
    const teardown = this.beginTeardown();
    try {
      const child = this.#fork();
      const exited = new Promise((resolve) => {
        if (child.exitCode !== null || child.signalCode !== null) resolve();
        else child.once("exit", resolve);
      });
      const kill = setTimeout(() => child.kill("SIGKILL"), killGrace);
      child.kill();
      await exited;
      clearTimeout(kill);
      for (const [stream, sink] of [[child.stdout, this.stdout], [child.stderr, this.stderr]]) {
        if (!stream) continue;
        stream.unpipe(sink);
        sink.setMaxListeners(sink.getMaxListeners() - 1);
      }
      this.#child = undefined;
    } catch (error) {
      this.#result.terminationError = error;
      throw error;
    } finally {
      teardown.finish(this.#result.acknowledged && !this.#result.terminationError && !this.#result.teardownError ? "passed" : "failed");
      this.settle(this.#result);
    }
  }
}
