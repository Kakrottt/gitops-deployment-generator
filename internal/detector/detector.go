package detector

import (
	"fmt"
)

const (
	// TypeNode represents a Node.js application.
	TypeNode = "node"
	// TypePython represents a Python application.
	TypePython = "python"
	// TypeJava represents a Java application.
	TypeJava = "java"
)

// DetectApplicationType inspects the given repository root directory and
// determines the application type based on well-known files.
func DetectApplicationType(root string) (string, error) {
	switch {
	case isNodeApp(root):
		return TypeNode, nil
	case isPythonApp(root):
		return TypePython, nil
	case isJavaApp(root):
		return TypeJava, nil
	default:
		return "", fmt.Errorf("could not detect application type (supported: node, python, java)")
	}
}

