package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ajeet/gitops-deployment-generator/internal/detector"
)

func TestGenerateDockerfile_Node(t *testing.T) {
	dir := t.TempDir()

	if err := GenerateDockerfile(detector.TypeNode, dir); err != nil {
		t.Fatalf("GenerateDockerfile returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "Dockerfile"))
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}

	if !strings.Contains(string(data), "node:18-alpine") {
		t.Fatalf("expected Dockerfile to contain node base image")
	}
}

