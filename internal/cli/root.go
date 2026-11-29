package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
)

// Description is the root command's one-line summary.
const Description = "AI-powered CLI toolkit for everyday tasks, using any OpenAI-compatible model."

// NewRoot builds the zaid root command. Help and version go to stdout;
// framework errors (unknown command or flag) are printed to stderr by Execute.
func NewRoot(s *IO, version string, cmds ...*cobra.Command) *cobra.Command {
	root := &cobra.Command{
		Use:           "zaid",
		Short:         Description,
		Long:          Description,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		// Args stays nil on purpose: cobra's legacy check rejects unknown
		// subcommands with "Did you mean" suggestions; cobra.NoArgs would not.
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command %q for %q", args[0], cmd.CommandPath())
			}
			_, _ = fmt.Fprintln(s.Err, cmd.UsageString())
			return errors.New(`Run "zaid --help" to see available commands.`) //nolint:staticcheck // user-facing sentence
		},
	}

	root.SuggestionsMinimumDistance = 2
	root.SetVersionTemplate("{{.Version}}\n")
	root.SetIn(s.In)
	root.SetOut(s.Out)
	root.SetErr(s.Err)
	root.AddCommand(cmds...)

	return root
}

// Execute runs root with args and returns the process exit code. Errors that
// already printed their own output (ExitError) only set the code; any other
// error is a framework error, printed to stderr with exit 1.
func Execute(ctx context.Context, s *IO, root *cobra.Command, args []string) int {
	root.SetArgs(args)

	err := root.ExecuteContext(ctx)
	if err == nil {
		return 0
	}

	var exit *ExitError
	if errors.As(err, &exit) {
		return exit.Code
	}

	_, _ = fmt.Fprintln(s.Err, err.Error())
	return 1
}

// Main runs zaid against the real process. On SIGINT it clears any spinner and
// exits 130.
func Main(s *IO, root *cobra.Command) int {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() {
		<-sig
		s.stopSpinner()
		os.Exit(130)
	}()

	return Execute(context.Background(), s, root, os.Args[1:])
}
