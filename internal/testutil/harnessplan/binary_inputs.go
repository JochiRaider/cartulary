package harnessplan

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

const producerRegistryPath = "tools/harness_producers.json"

// binaryProducer is the part of a producer declaration a closure reads.
type binaryProducer struct {
	ID            string   `json:"id"`
	Kind          string   `json:"kind"`
	Binding       string   `json:"binding"`
	Directory     string   `json:"directory"`
	Target        string   `json:"target"`
	Package       string   `json:"package"`
	Tags          string   `json:"tags"`
	Source        string   `json:"source"`
	ClientSupport string   `json:"client_support"`
	Inputs        []string `json:"inputs"`
	// Mode is a web bundle's build mode, which names the frontend artifact
	// it builds.
	Mode string `json:"mode"`
}

// binaryInputs adds what each runtime binary a unit's rows run is built from
// (P6-6). A row that runs a built server, operator or migrate binary depends
// on that binary as much as on its own test code, so the binary's Go import
// closure without tests joins the unit's closure. Where that closure embeds a
// generated directory, such as the web assets, the declared inputs it is
// generated from join too. The producer registry and the workspace layout
// say both; nothing is listed by hand. It returns the binaries' package
// directories.
func (p *cachePlanner) binaryInputs(ids []string, set members) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var registry struct {
		Producers []binaryProducer `json:"producers"`
	}
	var layout struct {
		Directories []layoutDirectory `json:"directories"`
	}
	for file, into := range map[string]any{producerRegistryPath: &registry, workspaceLayoutPath: &layout} {
		text, err := p.text(file)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(text), into); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		p.under(file, set, p.origin(OriginRuntimeBinary, file, ""))
	}
	// Binaries are grouped by build tags: tags decide which files a package
	// compiles, so each group is its own question to the Go command.
	tagged := map[string][]string{}
	for _, id := range ids {
		index := slices.IndexFunc(p.in.Topology.RuntimeBinaries, func(binary RuntimeBinary) bool { return binary.ID == id })
		if index < 0 {
			return nil, fmt.Errorf("runtime binary %s is not in the topology", id)
		}
		binding := p.in.Topology.RuntimeBinaries[index].OutputMakeVariable
		producer := slices.IndexFunc(registry.Producers, func(d binaryProducer) bool { return d.Kind == "go_binary" && d.Binding == binding })
		if producer < 0 || !strings.HasPrefix(registry.Producers[producer].Package, "./") {
			return nil, fmt.Errorf("runtime binary %s has no Go binary producer", id)
		}
		declared := registry.Producers[producer]
		tagged[declared.Tags] = append(tagged[declared.Tags], strings.TrimSuffix(strings.TrimPrefix(declared.Package, "./"), "/"))
	}
	var directories []string
	for _, tags := range slices.Sorted(maps.Keys(tagged)) {
		packages, err := p.goClosure(gopackages.Variant{Tags: tags}, dedupe(tagged[tags]), false)
		if err != nil {
			return nil, err
		}
		for directory, pkg := range packages {
			p.goFiles(pkg, set, p.origin(OriginRuntimeBinary, directory, ""))
			// The nearest module's files, the repository root's included,
			// fix the dependency versions the binary is built with.
			p.moduleManifests(directory, set)
			directories = append(directories, directory)
		}
	}
	directories = dedupe(directories)
	if _, err := p.embeddedInputs(registry.Producers, layout.Directories, directories, set); err != nil {
		return nil, err
	}
	return directories, nil
}

// layoutDirectory is a workspace layout entry.
type layoutDirectory struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

// embeddedInputs adds, for each generated directory of embedded assets that
// lies in one of directories, the declared inputs it is generated from: the
// web bundle's inputs and the client support source. It returns those
// generated directories, whose files no source snapshot holds, and records
// which artifact publishes each.
func (p *cachePlanner) embeddedInputs(producers []binaryProducer, layout []layoutDirectory, directories []string, set members) ([]string, error) {
	var generatedDirectories []string
	layoutPaths := map[string]string{}
	for _, entry := range layout {
		layoutPaths[entry.ID] = entry.Path
	}
	for _, embedded := range producers {
		generated := layoutPaths[embedded.Directory]
		if embedded.Kind != "embedded_assets" || generated == "" ||
			!slices.ContainsFunc(directories, func(directory string) bool { return strings.HasPrefix(generated, directory+"/") }) {
			continue
		}
		source := slices.IndexFunc(producers, func(d binaryProducer) bool { return d.Kind == "web_bundle" && d.Target == embedded.Source })
		if source < 0 {
			return nil, fmt.Errorf("embedded assets %s name no web bundle %s", embedded.ID, embedded.Source)
		}
		for _, input := range append(slices.Clone(producers[source].Inputs), embedded.ClientSupport) {
			if input != "" {
				p.under(input, set, p.origin(OriginRuntimeBinary, strings.TrimSuffix(input, "/"), ""))
			}
		}
		generatedDirectories = append(generatedDirectories, generated)
		if p.publishers == nil {
			p.publishers = map[string]string{}
		}
		p.publishers[generated] = embedded.Binding
	}
	return dedupe(generatedDirectories), nil
}

// producerDeclarations reads the producer registry and the workspace layout.
func (p *cachePlanner) producerDeclarations() ([]binaryProducer, []layoutDirectory, error) {
	var registry struct {
		Producers []binaryProducer `json:"producers"`
	}
	var layout struct {
		Directories []layoutDirectory `json:"directories"`
	}
	for file, into := range map[string]any{producerRegistryPath: &registry, workspaceLayoutPath: &layout} {
		text, err := p.text(file)
		if err != nil {
			return nil, nil, err
		}
		if err := json.Unmarshal([]byte(text), into); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	return registry.Producers, layout.Directories, nil
}
