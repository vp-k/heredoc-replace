package e2e

import "path/filepath"

func stateDirectory(base string) string {
	return filepath.Join(base, "Library", "Application Support", "myedit")
}
