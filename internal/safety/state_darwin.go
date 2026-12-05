package safety

import (
	"os"
	"path/filepath"
)

func stateLocation() (path, variable string) {
	return filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "myedit"), "HOME"
}
