package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ajeet/gitops-deployment-generator/internal/generator"
)

func newHelmCmd() *cobra.Command {
	var appType string
	var appName string
	var imageRepo string
	var imageTag string
	var servicePort int

	cmd := &cobra.Command{
		Use:   "helm",
		Short: "Generate a Helm chart for a specific application type",
		RunE: func(cmd *cobra.Command, args []string) error {
			if appType == "" {
				return fmt.Errorf("--type is required")
			}
			if appName == "" {
				appName = "sample-app"
			}
			if imageRepo == "" {
				imageRepo = "example.com/organization/sample-app"
			}
			if imageTag == "" {
				imageTag = "latest"
			}
			if servicePort == 0 {
				servicePort = 8080
			}

			if err := os.MkdirAll(outputPath, 0o755); err != nil {
				return fmt.Errorf("create output dir: %w", err)
			}

			if err := generator.GenerateHelmChart(appType, outputPath, generator.HelmConfig{
				AppName:      appName,
				ImageRepo:    imageRepo,
				ImageTag:     imageTag,
				ServicePort:  servicePort,
				ReplicaCount: 2,
			}); err != nil {
				return fmt.Errorf("generate Helm chart: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Generated Helm chart for %s at %s\n", appType, filepath.Join(outputPath, "helm"))
			return nil
		},
	}

	cmd.Flags().StringVar(&appType, "type", "", "Application type (node|python|java)")
	cmd.Flags().StringVar(&appName, "name", "sample-app", "Application name")
	cmd.Flags().StringVar(&imageRepo, "image-repo", "", "Container image repository")
	cmd.Flags().StringVar(&imageTag, "image-tag", "latest", "Container image tag")
	cmd.Flags().IntVar(&servicePort, "service-port", 8080, "Service port")

	return cmd
}

