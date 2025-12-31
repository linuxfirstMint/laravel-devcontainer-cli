package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"PHP Version", cfg.PHPVersion, "8.2"},
		{"Node Version", cfg.NodeVersion, "20"},
		{"DB Type", cfg.DBType, "mariadb"},
		{"DB Version", cfg.DBVersion, "10.11"},
		{"Frontend", cfg.Frontend, "blade"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, tt.got)
			}
		})
	}
}

func TestDefaultConfigBooleans(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got      bool
		expected bool
	}{
		{"Install Pest", cfg.InstallPest, true},
		{"Install Telescope", cfg.InstallTelescope, false},
		{"Install Debugbar", cfg.InstallDebugbar, false},
		{"Install Hooks", cfg.InstallHooks, true},
		{"Install EditorConfig", cfg.InstallEditorConfig, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, tt.got)
			}
		})
	}
}

func TestDBTypes(t *testing.T) {
	tests := []struct {
		dbType         string
		shouldExist    bool
		minVersions    int
	}{
		{"mariadb", true, 1},
		{"mysql", true, 1},
		{"postgres", true, 1},
		{"invalid", false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.dbType, func(t *testing.T) {
			versions, exists := DBTypes[tt.dbType]

			if exists != tt.shouldExist {
				t.Errorf("DBTypes[%s] existence mismatch: expected %v, got %v",
					tt.dbType, tt.shouldExist, exists)
			}

			if exists && len(versions) < tt.minVersions {
				t.Errorf("DBTypes[%s] has %d versions, expected at least %d",
					tt.dbType, len(versions), tt.minVersions)
			}
		})
	}
}

func TestPHPVersions(t *testing.T) {
	expectedVersions := []string{"8.1", "8.2", "8.3", "8.4"}

	if len(PHPVersions) != len(expectedVersions) {
		t.Errorf("Expected %d PHP versions, got %d", len(expectedVersions), len(PHPVersions))
	}

	for i, version := range expectedVersions {
		if PHPVersions[i] != version {
			t.Errorf("Expected PHP version %s at index %d, got %s", version, i, PHPVersions[i])
		}
	}
}

func TestNodeVersions(t *testing.T) {
	expectedVersions := []string{"18", "20", "22"}

	if len(NodeVersions) != len(expectedVersions) {
		t.Errorf("Expected %d Node versions, got %d", len(expectedVersions), len(NodeVersions))
	}

	for i, version := range expectedVersions {
		if NodeVersions[i] != version {
			t.Errorf("Expected Node version %s at index %d, got %s", version, i, NodeVersions[i])
		}
	}
}

func TestFrontendStacks(t *testing.T) {
	expectedStacks := map[string]bool{
		"blade":         true,
		"inertia-vue":   true,
		"inertia-react": true,
		"livewire":      true,
		"api":           true,
	}

	for stack := range expectedStacks {
		if _, exists := FrontendStacks[stack]; !exists {
			t.Errorf("Frontend stack %s should exist", stack)
		}
	}

	if len(FrontendStacks) != len(expectedStacks) {
		t.Errorf("Expected %d frontend stacks, got %d", len(expectedStacks), len(FrontendStacks))
	}
}
