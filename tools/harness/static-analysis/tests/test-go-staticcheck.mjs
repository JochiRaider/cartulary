import assert from "node:assert/strict";
import test from "node:test";
import path from "node:path";
import { spawnSync } from "../../workspace/child-process.mjs";
import { producerRegistryPath, producerRegistrySchemaID } from "../../execution/producers.mjs";
import { readProducerTagSets } from "../go-vet-tag-sets.mjs";
import { createFixture, repository } from "./fixtures.mjs";
import { scannerFixture, analyzerDirectory, analyzerPackage, authoredPackages, discoveryPatterns, assertToolEnvironment, pinnedGoFlags } from "./go-scanner-fixtures.mjs";

const tagSetReader = path.join(repository, "tools/harness/static-analysis/go-vet-tag-sets.mjs");

// Go vet reads its build tag sets through Node; the fake prints the fixture's.
function invoke(fixture, tool, overrides = {}) {
  return fixture.invoke(tool, tool === "go-vet" ? { NODE_BIN: fixture.fakeNode, ...overrides } : overrides);
}

// The build contexts a wrapper scans both modules in, in order: the default,
// then, for Go vet, each tag set the registry yields.
const buildContexts = (tool, tagSets) => tool === "go-vet" ? [[], ...tagSets.map((tags) => [`-tags=${tags}`])] : [[]];

// Each vet call as its module directory and the -tags argument it carries.
const vetContexts = (fixture) => fixture.calls("go").filter((call) => call.args[0] === "vet")
  .map((call) => [call.cwd, call.args.find((arg) => arg.startsWith("-tags=")) ?? null]);

for (const [tool, checks, tagSets] of [
  ["go-vet", null, []],
  ["go-vet", null, ["cartulary_harness"]],
  ["go-vet", null, ["alpha,zeta", "cartulary_harness"]],
  ["go-staticcheck", null, []],
  ["go-staticcheck", "SA*", []],
]) {
  test(`${tool} scans both modules with ${checks ?? "repository defaults"} and tag sets [${tagSets.join(" ")}]`, (t) => {
    const fixture = scannerFixture(t, { tagSets });
    const child = invoke(fixture, tool, checks ? { STATICCHECK_CHECKS: checks } : {});
    assert.equal(child.status, 0, child.stderr);
    const go = fixture.calls("go");
    const discovery = go.filter((call) => call.args[0] === "list");
    const scans = tool === "go-vet" ? go.filter((call) => call.args[0] === "vet") : fixture.calls();
    const prefix = tool === "go-vet" ? ["vet"] : checks ? [`-checks=${checks}`] : [];
    const contexts = buildContexts(tool, tagSets);
    assert.deepEqual(fixture.calls("node").map((call) => call.args), tool === "go-vet" ? [[tagSetReader, repository]] : []);
    assert.deepEqual(discovery.map((call) => call.args),
      contexts.flatMap((flags) => [["list", ...flags, ...discoveryPatterns], ["list", ...flags, "./..."]]));
    assert.deepEqual(scans.map((call) => call.args),
      contexts.flatMap((flags) => [[...prefix, ...flags, ...authoredPackages], [...prefix, ...flags, analyzerPackage]]));
    for (const calls of [discovery, scans]) {
      for (let index = 0; index < calls.length; index += 2) {
        const pair = calls.slice(index, index + 2);
        assert.deepEqual(pair.map((call) => call.cwd), [repository, analyzerDirectory]);
        for (const call of pair) assertToolEnvironment(fixture, call, false);
        assert.equal(pair[1].env.GOWORK, "off");
        assert.equal(pair[1].env.GOPROXY, "off");
        // The build context travels as an argument; the pinned flags stay as they were.
        assert.equal(pair[0].env.GOFLAGS, pinnedGoFlags);
        assert.equal(pair[1].env.GOFLAGS, `${pinnedGoFlags} -mod=readonly`);
      }
    }
  });
}

test("Staticcheck requires its tool before discovery", (t) => {
  const fixture = scannerFixture(t);
  const child = fixture.invoke("go-staticcheck", { STATICCHECK_BIN: path.join(fixture.root, "absent") });
  assert.notEqual(child.status, 0);
  assert.match(child.stderr, /requires an executable STATICCHECK_BIN/u);
  assert.match(child.stderr, /make bootstrap/u);
  assert.deepEqual(fixture.calls("go"), []);
  assert.deepEqual(fixture.calls(), []);
});

for (const tool of ["go-vet", "go-staticcheck"]) {
  for (const module of ["root", "analysis"]) {
    for (const [name, packages, goExit] of [
      ["failed empty", [], 9],
      ["failed partial", [analyzerPackage], 9],
      ["empty", [], 0],
      ["generated-only", ["github.com/JochiRaider/cartulary/internal/gen/contracts"], 0],
    ]) {
      test(`${tool} rejects ${name} discovery in ${module}`, (t) => {
        const config = { packages, goExit };
        const fixture = scannerFixture(t, module === "root" ? config : { analysis: config });
        const child = invoke(fixture, tool);
        assert.notEqual(child.status, 0);
        assert.match(child.stderr, /package discovery/u);
        const go = fixture.calls("go");
        const scans = tool === "go-vet" ? go.filter((call) => call.args[0] === "vet") : fixture.calls();
        assert.deepEqual(scans.map((call) => call.cwd), module === "root" ? [] : [repository]);
      });
    }
    test(`${tool} propagates a finding in ${module}`, (t) => {
      const config = { vetExit: 9, scannerExit: 9 };
      const fixture = scannerFixture(t, module === "root" ? config : { analysis: config });
      assert.equal(invoke(fixture, tool).status, 9);
      const scans = tool === "go-vet" ? fixture.calls("go").filter((call) => call.args[0] === "vet") : fixture.calls();
      assert.deepEqual(scans.map((call) => call.cwd), module === "root" ? [repository] : [repository, analyzerDirectory]);
    });
  }
}

