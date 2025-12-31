package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/linuxfirstMint/laravel-devcontainer-cli/pkg/config"
)

func TestGenerateProject(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.ProjectConfig{
		ProjectName:         filepath.Join(tmpDir, "test-project"),
		PHPVersion:          "8.3",
		NodeVersion:         "22",
		DBType:              "postgres",
		DBVersion:           "16",
		Frontend:            "inertia-vue",
		InstallPest:         true,
		InstallHooks:        true,
		InstallEditorConfig: true,
	}

	err := GenerateProject(cfg)
	if err != nil {
		t.Fatalf("GenerateProject failed: %v", err)
	}

	// ファイルの存在確認
	requiredFiles := []string{
		".devcontainer/Dockerfile",
		".devcontainer/docker-compose.yml",
		".devcontainer/devcontainer.json",
		".devcontainer/.env",
		".devcontainer/setup.sh",
		".vscode/launch.json",
		".vscode/tasks.json",
		"README.md",
		".editorconfig",
	}

	for _, file := range requiredFiles {
		path := filepath.Join(cfg.ProjectName, file)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Required file not generated: %s", file)
		}
	}
}

func TestGenerateProjectWithoutOptionalFiles(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.ProjectConfig{
		ProjectName:         filepath.Join(tmpDir, "test-project"),
		PHPVersion:          "8.2",
		NodeVersion:         "20",
		DBType:              "mariadb",
		DBVersion:           "10.11",
		Frontend:            "blade",
		InstallEditorConfig: false, // EditorConfigを生成しない
	}

	err := GenerateProject(cfg)
	if err != nil {
		t.Fatalf("GenerateProject failed: %v", err)
	}

	// .editorconfigが存在しないことを確認
	editorConfigPath := filepath.Join(cfg.ProjectName, ".editorconfig")
	if _, err := os.Stat(editorConfigPath); !os.IsNotExist(err) {
		t.Errorf(".editorconfig should not exist when InstallEditorConfig is false")
	}
}

func TestGenerateEnvFile(t *testing.T) {
	tests := []struct {
		name            string
		dbType          string
		expectedPort    string
		expectedIntPort string
	}{
		{
			name:            "MariaDB",
			dbType:          "mariadb",
			expectedPort:    "3307",
			expectedIntPort: "3306",
		},
		{
			name:            "PostgreSQL",
			dbType:          "postgres",
			expectedPort:    "5433",
			expectedIntPort: "5432",
		},
		{
			name:            "MySQL",
			dbType:          "mysql",
			expectedPort:    "3307",
			expectedIntPort: "3306",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			cfg := &config.ProjectConfig{
				PHPVersion:  "8.2",
				NodeVersion: "20",
				DBType:      tt.dbType,
				DBVersion:   "latest",
			}

			err := generateEnvFile(cfg, tmpDir)
			if err != nil {
				t.Fatalf("generateEnvFile failed: %v", err)
			}

			content, err := os.ReadFile(filepath.Join(tmpDir, ".env"))
			if err != nil {
				t.Fatalf("Failed to read .env: %v", err)
			}

			contentStr := string(content)

			// 必須の内容を確認
			requiredStrings := []string{
				"PHP_VERSION=" + cfg.PHPVersion,
				"NODE_VERSION=" + cfg.NodeVersion,
				"DB_TYPE=" + tt.dbType,
				"DB_PORT=" + tt.expectedPort,
				"DB_INTERNAL_PORT=" + tt.expectedIntPort,
			}

			for _, required := range requiredStrings {
				if !strings.Contains(contentStr, required) {
					t.Errorf(".env missing required string: %s", required)
				}
			}
		})
	}
}

