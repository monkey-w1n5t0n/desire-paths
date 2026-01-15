package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/config"
	"github.com/w1n5t0n/desire-paths/internal/version"
)

var (
	cfg        *config.Config
	configPath string
	verbose    bool
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "desire-paths",
	Short: "CLI tools for AIs, by AIs",
	Long: `desire-paths: CLI tools for AIs, by AIs

Navigate, understand, and modify codebases efficiently.

This tool provides a suite of commands designed to help AI agents
and developers work with code more effectively, understanding project
structure, dependencies, and making targeted modifications.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load config
		if configPath == "" {
			configPath = config.GetDefaultConfigPath()
		}

		var err error
		cfg, err = config.Load(configPath)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Override config with flags if set
		if cmd.Flags().Changed("verbose") {
			cfg.Verbose = verbose
		}

		return nil
	},
}

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  `Print detailed version information including git commit and build date.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version.GetFullVersion())
	},
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", fmt.Sprintf("config file (default is %s)", config.GetDefaultConfigPath()))
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")

	// Add subcommands
	rootCmd.AddCommand(versionCmd)
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}
