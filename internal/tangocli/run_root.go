//ff:func feature=cli type=command control=sequence
//ff:what runRoot — bare `tango` with no subcommand prints the help text
package tangocli

import "github.com/spf13/cobra"

// runRoot handles `tango` invoked with no subcommand: it prints the root help
// text and succeeds, as cobra does for a non-runnable root.
func runRoot(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
