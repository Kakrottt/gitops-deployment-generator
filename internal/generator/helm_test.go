package generator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateHelmChart(t *testing.T) {
	dir := t.TempDir()

	cfg := HelmConfig{
		AppName:      "test-app",
		ImageRepo:    "example.com/test-app",
		ImageTag:     "latest",
		ServicePort:  8080,
		ReplicaCount: 2,
	}

	if err := GenerateHelmChart("node", dir, cfg); err != nil {
		t.Fatalf("GenerateHelmChart returned error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "helm", "Chart.yaml")); err != nil {
		t.Fatalf("expected Chart.yaml to be generated: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "helm", "values.yaml")); err != nil {
		t.Fatalf("expected values.yaml to be generated: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "helm", "templates", "deployment.yaml")); err != nil {
		t.Fatalf("expected deployment.yaml template to be generated: %v", err)
	}
}

