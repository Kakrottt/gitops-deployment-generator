package detector

import "os"

func isPythonApp(root string) bool {
	paths := []string{
		root + "/requirements.txt",
		root + "/pyproject.toml",
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

