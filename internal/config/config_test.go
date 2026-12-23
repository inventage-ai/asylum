package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func ptrBool(b bool) *bool              { return &b }
func ptrStrSlice(s ...string) *[]string { v := append([]string(nil), s...); return &v }

func TestMerge(t *testing.T) {
	tests := []struct {
		name  string
		base  Config
		over  Config
		check func(t *testing.T, c Config)
	}{
		{
			name: "scalar last wins",
			base: Config{Agent: "claude"},
			over: Config{Agent: "gemini"},
			check: func(t *testing.T, c Config) {
				if c.Agent != "gemini" {
					t.Errorf("agent = %q, want %q", c.Agent, "gemini")
				}
			},
		},
		{
			name: "env-from-host merged per key",
			base: Config{EnvFromHost: map[string]string{"A": "HOST_A", "B": "HOST_B"}},
			over: Config{EnvFromHost: map[string]string{"B": "HOST_B2"}},
			check: func(t *testing.T, c Config) {
				want := map[string]string{"A": "HOST_A", "B": "HOST_B2"}
				if !reflect.DeepEqual(c.EnvFromHost, want) {
					t.Errorf("EnvFromHost = %v, want %v", c.EnvFromHost, want)
				}
			},
		},
		{
			name: "scalar empty overlay keeps base",
			base: Config{Agent: "claude"},
			over: Config{},
			check: func(t *testing.T, c Config) {
				if c.Agent != "claude" {
					t.Errorf("agent = %q, want %q", c.Agent, "claude")
				}
			},
		},
		{
			name: "version-check-interval last wins",
			base: Config{VersionCheckInterval: "24h"},
			over: Config{VersionCheckInterval: "1h"},
			check: func(t *testing.T, c Config) {
				if c.VersionCheckInterval != "1h" {
					t.Errorf("interval = %q, want %q", c.VersionCheckInterval, "1h")
				}
			},
		},
		{
			name: "version-check-interval empty overlay keeps base",
			base: Config{VersionCheckInterval: "168h"},
			over: Config{},
			check: func(t *testing.T, c Config) {
				if c.VersionCheckInterval != "168h" {
					t.Errorf("interval = %q, want %q", c.VersionCheckInterval, "168h")
				}
			},
		},
		{
			name: "ports concatenated",
			base: Config{Ports: []string{"3000"}},
			over: Config{Ports: []string{"8080"}},
			check: func(t *testing.T, c Config) {
				if len(c.Ports) != 2 {
					t.Errorf("ports = %v, want 2 entries", c.Ports)
				}
			},
		},
		{
			name: "env merged per key",
			base: Config{Env: map[string]string{"A": "1"}},
			over: Config{Env: map[string]string{"A": "2", "B": "3"}},
			check: func(t *testing.T, c Config) {
				if c.Env["A"] != "2" {
					t.Errorf("env A = %q, want 2", c.Env["A"])
				}
				if c.Env["B"] != "3" {
					t.Errorf("env B = %q, want 3", c.Env["B"])
				}
			},
		},
		{
			name: "kits per-key merge preserves base",
			base: Config{Kits: map[string]*KitConfig{"java": nil, "openspec": nil}},
			over: Config{Kits: map[string]*KitConfig{"python": nil}},
			check: func(t *testing.T, c Config) {
				for _, name := range []string{"java", "openspec", "python"} {
					if !c.KitActive(name) {
						t.Errorf("%s should be active", name)
					}
				}
			},
		},
		{
			name: "kits overlay overrides single kit options",
			base: Config{Kits: map[string]*KitConfig{
				"java": {DefaultVersion: "17"},
				"node": nil,
			}},
			over: Config{Kits: map[string]*KitConfig{
				"java": {DefaultVersion: "21"},
			}},
			check: func(t *testing.T, c Config) {
				if c.KitOption("java").DefaultVersion != "21" {
					t.Errorf("java version = %q, want 21", c.KitOption("java").DefaultVersion)
				}
				if !c.KitActive("node") {
					t.Error("node should still be active")
				}
			},
		},
		{
			name: "kits nil overlay KitConfig preserves base",
			base: Config{Kits: map[string]*KitConfig{"node": {Packages: []string{"tsx"}}}},
			over: Config{Kits: map[string]*KitConfig{"node": nil}},
			check: func(t *testing.T, c Config) {
				kc := c.KitOption("node")
				if kc == nil || len(kc.Packages) != 1 || kc.Packages[0] != "tsx" {
					t.Errorf("node packages = %v, want [tsx]", kc)
				}
			},
		},
		{
			name: "agents per-key merge preserves base",
			base: Config{Agents: map[string]*AgentConfig{"claude": nil}},
			over: Config{Agents: map[string]*AgentConfig{"gemini": nil}},
			check: func(t *testing.T, c Config) {
				if !c.AgentActive("claude") {
					t.Error("claude should still be active")
				}
				if !c.AgentActive("gemini") {
					t.Error("gemini should be active")
				}
			},
		},
		{
			name: "nil kits overlay keeps base",
			base: Config{Kits: map[string]*KitConfig{"java": nil}},
			over: Config{},
			check: func(t *testing.T, c Config) {
				if !c.KitActive("java") {
					t.Error("java should still be active")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Merge(tt.base, tt.over)
			tt.check(t, result)
		})
	}
}

func TestApplyFlags(t *testing.T) {
	cfg := Config{Agent: "claude", Ports: []string{"3000"}}
	flags := CLIFlags{Agent: "codex", Ports: []string{"9090"}, Java: "17"}
	result := applyFlags(cfg, flags)

	if result.Agent != "codex" {
		t.Errorf("agent = %q, want %q", result.Agent, "codex")
	}
	if len(result.Ports) != 2 {
		t.Errorf("ports = %v, want 2 entries", result.Ports)
	}
	if result.KitOption("java").DefaultVersion != "17" {
		t.Errorf("java = %q, want %q", result.KitOption("java").DefaultVersion, "17")
	}
}

func TestApplyFlagsKits(t *testing.T) {
	k := []string{"java", "python"}
	cfg := Config{}
	flags := CLIFlags{Kits: &k}
	result := applyFlags(cfg, flags)
	if !result.KitActive("java") || !result.KitActive("python") {
		t.Errorf("kits should include java and python, got %v", result.KitNames())
	}
}

func TestApplyFlagsAgents(t *testing.T) {
	a := []string{"claude", "gemini"}
	cfg := Config{}
	flags := CLIFlags{Agents: &a}
	result := applyFlags(cfg, flags)
	if !result.AgentActive("claude") || !result.AgentActive("gemini") {
		t.Errorf("agents should include claude and gemini, got %v", result.AgentNames())
	}
}

func TestKitHelpers(t *testing.T) {
	b := true
	cfg := Config{
		Kits: map[string]*KitConfig{
			"java":  {DefaultVersion: "21"},
			"node":  {ShadowNodeModules: &b},
			"title": {TabTitle: "test"},
		},
	}

	if cfg.KitOption("java").DefaultVersion != "21" {
		t.Errorf("JavaVersion() = %q, want 21", cfg.KitOption("java").DefaultVersion)
	}
	if cfg.TabTitle() != "test" {
		t.Errorf("TabTitle() = %q, want test", cfg.TabTitle())
	}
	if cfg.ShadowNodeModulesOff() {
		t.Error("ShadowNodeModulesOff() should be false when true")
	}
	if !cfg.KitActive("java") {
		t.Error("java should be active")
	}
	if cfg.KitActive("python") {
		t.Error("python should not be active")
	}
}

func TestPortCount(t *testing.T) {
	// Default
	cfg := Config{}
	if got := cfg.PortCount(); got != 5 {
		t.Errorf("default PortCount() = %d, want 5", got)
	}

	// Explicit
	cfg = Config{Kits: map[string]*KitConfig{"ports": {Count: 10}}}
	if got := cfg.PortCount(); got != 10 {
		t.Errorf("explicit PortCount() = %d, want 10", got)
	}

	// Zero means default
	cfg = Config{Kits: map[string]*KitConfig{"ports": {Count: 0}}}
	if got := cfg.PortCount(); got != 5 {
		t.Errorf("zero PortCount() = %d, want 5", got)
	}
}

func TestAgentIsolation(t *testing.T) {
	t.Run("returns value when set", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{"claude": {Config: "shared"}}}
		if got := cfg.AgentIsolation("claude"); got != "shared" {
			t.Errorf("got %q, want shared", got)
		}
	})
	t.Run("returns empty when not set", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{"claude": {}}}
		if got := cfg.AgentIsolation("claude"); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})
	t.Run("returns empty when agent missing", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{}}
		if got := cfg.AgentIsolation("claude"); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})
	t.Run("returns empty when agents nil", func(t *testing.T) {
		cfg := Config{}
		if got := cfg.AgentIsolation("claude"); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})
}

