package testrunner

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Manifest configures which scripts run in CI and optional expected stdout substrings.
type Manifest struct {
	Skip   []string          `json:"skip"`
	Expect map[string]string `json:"expect"`
}

// Result is the outcome of a single script run.
type Result struct {
	Script string
	OK     bool
	Output string
	Err    string
}

// LoadManifest reads tests/test_manifest.json or returns defaults.
func LoadManifest(testsDir string) (Manifest, error) {
	path := filepath.Join(testsDir, "test_manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultManifest(), nil
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, err
	}
	if m.Expect == nil {
		m.Expect = map[string]string{}
	}
	return m, nil
}

func defaultManifest() Manifest {
	return Manifest{
		Skip: []string{
			"test_input.dvn",
			"calculator.dvn",
			"test_system_fetch.dvn",
			"main.dvn",
		},
		Expect: map[string]string{
			"hello.dvn":          "Hello, World!",
			"test_factorial.dvn": "120",
			"test_nothing.dvn":   "x is nothing",
			"test_math.dvn":      "remainder",
		},
	}
}

func isSkipped(name string, skip []string) bool {
	for _, s := range skip {
		if s == name {
			return true
		}
	}
	return false
}

// Run executes runnable .dvn scripts under testsDir using the layman binary.
func Run(testsDir, laymanBin string, m Manifest) ([]Result, error) {
	entries, err := os.ReadDir(testsDir)
	if err != nil {
		return nil, err
	}

	var results []Result
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".dvn") {
			continue
		}
		if isSkipped(e.Name(), m.Skip) {
			continue
		}

		script := filepath.Join(testsDir, e.Name())
		cmd := exec.Command(laymanBin, "run", script)
		cmd.Dir = testsDir
		out, runErr := cmd.CombinedOutput()
		output := strings.TrimSpace(string(out))

		ok := runErr == nil
		errMsg := ""
		if runErr != nil {
			errMsg = runErr.Error()
			if output != "" {
				errMsg = output + "\n" + errMsg
			}
		}

		if expected, has := m.Expect[e.Name()]; has && ok {
			if !strings.Contains(output, expected) {
				ok = false
				errMsg = fmt.Sprintf("expected output containing %q, got: %s", expected, output)
			}
		}

		results = append(results, Result{
			Script: e.Name(),
			OK:     ok,
			Output: output,
			Err:    errMsg,
		})
	}
	return results, nil
}

// Failed returns results that did not pass.
func Failed(results []Result) []Result {
	var f []Result
	for _, r := range results {
		if !r.OK {
			f = append(f, r)
		}
	}
	return f
}
