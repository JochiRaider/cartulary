package gopackages

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The kept answers. A file holds what one tool answered under one view; its
// name says both, so a caller with another environment or another view never
// replaces these answers with its own. Nothing here is an input to a key:
// every answer is checked against the view before it is used, and a file
// that is missing, foreign or unreadable only costs the questions again.

const answersSchemaID = "cartulary.go_command_answers.v1"

// answersAge is how long an answers file outlives its last use.
const answersAge = 30 * 24 * time.Hour

// packageAnswer is a kept package answer with the signature of everything it
// was made from.
type packageAnswer struct {
	Signature string  `json:"signature"`
	Package   Package `json:"package"`
}

// settingsAnswer is a kept `go env` answer with the signature of the files
// it was made from.
type settingsAnswer struct {
	Signature string            `json:"signature"`
	Values    map[string]string `json:"values"`
}

type answers struct {
	SchemaID string `json:"schema_id"`
	// Identity is the tool identity and View the view the answers were made
	// under.
	Identity string `json:"identity"`
	View     string `json:"view"`
	// GoEnv names the environment files this tool reads: its toolchain's
	// go.env and the user's GOENV file. The tool's identity fixes where
	// they are, so they are asked for once; null until then.
	GoEnv    []string                  `json:"go_env"`
	Packages map[string]packageAnswer  `json:"packages"`
	Settings map[string]settingsAnswer `json:"settings"`
	// file is where the answers are kept; empty when they live for one
	// provider.
	file string
	// changedPackages and changedSettings name what this provider kept or
	// dropped, and learned says it found the environment files, so saving
	// merges only that into what another process wrote meanwhile.
	changedPackages, changedSettings map[string]bool
	learned                          bool
}

// openAnswers reads the answers one tool kept under one view in directory.
func openAnswers(directory, view string, tool Tool) *answers {
	empty := &answers{SchemaID: answersSchemaID, View: view, Packages: map[string]packageAnswer{}, Settings: map[string]settingsAnswer{},
		changedPackages: map[string]bool{}, changedSettings: map[string]bool{}}
	if directory == "" {
		return empty
	}
	identity, err := tool.identity()
	if err != nil {
		return empty
	}
	empty.Identity, empty.file = identity, filepath.Join(directory, view+"-"+identity+".json")
	if kept, ok := readAnswers(empty.file, view, identity); ok {
		empty.GoEnv, empty.Packages, empty.Settings = kept.GoEnv, kept.Packages, kept.Settings
	}
	return empty
}

func readAnswers(file, view, identity string) (answers, bool) {
	var kept answers
	data, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(data, &kept) != nil || kept.SchemaID != answersSchemaID || kept.Identity != identity || kept.View != view ||
		kept.Packages == nil || kept.Settings == nil {
		return answers{}, false
	}
	return kept, true
}

// outlives reports whether the answers are kept beyond this provider.
func (a *answers) outlives() bool { return a.file != "" }

func (a *answers) keepPackage(key string, answer packageAnswer) {
	a.Packages[key], a.changedPackages[key] = answer, true
}

func (a *answers) dropPackage(key string) {
	if _, kept := a.Packages[key]; kept {
		delete(a.Packages, key)
		a.changedPackages[key] = true
	}
}

func (a *answers) keepSettings(key string, answer settingsAnswer) {
	a.Settings[key], a.changedSettings[key] = answer, true
}

func (a *answers) dropSettings(key string) {
	if _, kept := a.Settings[key]; kept {
		delete(a.Settings, key)
		a.changedSettings[key] = true
	}
}

// save writes the answers when this provider changed any, over what the file
// holds by then, and otherwise marks the file used. Answers about a package
// whose directory the view no longer holds can never hold again and go.
// Files unused for answersAge go with them. A file that cannot be written is
// left as it was: it only saves work.
func (a *answers) save(source Source) {
	if a.file == "" {
		return
	}
	now := time.Now()
	if len(a.changedPackages)+len(a.changedSettings) == 0 && !a.learned {
		_ = os.Chtimes(a.file, now, now)
		return
	}
	merged := answers{SchemaID: answersSchemaID, Identity: a.Identity, View: a.View, GoEnv: a.GoEnv,
		Packages: map[string]packageAnswer{}, Settings: map[string]settingsAnswer{}}
	if current, ok := readAnswers(a.file, a.View, a.Identity); ok {
		merged.Packages, merged.Settings = current.Packages, current.Settings
	}
	for key := range a.changedPackages {
		if answer, kept := a.Packages[key]; kept {
			merged.Packages[key] = answer
		} else {
			delete(merged.Packages, key)
		}
	}
	for key := range a.changedSettings {
		if answer, kept := a.Settings[key]; kept {
			merged.Settings[key] = answer
		} else {
			delete(merged.Settings, key)
		}
	}
	held := map[string]bool{}
	for key, answer := range merged.Packages {
		directory := answer.Package.Dir
		if directory == "" {
			continue
		}
		present, known := held[directory]
		if !known {
			present = len(source.Members(directory, false)) != 0
			held[directory] = present
		}
		if !present {
			delete(merged.Packages, key)
		}
	}
	data, err := json.Marshal(merged)
	if err != nil || os.MkdirAll(filepath.Dir(a.file), 0o700) != nil || writeAtomic(a.file, data) != nil {
		return
	}
	a.changedPackages, a.changedSettings, a.learned = map[string]bool{}, map[string]bool{}, false
	sweep(filepath.Dir(a.file), now)
}

// sweep removes the answers files in directory that no process has used for
// answersAge: those of an environment or a toolchain that is gone.
func sweep(directory string, now time.Time) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if info, err := entry.Info(); err == nil && now.Sub(info.ModTime()) > answersAge {
			_ = os.Remove(filepath.Join(directory, entry.Name()))
		}
	}
}

// writeAtomic replaces a file with data by rename, so a reader sees the old
// answers or the new ones.
func writeAtomic(name string, data []byte) error {
	if existing, err := os.ReadFile(name); err == nil && bytes.Equal(existing, data) {
		return nil
	}
	temporary, err := os.CreateTemp(filepath.Dir(name), ".answers-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), name)
}
