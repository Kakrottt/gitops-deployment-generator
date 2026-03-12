package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ajeet/gitops-deployment-generator/internal/generator"
)

func newDockerfileCmd() *cobra.Command {
	var appType string

	cmd := &cobra.Command{
		Use:   "dockerfile",
		Short: "Generate a Dockerfile for a specific application type",
		RunE: func(cmd *cobra.Command, args []string) error {
			if appType == "" {
				return fmt.Errorf("--type is required")
			}

			if err := os.MkdirAll(outputPath, 0o755); err != nil {
				return fmt.Errorf("create output dir: %w", err)
			}

			if err := generator.GenerateDockerfile(appType, outputPath); err != nil {
				return fmt.Errorf("generate Dockerfile: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Generated Dockerfile for %s at %s\n", appType, filepath.Join(outputPath, "Dockerfile"))
			return nil
		},
	}

	cmd.Flags().StringVar(&appType, "type", "", "Application type (node|python|java)")

	return cmd
}