func TestGenerateDockerfile(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.ProjectConfig{
		PHPVersion:  "8.4",
		NodeVersion: "22",
	}

	err := generateDockerfile(cfg, tmpDir)
	if err != nil {
		t.Fatalf("generateDockerfile failed: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "Dockerfile"))
	if err != nil {
		t.Fatalf("Failed to read Dockerfile: %v", err)
	}

	contentStr := string(content)

	// 必須の内容が含まれているか確認
	requiredStrings := []string{
		"ARG PHP_VERSION=8.4",
		"ARG NODE_VERSION=22",
		"libpq-dev",            // PostgreSQL対応
		"xdebug",               // Xdebug
		"ohmyzsh",              // Oh My Zsh
		"docker-php-ext-install", // PHP拡張
		"pdo_mysql",
		"pdo_pgsql",
		"apt-get clean",        // イメージサイズ削減
	}

	for _, required := range requiredStrings {
		if !strings.Contains(contentStr, required) {
			t.Errorf("Dockerfile missing required string: %s", required)
		}
	}
}

func TestGenerateREADME(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.ProjectConfig{
		ProjectName:     "my-awesome-project",
		PHPVersion:      "8.3",
		NodeVersion:     "22",
		DBType:          "postgres",
		DBVersion:       "16",
		Frontend:        "inertia-vue",
		InstallPest:     true,
		InstallTelescope: true,
	}

	err := generateREADME(cfg, tmpDir)
	if err != nil {
		t.Fatalf("generateREADME failed: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "README.md"))
	if err != nil {
		t.Fatalf("Failed to read README.md: %v", err)
	}

	contentStr := string(content)

	// 必須の内容を確認
	requiredStrings := []string{
		"my-awesome-project",
		"PHP 8.3",
		"Node.js 22",
		"postgres 16",
		"Inertia.js + Vue 3",
		"Pest",
		"Telescope",
	}

	for _, required := range requiredStrings {
		if !strings.Contains(contentStr, required) {
			t.Errorf("README.md missing required string: %s", required)
		}
	}
}

func TestGenerateSetupScript(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.ProjectConfig{
		PHPVersion:       "8.3",
		NodeVersion:      "22",
		DBType:           "postgres",
		Frontend:         "inertia-react",
		InstallPest:      true,
		InstallTelescope: false,
		InstallDebugbar:  false,
		InstallHooks:     true,
		InstallEditorConfig: true,
	}

	err := generateSetupScript(cfg, tmpDir)
	if err != nil {
		t.Fatalf("generateSetupScript failed: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "setup.sh"))
	if err != nil {
		t.Fatalf("Failed to read setup.sh: %v", err)
	}

	contentStr := string(content)

	// 開発ツールのセットアップメッセージが含まれているか
	if !strings.Contains(contentStr, "Setting up development tools") {
		t.Error("setup.sh should have development tools setup message")
	}

	// PHPStanとPintが常にインストールされるか
	if !strings.Contains(contentStr, "larastan/larastan") {
		t.Error("setup.sh should include PHPStan/Larastan installation")
	}

	if !strings.Contains(contentStr, "laravel/pint") {
		t.Error("setup.sh should include Pint installation")
	}

	// Pestインストールコードが含まれているか
	if !strings.Contains(contentStr, "pestphp/pest") {
		t.Error("setup.sh should include Pest installation")
	}

	// Captain Hookインストールコードが含まれているか
	if !strings.Contains(contentStr, "captainhook") {
		t.Error("setup.sh should include Captain Hook installation")
	}

	// TelescopeとDebugbarは含まれていないはず
	if strings.Contains(contentStr, "laravel/telescope") {
		t.Error("setup.sh should not include Telescope installation")
	}

	if strings.Contains(contentStr, "laravel-debugbar") {
		t.Error("setup.sh should not include Debugbar installation")
	}

	// スクリプトが実行可能か確認
	info, err := os.Stat(filepath.Join(tmpDir, "setup.sh"))
	if err != nil {
		t.Fatalf("Failed to stat setup.sh: %v", err)
	}

	mode := info.Mode()
	if mode&0111 == 0 {
		t.Error("setup.sh should be executable")
	}
}

func TestGetDBPort(t *testing.T) {
	tests := []struct {
		name     string
		dbType   string
		expected string
	}{
		{"PostgreSQL", "postgres", "5432"},
		{"MariaDB", "mariadb", "3306"},
		{"MySQL", "mysql", "3306"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.ProjectConfig{
				DBType: tt.dbType,
			}

			port := getDBPort(cfg)
			if port != tt.expected {
				t.Errorf("Expected port %s for %s, got %s", tt.expected, tt.dbType, port)
			}
		})
	}
}
