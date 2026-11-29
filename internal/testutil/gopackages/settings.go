package gopackages

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The Go configuration files: what the Go command reads beyond the module to
// decide every answer. The workspace files can change where a module
// resolves; the toolchain's go.env and the user's GOENV file can set flags,
// tags and the toolchain. Every kept answer carries their digest.

// workspaceFiles are the workspace files the tool can read from the
// checkout: the one GOWORK names, none when it turns workspaces off, and
// otherwise a go.work in the checkout's root or any directory above it.
func (p *Provider) workspaceFiles() []string {
	value := ""
	for _, entry := range p.tool.Environment {
		if rest, ok := strings.CutPrefix(entry, "GOWORK="); ok {
			value = rest
		}
	}
	switch value {
	case "off":
		return nil
	case "":
		var files []string
		for directory := p.root; ; directory = filepath.Dir(directory) {
			files = append(files, filepath.Join(directory, "go.work"))
			if directory == filepath.Dir(directory) {
				return files
			}
		}
	}
	return []string{value}
}

// configure reads the Go configuration files once and returns their digest.
// The environment files are found by asking the Go command, once per tool:
// where they are depends only on the tool's identity.
func (p *Provider) configure() (string, error) {
	if p.configured {
		return p.configuration, p.configErr
	}
	p.configured = true
	if p.kept.GoEnv == nil {
		output, err := p.run("", p.tool.Environment, "env", "-json", "GOROOT", "GOENV")
		if err != nil {
			p.configErr = err
			return "", err
		}
		var reported map[string]string
		if err := json.Unmarshal(output, &reported); err != nil {
			p.configErr = fmt.Errorf("go env output: %w", err)
			return "", p.configErr
		}
		files := []string{}
		if reported["GOROOT"] != "" {
			files = append(files, filepath.Join(reported["GOROOT"], "go.env"))
		}
		if reported["GOENV"] != "" && reported["GOENV"] != "off" {
			files = append(files, reported["GOENV"])
		}
		p.kept.GoEnv, p.kept.learned = files, true
	}
	p.configFiles = append(p.workspaceFiles(), p.kept.GoEnv...)
	hash := sha256.New()
	for _, file := range p.configFiles {
		digest, err := fileDigest(file)
		switch {
		case err == nil:
		case errors.Is(err, fs.ErrNotExist):
			digest = "absent"
		default:
			digest = "unreadable"
		}
		hash.Write([]byte(file + "\x00" + digest + "\x00"))
	}
	p.configuration = hex.EncodeToString(hash.Sum(nil))
	return p.configuration, nil
}

// presentConfiguration lists the configuration files that exist.
func (p *Provider) presentConfiguration() []string {
	var present []string
	for _, file := range p.configFiles {
		if _, err := os.Lstat(file); err == nil {
			present = append(present, file)
		}
	}
	return present
}

// Settings reports the Go settings named, as `go env` gives them in the
// checkout's root after every configuration source has applied: the
// environment, the configuration files, and the root module's manifest,
// which can select a toolchain. A kept answer holds while the tool and all of
// those files are unchanged.
func (p *Provider) Settings(names []string) (map[string]string, error) {
	configuration, err := p.configure()
	if err != nil {
		return nil, err
	}
	names = dedupe(names)
	key := strings.Join(names, ",")
	signature := func() string {
		member, _ := p.source.Member("go.mod")
		sum := sha256.Sum256(append([]byte(configuration+"\x00"), member.Identity...))
		return hex.EncodeToString(sum[:])
	}
	if answer, ok := p.kept.Settings[key]; ok && answer.Signature == signature() {
		return answer.Values, nil
	}
	asked := time.Now()
	output, err := p.run("", p.tool.Environment, append([]string{"env", "-json"}, names...)...)
	if err != nil {
		return nil, err
	}
	var values map[string]string
	if err := json.Unmarshal(output, &values); err != nil {
		return nil, fmt.Errorf("go env output: %w", err)
	}
	if !p.kept.outlives() {
		return values, nil
	}
	read := p.presentConfiguration()
	if _, ok := p.source.Member("go.mod"); ok {
		read = append(read, filepath.Join(p.root, "go.mod"))
	}
	if settledBefore(read, asked) {
		p.kept.keepSettings(key, settingsAnswer{Signature: signature(), Values: values})
	} else {
		p.kept.dropSettings(key)
	}
	return values, nil
}

// fileDigest is the SHA-256 of a file's content.
func fileDigest(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
