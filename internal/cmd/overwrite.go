package cmd

import "fmt"

func overwriteBeforeNotice(scope, old string) string {
	return fmt.Sprintf("  %s!%s %s%s%s already set: %s%s%s — will be overwritten\n",
		clrYellow, clrReset, clrBold, scope, clrReset, clrGray, displayValue(old), clrReset)
}

func overwriteAfterNotice(scope, old string) string {
	return fmt.Sprintf("  %s!%s %s%s%s overwritten %s(was: %s)%s\n",
		clrYellow, clrReset, clrBold, scope, clrReset, clrGray, displayValue(old), clrReset)
}
