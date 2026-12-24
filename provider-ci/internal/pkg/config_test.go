package pkg

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadLocalConfigDefaultsMajorProviderUpgradesEnabled(t *testing.T) {
	dir := t.TempDir()

	configPath := filepath.Join(dir, ".ci-mgmt.yaml")
	if err := os.WriteFile(configPath, []byte("provider: aws\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	config, err := LoadLocalConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if config.DisableMajorProviderUpgrades {
		t.Fatal("expected major provider upgrades to be enabled by default")
	}
}

func TestLoadLocalConfigCanDisableMajorProviderUpgrades(t *testing.T) {
	dir := t.TempDir()

	configPath := filepath.Join(dir, ".ci-mgmt.yaml")
	if err := os.WriteFile(configPath, []byte(`provider: aws
disableMajorProviderUpgrades: true
`), 0o600); err != nil {
		t.Fatal(err)
	}

	config, err := LoadLocalConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !config.DisableMajorProviderUpgrades {
		t.Fatal("expected local config to disable major provider upgrades")
	}
}

func TestLoadLocalConfigTrustedPublishingDefaults(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   bool
	}{
		{name: "bridged unset", config: "provider: aws\n", want: true},
		{name: "native unset", config: "provider: command\ntemplate: native\n", want: true},
		{
			name:   "bridged explicit false",
			config: "provider: aws\nnugetTrustedPublishing: false\npypiTrustedPublishing: false\n",
			want:   false,
		},
		{
			name:   "native explicit false",
			config: "provider: command\ntemplate: native\nnugetTrustedPublishing: false\npypiTrustedPublishing: false\n",
			want:   false,
		},
		{name: "external-bridged-provider unset", config: "provider: xyz\ntemplate: external-bridged-provider\n", want: true},
		{name: "external-native-provider unset", config: "provider: xyz\ntemplate: external-native-provider\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := filepath.Join(t.TempDir(), ".ci-mgmt.yaml")
			if err := os.WriteFile(configPath, []byte(tt.config), 0o600); err != nil {
				t.Fatal(err)
			}

			config, err := LoadLocalConfig(configPath)
			if err != nil {
				t.Fatal(err)
			}
			if config.NuGetTrustedPublishing != tt.want {
				t.Errorf("nugetTrustedPublishing = %v, want %v", config.NuGetTrustedPublishing, tt.want)
			}
			if config.PyPITrustedPublishing != tt.want {
				t.Errorf("pypiTrustedPublishing = %v, want %v", config.PyPITrustedPublishing, tt.want)
			}
		})
	}
}

func TestLoadLocalConfigAcceptsDeprecatedDisableAgenticWorkflows(t *testing.T) {
	dir := t.TempDir()

	configPath := filepath.Join(dir, ".ci-mgmt.yaml")
	if err := os.WriteFile(configPath, []byte(`provider: aws
disableAgenticWorkflows: true
`), 0o600); err != nil {
		t.Fatal(err)
	}

	config, err := LoadLocalConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !config.DisableAgenticWorkflows {
		t.Fatal("expected local config to preserve deprecated disableAgenticWorkflows value")
	}
}

func TestGeneratePackageRendersOpenInspectSettings(t *testing.T) {
	outDir := t.TempDir()

	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.Provider = "aws"
	config.ESC.Enabled = true
	config.OpenInspect.Settings = map[string]any{
		"mode": "provider",
		"setup": map[string]any{
			"timeout": 900,
		},
	}

	if err := GeneratePackage(GenerateOpts{
		RepositoryName: "pulumi/pulumi-aws",
		OutDir:         outDir,
		TemplateName:   "native",
		Config:         config,
		SkipMigrations: true,
	}); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(outDir, ".openinspect", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}

	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}

	pathPrepend, ok := settings["pathPrepend"].([]any)
	if !ok || len(pathPrepend) != 1 || pathPrepend[0] != "~/.local/share/mise/shims" {
		t.Fatalf("expected default pathPrepend, got %#v", settings["pathPrepend"])
	}
	if settings["mode"] != "provider" {
		t.Fatalf("expected custom setting to be rendered, got %#v", settings["mode"])
	}
	setup, ok := settings["setup"].(map[string]any)
	if !ok || setup["timeout"] != float64(900) {
		t.Fatalf("expected nested custom setting to be rendered, got %#v", settings["setup"])
	}
}