func TestAgentCompanions(t *testing.T) {
	t.Run("returns configured list", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("codex", "gemini")},
		}}
		got := cfg.AgentCompanions("claude")
		if !reflect.DeepEqual(got, []string{"codex", "gemini"}) {
			t.Errorf("got %v, want [codex gemini]", got)
		}
	})
	t.Run("returns nil when unset", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{"claude": {}}}
		if got := cfg.AgentCompanions("claude"); got != nil {
			t.Errorf("got %v, want nil", got)
		}
	})
	t.Run("returns nil when explicitly empty", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice()},
		}}
		if got := cfg.AgentCompanions("claude"); got != nil {
			t.Errorf("got %v, want nil", got)
		}
	})
	t.Run("strips self-reference", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("claude", "codex")},
		}}
		got := cfg.AgentCompanions("claude")
		if !reflect.DeepEqual(got, []string{"codex"}) {
			t.Errorf("got %v, want [codex]", got)
		}
	})
	t.Run("dedupes duplicates", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("codex", "codex", "gemini")},
		}}
		got := cfg.AgentCompanions("claude")
		if !reflect.DeepEqual(got, []string{"codex", "gemini"}) {
			t.Errorf("got %v, want [codex gemini]", got)
		}
	})
	t.Run("returns nil when only self-references remain", func(t *testing.T) {
		cfg := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("claude")},
		}}
		if got := cfg.AgentCompanions("claude"); got != nil {
			t.Errorf("got %v, want nil", got)
		}
	})
	t.Run("returns nil when agents nil", func(t *testing.T) {
		cfg := Config{}
		if got := cfg.AgentCompanions("claude"); got != nil {
			t.Errorf("got %v, want nil", got)
		}
	})
}

