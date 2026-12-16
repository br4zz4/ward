package cmd

import (
	"github.com/spf13/cobra"
)

// NewEnvsCmd is the deprecated alias of `secrets`. It still works but is hidden
// from help and prints a deprecation notice after running.
func NewEnvsCmd() *cobra.Command {
	var prefixed bool

	c := &cobra.Command{
		Use:               "envs [--prefixed] [scope...]",
		Short:             "Deprecated: use 'secrets'",
		Hidden:            true,
		Args:              cobra.ArbitraryArgs,
		ValidArgsFunction: completeDotPaths,
		Run: func(c *cobra.Command, args []string) {
			runSecrets(c, args, prefixed, false)
			warnDeprecated("envs", "secrets")
		},
	}

	c.Flags().BoolVar(&prefixed, "prefixed", false, "use full path env var names")
	c.Flags().Bool("show-values", false, "print full values instead of masked ones (ignored in AI mode)")
	return c
}
