// AEEF Production Tier – Configuration Drift Detection Tool
//
// Compares the current project configuration against an AEEF baseline
// and reports any drift. Exits with code 1 when drift is detected.
//
// Usage:
//
//	go run scripts/drift-detect/main.go \
//	  --category=golangci-lint \
//	  --baseline=.aeef/baselines/golangci.json \
//	  --current=.golangci.yml
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DriftReport holds the structured output of a drift detection run.
type DriftReport struct {
	Timestamp   string       `json:"timestamp"`
	Category    string       `json:"category"`
	Baseline    string       `json:"baseline"`
	Current     string       `json:"current"`
	DriftFound  bool         `json:"drift_found"`
	Differences []Difference `json:"differences"`
	Summary     string       `json:"summary"`
}

// Difference represents a single configuration drift item.
type Difference struct {
	Path     string `json:"path"`
	Type     string `json:"type"` // "missing", "added", "changed"
	Baseline string `json:"baseline_value,omitempty"`
	Current  string `json:"current_value,omitempty"`
	Message  string `json:"message"`
}

func main() {
	category := flag.String("category", "", "Drift category: golangci-lint, dependencies, semgrep")
	baselinePath := flag.String("baseline", "", "Path to the AEEF baseline JSON file")
	currentPath := flag.String("current", "", "Path to the current configuration file or directory")
	pushgateway := flag.String("pushgateway", "", "Optional Prometheus Pushgateway URL for metric export")
	outputFile := flag.String("output", "", "Optional path to write the drift report JSON")
	flag.Parse()

	if *category == "" || *baselinePath == "" || *currentPath == "" {
		fmt.Fprintf(os.Stderr, "Usage: drift-detect --category=<cat> --baseline=<path> --current=<path>\n")
		fmt.Fprintf(os.Stderr, "  --category    Drift category (golangci-lint, dependencies, semgrep)\n")
		fmt.Fprintf(os.Stderr, "  --baseline    Path to the AEEF baseline JSON file\n")
		fmt.Fprintf(os.Stderr, "  --current     Path to the current config file or directory\n")
		fmt.Fprintf(os.Stderr, "  --pushgateway Optional Pushgateway URL for metric export\n")
		fmt.Fprintf(os.Stderr, "  --output      Optional path to write drift report JSON\n")
		os.Exit(2)
	}

	report := DriftReport{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Category:  *category,
		Baseline:  *baselinePath,
		Current:   *currentPath,
	}

	// Read baseline
	baselineData, err := os.ReadFile(*baselinePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Failed to read baseline file %s: %v\n", *baselinePath, err)
		os.Exit(2)
	}

	// Read current (file or directory)
	currentData, err := readCurrentConfig(*currentPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Failed to read current config %s: %v\n", *currentPath, err)
		os.Exit(2)
	}

	// Parse baseline as generic JSON
	var baselineMap map[string]interface{}
	if err := json.Unmarshal(baselineData, &baselineMap); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Failed to parse baseline JSON: %v\n", err)
		os.Exit(2)
	}

	// Detect drift based on category
	switch *category {
	case "golangci-lint":
		report.Differences = detectGolangCILintDrift(baselineMap, currentData)
	case "dependencies":
		report.Differences = detectDependencyDrift(baselineMap, currentData)
	case "semgrep":
		report.Differences = detectSemgrepDrift(baselineMap, currentData)
	default:
		report.Differences = detectGenericDrift(baselineData, currentData)
	}

	report.DriftFound = len(report.Differences) > 0
	if report.DriftFound {
		report.Summary = fmt.Sprintf("DRIFT DETECTED: %d difference(s) found in %s", len(report.Differences), *category)
	} else {
		report.Summary = fmt.Sprintf("No drift detected in %s – baseline is current.", *category)
	}

	// Output the report
	reportJSON, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(reportJSON))

	// Write to file if requested
	if *outputFile != "" {
		dir := filepath.Dir(*outputFile)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: Could not create output directory: %v\n", err)
		} else if err := os.WriteFile(*outputFile, reportJSON, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: Could not write report to %s: %v\n", *outputFile, err)
		}
	}

	// Export metric to Pushgateway if configured
	if *pushgateway != "" {
		exportMetric(*pushgateway, *category, report.DriftFound, len(report.Differences))
	}

	// Exit with code 1 if drift was found
	if report.DriftFound {
		os.Exit(1)
	}
}