func TestMergeAgentCompanions(t *testing.T) {
	t.Run("overlay replaces base when set", func(t *testing.T) {
		base := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("codex")},
		}}
		over := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("gemini")},
		}}
		got := Merge(base, over).AgentCompanions("claude")
		if !reflect.DeepEqual(got, []string{"gemini"}) {
			t.Errorf("got %v, want [gemini]", got)
		}
	})
	t.Run("overlay nil preserves base", func(t *testing.T) {
		base := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("codex")},
		}}
		over := Config{Agents: map[string]*AgentConfig{
			"claude": {Config: "shared"},
		}}
		got := Merge(base, over).AgentCompanions("claude")
		if !reflect.DeepEqual(got, []string{"codex"}) {
			t.Errorf("got %v, want [codex]", got)
		}
	})
	t.Run("overlay empty list clears base", func(t *testing.T) {
		base := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice("codex")},
		}}
		over := Config{Agents: map[string]*AgentConfig{
			"claude": {Companions: ptrStrSlice()},
		}}
		got := Merge(base, over).AgentCompanions("claude")
		if got != nil {
			t.Errorf("got %v, want nil after clear", got)
		}
	})
	t.Run("config field last-wins without affecting companions", func(t *testing.T) {
		base := Config{Agents: map[string]*AgentConfig{
			"claude": {Config: "isolated", Companions: ptrStrSlice("codex")},
		}}
		over := Config{Agents: map[string]*AgentConfig{
			"claude": {Config: "shared"},
		}}
		merged := Merge(base, over)
		if got := merged.AgentIsolation("claude"); got != "shared" {
			t.Errorf("isolation = %q, want shared", got)
		}
		if got := merged.AgentCompanions("claude"); !reflect.DeepEqual(got, []string{"codex"}) {
			t.Errorf("companions = %v, want [codex]", got)
		}
	})
	t.Run("yaml empty list clears inherited via Load", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum"), []byte("agents:\n  claude:\n    companions: [codex]\n"), 0644)
		baseFromYAML, err := LoadFile(filepath.Join(dir, ".asylum"))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, ".asylum.local"), []byte("agents:\n  claude:\n    companions: []\n"), 0644)
		overFromYAML, err := LoadFile(filepath.Join(dir, ".asylum.local"))
		if err != nil {
			t.Fatal(err)
		}
		merged := Merge(baseFromYAML, overFromYAML)
		if got := merged.AgentCompanions("claude"); got != nil {
			t.Errorf("expected empty-list overlay to clear inherited list, got %v", got)
		}
	})
}

func TestSetAgentIsolation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte("version: \"0.2\"\nagent: claude\nagents:\n  claude:\n"), 0644)

	if err := SetAgentIsolation(path, "claude", "shared"); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentIsolation("claude") != "shared" {
		t.Errorf("isolation = %q, want shared", cfg.AgentIsolation("claude"))
	}
}

func TestSetAgentIsolation_CreatesAgent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte("version: \"0.2\"\nagent: claude\n"), 0644)

	if err := SetAgentIsolation(path, "claude", "project"); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentIsolation("claude") != "project" {
		t.Errorf("isolation = %q, want project", cfg.AgentIsolation("claude"))
	}
}

func TestSetKitCredentials(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	initial := "version: \"2\"\nkits:\n  java:\n    versions:\n      - 17\n      - 21\n"
	os.WriteFile(cfgPath, []byte(initial), 0644)

	if err := SetKitCredentials(cfgPath, "java", "auto"); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(cfgPath)
	content := string(data)
	if !strings.Contains(content, "credentials: auto") {
		t.Errorf("expected 'credentials: auto' in config, got:\n%s", content)
	}
	if !strings.Contains(content, "versions:") {
		t.Errorf("existing content should be preserved, got:\n%s", content)
	}
}

func TestSetKitCredentials_NewKit(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	initial := "version: \"2\"\nkits:\n  node:\n"
	os.WriteFile(cfgPath, []byte(initial), 0644)

	if err := SetKitCredentials(cfgPath, "java", "auto"); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(cfgPath)
	content := string(data)
	if !strings.Contains(content, "java:") {
		t.Errorf("expected java kit added, got:\n%s", content)
	}
	if !strings.Contains(content, "credentials: auto") {
		t.Errorf("expected credentials: auto, got:\n%s", content)
	}
}

func TestSetKitCredentials_NoKitsSection(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	initial := "version: \"2\"\n"
	os.WriteFile(cfgPath, []byte(initial), 0644)

	if err := SetKitCredentials(cfgPath, "java", "auto"); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(cfgPath)
	content := string(data)
	if !strings.Contains(content, "kits:") {
		t.Errorf("expected kits section added, got:\n%s", content)
	}
	if !strings.Contains(content, "credentials: auto") {
		t.Errorf("expected credentials: auto, got:\n%s", content)
	}
}

func TestSetAgentIsolation_PreservesBlankLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	initial := "version: \"0.2\"\n\n# Comment\nagent: claude\n\nagents:\n  claude:\n  # gemini:\n"
	os.WriteFile(path, []byte(initial), 0644)

	if err := SetAgentIsolation(path, "claude", "isolated"); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	content := string(data)
	if !strings.Contains(content, "\n\n# Comment") {
		t.Errorf("blank line before comment should be preserved, got:\n%s", content)
	}
	if !strings.Contains(content, "  # gemini:") {
		t.Errorf("comment should remain at original indentation, got:\n%s", content)
	}
}

