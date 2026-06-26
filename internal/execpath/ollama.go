package execpath

import (
	"os"
	"path/filepath"
	"runtime"
)

// ResolveOllama returns an absolute path to the ollama binary.
func ResolveOllama() (string, error) {
	return Resolve("ollama", ollamaPreferred())
}

func ollamaPreferred() []string {
	if runtime.GOOS == "windows" {
		programFiles := os.Getenv("ProgramFiles")
		if programFiles != "" {
			return []string{filepath.Join(programFiles, "Ollama", "ollama.exe")}
		}
		return nil
	}
	return OllamaPaths
}