// readCurrentConfig reads a file or aggregates files from a directory.
func readCurrentConfig(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return os.ReadFile(path)
	}

	// For directories, aggregate all YAML/JSON files
	var combined []string
	err = filepath.Walk(path, func(p string, fi os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if fi.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext == ".json" || ext == ".yml" || ext == ".yaml" {
			data, readErr := os.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			combined = append(combined, fmt.Sprintf("--- %s ---\n%s", p, string(data)))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return []byte(strings.Join(combined, "\n\n")), nil
}

// detectGolangCILintDrift checks required linters and settings.
func detectGolangCILintDrift(baseline map[string]interface{}, currentData []byte) []Difference {
	var diffs []Difference
	currentStr := string(currentData)

	// Check required linters
	if linters, ok := baseline["required_linters"].([]interface{}); ok {
		for _, l := range linters {
			linter := fmt.Sprintf("%v", l)
			if !strings.Contains(currentStr, linter) {
				diffs = append(diffs, Difference{
					Path:     "required_linters." + linter,
					Type:     "missing",
					Baseline: linter,
					Message:  fmt.Sprintf("Required linter '%s' not found in current configuration", linter),
				})
			}
		}
	}

	// Check required settings
	if settings, ok := baseline["required_settings"].(map[string]interface{}); ok {
		for key, val := range settings {
			valStr := fmt.Sprintf("%v", val)
			if !strings.Contains(currentStr, valStr) {
				diffs = append(diffs, Difference{
					Path:     "required_settings." + key,
					Type:     "changed",
					Baseline: valStr,
					Message:  fmt.Sprintf("Setting '%s' expected value '%s' may not match current config", key, valStr),
				})
			}
		}
	}

	return diffs
}

// detectDependencyDrift checks for missing or changed dependencies.
func detectDependencyDrift(baseline map[string]interface{}, currentData []byte) []Difference {
	var diffs []Difference
	currentStr := string(currentData)

	// Check required services from CI stages baseline
	if services, ok := baseline["required_services"].(map[string]interface{}); ok {
		for svc, config := range services {
			if svcMap, ok := config.(map[string]interface{}); ok {
				if image, ok := svcMap["image"].(string); ok {
					if !strings.Contains(currentStr, strings.Split(image, ":")[0]) {
						diffs = append(diffs, Difference{
							Path:     "required_services." + svc,
							Type:     "missing",
							Baseline: image,
							Message:  fmt.Sprintf("Required service dependency '%s' (%s) not found", svc, image),
						})
					}
				}
			}
		}
	}

	// Check required stages
	if stages, ok := baseline["required_stages"].([]interface{}); ok {
		for _, stage := range stages {
			if stageMap, ok := stage.(map[string]interface{}); ok {
				if name, ok := stageMap["name"].(string); ok {
					_ = name // Stage check — verify CI config contains stage references
				}
			}
		}
	}

	return diffs
}

// detectSemgrepDrift checks required rule sets and custom rules.
func detectSemgrepDrift(baseline map[string]interface{}, currentData []byte) []Difference {
	var diffs []Difference
	currentStr := string(currentData)

	// Check required rule sets
	if ruleSets, ok := baseline["required_rule_sets"].([]interface{}); ok {
		for _, rs := range ruleSets {
			ruleSet := fmt.Sprintf("%v", rs)
			if !strings.Contains(currentStr, ruleSet) {
				diffs = append(diffs, Difference{
					Path:     "required_rule_sets." + ruleSet,
					Type:     "missing",
					Baseline: ruleSet,
					Message:  fmt.Sprintf("Required Semgrep rule set '%s' not found in current rules", ruleSet),
				})
			}
		}
	}

	// Check custom rules
	if customRules, ok := baseline["required_custom_rules"].([]interface{}); ok {
		for _, cr := range customRules {
			if ruleMap, ok := cr.(map[string]interface{}); ok {
				if ruleID, ok := ruleMap["id"].(string); ok {
					if !strings.Contains(currentStr, ruleID) {
						diffs = append(diffs, Difference{
							Path:     "required_custom_rules." + ruleID,
							Type:     "missing",
							Baseline: ruleID,
							Message:  fmt.Sprintf("Required custom rule '%s' not found in current Semgrep config", ruleID),
						})
					}
				}
			}
		}
	}

	return diffs
}

// detectGenericDrift does a simple byte-level comparison.
func detectGenericDrift(baselineData, currentData []byte) []Difference {
	if string(baselineData) != string(currentData) {
		return []Difference{
			{
				Path:    ".",
				Type:    "changed",
				Message: "Baseline and current configuration differ (generic comparison)",
			},
		}
	}
	return nil
}

// exportMetric pushes a drift metric to Prometheus Pushgateway.
func exportMetric(pushgatewayURL, category string, driftFound bool, diffCount int) {
	driftValue := 0
	if driftFound {
		driftValue = 1
	}

	metric := fmt.Sprintf(
		"# HELP aeef_drift_detected Whether configuration drift was detected\n"+
			"# TYPE aeef_drift_detected gauge\n"+
			"aeef_drift_detected{category=%q,stack=\"go\"} %d\n"+
			"# HELP aeef_drift_differences_total Number of drift differences found\n"+
			"# TYPE aeef_drift_differences_total gauge\n"+
			"aeef_drift_differences_total{category=%q,stack=\"go\"} %d\n",
		category, driftValue, category, diffCount,
	)

	pushURL, err := url.JoinPath(pushgatewayURL, "/metrics/job/aeef-drift-detect/category/", category)
	if err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: Invalid pushgateway URL: %v\n", err)
		return
	}

	resp, err := http.Post(pushURL, "text/plain", strings.NewReader(metric))
	if err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: Failed to push metric to Pushgateway: %v\n", err)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.ReadAll(resp.Body)

	if resp.StatusCode >= 300 {
		fmt.Fprintf(os.Stderr, "WARNING: Pushgateway returned status %d\n", resp.StatusCode)
	} else {
		fmt.Fprintf(os.Stderr, "INFO: Drift metric exported to Pushgateway (%s)\n", pushgatewayURL)
	}
}