func TestExpandTilde(t *testing.T) {
	home := "/Users/simon"
	tests := []struct {
		path, want string
	}{
		{"~/data", "/Users/simon/data"},
		{"~", "/Users/simon"},
		{"/absolute/path", "/absolute/path"},
		{"/home/claude/.m2", "/Users/simon/.m2"},
		{"/home/claude/.cache/pip", "/Users/simon/.cache/pip"},
		{"/home/claude", "/Users/simon"},
		{"relative", "relative"},
	}
	for _, tt := range tests {
		got := ExpandTilde(tt.path, home)
		if got != tt.want {
			t.Errorf("ExpandTilde(%q, %q) = %q, want %q", tt.path, home, got, tt.want)
		}
	}
}

func TestParseVolume(t *testing.T) {
	home := "/home/user"
	tests := []struct {
		name string
		raw  string
		want Volume
	}{
		{"standard syntax", "/host/path:/container/path", Volume{Host: "/host/path", Container: "/container/path"}},
		{"standard with options", "/host/path:/container/path:ro", Volume{Host: "/host/path", Container: "/container/path", Options: "ro"}},
		{"shorthand single path", "/data", Volume{Host: "/data", Container: "/data"}},
		{"shorthand with mount option", "/data:ro", Volume{Host: "/data", Container: "/data", Options: "ro"}},
		{"tilde expansion standard", "~/data:/data:ro", Volume{Host: "/home/user/data", Container: "/data", Options: "ro"}},
		{"tilde shorthand", "~/data", Volume{Host: "/home/user/data", Container: "/home/user/data"}},
		{"tilde expansion in container", "~/data:~/data:ro", Volume{Host: "/home/user/data", Container: "/home/user/data", Options: "ro"}},
		{"tilde expansion both paths", "~/src:~/dest", Volume{Host: "/home/user/src", Container: "/home/user/dest"}},
		{"three parts with single option", "/host:/container:ro", Volume{Host: "/host", Container: "/container", Options: "ro"}},
		{"four parts with two options", "/host:/container:ro:z", Volume{Host: "/host", Container: "/container", Options: "ro:z"}},
		{"three parts with selinux label", "/host:/container:z", Volume{Host: "/host", Container: "/container", Options: "z"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseVolume(tt.raw, home)
			if err != nil {
				t.Fatalf("ParseVolume(%q) unexpected error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("ParseVolume(%q) = %+v, want %+v", tt.raw, got, tt.want)
			}
		})
	}

	// Error cases
	errTests := []struct {
		name string
		raw  string
	}{
		{"empty string", ""},
		{"invalid option in third part", "/host:/container:bogus"},
		{"invalid option in fourth part", "/host:/container:ro:bogus"},
		{"empty host in two-part", ":/container"},
		{"empty host with mount option", ":ro"},
		{"empty container in two-part", "/host:"},
		{"empty host in multi-part", ":/container:ro"},
		{"empty container in multi-part", "/host::ro"},
	}
	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseVolume(tt.raw, home)
			if err == nil {
				t.Errorf("ParseVolume(%q) expected error, got nil", tt.raw)
			}
		})
	}
}

