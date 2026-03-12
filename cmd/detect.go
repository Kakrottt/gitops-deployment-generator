package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ajeet/gitops-deployment-generator/internal/detector"
	gitinternal "github.com/ajeet/gitops-deployment-generator/internal/git"
)

func newDetectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "detect",
		Short: "Detect the application type for a GitHub repository",
		RunE: func(cmd *cobra.Command, args []string) error {
			if repoURL == "" {
				return fmt.Errorf("--repo is required")
			}

			ctx := cmd.Context()

			meta, err := gitinternal.FetchRepoMetadata(ctx, repoURL)
			if err != nil {
				return fmt.Errorf("fetch repo metadata: %w", err)
			}

			tmpDir, err := os.MkdirTemp("", "gitops-gen-detect-*")
			if err != nil {
				return fmt.Errorf("create temp dir: %w", err)
			}
			defer os.RemoveAll(tmpDir)

			if err := gitinternal.CloneRepo(ctx, meta.CloneURL, tmpDir); err != nil {
				return fmt.Errorf("clone repo: %w", err)
			}

			appType, err := detector.DetectApplicationType(tmpDir)
			if err != nil {
				return fmt.Errorf("detect application type: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), appType)
			return nil
		},
	}

	return cmd
}