// A file that compiles only without a set's tags passes every earlier pass
// and fails that set's, which the wrapper names.
for (const module of ["root", "analysis"]) {
  test(`go-vet propagates a tag set finding in ${module}`, (t) => {
    const config = { vetExit: 9, failArgument: "-tags=zeta" };
    const fixture = scannerFixture(t, { tagSets: ["alpha", "zeta"], ...(module === "root" ? config : { analysis: config }) });
    const child = invoke(fixture, "go-vet");
    assert.equal(child.status, 9);
    assert.match(child.stderr, /go vet failed under build tags zeta from tools\/harness_producers\.json/u);
    assert.doesNotMatch(child.stderr, /build tags alpha/u);
    assert.deepEqual(vetContexts(fixture), [[repository, null], [analyzerDirectory, null], [repository, "-tags=alpha"], [analyzerDirectory, "-tags=alpha"],
      [repository, "-tags=zeta"], ...(module === "root" ? [] : [[analyzerDirectory, "-tags=zeta"]])]);
  });

  test(`go-vet rejects failed tag set discovery in ${module}`, (t) => {
    const config = { goExit: 9, failArgument: "-tags=cartulary_harness" };
    const fixture = scannerFixture(t, { tagSets: ["cartulary_harness"], ...(module === "root" ? config : { analysis: config }) });
    const child = invoke(fixture, "go-vet");
    assert.notEqual(child.status, 0);
    assert.match(child.stderr, /package discovery failed/u);
    assert.match(child.stderr, /build tags cartulary_harness/u);
    assert.deepEqual(vetContexts(fixture), [[repository, null], [analyzerDirectory, null], ...(module === "root" ? [] : [[repository, "-tags=cartulary_harness"]])]);
  });
}

test("go-vet stops before discovery when it cannot read the tag sets", (t) => {
  const fixture = scannerFixture(t, { tagSets: ["cartulary_harness"], tagSetsExit: 1 });
  const child = invoke(fixture, "go-vet");
  assert.equal(child.status, 1);
  assert.match(child.stderr, /cannot read the build tag sets in tools\/harness_producers\.json/u);
  assert.deepEqual(fixture.calls("go"), []);
});

test("go-vet requires Node before discovery", (t) => {
  const fixture = scannerFixture(t);
  const env = { ...fixture.env };
  delete env.NODE_BIN;
  const child = spawnSync("bash", [path.join(repository, "tools/harness/static-analysis/go-vet.sh")], { cwd: repository, env, encoding: "utf8", timeout: 15000 });
  assert.notEqual(child.status, 0);
  assert.match(child.stderr, /NODE_BIN is required/u);
  assert.deepEqual(fixture.calls("go"), []);
});

// The reader: a registry fixture of Go binaries, each with the given tags.
function registryFixture(t, tagValues) {
  const fixture = createFixture(t);
  fixture.write(producerRegistryPath, {
    schema_id: producerRegistrySchemaID,
    producers: tagValues.map((tags, index) => ({ id: `binary-${index}`, kind: "go_binary", binding: `BINARY_${index}_BIN`, directory: "binaries",
      package: "./cmd/server", name: `binary-${index}`, ...(tags === null ? {} : { tags }) })),
  });
  return fixture;
}

for (const [name, tagValues, expected] of [
  ["no tag set", [null], []],
  ["one tag set", [null, "cartulary_harness"], ["cartulary_harness"]],
  ["each distinct tag set once, its tags sorted", ["cartulary_harness", "zeta,alpha", null, "alpha,zeta,alpha", "cartulary_harness"], ["alpha,zeta", "cartulary_harness"]],
]) {
  test(`the tag set reader yields ${name}`, (t) => {
    const fixture = registryFixture(t, tagValues);
    assert.deepEqual(readProducerTagSets(fixture.root), expected);
    const child = spawnSync(process.execPath, [tagSetReader, fixture.root], { encoding: "utf8", timeout: 15000 });
    assert.equal(child.status, 0, child.stderr);
    assert.equal(child.stdout, expected.map((tags) => `${tags}\n`).join(""));
  });
}

for (const [name, write, message] of [
  ["a missing registry", () => {}, /ENOENT/u],
  ["malformed JSON", (fixture) => fixture.write(producerRegistryPath, "{\"schema_id\":"), /JSON/u],
  ["another schema", (fixture) => fixture.write(producerRegistryPath, { schema_id: "fixture", producers: [] }), /must declare/u],
  ["tags the schema refuses", (fixture) => fixture.write(producerRegistryPath, { schema_id: producerRegistrySchemaID,
    producers: [{ id: "binary", kind: "go_binary", binding: "BINARY_BIN", directory: "binaries", package: "./cmd/server", name: "binary", tags: "alpha zeta" }] }), /validation failed/u],
]) {
  test(`the tag set reader fails on ${name}`, (t) => {
    const fixture = createFixture(t);
    write(fixture);
    assert.throws(() => readProducerTagSets(fixture.root), message);
    const child = spawnSync(process.execPath, [tagSetReader, fixture.root], { encoding: "utf8", timeout: 15000 });
    assert.equal(child.status, 1);
    assert.equal(child.stdout, "");
    assert.match(child.stderr, /^cannot read the build tag sets in tools\/harness_producers\.json: /u);
  });
}