func TestWithoutShadowed(t *testing.T) {
	tests := []struct {
		name    string
		base    []string
		overlay []string
		want    []string
	}{
		{"exact match", []string{"/data:ro", "/other"}, []string{"/data"}, []string{"/other"}},
		{"same container path, different host", []string{"/a:/data"}, []string{"/b:/data:ro"}, nil},
		{"tilde vs absolute", []string{"~/data:ro"}, []string{"/home/user/data"}, nil},
		{"trailing slash", []string{"/data:ro"}, []string{"/data/"}, nil},
		{"nested path kept", []string{"/data:ro"}, []string{"/data/sub"}, []string{"/data:ro"}},
		{"unparsable base kept", []string{"/data:/data:bogus"}, []string{"/data"}, []string{"/data:/data:bogus"}},
		{"unparsable overlay shadows nothing", []string{"/data"}, []string{":/data"}, []string{"/data"}},
		{"empty overlay", []string{"/data"}, nil, []string{"/data"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := withoutShadowed(tt.base, tt.overlay, "/home/user")
			if !slices.Equal(got, tt.want) {
				t.Errorf("withoutShadowed(%q, %q) = %q, want %q", tt.base, tt.overlay, got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	projectConfig := `agent: gemini
ports:
  - "8080"
`
	os.WriteFile(filepath.Join(dir, ".asylum"), []byte(projectConfig), 0644)

	localConfig := `agent: codex
`
	os.WriteFile(filepath.Join(dir, ".asylum.local"), []byte(localConfig), 0644)

	cfg, err := Load(dir, CLIFlags{}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Agent != "codex" {
		t.Errorf("agent = %q, want %q", cfg.Agent, "codex")
	}
	found := false
	for _, p := range cfg.Ports {
		if p == "8080" {
			found = true
		}
	}
	if !found {
		t.Errorf("ports %v missing 8080", cfg.Ports)
	}
}

func TestLoadVolumePrecedence(t *testing.T) {
	tests := []struct {
		name                string
		project             string // project dir name under home
		global, proj, local []string
		cli                 []string
		want                []string
	}{
		{name: "global mount of the project is dropped", project: "repo", global: []string{"~/repo:ro"}, want: nil},
		{name: "global mount kept for other projects", project: "other", global: []string{"~/repo:ro"}, want: []string{"~/repo:ro"}},
		{name: "project replaces global", project: "repo", global: []string{"/data:ro"}, proj: []string{"/data"}, want: []string{"/data"}},
		{name: "local replaces project", project: "repo", proj: []string{"/src:/data"}, local: []string{"/other:/data:ro"}, want: []string{"/other:/data:ro"}},
		{name: "CLI replaces config", project: "repo", global: []string{"/data"}, cli: []string{"/data:ro"}, want: []string{"/data:ro"}},
		{name: "local mount of the project is kept", project: "repo", local: []string{"~/repo:ro"}, want: []string{"~/repo:ro"}},
		{name: "CLI mount of the project is kept", project: "repo", global: []string{"~/repo"}, cli: []string{"~/repo:ro"}, want: []string{"~/repo:ro"}},
		{name: "nested path kept", project: "repo", global: []string{"/data:ro"}, proj: []string{"/data/sub"}, want: []string{"/data:ro", "/data/sub"}},
		{name: "same-layer duplicates kept", project: "repo", proj: []string{"/a:/data", "/b:/data"}, want: []string{"/a:/data", "/b:/data"}},
	}
	writeVolumes := func(t *testing.T, path string, vols []string) {
		t.Helper()
		content := "version: \"0.2\"\nvolumes:\n"
		for _, v := range vols {
			content += "  - \"" + v + "\"\n"
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			projectDir := filepath.Join(home, tt.project)
			os.MkdirAll(projectDir, 0755)
			os.MkdirAll(filepath.Join(home, ".asylum"), 0755)
			writeVolumes(t, filepath.Join(home, ".asylum", "config.yaml"), tt.global)
			writeVolumes(t, filepath.Join(projectDir, ".asylum"), tt.proj)
			writeVolumes(t, filepath.Join(projectDir, ".asylum.local"), tt.local)

			cfg, err := Load(projectDir, CLIFlags{Volumes: tt.cli}, "")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !slices.Equal(cfg.Volumes, tt.want) {
				t.Errorf("volumes = %q, want %q", cfg.Volumes, tt.want)
			}
		})
	}
}

func TestToolVersionsJava(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	t.Run("provides java version", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".tool-versions"), []byte("java 21.0.2\n"), 0644)
		cfg, err := Load(dir, CLIFlags{}, "")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.KitOption("java").DefaultVersion != "21.0.2" {
			t.Errorf("java = %q, want %q", cfg.KitOption("java").DefaultVersion, "21.0.2")
		}
	})

	t.Run("CLI flag overrides", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".tool-versions"), []byte("java 21.0.2\n"), 0644)
		cfg, err := Load(dir, CLIFlags{Java: "25"}, "")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.KitOption("java").DefaultVersion != "25" {
			t.Errorf("java = %q, want %q", cfg.KitOption("java").DefaultVersion, "25")
		}
	})

	t.Run("project config overrides tool-versions", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".tool-versions"), []byte("java 21.0.2\n"), 0644)
		os.WriteFile(filepath.Join(dir, ".asylum"), []byte("kits:\n  java:\n    default-version: \"17\"\n"), 0644)
		cfg, err := Load(dir, CLIFlags{}, "")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.KitOption("java").DefaultVersion != "17" {
			t.Errorf("java = %q, want %q (project config should override .tool-versions)", cfg.KitOption("java").DefaultVersion, "17")
		}
	})

	t.Run("tool-versions overrides global config", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".tool-versions"), []byte("java 21.0.2\n"), 0644)
		// Set global config with java 11
		os.MkdirAll(filepath.Join(homeDir, ".asylum"), 0755)
		os.WriteFile(filepath.Join(homeDir, ".asylum", "config.yaml"), []byte("version: \"0.2\"\nkits:\n  java:\n    default-version: \"11\"\n"), 0644)
		defer os.Remove(filepath.Join(homeDir, ".asylum", "config.yaml"))
		cfg, err := Load(dir, CLIFlags{}, "")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.KitOption("java").DefaultVersion != "21.0.2" {
			t.Errorf("java = %q, want %q (.tool-versions should override global config)", cfg.KitOption("java").DefaultVersion, "21.0.2")
		}
	})
}

