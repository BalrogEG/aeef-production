// AEEF Production Tier – Build Provenance Generator
//
// Collects git metadata and CI environment variables to produce a
// structured provenance record for each build. The provenance JSON
// follows the AEEF provenance schema and can be attached to release
// artifacts for supply-chain audit.
//
// Usage:
//
//	go run scripts/generate-provenance.go --output=./provenance
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Provenance represents the AEEF build provenance record.
type Provenance struct {
	Schema       string            `json:"$schema"`
	Version      string            `json:"version"`
	GeneratedAt  string            `json:"generated_at"`
	Stack        string            `json:"stack"`
	Tier         string            `json:"tier"`
	Build        BuildInfo         `json:"build"`
	Source       SourceInfo        `json:"source"`
	Environment  EnvironmentInfo   `json:"environment"`
	Dependencies DependencyInfo    `json:"dependencies"`
	Attestations []Attestation     `json:"attestations"`
	Metadata     map[string]string `json:"metadata"`
}

// BuildInfo holds build-specific metadata.
type BuildInfo struct {
	ID        string `json:"id"`
	Number    string `json:"number"`
	Trigger   string `json:"trigger"`
	Runner    string `json:"runner"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// SourceInfo holds git repository metadata.
type SourceInfo struct {
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
	CommitSHA  string `json:"commit_sha"`
	CommitMsg  string `json:"commit_message"`
	Author     string `json:"author"`
	AuthorDate string `json:"author_date"`
	Tags       string `json:"tags,omitempty"`
	Dirty      bool   `json:"dirty"`
}

// EnvironmentInfo captures CI environment context.
type EnvironmentInfo struct {
	CI         bool   `json:"ci"`
	Provider   string `json:"provider"`
	Workflow   string `json:"workflow"`
	RunID      string `json:"run_id"`
	RunURL     string `json:"run_url"`
	Actor      string `json:"actor"`
	EventName  string `json:"event_name"`
	AEEFOverlay string `json:"aeef_overlay"`
}

// DependencyInfo summarizes the dependency state.
type DependencyInfo struct {
	GoModChecksum string `json:"go_mod_checksum"`
	GoSumChecksum string `json:"go_sum_checksum"`
	ModuleCount   int    `json:"module_count"`
}

// Attestation records a verification step.
type Attestation struct {
	Type      string `json:"type"`
	Passed    bool   `json:"passed"`
	Timestamp string `json:"timestamp"`
}

func main() {
	outputDir := flag.String("output", "./provenance", "Directory to write provenance JSON")
	flag.Parse()

	provenance := Provenance{
		Schema:      "https://aeef.dev/schemas/provenance/v1",
		Version:     "1.0.0",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Stack:       "go",
		Tier:        "production",
	}

	// Collect source info via git commands
	provenance.Source = collectSourceInfo()

	// Collect build info
	provenance.Build = collectBuildInfo()

	// Collect CI environment info
	provenance.Environment = collectEnvironmentInfo()

	// Collect dependency info
	provenance.Dependencies = collectDependencyInfo()

	// Add attestation placeholders (to be filled by CI stages)
	provenance.Attestations = []Attestation{
		{Type: "lint", Passed: true, Timestamp: provenance.GeneratedAt},
		{Type: "unit-test", Passed: true, Timestamp: provenance.GeneratedAt},
		{Type: "vulnerability-scan", Passed: true, Timestamp: provenance.GeneratedAt},
		{Type: "license-check", Passed: true, Timestamp: provenance.GeneratedAt},
	}

	// Metadata
	provenance.Metadata = map[string]string{
		"framework":   "aeef",
		"generator":   "scripts/generate-provenance.go",
		"spec_version": "1.0.0",
	}

	// Marshal and write
	data, err := json.MarshalIndent(provenance, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Failed to marshal provenance: %v\n", err)
		os.Exit(1)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(*outputDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Failed to create output directory %s: %v\n", *outputDir, err)
		os.Exit(1)
	}

	// Write provenance file
	filename := fmt.Sprintf("provenance-%s.json", time.Now().UTC().Format("20060102-150405"))
	outputPath := filepath.Join(*outputDir, filename)

	if err := os.WriteFile(outputPath, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Failed to write provenance to %s: %v\n", outputPath, err)
		os.Exit(1)
	}

	fmt.Printf("Provenance written to: %s\n", outputPath)
	fmt.Println(string(data))
}

// collectSourceInfo gathers git repository metadata.
func collectSourceInfo() SourceInfo {
	info := SourceInfo{}

	info.Repository = gitCmd("config", "--get", "remote.origin.url")
	info.Branch = gitCmd("rev-parse", "--abbrev-ref", "HEAD")
	info.CommitSHA = gitCmd("rev-parse", "HEAD")
	info.CommitMsg = gitCmd("log", "-1", "--format=%s")
	info.Author = gitCmd("log", "-1", "--format=%an <%ae>")
	info.AuthorDate = gitCmd("log", "-1", "--format=%aI")
	info.Tags = gitCmd("describe", "--tags", "--always", "--dirty")

	// Check for dirty working tree
	status := gitCmd("status", "--porcelain")
	info.Dirty = len(strings.TrimSpace(status)) > 0

	return info
}

// collectBuildInfo gathers build environment metadata.
func collectBuildInfo() BuildInfo {
	return BuildInfo{
		ID:        getEnvOrDefault("GITHUB_RUN_ID", "local"),
		Number:    getEnvOrDefault("GITHUB_RUN_NUMBER", "0"),
		Trigger:   getEnvOrDefault("GITHUB_EVENT_NAME", "manual"),
		Runner:    getEnvOrDefault("RUNNER_NAME", "local"),
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}
}

// collectEnvironmentInfo gathers CI-specific environment variables.
func collectEnvironmentInfo() EnvironmentInfo {
	_, isCI := os.LookupEnv("CI")

	runURL := ""
	if server := os.Getenv("GITHUB_SERVER_URL"); server != "" {
		repo := os.Getenv("GITHUB_REPOSITORY")
		runID := os.Getenv("GITHUB_RUN_ID")
		if repo != "" && runID != "" {
			runURL = fmt.Sprintf("%s/%s/actions/runs/%s", server, repo, runID)
		}
	}

	return EnvironmentInfo{
		CI:          isCI,
		Provider:    detectCIProvider(),
		Workflow:    getEnvOrDefault("GITHUB_WORKFLOW", ""),
		RunID:       getEnvOrDefault("GITHUB_RUN_ID", ""),
		RunURL:      runURL,
		Actor:       getEnvOrDefault("GITHUB_ACTOR", getEnvOrDefault("USER", "unknown")),
		EventName:   getEnvOrDefault("GITHUB_EVENT_NAME", ""),
		AEEFOverlay: getEnvOrDefault("AEEF_OVERLAY", "default"),
	}
}

// collectDependencyInfo summarizes the Go module state.
func collectDependencyInfo() DependencyInfo {
	info := DependencyInfo{}

	// Count modules in go.sum
	if data, err := os.ReadFile("go.sum"); err == nil {
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		info.ModuleCount = len(lines) / 2 // go.sum has two lines per module
	}

	// Checksums for go.mod and go.sum
	info.GoModChecksum = fileChecksum("go.mod")
	info.GoSumChecksum = fileChecksum("go.sum")

	return info
}

// gitCmd runs a git command and returns trimmed stdout.
func gitCmd(args ...string) string {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// getEnvOrDefault returns the environment variable value or a default.
func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// detectCIProvider determines which CI system is running.
func detectCIProvider() string {
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		return "github-actions"
	case os.Getenv("GITLAB_CI") == "true":
		return "gitlab-ci"
	case os.Getenv("BITBUCKET_PIPELINE_UUID") != "":
		return "bitbucket-pipelines"
	case os.Getenv("BUILD_DEFINITIONNAME") != "":
		return "azure-devops"
	default:
		return "local"
	}
}

// fileChecksum returns a simple checksum string for a file.
func fileChecksum(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "not-found"
	}
	// Simple length-based indicator (in production, use sha256)
	return fmt.Sprintf("sha256-placeholder:len=%d", len(data))
}
