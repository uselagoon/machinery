package client

import (
	"regexp"
	"strings"
)

const potentialSecretFields = `\b(?:token|privateKey|value|webhook)`

var (
	authHead    = regexp.MustCompile(`Authorization:\[[^\]]*\]`)
	secretValue = regexp.MustCompile(`(` + potentialSecretFields + `"?\s*:\s*)"(?:[^"\\]|\\.)+"`)
	secretVar   = regexp.MustCompile(potentialSecretFields + `:`)
)

func redact(s string) string {
	// no reliable way to determine the end of a var secret, so jsut redact the whole line if found
	if strings.HasPrefix(s, ">> variables:") && secretVar.MatchString(s) {
		return ">> variables: [REDACTED]"
	}
	s = authHead.ReplaceAllString(s, "Authorization:[REDACTED]")
	return secretValue.ReplaceAllString(s, `${1}"[REDACTED]"`)
}