func TestMergeKitConfig(t *testing.T) {
	boolPtr := func(v bool) *bool { return &v }

	tests := []struct {
		name  string
		base  *KitConfig
		over  *KitConfig
		check func(t *testing.T, kc *KitConfig)
	}{
		{
			name: "nil base returns overlay",
			base: nil,
			over: &KitConfig{DefaultVersion: "21"},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.DefaultVersion != "21" {
					t.Errorf("version = %q, want 21", kc.DefaultVersion)
				}
			},
		},
		{
			name: "nil overlay returns base",
			base: &KitConfig{DefaultVersion: "17"},
			over: nil,
			check: func(t *testing.T, kc *KitConfig) {
				if kc.DefaultVersion != "17" {
					t.Errorf("version = %q, want 17", kc.DefaultVersion)
				}
			},
		},
		{
			name: "both nil returns nil",
			base: nil,
			over: nil,
			check: func(t *testing.T, kc *KitConfig) {
				if kc != nil {
					t.Error("expected nil")
				}
			},
		},
		{
			name: "scalar override",
			base: &KitConfig{DefaultVersion: "17", TabTitle: "base"},
			over: &KitConfig{DefaultVersion: "21"},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.DefaultVersion != "21" {
					t.Errorf("version = %q, want 21", kc.DefaultVersion)
				}
				if kc.TabTitle != "base" {
					t.Errorf("tab title = %q, want base", kc.TabTitle)
				}
			},
		},
		{
			name: "disabled flag override",
			base: &KitConfig{},
			over: &KitConfig{Disabled: boolPtr(true)},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.Disabled == nil || !*kc.Disabled {
					t.Error("disabled should be true")
				}
			},
		},
		{
			name: "disabled false overrides disabled true",
			base: &KitConfig{Disabled: boolPtr(true)},
			over: &KitConfig{Disabled: boolPtr(false)},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.Disabled == nil || *kc.Disabled {
					t.Error("disabled should be false (project override)")
				}
			},
		},
		{
			name: "packages concat",
			base: &KitConfig{Packages: []string{"tsx"}},
			over: &KitConfig{Packages: []string{"vitest"}},
			check: func(t *testing.T, kc *KitConfig) {
				if len(kc.Packages) != 2 || kc.Packages[0] != "tsx" || kc.Packages[1] != "vitest" {
					t.Errorf("packages = %v, want [tsx vitest]", kc.Packages)
				}
			},
		},
		{
			name: "build concat",
			base: &KitConfig{Build: []string{"apt-get install foo"}},
			over: &KitConfig{Build: []string{"curl bar"}},
			check: func(t *testing.T, kc *KitConfig) {
				if len(kc.Build) != 2 || kc.Build[0] != "apt-get install foo" || kc.Build[1] != "curl bar" {
					t.Errorf("build = %v, want [apt-get install foo, curl bar]", kc.Build)
				}
			},
		},
		{
			name: "schemes concat",
			base: &KitConfig{Schemes: []string{"dropshare5"}},
			over: &KitConfig{Schemes: []string{"vscode"}},
			check: func(t *testing.T, kc *KitConfig) {
				if len(kc.Schemes) != 2 || kc.Schemes[0] != "dropshare5" || kc.Schemes[1] != "vscode" {
					t.Errorf("schemes = %v, want [dropshare5 vscode]", kc.Schemes)
				}
			},
		},
		{
			name: "versions replace",
			base: &KitConfig{Versions: []string{"17", "21"}},
			over: &KitConfig{Versions: []string{"25"}},
			check: func(t *testing.T, kc *KitConfig) {
				if len(kc.Versions) != 1 || kc.Versions[0] != "25" {
					t.Errorf("versions = %v, want [25]", kc.Versions)
				}
			},
		},
		{
			name: "nil overlay versions preserves base",
			base: &KitConfig{Versions: []string{"17", "21"}},
			over: &KitConfig{},
			check: func(t *testing.T, kc *KitConfig) {
				if len(kc.Versions) != 2 {
					t.Errorf("versions = %v, want [17 21]", kc.Versions)
				}
			},
		},
		{
			name: "count nonzero replaces",
			base: &KitConfig{Count: 5},
			over: &KitConfig{Count: 10},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.Count != 10 {
					t.Errorf("count = %d, want 10", kc.Count)
				}
			},
		},
		{
			name: "count zero preserves base",
			base: &KitConfig{Count: 5},
			over: &KitConfig{},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.Count != 5 {
					t.Errorf("count = %d, want 5", kc.Count)
				}
			},
		},
		{
			name: "credentials overlay replaces base",
			base: &KitConfig{Credentials: &Credentials{Auto: true}},
			over: &KitConfig{Credentials: &Credentials{Explicit: []string{"nexus"}}},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.Credentials == nil || kc.Credentials.Auto || len(kc.Credentials.Explicit) != 1 || kc.Credentials.Explicit[0] != "nexus" {
					t.Errorf("credentials = %+v, want explicit [nexus]", kc.Credentials)
				}
			},
		},
		{
			name: "absent credentials in overlay preserves base",
			base: &KitConfig{Credentials: &Credentials{Auto: true}},
			over: &KitConfig{},
			check: func(t *testing.T, kc *KitConfig) {
				if kc.Credentials == nil || !kc.Credentials.Auto {
					t.Errorf("credentials = %+v, want auto", kc.Credentials)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mergeKitConfig(tt.base, tt.over)
			tt.check(t, result)
		})
	}
}

func TestLoadSkipsDirectoryAsConfig(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	os.MkdirAll(filepath.Join(homeDir, ".asylum"), 0755)

	cfg, err := Load(homeDir, CLIFlags{}, "")
	if err != nil {
		t.Fatalf("Load should skip directories, got error: %v", err)
	}
	if cfg.Agent != "" {
		t.Errorf("agent = %q, want empty", cfg.Agent)
	}
}

func TestKitPackagesFromProjectConfig(t *testing.T) {
	// Regression test: kit packages from project config must survive merge
	// and be accessible via KitPackages (issue #16).
	global := Config{
		Kits: map[string]*KitConfig{
			"node": {ShadowNodeModules: ptrBool(true)},
		},
	}
	project := Config{
		Kits: map[string]*KitConfig{
			"node": {Packages: []string{"typescript-language-server"}},
		},
	}
	merged := Merge(global, project)

	pkgs := merged.KitPackages("node")
	if len(pkgs) != 1 || pkgs[0] != "typescript-language-server" {
		t.Errorf("KitPackages(node) = %v, want [typescript-language-server]", pkgs)
	}

	// Also verify shadow-node-modules survived the merge
	kc := merged.KitOption("node")
	if kc == nil || kc.ShadowNodeModules == nil || !*kc.ShadowNodeModules {
		t.Error("shadow-node-modules should be preserved from global config")
	}
}

