//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunenvironment"
	"golang.org/x/sys/unix"
)

// A run's environment record says what the run executed on, beyond the
// capacity the manifest holds: the kernel and distribution, how long the host
// has been up, where Go's temporary work went, how full the stores are that
// grow with use, and the Docker engine with its object counts
// (TH-HARNESS-REQ-882, G160). Two runs of one tree that executed differently
// are compared by it.
//
// The record is an observation: it never fails or delays the run. The engine
// is asked over its socket, in the background; whatever has not answered when
// the graph ends is left out, and an absent engine is recorded as absent.
const runEnvironmentFile = "environment.json"

// dockerSocket is the engine's local socket; a test points it at its own.
var dockerSocket = "/var/run/docker.sock"

type runEnvironment struct {
	record map[string]any
	docker chan map[string]any
}

// startRunEnvironment reads the host facts and begins asking the engine.
// results is the directory that holds every retained run, goTemp the run's Go
// temporary directory (empty when it has none).
func startRunEnvironment(ctx context.Context, root, results, goTemp string) *runEnvironment {
	e := &runEnvironment{docker: make(chan map[string]any, 1)}
	var name unix.Utsname
	kernel := ""
	if unix.Uname(&name) == nil {
		kernel = unix.ByteSliceToString(name.Release[:])
	}
	distribution := map[string]any{"id": "", "version_id": ""}
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			switch value = strings.Trim(value, `"`); key {
			case "ID":
				distribution["id"] = bounded(value)
			case "VERSION_ID":
				distribution["version_id"] = bounded(value)
			}
		}
	}
	uptime := int64(0)
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		if seconds, err := strconv.ParseFloat(strings.Fields(string(data) + " 0")[0], 64); err == nil {
			uptime = int64(seconds)
		}
	}
	base := "none"
	if goTemp != "" {
		base = "disk"
		if strings.HasPrefix(goTemp, goTempMemoryParent+"/") {
			base = "memory"
		}
	}
	_, memoryAvailable, _ := statMemory(goTempMemoryParent)
	archives, archiveBytes := int64(0), int64(0)
	if entries, err := os.ReadDir(filepath.Join(root, ".cartulary/release-artifacts/packages")); err == nil {
		for _, entry := range entries {
			if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
				archives++
				archiveBytes += info.Size()
			}
		}
	}
	runs := int64(0)
	if entries, err := os.ReadDir(results); err == nil {
		runs = int64(len(entries))
	}
	e.record = map[string]any{"schema_id": harnessrunenvironment.ID, "kernel_release": bounded(kernel), "distribution": distribution, "uptime_seconds": uptime,
		"go_temporary": map[string]any{"base": base, "memory_available_bytes": int64(min(memoryAvailable, 1<<62))},
		"stores":       map[string]any{"package_archives": archives, "package_archive_bytes": archiveBytes, "retained_runs": runs}, "docker": nil}
	go func() { e.docker <- dockerFacts(ctx) }()
	return e
}

// bounded keeps a host string inside the record's bound.
func bounded(value string) string {
	if len(value) > 128 {
		value = value[:128]
	}
	return strings.ToValidUTF8(value, "?")
}

// dockerFacts asks the engine for its version, storage driver and object
// counts; nil when there is no engine or it does not answer in time.
func dockerFacts(ctx context.Context) map[string]any {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", dockerSocket)
	}}}
	defer client.CloseIdleConnections()
	get := func(path string, into any) bool {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker"+path, nil)
		if err != nil {
			return false
		}
		response, err := client.Do(request)
		if err != nil {
			return false
		}
		defer response.Body.Close()
		return response.StatusCode == http.StatusOK && json.NewDecoder(http.MaxBytesReader(nil, response.Body, 64<<20)).Decode(into) == nil
	}
	var version struct{ Version string }
	var info struct {
		Driver string
		Images int64
	}
	if !get("/version", &version) || !get("/info", &info) {
		return nil
	}
	facts := map[string]any{"server_version": bounded(version.Version), "storage_driver": bounded(info.Driver), "images": info.Images,
		"application_images": nil, "seed_images": nil, "volumes": nil, "build_cache_entries": nil}
	var images []struct{ RepoTags []string }
	if get("/images/json", &images) {
		application, seed := int64(0), int64(0)
		for _, image := range images {
			for _, tag := range image.RepoTags {
				switch repository, _, _ := strings.Cut(tag, ":"); repository {
				case "cartulary/local":
					application++
				case "cartulary-postgres-seed":
					seed++
				}
			}
		}
		facts["application_images"], facts["seed_images"] = application, seed
	}
	var volumes struct{ Volumes []json.RawMessage }
	if get("/volumes", &volumes) {
		facts["volumes"] = int64(len(volumes.Volumes))
	}
	var usage struct{ BuildCache []json.RawMessage }
	if get("/system/df?type=build-cache", &usage) {
		facts["build_cache_entries"] = int64(len(usage.BuildCache))
	}
	return facts
}

// publish writes the record into the run root with what the engine has
// answered so far.
func (e *runEnvironment) publish(runRoot string) {
	select {
	case facts := <-e.docker:
		if facts != nil {
			e.record["docker"] = facts
		}
	default:
	}
	document, err := documentBytes(harnessrunenvironment.ID, e.record)
	if err != nil {
		return
	}
	_ = harnesslocal.PublishNew(filepath.Join(runRoot, runEnvironmentFile), append(document, '\n'))
}
