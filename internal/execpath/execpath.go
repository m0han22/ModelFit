// Package execpath resolves external binaries to absolute paths (preferred locations first, then PATH).
package execpath

import (
	"os"
	"os/exec"
	"runtime"
)

// Resolve returns the first path in preferred that exists as a non-directory file, otherwise exec.LookPath(name).
// preferred should be absolute paths in stable order (e.g. /usr/bin before PATH).
func Resolve(name string, preferred []string) (string, error) {
	for _, p := range preferred {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() && likelyExecutable(st) {
			return p, nil
		}
	}
	return exec.LookPath(name)
}

func likelyExecutable(st os.FileInfo) bool {
	if runtime.GOOS == "windows" {
		return true
	}
	return st.Mode()&0111 != 0
}

// NvidiaSMIPaths are checked before PATH for nvidia-smi.
var NvidiaSMIPaths = []string{
	"/usr/bin/nvidia-smi",
	"/usr/local/bin/nvidia-smi",
	"/opt/homebrew/bin/nvidia-smi",
}

// SystemProfilerPaths are checked before PATH for system_profiler (macOS).
var SystemProfilerPaths = []string{
	"/usr/sbin/system_profiler",
	"/usr/bin/system_profiler",
}

// OllamaPaths are checked before PATH for the ollama CLI.
var OllamaPaths = []string{
	"/usr/local/bin/ollama",
	"/usr/bin/ollama",
	"/opt/homebrew/bin/ollama",
}
