import validateHarnessProducers from "../contract/generated/schema-validators/validateCartularyHarnessProducers.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import { producerRegistryPath, readProducerRegistry } from "../execution/producers.mjs";

// The build tag sets the registered producers build Go with. Each is a
// shipped build configuration that no catalog row compiles tests in, so
// `go vet` checks every package under each one as well as under the default
// configuration. Reading the sets here covers a new producer's tags with no
// lint edit. A set names its tags once, sorted, and appears once.
export function producerTagSets(registry) {
  assertSchema(validateHarnessProducers, registry);
  const sets = new Set();
  for (const producer of registry.producers) {
    const tags = [...new Set((producer.tags ?? "").split(",").filter(Boolean))].sort();
    if (tags.length > 0) sets.add(tags.join(","));
  }
  return [...sets].sort();
}

/** The tag sets of the producer registry under root; throws when it cannot be read. */
export function readProducerTagSets(root) {
  return producerTagSets(readProducerRegistry(root));
}

if (import.meta.url === `file://${process.argv[1]}`) {
  if (process.argv.length !== 3) {
    process.stderr.write("usage: go-vet-tag-sets.mjs <repository-root>\n");
    process.exit(2);
  }
  let sets;
  try {
    sets = readProducerTagSets(process.argv[2]);
  } catch (error) {
    process.stderr.write(`cannot read the build tag sets in ${producerRegistryPath}: ${error.message}\n`);
    process.exit(1);
  }
  for (const tags of sets) process.stdout.write(`${tags}\n`);
}
