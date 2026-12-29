import assert from "node:assert/strict";
import {packageSourceProjectPattern} from "./package-qualification-project.mjs";
import {createHash} from "node:crypto";
import {chmodSync, copyFileSync, mkdirSync, readFileSync, renameSync, writeFileSync} from "node:fs";
import path from "node:path";
import {spawnSync} from "node:child_process";
import {fileURLToPath} from "node:url";
import {setTimeout as delay} from "node:timers/promises";
import {buildReceipt, goOutput, pins, verifyArchive} from "../harness/readiness/cryptographic-module.mjs";
import {goRunnerBuildContext} from "../harness/test-catalog/index.mjs";
import {referencePlatform} from "../harness/readiness/reference-platform.mjs";
import {assertPackagedRendererLayout} from "../report-renderer/stage-installation.mjs";
import { publicExitCodeForFailure } from "../harness/contract/failure-taxonomy.mjs";
import {CommandFailure, reportCommandFailure} from "../harness/runtime/command-failure.mjs";
import {beginStage} from "../harness/runtime/unit-execution-record.mjs";
import {commandOutcome} from "./package-operation-result.mjs";

function command(binary,args,options={}) {
  const r=spawnSync(binary,args,{encoding:"utf8",timeout:180000,maxBuffer:16*1024*1024,...options});
  if(r.error || r.status!==0) {
    const diagnostic = /^Package client probe failed: [a-zA-Z0-9 :_-]+$/.test(r.stderr?.trim() || "") ? `: ${r.stderr.trim()}` : "";
    throw new CommandFailure(`package platform command failed: ${path.basename(binary)} ${args[0] || ""} (status ${r.status}; ${commandOutcome(r)})${diagnostic}`,
      {failure_class:"harness",failure_reason:"child_target_failure"},{cause:r.error});
  }
  return r.stdout.trim();
}
const save=(artifacts,name,value)=>writeFileSync(path.join(artifacts,name),JSON.stringify(value,null,2)+"\n",{mode:0o600});

// What the render probe reads under /probe-fixtures, and the repository file
// staged as each. The probe takes no path, so a name is part of its interface
// (tools/renderprobe): it says what the file is for, not which version of a
// contract it holds, and a fixture's new version changes one line here.
//cartulary:reads contracts/reporting/fixtures/slidev-source.v2.json contracts/report-composition/fixtures/full-map.v3.json
const renderFixtures=[
  // Reporting's serializer vector, rendered as Reporting's two stages.
  ["reporting-vector.json","contracts/reporting/fixtures/slidev-source.v2.json"],
  // A contract deck with a diagram and text, exported as decks are (BR-9.4).
  ["contract-deck.json","contracts/report-composition/fixtures/full-map.v3.json"],
];
const repositoryRoot=path.resolve(import.meta.dirname,"../..");

// Stages the render probe's fixtures, read-only, in the folder rendererProbe
// mounts, and returns that folder.
export function stageRenderFixtures(work) {
  const fixtures=path.join(work,"render-fixtures");mkdirSync(fixtures,{mode:0o755});chmodSync(fixtures,0o755);
  for(const [name,source] of renderFixtures) {
    const staged=path.join(fixtures,name);
    copyFileSync(path.join(repositoryRoot,source),staged);chmodSync(staged,0o444);
  }
  return fixtures;
}

