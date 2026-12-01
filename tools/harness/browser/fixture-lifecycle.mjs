// Fixed physical-browser operations for the native fixture owner. Allocation,
// sharing, clone ordinals, dependency ordering and recovery decisions live in Go.
import path from "node:path";
import { fileURLToPath } from "node:url";
import { borrowRuntime } from "../runtime/session-client.mjs";
import { readImmutableLocalFile, readReplacedLocalFile } from "../runtime/secure-local-files.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { acquireProcess } from "./acquire-process.mjs";
import { CommandFailure } from "../runtime/command-failure.mjs";
import { normalizeFailureRecord } from "../contract/failure-taxonomy.mjs";
import { findCleanupDiagnostic, withCleanupDiagnostic } from "../runtime/cleanup-diagnostic.mjs";
import { browserAcquisitionLaunchArguments, recordAcquisitionProcess, createBrowserAcquisition, createAcquisitionLaunch, closeAcquisitionLaunch,
  readBrowserAcquisition, settleBrowserAcquisition } from "./browser-acquisition.mjs";
import validateBrowserResetAttempt from "../contract/generated/schema-validators/validateCartularyBrowserResetAttempt.cjs";
import validateTestServicesBrowserAdmission from "../contract/generated/schema-validators/validateCartularyTestServicesBrowserAdmission.cjs";
import validateWebE2eStack from "../contract/generated/schema-validators/validateCartularyWebE2eStack.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import { proveStackProcesses } from "./browser-session-evidence.mjs";