func TestKitPackagesFromProjectConfig_NilBase(t *testing.T) {
	// When global config has node: ~ (nil KitConfig), project packages must still work
	global := Config{
		Kits: map[string]*KitConfig{
			"node": nil,
		},
	}
	project := Config{
		Kits: map[string]*KitConfig{
			"node": {Packages: []string{"turbo"}},
		},
	}
	merged := Merge(global, project)

	pkgs := merged.KitPackages("node")
	if len(pkgs) != 1 || pkgs[0] != "turbo" {
		t.Errorf("KitPackages(node) = %v, want [turbo]", pkgs)
	}
}

func TestConfigHash(t *testing.T) {
	t.Run("deterministic", func(t *testing.T) {
		cfg := Config{
			Volumes: []string{"/b", "/a"},
			Env:     map[string]string{"Z": "1", "A": "2"},
			Ports:   []string{"8080", "3000"},
		}
		h1 := ConfigHash(cfg)
		h2 := ConfigHash(cfg)
		if h1 != h2 {
			t.Errorf("same config produced different hashes: %s vs %s", h1, h2)
		}
	})

	t.Run("different configs differ", func(t *testing.T) {
		a := Config{Volumes: []string{"/a"}}
		b := Config{Volumes: []string{"/b"}}
		if ConfigHash(a) == ConfigHash(b) {
			t.Error("different volumes should produce different hashes")
		}

		c := Config{Env: map[string]string{"K": "v1"}}
		d := Config{Env: map[string]string{"K": "v2"}}
		if ConfigHash(c) == ConfigHash(d) {
			t.Error("different env should produce different hashes")
		}

		e := Config{Ports: []string{"3000"}}
		f := Config{Ports: []string{"8080"}}
		if ConfigHash(e) == ConfigHash(f) {
			t.Error("different ports should produce different hashes")
		}
	})

	t.Run("empty config stable", func(t *testing.T) {
		h := ConfigHash(Config{})
		if h == "" {
			t.Error("empty config should produce a non-empty hash")
		}
		if h != ConfigHash(Config{}) {
			t.Error("empty config hash should be stable")
		}
	})

	t.Run("order independent", func(t *testing.T) {
		a := Config{
			Volumes: []string{"/z", "/a", "/m"},
			Ports:   []string{"9000", "3000", "5000"},
		}
		b := Config{
			Volumes: []string{"/a", "/m", "/z"},
			Ports:   []string{"3000", "5000", "9000"},
		}
		if ConfigHash(a) != ConfigHash(b) {
			t.Error("same values in different order should produce same hash")
		}
	})

	t.Run("credential change detected", func(t *testing.T) {
		auto := Config{Kits: map[string]*KitConfig{
			"java": {Credentials: &Credentials{Auto: true}},
		}}
		explicit := Config{Kits: map[string]*KitConfig{
			"java": {Credentials: &Credentials{Explicit: []string{"nexus"}}},
		}}
		if ConfigHash(auto) == ConfigHash(explicit) {
			t.Error("different credential configs should produce different hashes")
		}
	})

	t.Run("nil kit config differs from absent kit", func(t *testing.T) {
		withKit := Config{Kits: map[string]*KitConfig{
			"java": nil,
		}}
		without := Config{}
		if ConfigHash(withKit) == ConfigHash(without) {
			t.Error("declared kit (even with nil config) should differ from absent kit")
		}
	})

	t.Run("non-runtime fields excluded", func(t *testing.T) {
		base := Config{}
		varied := Config{Agent: "claude", Version: "2", ReleaseChannel: "dev", Agents: map[string]*AgentConfig{"claude": {Config: "shared"}}}
		if ConfigHash(base) != ConfigHash(varied) {
			t.Error("non-runtime fields (Agent, Version, ReleaseChannel, Agents) should not affect hash")
		}
	})

	t.Run("new kit config fields included automatically", func(t *testing.T) {
		without := Config{Kits: map[string]*KitConfig{"java": {}}}
		with := Config{Kits: map[string]*KitConfig{"java": {Isolation: "project"}}}
		if ConfigHash(without) == ConfigHash(with) {
			t.Error("any non-zero config field should affect hash without explicit code changes")
		}
	})
}

func TestResolveProjectConfigPath(t *testing.T) {
	t.Run("only canonical present", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum"), []byte("agent: claude\n"), 0644)
		got, err := resolveProjectConfigPath(dir, ".asylum", ".asylum.yaml")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != filepath.Join(dir, ".asylum") {
			t.Errorf("got %q, want canonical path", got)
		}
	})

	t.Run("only alias present", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum.yaml"), []byte("agent: claude\n"), 0644)
		got, err := resolveProjectConfigPath(dir, ".asylum", ".asylum.yaml")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != filepath.Join(dir, ".asylum.yaml") {
			t.Errorf("got %q, want alias path", got)
		}
	})

	t.Run("both present returns error", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum"), []byte("agent: claude\n"), 0644)
		os.WriteFile(filepath.Join(dir, ".asylum.yaml"), []byte("agent: gemini\n"), 0644)
		_, err := resolveProjectConfigPath(dir, ".asylum", ".asylum.yaml")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), ".asylum") || !strings.Contains(err.Error(), ".asylum.yaml") {
			t.Errorf("error should name both files, got: %v", err)
		}
	})

	t.Run("neither present returns empty", func(t *testing.T) {
		dir := t.TempDir()
		got, err := resolveProjectConfigPath(dir, ".asylum", ".asylum.yaml")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Errorf("got %q, want empty string", got)
		}
	})
}

