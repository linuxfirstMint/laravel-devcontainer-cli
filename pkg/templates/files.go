package templates

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kou/laravel-devcontainer-cli/pkg/config"
)

func generateSetupScript(cfg *config.ProjectConfig, dir string) error {
	frontendNum := "1"
	switch cfg.Frontend {
	case "inertia-vue":
		frontendNum = "2"
	case "inertia-react":
		frontendNum = "3"
	case "livewire":
		frontendNum = "4"
	case "api":
		frontendNum = "5"
	}

	installTools := fmt.Sprintf(`
    # Install selected tools
    %s
    %s
    %s
    %s
    %s
`,
		generatePestInstall(cfg.InstallPest),
		generateTelescopeInstall(cfg.InstallTelescope),
		generateDebugbarInstall(cfg.InstallDebugbar),
		generateHooksInstall(cfg.InstallHooks),
		generateEditorConfigInstall(cfg.InstallEditorConfig))

	content := fmt.Sprintf(`#!/bin/bash

# Exit on error
set -e

echo "Checking Laravel project setup..."

# Check if Laravel is already fully set up
if [ -f "composer.json" ] && [ -d "vendor" ] && [ -f ".env" ]; then
    echo "Laravel project is already set up. Skipping installation."
    echo "Run 'php artisan serve --host=0.0.0.0' to start the development server"
    exit 0
fi

# Check if composer.json exists (Laravel already installed)
if [ ! -f "composer.json" ]; then
    # Set frontend choice (from CLI config)
    frontend_choice=%s

    echo "Creating new Laravel project..."
    # Create Laravel in a temporary directory
    TMP_DIR=$(mktemp -d)
    composer create-project laravel/laravel "$TMP_DIR"

    # Move all files from temp directory to workspace (excluding .devcontainer)
    shopt -s dotglob
    for item in "$TMP_DIR"/*; do
        if [ "$(basename "$item")" != ".devcontainer" ] && [ "$(basename "$item")" != ".vscode" ]; then
            mv "$item" ./
        fi
    done
    shopt -u dotglob
    rm -rf "$TMP_DIR"

    echo "Configuring environment..."
    # Update .env file for database
    sed -i 's/DB_CONNECTION=sqlite/DB_CONNECTION=mysql/' .env || true
    sed -i 's/# DB_HOST=127.0.0.1/DB_HOST=db/' .env || true
    sed -i 's/# DB_PORT=3306/DB_PORT=%s/' .env || true
    sed -i 's/# DB_DATABASE=laravel/DB_DATABASE=laravel/' .env || true
    sed -i 's/# DB_USERNAME=root/DB_USERNAME=laravel/' .env || true
    sed -i 's/# DB_PASSWORD=/DB_PASSWORD=laravel/' .env || true

    # Wait for database to be ready
    echo "Waiting for database connection..."
    MAX_TRIES=30
    COUNT=0
    until mysql -h db -u laravel -plaravel -e "SELECT 1" &> /dev/null || psql -h db -U laravel -d laravel -c "SELECT 1" &> /dev/null; do
        COUNT=$((COUNT + 1))
        if [ $COUNT -ge $MAX_TRIES ]; then
            echo "Error: Could not connect to database after $MAX_TRIES attempts"
            exit 1
        fi
        echo "Waiting for database to be ready... ($COUNT/$MAX_TRIES)"
        sleep 2
    done

    echo "Database is ready!"

    # Run migrations
    echo "Running migrations..."
    php artisan migrate --force

    # Install frontend stack based on choice
    echo ""
    echo "Setting up frontend stack..."
    case $frontend_choice in
        1)
            echo "✓ Blade-only setup complete (no additional packages)"
            ;;
        2)
            echo "Installing Inertia.js + Vue 3..."
            composer require inertiajs/inertia-laravel --no-interaction
            npm install @inertiajs/vue3 @vitejs/plugin-vue vue
            php artisan inertia:middleware
            echo "✓ Inertia.js + Vue 3 installed"
            ;;
        3)
            echo "Installing Inertia.js + React..."
            composer require inertiajs/inertia-laravel --no-interaction
            npm install @inertiajs/react @vitejs/plugin-react react react-dom
            php artisan inertia:middleware
            echo "✓ Inertia.js + React installed"
            ;;
        4)
            echo "Installing Livewire..."
            composer require livewire/livewire --no-interaction
            echo "✓ Livewire installed"
            ;;
        5)
            echo "✓ API-only setup (no frontend packages)"
            ;;
    esac

    # Install static analysis tools (always installed)
    echo "Installing static analysis tools..."
    composer require --dev "larastan/larastan:^2.0" --no-interaction
    composer require --dev "laravel/pint" --no-interaction

    # Create PHPStan configuration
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
%s
    echo ""
    echo "==================================="
    echo "Installation complete!"
    echo "==================================="
else
    echo "Laravel project already exists. Installing dependencies..."
    composer install
fi

echo "Laravel setup complete!"
echo "Run 'php artisan serve --host=0.0.0.0' to start the development server"
`, frontendNum, getDBPort(cfg), installTools)

	return os.WriteFile(filepath.Join(dir, "setup.sh"), []byte(content), 0755)
}

func getDBPort(cfg *config.ProjectConfig) string {
	if cfg.DBType == "postgres" {
		return "5432"
	}
	return "3306"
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

1. Open in VS Code
2. Run: Dev Containers: Reopen in Container
3. Wait for setup to complete
4. Run: php artisan serve --host=0.0.0.0
5. Open http://localhost:8000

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
