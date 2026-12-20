package cmd

// overwriteBeforeNotice is the warning printed before the interactive prompt
// when the secret already exists.
func overwriteBeforeNotice(scope, old string) string {
	return ""
}

// overwriteAfterNotice is the warning printed after a non-interactive set
// overwrote an existing secret.
func overwriteAfterNotice(scope, old string) string {
	return ""
}
