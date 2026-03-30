package catalog

import "regexp"

// Ollama/model tag allowlist: letters, digits, dot, underscore, colon, hyphen.
// Same rule should be applied before ollama pull/exec (see security plan).
var ollamaNamePattern = regexp.MustCompile(`^[a-zA-Z0-9._:-]+$`)

// ValidOllamaName reports whether s is non-empty and matches the allowlist used for catalog ollama_name
// and recommended for runtime model/tag validation.
func ValidOllamaName(s string) bool {
	return s != "" && ollamaNamePattern.MatchString(s)
}
