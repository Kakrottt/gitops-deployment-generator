package detector

import "os"

func isJavaApp(root string) bool {
	paths := []string{
		root + "/pom.xml",
		root + "/build.gradle",
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

