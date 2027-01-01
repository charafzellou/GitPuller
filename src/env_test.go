package main

import "testing"

// make keeps the quotes and the space before an inline comment from .env
func TestSetVarEnvsTrimsQuotesBeforeSpaces(t *testing.T) {
	t.Setenv("MODE", `"users" `)
	t.Setenv("PSEUDONAME", `'octocat' `)
	t.Setenv("PERSONAL_ACCESS_TOKEN", `"" `)

	mode, pseudo, token := setVarEnvs()
	if mode != "users" || pseudo != "octocat" || token != "" {
		t.Errorf("got %q %q %q", mode, pseudo, token)
	}
}
