package detector

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectApplicationType_Node(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := DetectApplicationType(dir)
	if err != nil {
		t.Fatalf("DetectApplicationType returned error: %v", err)
	}
	if got != TypeNode {
		t.Fatalf("expected %q, got %q", TypeNode, got)
	}
}

func TestDetectApplicationType_Python(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte("flask"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := DetectApplicationType(dir)
	if err != nil {
		t.Fatalf("DetectApplicationType returned error: %v", err)
	}
	if got != TypePython {
		t.Fatalf("expected %q, got %q", TypePython, got)
	}
}

func TestDetectApplicationType_Java(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pom.xml"), []byte("<project></project>"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := DetectApplicationType(dir)
	if err != nil {
		t.Fatalf("DetectApplicationType returned error: %v", err)
	}
	if got != TypeJava {
		t.Fatalf("expected %q, got %q", TypeJava, got)
	}
}