func TestLoad_YAMLAlias(t *testing.T) {
	t.Run("project layer uses .yaml alias", func(t *testing.T) {
		homeDir := t.TempDir()
		t.Setenv("HOME", homeDir)
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum.yaml"), []byte("agent: gemini\n"), 0644)

		cfg, err := Load(dir, CLIFlags{}, "")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.Agent != "gemini" {
			t.Errorf("agent = %q, want %q", cfg.Agent, "gemini")
		}
	})

	t.Run("mixed canonical project and alias local", func(t *testing.T) {
		homeDir := t.TempDir()
		t.Setenv("HOME", homeDir)
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum"), []byte("agent: gemini\nports:\n  - \"8080\"\n"), 0644)
		os.WriteFile(filepath.Join(dir, ".asylum.local.yaml"), []byte("agent: codex\n"), 0644)

		cfg, err := Load(dir, CLIFlags{}, "")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.Agent != "codex" {
			t.Errorf("agent = %q, want %q (local should win)", cfg.Agent, "codex")
		}
		found := false
		for _, p := range cfg.Ports {
			if p == "8080" {
				found = true
			}
		}
		if !found {
			t.Errorf("ports %v missing 8080 from project layer", cfg.Ports)
		}
	})

	t.Run("both canonical and alias in same layer errors", func(t *testing.T) {
		homeDir := t.TempDir()
		t.Setenv("HOME", homeDir)
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".asylum"), []byte("agent: gemini\n"), 0644)
		os.WriteFile(filepath.Join(dir, ".asylum.yaml"), []byte("agent: codex\n"), 0644)

		_, err := Load(dir, CLIFlags{}, "")
		if err == nil {
			t.Fatal("expected error from Load, got nil")
		}
		if !strings.Contains(err.Error(), ".asylum.yaml") {
			t.Errorf("error should mention conflicting filenames, got: %v", err)
		}
	})
}

func TestVersionCheckStaleness(t *testing.T) {
	day := 24 * time.Hour
	tests := []struct {
		name  string
		value string
		want  time.Duration
	}{
		{"unset defaults to 24h", "", day},
		{"valid duration honoured", "1h", time.Hour},
		{"weekly duration honoured", "168h", 168 * time.Hour},
		{"invalid falls back to default", "soon", day},
		{"zero falls back to default", "0s", day},
		{"negative falls back to default", "-5m", day},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Config{VersionCheckInterval: tt.value}).VersionCheckStaleness(); got != tt.want {
				t.Errorf("VersionCheckStaleness(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestLoadEnvFromHostLayers(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(homeDir, ".asylum"), 0755)
	os.WriteFile(filepath.Join(homeDir, ".asylum", "config.yaml"), []byte("version: \"0.2\"\nenv-from-host:\n  GH_TOKEN: GH_TOKEN_WORK\n  NPM_TOKEN: NPM_TOKEN_HOST\n"), 0644)
	os.WriteFile(filepath.Join(dir, ".asylum"), []byte("env-from-host:\n  AWS_SECRET_ACCESS_KEY: AWS_SECRET_ACCESS_KEY\n  NPM_TOKEN: OTHER\n"), 0644)
	os.WriteFile(filepath.Join(dir, ".asylum.local"), []byte("env-from-host:\n  GH_TOKEN: GH_TOKEN_PRIVATE\n"), 0644)

	cfg, err := Load(dir, CLIFlags{}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := map[string]string{"GH_TOKEN": "GH_TOKEN_PRIVATE", "NPM_TOKEN": "NPM_TOKEN_HOST"}
	if !reflect.DeepEqual(cfg.EnvFromHost, want) {
		t.Errorf("EnvFromHost = %v, want %v (project layer must be ignored)", cfg.EnvFromHost, want)
	}
}

func TestLoadEnvFromHostIgnoredInProjectAlias(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".asylum.yaml"), []byte("env-from-host:\n  SECRET: SECRET\n"), 0644)

	cfg, err := Load(dir, CLIFlags{}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EnvFromHost != nil {
		t.Errorf("EnvFromHost = %v, want nil", cfg.EnvFromHost)
	}
}

func TestLoadSeedIgnoredInProjectLayer(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(homeDir, ".asylum"), 0755)
	os.WriteFile(filepath.Join(homeDir, ".asylum", "config.yaml"), []byte("version: \"0.2\"\nagents:\n  claude:\n    seed: settings\n"), 0644)
	os.WriteFile(filepath.Join(dir, ".asylum"), []byte("agents:\n  claude:\n    config: project\n    seed: full\n  codex:\n    seed: full\n"), 0644)

	cfg, err := Load(dir, CLIFlags{}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.AgentSeed("claude"); got != "settings" {
		t.Errorf("claude seed = %q, want settings (project layer must be ignored)", got)
	}
	if got := cfg.AgentIsolation("claude"); got != "project" {
		t.Errorf("claude config = %q, other project-layer fields must still apply", got)
	}
	if got := cfg.AgentSeed("codex"); got != "full" {
		t.Errorf("codex seed = %q, want default full", got)
	}

	os.WriteFile(filepath.Join(dir, ".asylum.local"), []byte("agents:\n  claude:\n    seed: none\n"), 0644)
	cfg, err = Load(dir, CLIFlags{}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.AgentSeed("claude"); got != "none" {
		t.Errorf("claude seed = %q, want none from .asylum.local", got)
	}
}
