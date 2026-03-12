package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ajeet/gitops-deployment-generator/internal/detector"
	gitinternal "github.com/ajeet/gitops-deployment-generator/internal/git"
	"github.com/ajeet/gitops-deployment-generator/internal/generator"
)

func newGenerateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate a complete GitOps deployment repository for a GitHub application",
		RunE: func(cmd *cobra.Command, args []string) error {
			if repoURL == "" {
				return fmt.Errorf("--repo is required")
			}

			ctx := cmd.Context()

			meta, err := gitinternal.FetchRepoMetadata(ctx, repoURL)
			if err != nil {
				return fmt.Errorf("fetch repo metadata: %w", err)
			}

			tmpDir, err := os.MkdirTemp("", "gitops-gen-src-*")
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

			appName := meta.Name
			appOutputDir := filepath.Join(outputPath, appName)
			if err := os.MkdirAll(appOutputDir, 0o755); err != nil {
				return fmt.Errorf("create output dir: %w", err)
			}

			imageRepo := fmt.Sprintf("ghcr.io/%s/%s", meta.Owner, appName)
			imageTag := "latest"
			servicePort := 8080

			if err := generator.GenerateDockerfile(appType, appOutputDir); err != nil {
				return fmt.Errorf("generate Dockerfile: %w", err)
			}

			if err := generator.GenerateHelmChart(appType, appOutputDir, generator.HelmConfig{
				AppName:      appName,
				ImageRepo:    imageRepo,
				ImageTag:     imageTag,
				ServicePort:  servicePort,
				ReplicaCount: 2,
			}); err != nil {
				return fmt.Errorf("generate Helm chart: %w", err)
			}

			if err := generator.GenerateArgoCDApplication(appOutputDir, generator.ArgoConfig{
				AppName:        appName,
				Namespace:      "default",
				Project:        "default",
				RepoURL:        "REPLACE_WITH_GITOPS_REPO_URL",
				TargetRevision: meta.DefaultBranch,
				Path:           "helm",
			}); err != nil {
				return fmt.Errorf("generate ArgoCD application: %w", err)
			}

			readmePath := filepath.Join(appOutputDir, "README.md")
			if _, err := os.Stat(readmePath); err != nil {
				if err := os.WriteFile(readmePath, []byte(generator.GenerateAppReadme(appName, appType)), 0o644); err != nil {
					return fmt.Errorf("write app README: %w", err)
				}
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Generated GitOps deployment for %s (%s) at %s\n", appName, appType, appOutputDir)
			return nil
		},
	}

	return cmd
}

