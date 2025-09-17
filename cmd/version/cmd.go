package version

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Embedded by --ldflags on build time
// Versioning should follow the SemVer guidelines
// https://semver.org/
var (
	// Version is the main version at the moment.
	Version string // the main version at the moment
	Commit  string // the git commit that the binary was built on
)

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "show binary version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%s %s-%s\n", cmd.Parent().Name(), Version, Commit)
		},
	}

	return cmd
}
