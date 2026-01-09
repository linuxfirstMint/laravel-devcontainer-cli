package templates

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/linuxfirstMint/laravel-devcontainer-cli/pkg/config"
)

func GenerateProject(cfg *config.ProjectConfig) error {
	// Create project directory
	if err := os.MkdirAll(cfg.ProjectName, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Create .devcontainer directory
	devcontainerDir := filepath.Join(cfg.ProjectName, ".devcontainer")
	if err := os.MkdirAll(devcontainerDir, 0755); err != nil {
		return fmt.Errorf("failed to create .devcontainer directory: %w", err)
	}

	// Create .vscode directory
	vscodeDir := filepath.Join(cfg.ProjectName, ".vscode")
	if err := os.MkdirAll(vscodeDir, 0755); err != nil {
		return fmt.Errorf("failed to create .vscode directory: %w", err)
	}

	// Generate files
	if err := generateEnvFile(cfg, devcontainerDir); err != nil {
		return err
	}

	if err := generateDockerfile(cfg, devcontainerDir); err != nil {
		return err
	}

	if err := generateDockerCompose(cfg, devcontainerDir); err != nil {
		return err
	}

	if err := generateDevcontainerJSON(cfg, devcontainerDir); err != nil {
		return err
	}

	if err := generateSetupScript(cfg, devcontainerDir); err != nil {
		return err
	}

	if err := generateLaunchJSON(cfg, vscodeDir); err != nil {
		return err
	}

	if err := generateTasksJSON(cfg, vscodeDir); err != nil {
		return err
	}

	if err := generateREADME(cfg, cfg.ProjectName); err != nil {
		return err
	}

	if cfg.InstallEditorConfig {
		if err := generateEditorConfig(cfg, cfg.ProjectName); err != nil {
			return err
		}
	}

	return nil
}

func generateEnvFile(cfg *config.ProjectConfig, dir string) error {
	// SQLite doesn't need DB configuration
	if cfg.DBType == "sqlite" {
		content := fmt.Sprintf(`# PHP Version (8.1, 8.2, 8.3, 8.4)
PHP_VERSION=%s

# Node.js Version (18, 20, 22)
NODE_VERSION=%s

# Database Configuration
DB_TYPE=sqlite
`, cfg.PHPVersion, cfg.NodeVersion)
		return os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0644)
	}

	dbInternalPort := "3306"
	dbPort := "3307"

	if cfg.DBType == "postgres" {
		dbInternalPort = "5432"
		dbPort = "5433"
	}

	content := fmt.Sprintf(`# PHP Version (8.1, 8.2, 8.3, 8.4)
PHP_VERSION=%s

# Node.js Version (18, 20, 22)
NODE_VERSION=%s

# Database Configuration
DB_TYPE=%s
DB_VERSION=%s
DB_PORT=%s
DB_INTERNAL_PORT=%s

# Database Credentials
DB_DATABASE=laravel
DB_USER=laravel
DB_PASSWORD=laravel
DB_ROOT_PASSWORD=root
`, cfg.PHPVersion, cfg.NodeVersion, cfg.DBType, cfg.DBVersion, dbPort, dbInternalPort)

	return os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0644)
}

func generateDockerfile(cfg *config.ProjectConfig, dir string) error {
	tmpl := `ARG PHP_VERSION={{.PHPVersion}}
FROM php:${PHP_VERSION}-fpm

# Install system dependencies
RUN apt-get update && apt-get install -y \
    git \
    curl \
    libpng-dev \
    libonig-dev \
    libxml2-dev \
    libpq-dev \
    zip \
    unzip \
    libzip-dev \
    default-mysql-client \
    postgresql-client \
    zsh \
    && docker-php-ext-install pdo_mysql pdo_pgsql mbstring exif pcntl bcmath gd zip \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

# Install Xdebug
RUN pecl install xdebug \
    && docker-php-ext-enable xdebug

# Configure Xdebug
RUN echo "xdebug.mode=develop,debug,coverage" >> /usr/local/etc/php/conf.d/docker-php-ext-xdebug.ini \
    && echo "xdebug.start_with_request=yes" >> /usr/local/etc/php/conf.d/docker-php-ext-xdebug.ini \
    && echo "xdebug.client_host=host.docker.internal" >> /usr/local/etc/php/conf.d/docker-php-ext-xdebug.ini \
    && echo "xdebug.client_port=9003" >> /usr/local/etc/php/conf.d/docker-php-ext-xdebug.ini \
    && echo "xdebug.log=/tmp/xdebug.log" >> /usr/local/etc/php/conf.d/docker-php-ext-xdebug.ini \
    && echo "xdebug.idekey=VSCODE" >> /usr/local/etc/php/conf.d/docker-php-ext-xdebug.ini

# Configure PHP
RUN echo "memory_limit=512M" >> /usr/local/etc/php/conf.d/custom.ini

# Install Composer
COPY --from=composer:latest /usr/bin/composer /usr/bin/composer

# Install Node.js and npm
ARG NODE_VERSION={{.NodeVersion}}
RUN curl -fsSL https://deb.nodesource.com/setup_${NODE_VERSION}.x | bash - \
    && apt-get install -y nodejs

# Set working directory
WORKDIR /workspace

# Create a non-root user
ARG USERNAME=vscode
ARG USER_UID=1000
ARG USER_GID=$USER_UID

RUN groupadd --gid $USER_GID $USERNAME \
    && useradd --uid $USER_UID --gid $USER_GID -m $USERNAME -s /bin/zsh \
    && apt-get install -y sudo \
    && echo $USERNAME ALL=\(root\) NOPASSWD:ALL > /etc/sudoers.d/$USERNAME \
    && chmod 0440 /etc/sudoers.d/$USERNAME

# Install Oh My Zsh for vscode user
USER $USERNAME
RUN sh -c "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)" "" --unattended

USER $USERNAME
`

	t, err := template.New("dockerfile").Parse(tmpl)
	if err != nil {
		return err
	}

	f, err := os.Create(filepath.Join(dir, "Dockerfile"))
	if err != nil {
		return err
	}
	defer f.Close()

	return t.Execute(f, cfg)
}

