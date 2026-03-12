package detector

import "os"

func isNodeApp(root string) bool {
	paths := []string{
		root + "/package.json",
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

