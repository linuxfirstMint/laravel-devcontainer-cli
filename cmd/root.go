package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "laravel-devcontainer",
	Short: "Laravel DevContainer project generator",
	Long: color.CyanString(`
╔═══════════════════════════════════════╗
║  Laravel DevContainer CLI             ║
║  Create Laravel projects with ease    ║
╚═══════════════════════════════════════╝
`),
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