func generateDockerCompose(cfg *config.ProjectConfig, dir string) error {
	// SQLite doesn't need a DB container
	if cfg.DBType == "sqlite" {
		content := `services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
      args:
        PHP_VERSION: ${PHP_VERSION:-8.2}
        NODE_VERSION: ${NODE_VERSION:-20}
    volumes:
      - ..:/workspace:cached
    command: sleep infinity
    networks:
      - laravel

networks:
  laravel:
    driver: bridge
`
		return os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte(content), 0644)
	}

	content := `services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
      args:
        PHP_VERSION: ${PHP_VERSION:-8.2}
        NODE_VERSION: ${NODE_VERSION:-20}
    volumes:
      - ..:/workspace:cached
    command: sleep infinity
    networks:
      - laravel
    depends_on:
      - db

  db:
    image: ${DB_TYPE:-mariadb}:${DB_VERSION:-10.11}
    restart: unless-stopped
    environment:
      # MySQL/MariaDB
      MYSQL_ROOT_PASSWORD: ${DB_ROOT_PASSWORD:-root}
      MYSQL_DATABASE: ${DB_DATABASE:-laravel}
      MYSQL_USER: ${DB_USER:-laravel}
      MYSQL_PASSWORD: ${DB_PASSWORD:-laravel}
      # PostgreSQL
      POSTGRES_PASSWORD: ${DB_ROOT_PASSWORD:-root}
      POSTGRES_DB: ${DB_DATABASE:-laravel}
      POSTGRES_USER: ${DB_USER:-laravel}
    volumes:
      - db-data:/var/lib/mysql
      - db-data:/var/lib/postgresql/data
    networks:
      - laravel
    ports:
      - "${DB_PORT:-3307}:${DB_INTERNAL_PORT:-3306}"

networks:
  laravel:
    driver: bridge

volumes:
  db-data:
`

	return os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte(content), 0644)
}

func generateDevcontainerJSON(cfg *config.ProjectConfig, dir string) error {
	content := `{
  "name": "Laravel Development",
  "dockerComposeFile": "docker-compose.yml",
  "service": "app",
  "workspaceFolder": "/workspace",

  "customizations": {
    "vscode": {
      "extensions": [
        "bmewburn.vscode-intelephense-client",
        "xdebug.php-debug",
        "MehediDracula.php-namespace-resolver",
        "onecentlin.laravel-blade",
        "onecentlin.laravel5-snippets",
        "amiralizadeh9480.laravel-extra-intellisense",
        "ryannaddy.laravel-artisan",
        "shufo.vscode-blade-formatter",
        "esbenp.prettier-vscode",
        "EditorConfig.EditorConfig",
        "Anthropic.claude-code"
      ],
      "settings": {
        "php.suggest.basic": false,
        "editor.formatOnSave": true,
        "editor.defaultFormatter": "esbenp.prettier-vscode",
        "[blade]": {
          "editor.defaultFormatter": "shufo.vscode-blade-formatter"
        },
        "[php]": {
          "editor.defaultFormatter": "bmewburn.vscode-intelephense-client"
        }
      }
    }
  },

  "forwardPorts": [8000, 3306, 9003],

  "postCreateCommand": "bash .devcontainer/setup.sh",

  "remoteUser": "vscode"
}
`

	return os.WriteFile(filepath.Join(dir, "devcontainer.json"), []byte(content), 0644)
}

// Continue in next file...
