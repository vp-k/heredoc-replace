package safety

import (
	"os"
	"path/filepath"
)

func stateLocation() (path, variable string) {
	if state := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(state) {
		return filepath.Join(state, "myedit"), "XDG_STATE_HOME"
	}
	return filepath.Join(os.Getenv("HOME"), ".local", "state", "myedit"), "XDG_STATE_HOME or HOME"
}