const root = path.resolve(import.meta.dirname, "../../..");
// The stack these operations start, reset and settle runs these scripts and
// the helpers they start by path; a browser cohort attaching to the stack
// holds them in its key (G116).
//cartulary:reads tools/harness/browser/start-web-e2e.sh tools/harness/browser/reset-web-e2e-stack.sh tools/harness/browser/web-e2e-lifecycle.sh tools/harness/browser/browser-lifecycle-adapter.sh tools/harness/browser/lifecycle
//cartulary:reads tools/harness/contract/schema-id.sh tools/harness/execution/step-runtime.sh tools/harness/output/test-output.sh tools/harness/readiness/process-lifecycle.sh tools/workspace_layout.generated.sh
//cartulary:reads tools/harness/browser/browser-reset-attempt.mjs tools/harness/browser/browser-runtime-profile.mjs tools/harness/browser/server-log-retention.mjs tools/harness/browser/web-e2e-session-cli.mjs
//cartulary:reads tools/harness/contract/harness-contract-cli.mjs tools/harness/runtime/command-failure-cli.mjs tools/harness/workspace/layout.mjs tools/harness/browser/reference-pack-fixture.mjs
export async function fixtureLifecycle(operation, args, environment = process.env) {
  const runtime = borrowRuntime({ repoRoot: root,
    runRoot: path.join(environment.CARTULARY_TEST_RESULTS_DIR, environment.CARTULARY_TEST_RUN_ID), environment });
  const sessionRoot = environment.CARTULARY_WEB_E2E_PRIVATE_SESSION_ROOT;
  if (operation === "prepare" && args.length === 1) {
    const file = createBrowserAcquisition({ runtime, sessionRoot,
      leaseFile: path.join(sessionRoot, "stack.lease"), suiteLease: args[0] });
    return { file, launch_id: createAcquisitionLaunch(file, "producer") };
  }
  if (operation === "start" && args.length === 2) {
    const owner=readBrowserAcquisition(args[0],runtime),abort=new AbortController();
    const stop=()=>abort.abort(Object.assign(new Error("cancelled"),{failure_class:"interrupted",failure_reason:"cancelled_or_interrupted"}));
    process.on("SIGTERM",stop);process.on("SIGINT",stop);
    try { await acquireProcess(process.execPath,browserAcquisitionLaunchArguments(args[0],args[1],path.join(root,"tools/harness/browser/start-web-e2e.sh"),
      ["--session-start","--env-file",path.join(owner.session_root,"stack.env"),"--lease-file",owner.ready_lease]),
      {cwd:root,environment,signal:abort.signal,onChildProcess:(pid)=>{recordAcquisitionProcess(args[0],args[1],pid);return()=>{};},onReaped:()=>closeAcquisitionLaunch(args[0],args[1])}); }
    finally { process.removeListener("SIGTERM",stop);process.removeListener("SIGINT",stop); }
    return {};
  }
  if (operation === "reset" && args.length === 1 && /^[A-Za-z0-9][A-Za-z0-9_.-]*$/u.test(args[0]) &&
      /^[A-Za-z0-9][A-Za-z0-9_.-]*$/u.test(environment.CARTULARY_TEST_TARGET ?? "")) {
    const abort = new AbortController();
    const stop = () => abort.abort(Object.assign(new Error("cancelled"), { failure_class: "interrupted", failure_reason: "cancelled_or_interrupted" }));
    process.on("SIGTERM", stop); process.on("SIGINT", stop);
    try {
      await acquireProcess(path.join(root, "tools/harness/browser/reset-web-e2e-stack.sh"), ["--label", args[0]],
        { cwd: root, environment, signal: abort.signal });
    } catch (error) {
      if (abort.signal.aborted) throw error;
      const file = path.join(environment.CARTULARY_TEST_RESULTS_DIR, environment.CARTULARY_TEST_RUN_ID,
        environment.CARTULARY_TEST_TARGET, "reset-boundary", `${args[0]}.attempt.json`);
      let attempt;
      try {
        attempt = parseStrictJSON(readReplacedLocalFile(file, { maximum: 1048576 }).toString());
        assertSchema(validateBrowserResetAttempt, attempt);
        if (attempt.reset_id !== args[0] || attempt.status !== "fail") throw new Error("reset outcome mismatch");
      } catch {
        throw new CommandFailure("browser preparation lacks valid reset evidence", { failure_class: "artifact", failure_reason: "artifact_error" });
      }
      throw new CommandFailure("browser preparation failed", { failure_class: attempt.failure_class, failure_reason: attempt.failure_reason });
    } finally { process.removeListener("SIGTERM", stop); process.removeListener("SIGINT", stop); }
    return {};
  }
  if (["settle", "recover", "inspect"].includes(operation)) {
    if (args.length < 1 || args.length > (operation === "recover" ? 3 : 1)) throw new Error("invalid lifecycle arity");
    const owner = readBrowserAcquisition(args[0], runtime);
    if (operation === "inspect") return { suite_lease: owner.suite_lease };
    else await settleBrowserAcquisition({ file: args[0], runtime, root, environment, recovery: operation === "recover", ownedServices: args.slice(1), recoveryResultsRoot: environment.CARTULARY_BROWSER_RECOVERY_RESULTS_DIR });
    return {};
  }
  if (operation === "validate" && args.length === 1) {
    const attached = parseStrictJSON(readReplacedLocalFile(args[0], { maximum: 1048576 }).toString());
    if (!attached || Array.isArray(attached) || Object.entries(attached).some(([key,value]) => !/^[A-Z][A-Z0-9_]*$/u.test(key) || typeof value !== "string")) throw new Error("invalid stack environment");
    const file = attached.CARTULARY_WEB_E2E_STACK_JSON_FILE;
    const suite = environment.CARTULARY_TEST_SUITE_ID, session = environment.CARTULARY_BROWSER_SESSION_GROUP;
    if (![suite,session].every((value) => typeof value === "string" && /^[A-Za-z0-9_.-]+$/u.test(value) && value !== "." && value !== "..")) throw new Error("invalid stack identity");
    const expected = path.join(environment.CARTULARY_TEST_RESULTS_DIR,environment.CARTULARY_TEST_RUN_ID,"_shared/test-services",suite,"browser-sessions",session,"stack-v8.json");
    if (file !== expected) throw new Error("foreign stack attachment");
    const stack = parseStrictJSON(readReplacedLocalFile(file, { maximum: 1048576 }).toString());
    assertSchema(validateWebE2eStack, stack);
    const admission = parseStrictJSON(readImmutableLocalFile(path.join(path.dirname(file), "service-admission.json"), { maximum: 1048576 }).toString());
    assertSchema(validateTestServicesBrowserAdmission, admission);
    if ([stack,admission].some((value) => value.suite_id !== suite || value.browser_session_id !== session)) throw new Error("stack identity mismatch");
    // Trust admission is needed by the physical renderer before a group runs
    // the complete application attachment check.
    return { ...attached, CARTULARY_WEB_E2E_TLS_TRUST_SHA256: stack.tls_trust_sha256 };
  }
  // The broker proves the stack's live processes before it hands each lease
  // over; the group attaches through the attestation (G116).
  if (operation === "prove" && args.length === 1) {
    if (args[0] !== environment.CARTULARY_WEB_E2E_STACK_JSON_FILE) throw new Error("foreign stack attachment");
    return { CARTULARY_WEB_E2E_PROCESS_ATTESTATION: proveStackProcesses(args[0]) };
  }
  throw new Error("unknown fixture lifecycle operation");
}
if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try { process.stdout.write(`${JSON.stringify(await fixtureLifecycle(process.argv[2], process.argv.slice(3)))}\n`); }
  catch(error) {
    const failure=normalizeFailureRecord({failure_class:error.failure_class??"harness",failure_reason:error.failure_reason??"fixture_error"});
    process.stdout.write(`${JSON.stringify({failure_class:failure.failure_class,failure_reason:failure.failure_reason})}\n`);
    const operation=process.argv[2];
    const diagnostic=findCleanupDiagnostic(error) ?? (["settle", "recover", "inspect"].includes(operation)
      ? findCleanupDiagnostic(withCleanupDiagnostic(error, operation === "inspect" ? "recovery_proof" : "browser_settlement")) : null);
    process.stderr.write(diagnostic ? `${JSON.stringify(diagnostic)}\n` : "fixture lifecycle rejected or failed\n");
    process.exitCode=failure.failure_class==="artifact"?11:12;
  }
}