func TestGeneratePackageDeletesLegacyClaudeFiles(t *testing.T) {
	outDir := t.TempDir()

	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.Provider = "aws"
	config.ESC.Enabled = true

	legacyFiles := []string{
		".claude/CLAUDE.md",
		".claude/skills/provider-code-review/SKILL.md",
		".claude/skills/pulumi-upgrade-provider/SKILL.md",
		".claude/skills/pulumi-upgrade-provider/references/upgrade-provider-errors.md",
		".claude/skills/upstream-patches/SKILL.md",
	}
	for _, path := range legacyFiles {
		fullPath := filepath.Join(outDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("legacy generated file\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	unmanagedFile := ".claude/skills/provider-owned/SKILL.md"
	fullUnmanagedPath := filepath.Join(outDir, unmanagedFile)
	if err := os.MkdirAll(filepath.Dir(fullUnmanagedPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullUnmanagedPath, []byte("provider-owned file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := GeneratePackage(GenerateOpts{
		RepositoryName: "pulumi/pulumi-aws",
		OutDir:         outDir,
		TemplateName:   "bridged-provider",
		Config:         config,
		SkipMigrations: true,
	}); err != nil {
		t.Fatal(err)
	}

	for _, path := range legacyFiles {
		if _, err := os.Stat(filepath.Join(outDir, path)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be absent, got err %v", path, err)
		}
	}
	if _, err := os.Stat(fullUnmanagedPath); err != nil {
		t.Fatalf("expected %s to be preserved, got err %v", unmanagedFile, err)
	}
}

func TestGeneratePackageDeletesLegacyAgenticWorkflowFiles(t *testing.T) {
	outDir := t.TempDir()

	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.Provider = "aws"
	config.ESC.Enabled = true

	for _, path := range getConfigDeletedFiles(config) {
		fullPath := filepath.Join(outDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("legacy generated file\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	unmanagedFiles := []string{
		".github/aw/provider-lock.json",
		".github/snippets/provider-snippet.md",
		".github/workflows/shared/provider-shared.md",
	}
	for _, path := range unmanagedFiles {
		fullPath := filepath.Join(outDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("provider-owned file\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := GeneratePackage(GenerateOpts{
		RepositoryName: "pulumi/pulumi-aws",
		OutDir:         outDir,
		TemplateName:   "bridged-provider",
		Config:         config,
		SkipMigrations: true,
	}); err != nil {
		t.Fatal(err)
	}

	for _, path := range getConfigDeletedFiles(config) {
		if _, err := os.Stat(filepath.Join(outDir, path)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be absent, got err %v", path, err)
		}
	}
	for _, path := range unmanagedFiles {
		if _, err := os.Stat(filepath.Join(outDir, path)); err != nil {
			t.Fatalf("expected %s to be preserved, got err %v", path, err)
		}
	}
}

func TestGeneratePackageDeletesLegacyProviderPrefixedAgenticWorkflows(t *testing.T) {
	outDir := t.TempDir()

	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.Provider = "aws"
	config.ESC.Enabled = true

	for _, path := range []string{
		".github/workflows/aws-pr-rereview.lock.yml",
		".github/workflows/aws-pr-rereview.md",
		".github/workflows/aws-pr-review.lock.yml",
		".github/workflows/aws-pr-review.md",
	} {
		fullPath := filepath.Join(outDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("legacy workflow\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := GeneratePackage(GenerateOpts{
		RepositoryName: "pulumi/pulumi-aws",
		OutDir:         outDir,
		TemplateName:   "bridged-provider",
		Config:         config,
		SkipMigrations: true,
	}); err != nil {
		t.Fatal(err)
	}

	for _, path := range getConfigDeletedFiles(config) {
		if _, err := os.Stat(filepath.Join(outDir, path)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be absent, got err %v", path, err)
		}
	}
}

func TestGeneratePackageUsesUpgradeProviderRunner(t *testing.T) {
	outDir := t.TempDir()

	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.Provider = "aws"
	config.ESC.Enabled = true
	config.Runner.UpgradeProvider = "ubuntu-24.04"

	if err := GeneratePackage(GenerateOpts{
		RepositoryName: "pulumi/pulumi-aws",
		OutDir:         outDir,
		TemplateName:   "bridged-provider",
		Config:         config,
		SkipMigrations: true,
	}); err != nil {
		t.Fatal(err)
	}

	workflow, err := os.ReadFile(filepath.Join(outDir, ".github/workflows/upgrade-provider.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(workflow), "    runs-on: ubuntu-24.04\n") {
		t.Fatalf("expected upgrade-provider workflow to use custom runner, got:\n%s", workflow)
	}
}

func TestGeneratePackageValidatesPublishPulumiVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		wantErr bool
	}{
		{name: "unset", version: ""},
		{name: "release", version: "3.274.1"},
		{name: "prerelease", version: "3.275.0-alpha.1"},
		{name: "latest", version: "latest", wantErr: true},
		{name: "v prefix", version: "v3.274.1", wantErr: true},
		{name: "partial", version: "3.274", wantErr: true},
		{name: "quote", version: `3.274.1"`, wantErr: true},
		{name: "newline", version: "3.274.1\nFOO = 1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := loadDefaultConfig()
			if err != nil {
				t.Fatal(err)
			}
			config.Provider = "aws"
			config.ESC.Enabled = true
			config.Publish.PulumiVersion = tt.version

			err = GeneratePackage(GenerateOpts{
				RepositoryName: "pulumi/pulumi-aws",
				OutDir:         t.TempDir(),
				TemplateName:   "bridged-provider",
				Config:         config,
				SkipMigrations: true,
			})
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error for publish.pulumiVersion %q", tt.version)
			}
			if !tt.wantErr && err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The test-providers snapshots regenerate from an empty directory, so they
// never see a provider that unsets publish.pulumiVersion after setting it.
func TestGeneratePackageDeletesStaleMisePublishConfig(t *testing.T) {
	outDir := t.TempDir()

	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.Provider = "aws"
	config.ESC.Enabled = true

	stale := filepath.Join(outDir, ".config", "mise.publish.toml")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("[tools]\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := GeneratePackage(GenerateOpts{
		RepositoryName: "pulumi/pulumi-aws",
		OutDir:         outDir,
		TemplateName:   "bridged-provider",
		Config:         config,
		SkipMigrations: true,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("expected .config/mise.publish.toml to be absent, got err %v", err)
	}
}

// Templates without the internal community PR workflows must delete a stale
// pull-request.yml even when clean-github-workflows is off.
func TestGeneratePackageDeletesStalePullRequestWorkflow(t *testing.T) {
	for _, templateName := range []string{
		"external-bridged-provider",
		"external-native-provider",
		"parameterized-go",
	} {
		t.Run(templateName, func(t *testing.T) {
			outDir := t.TempDir()

			config, err := loadDefaultConfig()
			if err != nil {
				t.Fatal(err)
			}
			config.Provider = "xyz"
			config.ESC.Enabled = true
			config.CleanGithubWorkflows = false

			stale := filepath.Join(outDir, ".github", "workflows", "pull-request.yml")
			if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(stale, []byte("on:\n  pull_request_target: {}\n"), 0o600); err != nil {
				t.Fatal(err)
			}

			if err := GeneratePackage(GenerateOpts{
				RepositoryName: "pulumi/pulumi-xyz",
				OutDir:         outDir,
				TemplateName:   templateName,
				Config:         config,
				SkipMigrations: true,
			}); err != nil {
				t.Fatal(err)
			}

			if _, err := os.Stat(stale); !os.IsNotExist(err) {
				t.Fatalf("expected .github/workflows/pull-request.yml to be absent, got err %v", err)
			}
		})
	}
}

func TestLoadDefaultConfigLoadsMiseActionVersion(t *testing.T) {
	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(config.ActionVersions.MiseAction, "jdx/mise-action@") {
		t.Fatalf("expected ActionVersions.MiseAction to be populated from action-versions.yml, got %q", config.ActionVersions.MiseAction)
	}
}

func TestLoadDefaultConfigLoadsReleaseByPrLabelActionVersion(t *testing.T) {
	config, err := loadDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(config.ActionVersions.ReleaseByPrLabel, "pulumi/engineering-system/actions/release-by-pr-label@") {
		t.Fatalf("expected ActionVersions.ReleaseByPrLabel to be populated from action-versions.yml, got %q", config.ActionVersions.ReleaseByPrLabel)
	}
}

func TestPublishPublishes(t *testing.T) {
	tests := []struct {
		sdk      string
		language string
		want     bool
	}{
		{"all", "nodejs", true},
		{"all,!java", "java", false},
		{"all,!java", "python", true},
		{"nodejs,python", "python", true},
		{"nodejs,python", "dotnet", false},
		{"!all,nodejs", "nodejs", true},
		{"!all,nodejs", "python", false},
		{"", "nodejs", false},
		{"All", "nodejs", true},
		{"NodeJS,Python", "python", true},
		{"ALL,!Java", "java", false},
		{"dotnet", "dotnet", true},
		{"dotnet", "nodejs", false},
		{"nodejs,!nodejs", "nodejs", false},
		{"all,!all", "nodejs", false},
		{"all,!all", "java", false},
	}
	for _, tt := range tests {
		t.Run(tt.sdk+"/"+tt.language, func(t *testing.T) {
			if got := (publish{SDK: tt.sdk}).Publishes(tt.language); got != tt.want {
				t.Fatalf("Publishes(%q) with sdk %q = %v, want %v", tt.language, tt.sdk, got, tt.want)
			}
		})
	}
}
