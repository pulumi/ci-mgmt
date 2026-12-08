// Copyright 2026, Pulumi Corporation. All rights reserved.

package pkg

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInstallPulumiYAML(t *testing.T) {
	for _, tt := range []struct {
		name          string
		version       string
		versionStatus string
		installStatus string
		wantInstall   bool
		wantError     bool
	}{
		{name: "older", version: "v3.268.0"},
		{name: "last bundled", version: "v3.279.0"},
		{name: "older patch", version: "v3.279.99"},
		{name: "boundary", version: "v3.280.0", wantInstall: true},
		{name: "patch", version: "v3.280.1", wantInstall: true},
		{name: "minor", version: "v3.281.0", wantInstall: true},
		{name: "major", version: "v4.0.0", wantInstall: true},
		{name: "development", version: "v3.280.0-dev.0", wantInstall: true},
		{name: "version failure", versionStatus: "1", wantError: true},
		{name: "installation failure", version: "v3.280.0", installStatus: "1", wantInstall: true, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "install.log")
			stub := `#!/usr/bin/env bash
set -euo pipefail
if [[ "$*" == "version" ]]; then
  echo "$TEST_VERSION"
  exit "${TEST_VERSION_STATUS:-0}"
fi
printf '%s\n' "$*" > "$TEST_INSTALL_LOG"
exit "${TEST_INSTALL_STATUS:-0}"
`
			if err := os.WriteFile(filepath.Join(dir, "pulumi"), []byte(stub), 0o700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "templates/all/.config/install-pulumi-yaml.sh")
			cmd.Env = append(os.Environ(),
				"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"TEST_VERSION="+tt.version,
				"TEST_VERSION_STATUS="+tt.versionStatus,
				"TEST_INSTALL_STATUS="+tt.installStatus,
				"TEST_INSTALL_LOG="+log)
			output, err := cmd.CombinedOutput()
			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError = %v: %s", err, tt.wantError, output)
			}
			data, err := os.ReadFile(log)
			if !tt.wantInstall {
				if !os.IsNotExist(err) {
					t.Fatalf("unexpected install: %s (error: %v)", data, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "plugin install language yaml\n" {
				t.Fatalf("unexpected install arguments: %q", data)
			}
		})
	}
}
