package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/br4zz4/ward/internal/secrets"
	"github.com/spf13/cobra"
)

func NewTreeCmd() *cobra.Command {
	var showValues bool
	c := &cobra.Command{
		Use:               "tree [scope]",
		Short:             "Show the merged tree with source file and line for each value",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeDotPaths,
		Run: func(_ *cobra.Command, args []string) {
			maskValues = !showValues
			runTree(args)
		},
	}
	c.Flags().BoolVar(&showValues, "show-values", false, "print full values instead of masked ones (ignored in AI mode)")
	return c
}

// runTree renders the merged secrets tree with per-value origins, highlighting
// conflicts and env var collisions. Shared by `tree` and the deprecated `view`.
func runTree(args []string) {
	enforceVaultStructure()
	eng, err := newEngine()
	if err != nil {
		fatal(err)
	}

	result, err := eng.MergeForView()
	if err != nil {
		fatal(err)
	}
	printEngineWarnings(eng)

	// Build conflict map: dot-path → Conflict (for full source info).
	conflicts := map[string]secrets.Conflict{}
	if result.ConflictErr != nil {
		for _, c := range result.ConflictErr.Conflicts {
			conflicts[c.Key] = c
		}
	}

	// Detect env var collisions to highlight affected leafs.
	var envCollisions map[string]bool // dot-path → true
	if len(args) == 0 {
		_, envErr := eng.EnvVars(result, false)
		if envErr != nil {
			var ece *secrets.EnvConflictError
			if errors.As(envErr, &ece) {
				envCollisions = make(map[string]bool, len(ece.Conflicts)*2)
				for _, c := range ece.Conflicts {
					envCollisions[c.DotPaths[0]] = true
					envCollisions[c.DotPaths[1]] = true
				}
			}
		}
	}

	if len(args) == 1 {
		sc := secrets.ParseScope(args[0])
		node, err := eng.GetAtPath(result, sc.TreePath())
		if err != nil {
			fatal(err)
		}
		fmt.Println(sc.FullPath())
		printTreeWithOrigin(node, 1, conflicts, sc.TreePath(), envCollisions)
	} else {
		printTreeWithOrigin(&secrets.Node{Children: result.Tree}, 0, conflicts, "", envCollisions)
	}

	if len(envCollisions) > 0 {
		fmt.Fprintf(os.Stderr, "\n%s⚠ env var collisions detected%s\n",
			clrLightRed+clrBold, clrReset)
	}
}
