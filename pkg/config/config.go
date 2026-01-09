package config

type ProjectConfig struct {
	ProjectName  string
	PHPVersion   string
	NodeVersion  string
	DBType       string
	DBVersion    string
	Frontend     string
	InstallPest  bool
	InstallTelescope bool
	InstallDebugbar bool
	InstallHooks bool
	InstallEditorConfig bool
}

var PHPVersions = []string{"8.1", "8.2", "8.3", "8.4"}
var NodeVersions = []string{"18", "20", "22"}
var DBTypes = map[string][]string{
	"mariadb":  {"10.11", "11.0", "11.1", "11.2"},
	"mysql":    {"8.0", "8.4"},
	"postgres": {"15", "16", "17"},
	"sqlite":   {""},
}
var FrontendStacks = map[string]string{
	"blade":         "Blade only (Traditional server-side)",
	"inertia-vue":   "Inertia.js + Vue 3 (SPA)",
	"inertia-react": "Inertia.js + React (SPA)",
	"livewire":      "Livewire (Reactive server-side)",
	"api":           "API only (No frontend)",
}

func DefaultConfig() *ProjectConfig {
	return &ProjectConfig{
		PHPVersion:  "8.2",
		NodeVersion: "20",
		DBType:      "mariadb",
		DBVersion:   "10.11",
		Frontend:    "blade",
		InstallPest: true,
		InstallTelescope: false,
		InstallDebugbar: false,
		InstallHooks: true,
		InstallEditorConfig: true,
	}
}
