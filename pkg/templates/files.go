package templates

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/linuxfirstMint/laravel-devcontainer-cli/pkg/config"
)

func generateSetupScript(cfg *config.ProjectConfig, dir string) error {
	installTools := fmt.Sprintf(`%s%s%s%s%s`,
		generatePestInstall(cfg.InstallPest),
		generateTelescopeInstall(cfg.InstallTelescope),
		generateDebugbarInstall(cfg.InstallDebugbar),
		generateHooksInstall(cfg.InstallHooks),
		generateEditorConfigInstall(cfg.InstallEditorConfig))

	content := fmt.Sprintf(`#!/bin/bash
# DevContainer setup script
# This script installs development tools only
# Laravel project should already exist

set -e

echo "==================================="
echo "Setting up development tools..."
echo "==================================="

# Check if composer.json exists
if [ ! -f "composer.json" ]; then
    echo "Error: composer.json not found!"
    echo "Please create a Laravel project first:"
    echo "  composer create-project laravel/laravel ."
    exit 1
fi

# Install dependencies if vendor doesn't exist
if [ ! -d "vendor" ]; then
    echo "Installing composer dependencies..."
    composer install --no-interaction
fi

# Install static analysis tools (always)
echo ""
echo "Installing static analysis tools..."
composer require --dev "larastan/larastan:^2.0" --no-interaction || true
composer require --dev "laravel/pint" --no-interaction || true

# Create PHPStan configuration if it doesn't exist
if [ ! -f "phpstan.neon" ]; then
    echo "Creating phpstan.neon..."
    cat > phpstan.neon << 'EOF'
includes:
    - vendor/larastan/larastan/extension.neon

parameters:
    paths:
        - app/
        - routes/
        - database/
    level: 5
    ignoreErrors:
    excludePaths:
EOF
fi

# Install selected additional tools
%s

echo ""
echo "==================================="
echo "Development tools installed!"
echo "==================================="
echo ""
echo "Available commands:"
echo "  ./vendor/bin/phpstan analyse  - Run static analysis"
echo "  ./vendor/bin/pint            - Format code"
echo "  php artisan serve --host=0.0.0.0 - Start dev server"
`, installTools)

	return os.WriteFile(filepath.Join(dir, "setup.sh"), []byte(content), 0755)
}

func getDBPort(cfg *config.ProjectConfig) string {
	if cfg.DBType == "postgres" {
		return "5432"
	}
	return "3306"
}

func getDBConnection(cfg *config.ProjectConfig) string {
	if cfg.DBType == "postgres" {
		return "pgsql"
	}
	return "mysql"
}

func generatePestInstall(install bool) string {
	if !install {
		return ""
	}
	return `    echo "Installing Pest..."
    composer require pestphp/pest --dev --with-all-dependencies --no-interaction
    composer require pestphp/pest-plugin-laravel --dev --no-interaction
    ./vendor/bin/pest --init
    echo "✓ Pest installed"`
}

func generateTelescopeInstall(install bool) string {
	if !install {
		return ""
	}
	return `    echo "Installing Telescope..."
    composer require laravel/telescope --dev --no-interaction
    php artisan telescope:install
    php artisan migrate --force
    echo "✓ Telescope installed"`
}

func generateDebugbarInstall(install bool) string {
	if !install {
		return ""
	}
	return `    echo "Installing Debugbar..."
    composer require barryvdh/laravel-debugbar --dev --no-interaction
    echo "✓ Debugbar installed"`
}

func generateHooksInstall(install bool) string {
	if !install {
		return ""
	}
	return `    echo "Installing Captain Hook..."
    composer require captainhook/captainhook --dev --no-interaction
    composer require captainhook/plugin-composer --dev --no-interaction
    cat > captainhook.json << 'HOOKEOF'
{
    "pre-commit": {
        "enabled": true,
        "actions": [
            {
                "action": "vendor/bin/pint --test",
                "label": "Code style check"
            },
            {
                "action": "vendor/bin/phpstan analyse --error-format=raw",
                "label": "Static analysis"
            }
        ]
    }
}
HOOKEOF
    ./vendor/bin/captainhook install -f
    echo "✓ Captain Hook installed"`
}

func generateEditorConfigInstall(install bool) string {
	if !install {
		return ""
	}
	return `    cat > .editorconfig << 'ECEOF'
root = true

[*]
charset = utf-8
end_of_line = lf
indent_size = 4
indent_style = space
insert_final_newline = true
trim_trailing_whitespace = true

[*.md]
trim_trailing_whitespace = false

[*.{yml,yaml}]
indent_size = 2

[*.{js,jsx,ts,tsx,vue}]
indent_size = 2

[*.blade.php]
indent_size = 4
ECEOF
    echo "✓ EditorConfig created"`
}

