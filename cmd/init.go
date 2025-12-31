package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/linuxfirstMint/laravel-devcontainer-cli/pkg/config"
	"github.com/linuxfirstMint/laravel-devcontainer-cli/pkg/templates"
	"github.com/spf13/cobra"
)

var (
	phpVersion  string
	nodeVersion string
	dbType      string
	frontend    string
	nonInteractive bool
)

var initCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize a new Laravel DevContainer project",
	Long:  "Create a new Laravel project with DevContainer configuration",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().StringVar(&phpVersion, "php", "", "PHP version (8.1, 8.2, 8.3, 8.4)")
	initCmd.Flags().StringVar(&nodeVersion, "node", "", "Node.js version (18, 20, 22)")
	initCmd.Flags().StringVar(&dbType, "db", "", "Database type (mariadb, mysql, postgres)")
	initCmd.Flags().StringVar(&frontend, "frontend", "", "Frontend stack (blade, inertia-vue, inertia-react, livewire, api)")
	initCmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Use default values without prompts")
}

func runInit(cmd *cobra.Command, args []string) error {
	cfg := config.DefaultConfig()

	// Get project name
	if len(args) > 0 {
		cfg.ProjectName = args[0]
	} else if !nonInteractive {
		prompt := &survey.Input{
			Message: "Project name:",
			Default: "my-laravel-project",
		}
		survey.AskOne(prompt, &cfg.ProjectName, survey.WithValidator(survey.Required))
	} else {
		cfg.ProjectName = "my-laravel-project"
	}

	// Check if directory exists
	if _, err := os.Stat(cfg.ProjectName); !os.IsNotExist(err) {
		return fmt.Errorf("directory '%s' already exists", cfg.ProjectName)
	}

	// Interactive configuration
	if !nonInteractive {
		if err := askConfiguration(cfg); err != nil {
			return err
		}
	} else {
		// Use flags or defaults
		if phpVersion != "" {
			cfg.PHPVersion = phpVersion
		}
		if nodeVersion != "" {
			cfg.NodeVersion = nodeVersion
		}
		if dbType != "" {
			cfg.DBType = dbType
		}
		if frontend != "" {
			cfg.Frontend = frontend
		}
	}

	// Set DB version based on type
	if versions, ok := config.DBTypes[cfg.DBType]; ok && len(versions) > 0 {
		cfg.DBVersion = versions[0]
	}

	// Display configuration
	displayConfiguration(cfg)

	// Confirm
	if !nonInteractive {
		confirm := false
		prompt := &survey.Confirm{
			Message: "Create project with this configuration?",
			Default: true,
		}
		survey.AskOne(prompt, &confirm)
		if !confirm {
			color.Yellow("Project creation cancelled.")
			return nil
		}
	}

	// Create project
	color.Cyan("\n🚀 Creating Laravel DevContainer project...\n")

	if err := templates.GenerateProject(cfg); err != nil {
		return fmt.Errorf("failed to generate project: %w", err)
	}

	// Success message
	color.Green("\n✓ Project created successfully!\n")
	color.Cyan("\nNext steps:")
	fmt.Printf("  cd %s\n", cfg.ProjectName)
	fmt.Println("  code .")
	fmt.Println("  # Then: Dev Containers: Reopen in Container")

	return nil
}

func askConfiguration(cfg *config.ProjectConfig) error {
	// PHP Version
	phpPrompt := &survey.Select{
		Message: "Select PHP version:",
		Options: config.PHPVersions,
		Default: cfg.PHPVersion,
	}
	survey.AskOne(phpPrompt, &cfg.PHPVersion)

	// Node.js Version
	nodePrompt := &survey.Select{
		Message: "Select Node.js version:",
		Options: config.NodeVersions,
		Default: cfg.NodeVersion,
	}
	survey.AskOne(nodePrompt, &cfg.NodeVersion)

	// Database Type
	dbOptions := []string{"mariadb", "mysql", "postgres"}
	dbPrompt := &survey.Select{
		Message: "Select database type:",
		Options: dbOptions,
		Default: cfg.DBType,
	}
	survey.AskOne(dbPrompt, &cfg.DBType)

	// Frontend Stack
	frontendOptions := make([]string, 0, len(config.FrontendStacks))
	frontendLabels := make(map[string]string)
	for key, label := range config.FrontendStacks {
		frontendOptions = append(frontendOptions, key)
		frontendLabels[key] = label
	}

	frontendPrompt := &survey.Select{
		Message: "Select frontend stack:",
		Options: frontendOptions,
		Default: cfg.Frontend,
		Description: func(value string, index int) string {
			return frontendLabels[value]
		},
	}
	survey.AskOne(frontendPrompt, &cfg.Frontend)

	// Additional tools
	color.Cyan("\n📦 Additional Development Tools\n")

	toolsPrompt := &survey.MultiSelect{
		Message: "Select tools to install:",
		Options: []string{
			"Pest (Modern testing framework)",
			"Laravel Telescope (Debugging assistant)",
			"Laravel Debugbar (Debug toolbar)",
			"Captain Hook (Git hooks for code quality)",
			"EditorConfig (Code style consistency)",
		},
		Default: []int{0, 3, 4}, // Pest, Captain Hook, EditorConfig
	}

	selectedTools := []string{}
	survey.AskOne(toolsPrompt, &selectedTools)

	// Map selections to config
	cfg.InstallPest = contains(selectedTools, "Pest (Modern testing framework)")
	cfg.InstallTelescope = contains(selectedTools, "Laravel Telescope (Debugging assistant)")
	cfg.InstallDebugbar = contains(selectedTools, "Laravel Debugbar (Debug toolbar)")
	cfg.InstallHooks = contains(selectedTools, "Captain Hook (Git hooks for code quality)")
	cfg.InstallEditorConfig = contains(selectedTools, "EditorConfig (Code style consistency)")

	return nil
}

func displayConfiguration(cfg *config.ProjectConfig) {
	color.Cyan("\n📋 Project Configuration:\n")
	fmt.Printf("  Project name:  %s\n", color.GreenString(cfg.ProjectName))
	fmt.Printf("  PHP version:   %s\n", color.YellowString(cfg.PHPVersion))
	fmt.Printf("  Node version:  %s\n", color.YellowString(cfg.NodeVersion))
	fmt.Printf("  Database:      %s %s\n", color.YellowString(cfg.DBType), cfg.DBVersion)
	fmt.Printf("  Frontend:      %s\n", color.YellowString(config.FrontendStacks[cfg.Frontend]))

	tools := []string{}
	if cfg.InstallPest { tools = append(tools, "Pest") }
	if cfg.InstallTelescope { tools = append(tools, "Telescope") }
	if cfg.InstallDebugbar { tools = append(tools, "Debugbar") }
	if cfg.InstallHooks { tools = append(tools, "Captain Hook") }
	if cfg.InstallEditorConfig { tools = append(tools, "EditorConfig") }

	if len(tools) > 0 {
		fmt.Printf("  Tools:         %s\n", color.MagentaString(strings.Join(tools, ", ")))
	}
	fmt.Println()
}

func contains(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}