export function rendererProbe(work, artifacts, project, image, host, lsm) {
  assert.equal(host.Privileged,false,"renderer qualification forbids privileged containers");
  assert.ok(!host.CapAdd?.length,"renderer qualification forbids added host capabilities");
  assert.ok(!host.SecurityOpt?.some(option=>/unconfined/.test(option)),"renderer qualification forbids unconfined policies");
  assert.deepEqual(host.CapDrop,["ALL"]);
  const profileFile=path.join(work,"release/assets/application-seccomp.v1.json"),profileBytes=readFileSync(profileFile);
  const profile=JSON.parse(profileBytes),policyDigest=createHash("sha256").update(profileBytes).digest("hex");
  const seccomp=host.SecurityOpt.find(option=>option.startsWith("seccomp="));
  assert.ok(seccomp,"application outer seccomp profile missing");
  assert.deepEqual(JSON.parse(seccomp.slice("seccomp=".length)),profile,"deployed seccomp profile differs from installed release");
  const args=["create","--network","none","--read-only","--label",`com.docker.compose.project=${project}`,
    "--tmpfs","/tmp:rw,nosuid,nodev,size=1g,mode=1777",
    "--mount",`type=bind,source=${path.join(work,"render-probe")},target=/render-probe,readonly`,
    "--mount",`type=bind,source=${path.join(work,"render-fixtures")},target=/probe-fixtures,readonly`,
    "--entrypoint","/render-probe"];
  for(const capability of host.CapDrop || []) args.push("--cap-drop",capability);
  for(const option of host.SecurityOpt || []) args.push("--security-opt",option.startsWith("seccomp=") ? `seccomp=${profileFile}` : option);
  const id=command("docker",[...args,image]);assert.match(id,/^[a-f0-9]{64}$/);
  let primary;
  try {
    const actualLSM=JSON.parse(command("docker",["inspect","--format",'{"apparmor":{{json .AppArmorProfile}},"process_label":{{json .ProcessLabel}}}',id]));
    assert.equal(actualLSM.apparmor,lsm.apparmor,"probe must use the deployed AppArmor policy");
    assert.equal(actualLSM.process_label.split(":").slice(0,3).join(":"),lsm.process_label.split(":").slice(0,3).join(":"),"probe must use the deployed SELinux domain");
    const execution=spawnSync("docker",["start","--attach",id],{encoding:"utf8",timeout:300000,maxBuffer:64*1024});
    const state=JSON.parse(command("docker",["inspect","--format","{{json .State}}",id]));
    const result=JSON.parse(execution.stdout || "{}");
    save(artifacts,"renderer-container.json",{image,container_id:id,exit_code:state.ExitCode,oom_killed:state.OOMKilled,
      security_options:host.SecurityOpt.map(option=>option.startsWith("seccomp=") ? `seccomp=sha256:${policyDigest}` : option),cap_drop:host.CapDrop,lsm:actualLSM,qualification:result});
    assert.equal(execution.error,undefined,"renderer container observation failed");
    assert.equal(execution.status,0,`renderer container rejected: ${result.reason_code || "unavailable"}`);
    assert.equal(state.ExitCode,0);assert.equal(state.OOMKilled,false);
    assert.equal(result.schema_id,"cartulary.packaged_renderer_qualification.v1");assert.equal(result.status,"pass");
    assert.equal(result.outer_policy_verified,true);
    assert.deepEqual(result.operations.map(item=>item.operation),["mermaid_svg","slidev_pdf","deck_pdf"]);
    for(const item of result.operations) {assert.equal(item.fresh_attempts,2);assert.equal(item.native_loopback_observed,true);assert.equal(item.cleanup_verified,true);}
  } catch(error) {primary=error;throw error;}
  finally {
    try {command("docker",["rm","--force","--volumes",id]);}
    catch(cause) {
      const failure=new CommandFailure("package platform container cleanup failed",{failure_class:"harness",failure_reason:"cleanup_error"},{cause});
      if(primary) (primary.cleanupFailures??=[]).push(failure);
      else throw failure;
    }
  }
}

// The client probe runs on the host, outside the package's containers, with an
// empty environment: only the stdin trust and credentials reach it.
export function clientProbe(work,origin,credentials={}) {
  const value=JSON.parse(command(path.join(work,"client-probe"),[],{env:{},input:JSON.stringify({origin,ca:readFileSync(path.join(work,"tls/ca.pem"),"utf8"),...credentials})}));
  const policy=pins();
  assert.equal(value.status,"pass");assert.equal(value.client_os,"linux");
  assert.equal(value.toolchain,policy.go_toolchain);assert.equal(value.module_version,policy.cryptographic_module.service_version);
  assert.equal(value.module_selector,policy.cryptographic_module.selector);assert.equal(value.module_enabled,true);
  assert.ok(Math.abs(Date.now()-value.unix_ms)<30000,"client probe clock skew exceeds 30 seconds");
  return value;
}

