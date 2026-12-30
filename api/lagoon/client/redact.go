package client

import "regexp"

const potentialSecretFields = `\b(?:token|privateKey|value|webhook)`

var (
	authHead    = regexp.MustCompile(`Authorization:\[[^\]]*\]`)
	secretValue = regexp.MustCompile(`(` + potentialSecretFields + `"?\s*:\s*)"(?:[^"\\]|\\.)+"`)
)

func redact(s string) string {
	s = authHead.ReplaceAllString(s, "Authorization:[REDACTED]")
	return secretValue.ReplaceAllString(s, `${1}"[REDACTED]"`)
}
