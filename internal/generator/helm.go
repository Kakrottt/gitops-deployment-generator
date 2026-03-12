package generator

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"text/template"

	pkgtemplates "github.com/ajeet/gitops-deployment-generator/pkg/templates"
)

// HelmConfig controls how the generated Helm chart is parameterised.
type HelmConfig struct {
	AppName      string
	ImageRepo    string
	ImageTag     string
	ServicePort  int
	ReplicaCount int
}

// GenerateHelmChart renders a Helm chart into outputDir/helm using embedded templates.
func GenerateHelmChart(appType, outputDir string, cfg HelmConfig) error {
	helmDir := filepath.Join(outputDir, "helm")
	templatesDir := filepath.Join(helmDir, "templates")

	if err := os.MkdirAll(templatesDir, 0o755); err != nil {
		return fmt.Errorf("create helm templates dir: %w", err)
	}

	// Render Chart.yaml
	if err := renderTemplateFile("helm/Chart.yaml.tmpl", filepath.Join(helmDir, "Chart.yaml"), cfg); err != nil {
		return err
	}

	// Render values.yaml
	if err := renderTemplateFile("helm/values.yaml.tmpl", filepath.Join(helmDir, "values.yaml"), cfg); err != nil {
		return err
	}

	// Copy raw Helm templates (deployment/service/ingress/hpa) from embedded FS.
	if err := fs.WalkDir(pkgtemplates.FS, "helm/templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel("helm/templates", path)
		if err != nil {
			return err
		}

		target := filepath.Join(templatesDir, rel)

		if err := copyFileFromEmbed(path, target); err != nil {
			return fmt.Errorf("copy helm template %s: %w", path, err)
		}

		return nil
	}); err != nil {
		return fmt.Errorf("walk helm templates: %w", err)
	}

	_ = appType // reserved for future per-stack customisations

	return nil
}

func renderTemplateFile(embedPath, outPath string, data any) error {
	tmpl, err := template.ParseFS(pkgtemplates.FS, embedPath)
	if err != nil {
		return fmt.Errorf("parse template %s: %w", embedPath, err)
	}

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create file %s: %w", outPath, err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("execute template %s: %w", embedPath, err)
	}
	return nil
}

func copyFileFromEmbed(embedPath, outPath string) error {
	data, err := pkgtemplates.FS.Open(embedPath)
	if err != nil {
		return err
	}
	defer data.Close()

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}

	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, data); err != nil {
		return err
	}
	return nil
}