async function main() {
 const [operation,work,artifacts,project,origin]=process.argv.slice(2);
 if(!["layout","prepare","observe","replace"].includes(operation) ||
    !path.isAbsolute(work || "") || !path.isAbsolute(artifacts || "") ||
    !packageSourceProjectPattern.test(project || "") ||
    (operation==="layout" && !/^[a-f0-9]{64}$/.test(origin || ""))) {
   throw new CommandFailure("invalid package platform inputs",{failure_class:"config",failure_reason:"usage_error"});
 }
 const go=process.env.GO || "go";
 // Probes build under the pinned Go environment every build and test shares.
 const env={...process.env,...goRunnerBuildContext(process.cwd()).environment,GOCACHE:process.env.GO_CACHE_DIR,GOMODCACHE:process.env.GO_MOD_CACHE_DIR,GOTMPDIR:process.env.GO_TMP_DIR};
 const compose=(...args)=>command("docker",["compose","--project-name",project,"--env-file",path.join(work,".env"),"-f",path.join(work,"release/assets/docker-compose.yml"),...args]);
 if(operation==="layout") {
   const id=origin;assert.match(id,/^[a-f0-9]{64}$/);
   const receiptFile=path.join(work,"image-renderer-receipt.json"),manifestFile=path.join(work,"image-renderer-manifest.json");
   command("docker",["cp",`${id}:/opt/cartulary/report-renderer/installation.json`,receiptFile]);
   const receiptBytes=readFileSync(receiptFile),digest=JSON.parse(receiptBytes).manifest_sha256;assert.match(digest,/^[a-f0-9]{64}$/);
   command("docker",["cp",`${id}:/opt/cartulary/report-renderer/${digest}.json`,manifestFile]);
   const admitted=assertPackagedRendererLayout(readFileSync(path.join(work,"image-files.txt"),"utf8").trimEnd().split("\n"),receiptBytes,readFileSync(manifestFile));
   save(artifacts,"renderer-image-layout.json",{installation_sha256:admitted,exact_file_set:true});
   return;
 }
 if(operation==="prepare") {
   verifyArchive(go,env);
   const client=path.join(work,"client-probe");
   goOutput(go,["build","-o",client,"./tools/clientprobe"],{...env,GOOS:"linux",GOARCH:"amd64"});
   save(artifacts,"client-probe.crypto.json",buildReceipt(go,client,env));
   const renderer=path.join(work,"render-probe");
   goOutput(go,["build","-o",renderer,"./tools/renderprobe"],{...env,GOOS:"linux",GOARCH:"amd64"});
   chmodSync(renderer,0o555);
   save(artifacts,"renderer-probe.crypto.json",buildReceipt(go,renderer,env));
   stageRenderFixtures(work);
   return;
 }
 if(operation!=="observe" && operation!=="replace") throw new Error("unsupported package platform operation");
 if(operation==="observe") {
   const environment={...referencePlatform(command),formal_cmvp_applicability:"unestablished",services:{}};
   for(const service of ["app","postgres","seaweedfs-s3"]) {
     const id=compose("ps","-q",service);assert.match(id,/^[a-f0-9]{64}$/);
     const selected=JSON.parse(command("docker",["inspect","--format",'{"image":{{json .Image}},"limits":{{json .HostConfig}},"mounts":{{json .Mounts}},"lsm":{"apparmor":{{json .AppArmorProfile}},"process_label":{{json .ProcessLabel}}}}',id]));
     environment.services[service]={container_id:id,image:JSON.parse(command("docker",["image","inspect","--format",'{{json .}}',selected.image])).Id,limits:{cpuset:selected.limits.CpusetCpus,nanocpus:selected.limits.NanoCpus,memory:selected.limits.Memory,memory_swap:selected.limits.MemorySwap},mounts:selected.mounts.map(({Type,Name,Source,Destination,RW})=>({Type,Name,Source,Destination,RW})),resolved_image:JSON.parse(command("docker",["image","inspect","--format",'{{json .}}',selected.image]))};
     const resolved=environment.services[service].resolved_image;
     environment.services[service].resolved_image={id:resolved.Id,repo_digests:resolved.RepoDigests,os:resolved.Os,architecture:resolved.Architecture};
     assert.equal(resolved.Os,"linux");assert.equal(resolved.Architecture,"amd64");
     if(service==="app") rendererProbe(work,artifacts,project,selected.image,selected.limits,selected.lsm);
     if(service==="app") for(const binary of ["server","migrate","operator"]) {
       const target=path.join(work,`qualified-${binary}`);
       command("docker",["cp",`${id}:/usr/local/bin/cartulary-${binary}`,target]);
       save(artifacts,`${binary}.crypto.json`,buildReceipt(go,target,env));
     }
   }
   save(artifacts,"environment.json",environment);
   save(artifacts,"client-https.json",clientProbe(work,origin));
   return;
 }
 const operate=(action)=>command(path.join(work,"release/assets/scripts/package.sh"),[action],{env:{...process.env,CARTULARY_MVP_DIR:work},timeout:300000});
 const stages=[];
 const checkpoint=(stage)=>{stages.push(stage);save(artifacts,"certificate-replacement-progress.json",{completed:stages});};
 // Each step is a stage of the unit's execution record, to the next one.
 let endStage=()=>{};
 const step=(name)=>{endStage();endStage=beginStage(`replace certificates: ${name}`);};
 step("probe and stop");
 const before=clientProbe(work,origin);
 const formatIdentity=()=>compose("exec","-T","--user","postgres","postgres","psql","-U","postgres","-d","cartulary","-Atc","SELECT format_id FROM application_crypto_format");
 const admittedFormat=formatIdentity();
 assert.equal(admittedFormat,"cartulary.application_crypto_format.v1");
 operate("stop");
 step("start with renewed certificates");
 for(const name of ["postgres","seaweed","application","migration","runtime","recovery","restore-migration","restore-recovery"]) for(const suffix of ["crt","key"]) {
   const target=path.join(work,"tls",`${name}.${suffix}`);
   copyFileSync(path.join(work,"tls",`${name}.replacement.${suffix}`),target+".next");renameSync(target+".next",target);
 }
 operate("start");
 checkpoint("installed startup renewed service transports");
 step("reject a wrong certificate purpose");
 operate("stop");
 // A valid certificate for a different database role must fail authentication.
 for(const suffix of ["crt","key"]) {
   const target=path.join(work,"tls",`runtime.${suffix}`);
   copyFileSync(target,target+".admitted");
   copyFileSync(path.join(work,"tls",`migration.${suffix}`),target+".next");renameSync(target+".next",target);
 }
 const wrongPurpose=spawnSync("docker",["compose","--project-name",project,"--env-file",path.join(work,".env"),"-f",path.join(work,"release/assets/docker-compose.yml"),"run","--rm","--no-deps","app"],{encoding:"utf8",timeout:30000,maxBuffer:1024*1024});
 for(const suffix of ["crt","key"]) {
   const target=path.join(work,"tls",`runtime.${suffix}`);renameSync(target+".admitted",target);
 }
 assert.equal(wrongPurpose.status,2,"wrong database certificate purpose must reject actual server startup");
 // Compose progress precedes the server's one complete JSON diagnostic.
 // Parse the entire suffix: formatted JSON is valid; trailing output is not.
 const diagnosticStart=wrongPurpose.stderr.search(/^\{/m);
 assert.notEqual(diagnosticStart,-1,"server must emit a structured deployment diagnostic");
 const admissionDiagnostic=JSON.parse(wrongPurpose.stderr.slice(diagnosticStart));
 assert.equal(admissionDiagnostic.error.code,"invalid_deployment_config");
 assert.deepEqual(admissionDiagnostic.error.details.items,[{
   path:"roots.database_storage",reason_code:"postgres_admission_failed",message:"Database connection admission failed.",
 }]);
 checkpoint("wrong certificate purpose rejected without format mutation");
 assert.equal(formatIdentity(),admittedFormat);
 step("migrate");
 compose("run","--rm","--no-deps","migrate");
 checkpoint("renewed migration credential admitted");
 step("object-store init");
 let initialized;
 try { initialized=JSON.parse(compose("run","--rm","--no-deps","object-store-init")); }
 catch(error) {
   const log=spawnSync("docker",["compose","--project-name",project,"--env-file",path.join(work,".env"),"-f",path.join(work,"release/assets/docker-compose.yml"),"logs","--no-color","--tail","120","seaweedfs-s3"],{encoding:"utf8",timeout:10000,maxBuffer:1024*1024});
   const lines=`${log.stdout || ""}\n${log.stderr || ""}`.split("\n").filter(line=>!/(secret|credential|access.?key|authorization|token|password|BEGIN.*KEY)/i.test(line));
   writeFileSync(path.join(artifacts,"seaweed-replacement-diagnostic.log"),lines.join("\n"),{mode:0o600});
   const service=compose("ps","-q","seaweedfs-s3");
   if(service) save(artifacts,"seaweed-replacement-state.json",JSON.parse(command("docker",["inspect","--format",'{{json .State}}',service])));
   throw error;
 }
 assert.equal(initialized.already_exists,true,"renewal must preserve the existing bucket");
 assert.equal(initialized.created,false,"renewal must never replace retained storage with a fresh bucket");
 checkpoint("renewed recovery credential and S3 transport admitted");
 step("start and probe");
 operate("start");
 let after;
 for(let attempt=0;attempt<60;attempt++) {try {after=clientProbe(work,origin);break;} catch {await delay(1000);}}
 assert.ok(after,"renewed application did not become ready for the client probe");
 assert.notEqual(before.leaf_sha256,after.leaf_sha256);
 step("kill and recover");
 const appID=compose("ps","-q","app");assert.match(appID,/^[a-f0-9]{64}$/);
 command("docker",["kill","--signal","KILL",appID]);operate("start");
 let restarted;
 for(let attempt=0;attempt<60;attempt++) {try {restarted=clientProbe(work,origin);break;} catch {await delay(1000);}}
 assert.ok(restarted,"owned application did not recover after interruption");
 assert.equal(restarted.leaf_sha256,after.leaf_sha256);assert.equal(formatIdentity(),admittedFormat);
 endStage();
 save(artifacts,"certificate-replacement.json",{before,after,restarted,all_purpose_leaves_replaced:true,wrong_database_certificate_purpose_rejected:true,owned_services_recreated:true,owned_app_interruption_recovered:true,format_identity_preserved:true});
}
if (process.argv[1] && path.resolve(process.argv[1])===fileURLToPath(import.meta.url)) {
 try {await main();} catch(error) {
   const failure=reportCommandFailure(path.resolve(import.meta.dirname,"../.."),error,
     error instanceof assert.AssertionError ? {failure_class:"product",failure_reason:"test_assertion_failure"} : {failure_class:"artifact",failure_reason:"artifact_error"});
   process.stderr.write(`Package platform failed: ${failure.failure_class}/${failure.failure_reason}\n`);
   // command() builds this message only from closed fields, never raw output.
   if(failure.failure_reason==="child_target_failure") process.stderr.write(`${error.message}\n`);
   if(error.cleanupFailures?.length) process.stderr.write(`Package platform cleanup failed: ${error.cleanupFailures.length} steps\n`);
   process.exitCode=publicExitCodeForFailure(failure);
 }
}