func generateLaunchJSON(cfg *config.ProjectConfig, dir string) error {
	content := `{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Listen for Xdebug",
      "type": "php",
      "request": "launch",
      "port": 9003,
      "pathMappings": {
        "/workspace": "${workspaceFolder}"
      }
    },
    {
      "name": "Launch Artisan Command",
      "type": "php",
      "request": "launch",
      "program": "${workspaceFolder}/artisan",
      "args": ["serve", "--host=0.0.0.0"],
      "cwd": "${workspaceFolder}",
      "port": 9003,
      "pathMappings": {
        "/workspace": "${workspaceFolder}"
      }
    }
  ]
}
`

	return os.WriteFile(filepath.Join(dir, "launch.json"), []byte(content), 0644)
}

func generateTasksJSON(cfg *config.ProjectConfig, dir string) error {
	content := `{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "PHPStan: Analyse",
      "type": "shell",
      "command": "./vendor/bin/phpstan analyse",
      "problemMatcher": [],
      "group": {
        "kind": "test",
        "isDefault": false
      }
    },
    {
      "label": "Pint: Format Code",
      "type": "shell",
      "command": "./vendor/bin/pint",
      "problemMatcher": [],
      "group": {
        "kind": "build",
        "isDefault": false
      }
    },
    {
      "label": "Artisan: Serve",
      "type": "shell",
      "command": "php artisan serve --host=0.0.0.0",
      "problemMatcher": [],
      "isBackground": true
    }
  ]
}
`

	return os.WriteFile(filepath.Join(dir, "tasks.json"), []byte(content), 0644)
}

func generateREADME(cfg *config.ProjectConfig, dir string) error {
	content := fmt.Sprintf(`# %s

Laravel project with DevContainer configuration.

## Environment

- PHP %s
- Node.js %s
- Database: %s %s
- Frontend: %s

## Getting Started

### 1. Create Laravel Project (if not exists)

If you don't have a Laravel project yet:

` + "```bash" + `
composer create-project laravel/laravel .
` + "```" + `

### 2. Open in DevContainer

1. Open in VS Code
2. Run: **Dev Containers: Reopen in Container**
3. Wait for setup to complete (development tools will be installed)

### 3. Configure Database

Update your ` + "`.env`" + ` file:

` + "```bash" + `
DB_CONNECTION=%s
DB_HOST=db
DB_PORT=%s
DB_DATABASE=laravel
DB_USERNAME=laravel
DB_PASSWORD=laravel
` + "```" + `

### 4. Run Migrations

` + "```bash" + `
php artisan migrate
` + "```" + `

### 5. Start Development Server

` + "```bash" + `
php artisan serve --host=0.0.0.0
` + "```" + `

Open http://localhost:8000

## Development Tools

- Xdebug (debugging)
- PHPStan (static analysis)
- Laravel Pint (code style)
%s

## Commands

` + "```bash" + `
# Static analysis
./vendor/bin/phpstan analyse

# Format code
./vendor/bin/pint

# Run tests
%s
` + "```" + `
`,
		cfg.ProjectName,
		cfg.PHPVersion,
		cfg.NodeVersion,
		cfg.DBType,
		cfg.DBVersion,
		config.FrontendStacks[cfg.Frontend],
		getDBConnection(cfg),
		getDBPort(cfg),
		generateToolsList(cfg),
		getTestCommand(cfg))

	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(content), 0644)
}

func generateToolsList(cfg *config.ProjectConfig) string {
	tools := ""
	if cfg.InstallPest {
		tools += "- Pest (testing)\n"
	}
	if cfg.InstallTelescope {
		tools += "- Laravel Telescope (debugging)\n"
	}
	if cfg.InstallDebugbar {
		tools += "- Laravel Debugbar (toolbar)\n"
	}
	if cfg.InstallHooks {
		tools += "- Captain Hook (git hooks)\n"
	}
	if cfg.InstallEditorConfig {
		tools += "- EditorConfig\n"
	}
	return tools
}

func getTestCommand(cfg *config.ProjectConfig) string {
	if cfg.InstallPest {
		return "./vendor/bin/pest"
	}
	return "php artisan test"
}

func generateEditorConfig(cfg *config.ProjectConfig, dir string) error {
	content := `root = true

[*]
charset = utf-8
end_of_line = lf
indent_size = 4
indent_style = space
insert_final_newline = true
trim_trailing_whitespace = true

[*.md]
trim_trailing_whitespace = false

[*.{yml,yaml}]
indent_size = 2

[*.{js,jsx,ts,tsx,vue}]
indent_size = 2

[*.blade.php]
indent_size = 4
`

	return os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte(content), 0644)
}
