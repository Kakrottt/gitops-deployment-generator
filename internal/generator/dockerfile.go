package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/ajeet/gitops-deployment-generator/internal/detector"
	pkgtemplates "github.com/ajeet/gitops-deployment-generator/pkg/templates"
)

// GenerateDockerfile renders an opinionated Dockerfile for the given
// application type into the specified output directory.
func GenerateDockerfile(appType, outputDir string) error {
	var tmplPath string

	switch appType {
	case detector.TypeNode:
		tmplPath = "dockerfiles/node.Dockerfile.tmpl"
	case detector.TypePython:
		tmplPath = "dockerfiles/python.Dockerfile.tmpl"
	case detector.TypeJava:
		tmplPath = "dockerfiles/java.Dockerfile.tmpl"
	default:
		return fmt.Errorf("unsupported application type %q for Dockerfile generation", appType)
	}

	tmpl, err := template.ParseFS(pkgtemplates.FS, tmplPath)
	if err != nil {
		return fmt.Errorf("parse dockerfile template: %w", err)
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	outPath := filepath.Join(outputDir, "Dockerfile")
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create Dockerfile: %w", err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, nil); err != nil {
		return fmt.Errorf("execute Dockerfile template: %w", err)
	}

	return nil
}

