package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/linuxfirstMint/laravel-devcontainer-cli/pkg/config"
)

func containsString(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestContainsHelper(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		str      string
		expected bool
	}{
		{
			name:     "String exists",
			slice:    []string{"foo", "bar", "baz"},
			str:      "bar",
			expected: true,
		},
		{
			name:     "String does not exist",
			slice:    []string{"foo", "bar", "baz"},
			str:      "qux",
			expected: false,
		},
		{
			name:     "Empty slice",
			slice:    []string{},
			str:      "foo",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.slice, tt.str)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestRunInitNonInteractive(t *testing.T) {
	// 一時ディレクトリに移動
	originalDir, _ := os.Getwd()
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)
	defer os.Chdir(originalDir)

	// フラグを設定
	phpVersion = "8.3"
	nodeVersion = "22"
	dbType = "postgres"
	frontend = "inertia-vue"
	nonInteractive = true

	// コマンド実行
	err := runInit(initCmd, []string{"test-cli-project"})
	if err != nil {
		t.Fatalf("runInit failed: %v", err)
	}

	// プロジェクトディレクトリが作成されたか確認
	projectDir := filepath.Join(tmpDir, "test-cli-project")
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		t.Error("Project directory was not created")
	}

	// 主要ファイルの存在確認
	requiredFiles := []string{
		".devcontainer/Dockerfile",
		".devcontainer/.env",
		"README.md",
	}

	for _, file := range requiredFiles {
		path := filepath.Join(projectDir, file)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Required file not created: %s", file)
		}
	}

	// .envファイルの内容確認
	envPath := filepath.Join(projectDir, ".devcontainer/.env")
	content, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatalf("Failed to read .env: %v", err)
	}

	envStr := string(content)
	requiredStrings := []string{
		"PHP_VERSION=8.3",
		"NODE_VERSION=22",
		"DB_TYPE=postgres",
	}

	for _, required := range requiredStrings {
		if !containsString(envStr, required) {
			t.Errorf(".env should contain %s", required)
		}
	}

	// クリーンアップ
	phpVersion = ""
	nodeVersion = ""
	dbType = ""
	frontend = ""
	nonInteractive = false
}

func TestRunInitExistingDirectory(t *testing.T) {
	originalDir, _ := os.Getwd()
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)
	defer os.Chdir(originalDir)

	// プロジェクトディレクトリを事前に作成（既存ファイル付き）
	projectName := "existing-project"
	os.Mkdir(projectName, 0755)
	os.WriteFile(filepath.Join(projectName, "LICENSE"), []byte("MIT"), 0644)

	nonInteractive = true
	defer func() { nonInteractive = false }()

	// 既存ディレクトリに対してコマンドを実行（成功するべき）
	err := runInit(initCmd, []string{projectName})

	if err != nil {
		t.Fatalf("runInit should succeed for existing directory: %v", err)
	}

	// .devcontainerディレクトリが作成されたか確認
	devcontainerDir := filepath.Join(tmpDir, projectName, ".devcontainer")
	if _, err := os.Stat(devcontainerDir); os.IsNotExist(err) {
		t.Error(".devcontainer directory was not created")
	}

	// 既存ファイルが保持されているか確認
	licensePath := filepath.Join(tmpDir, projectName, "LICENSE")
	if _, err := os.Stat(licensePath); os.IsNotExist(err) {
		t.Error("Existing LICENSE file should be preserved")
	}
}

func TestDisplayConfiguration(t *testing.T) {
	// この関数は出力のみなので、パニックしないことを確認
	cfg := &config.ProjectConfig{
		ProjectName:         "test-project",
		PHPVersion:          "8.3",
		NodeVersion:         "22",
		DBType:              "mariadb",
		DBVersion:           "10.11",
		Frontend:            "blade",
		InstallPest:         true,
		InstallTelescope:    false,
		InstallDebugbar:     false,
		InstallHooks:        true,
		InstallEditorConfig: true,
	}

	// パニックしなければOK
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("displayConfiguration panicked: %v", r)
		}
	}()

	displayConfiguration(cfg)
}
