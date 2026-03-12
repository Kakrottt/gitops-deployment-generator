package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	repoURL    string
	outputPath string
)

// Execute runs the root command.
func Execute() {
	rootCmd := newRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gitops-gen",
		Short: "Generate GitOps-ready deployment repositories for ArgoCD",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Attach a cancellable context to the command for downstream use.
			ctx := context.Background()
			cmd.SetContext(ctx)
			return nil
		},
	}

	cmd.PersistentFlags().StringVar(&repoURL, "repo", "", "GitHub repository URL (e.g. https://github.com/user/app)")
	cmd.PersistentFlags().StringVar(&outputPath, "output", "./output", "Output directory for generated GitOps repository")

	cmd.AddCommand(
		newGenerateCmd(),
		newDetectCmd(),
		newHelmCmd(),
		newDockerfileCmd(),
	)

	return cmd
}

