package client

import "regexp"

const potentialSecretFields = `\b(?:token|privateKey|value|webhook)`

var (
	authHead    = regexp.MustCompile(`Authorization:\[[^\]]*\]`)
	secretValue = regexp.MustCompile(`(` + potentialSecretFields + `"?\s*:\s*)"(?:[^"\\]|\\.)+"`)
)

// disables redaction in debug output
var ShowSecrets bool

func redact(s string) string {
	if ShowSecrets {
		return s
	}
	s = authHead.ReplaceAllString(s, "Authorization:[REDACTED]")
	return secretValue.ReplaceAllString(s, `${1}"[REDACTED]"`)
}
