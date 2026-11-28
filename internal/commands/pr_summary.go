package commands

import (
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

const prSummaryLimit = 12000

const prSummarySystem = `You are an expert developer. Given a git diff, output a PR description in exactly this format:

# <pull-request-title>

## Summary

- point one
- point two

Rules: title under 60 chars. Each bullet under 14 words — action verb + what changed, nothing else. 4 bullets max. No sub-bullets, no explanations, no preamble, no trailing text.`

// git runs git with an argument slice (never a shell string). Failure is
// judged by exit status alone; stderr is discarded.
func git(args ...string) (string, bool) {
	out, err := exec.Command("git", args...).Output()
	return string(out), err == nil
}

func refExists(ref string) bool {
	_, ok := git("rev-parse", "--verify", "--quiet", ref)
	return ok
}

// autoDetectBase tries origin/HEAD's target, then origin/main, origin/master,
// main and master. It returns "" when none resolves.
func autoDetectBase() string {
	if out, ok := git("symbolic-ref", "refs/remotes/origin/HEAD"); ok {
		ref := strings.Replace(cli.TrimJS(out), "refs/remotes/", "", 1)
		if refExists(ref) {
			return ref
		}
	}
	for _, candidate := range []string{"origin/main", "origin/master", "main", "master"} {
		if refExists(candidate) {
			return candidate
		}
	}
	return ""
}

// PRSummary builds "zaid pr-summary".
func PRSummary(s *cli.IO) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pr-summary [file]",
		Short:   "Generate a PR title and summary from a git diff.",
		Args:    cobra.MaximumNArgs(1),
		Example: "  zaid pr-summary\n  zaid pr-summary changes.diff\n  zaid pr-summary --base develop",
	}
	c := cli.AddCommon(cmd)
	var baseFlag string
	cmd.Flags().StringVar(&baseFlag, "base", "", "Base branch to diff against (default: auto-detected from origin/HEAD)")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// Config is checked before any input handling (CONTRACT #9).
		if _, err := ai.RequireAIConfig(c.Model); err != nil {
			return s.Fail(c.JSON, err.Error())
		}

		var diff string
		var base, compare *string
		source := "git"

		if len(args) == 1 && args[0] != "" {
			source = args[0]
			if !isFile(source) {
				return s.Fail(c.JSON, "pr-summary: not a valid file: "+source)
			}
			data, err := os.ReadFile(source)
			if err != nil {
				return s.Fail(c.JSON, "pr-summary: "+err.Error())
			}
			diff = string(data)
		} else {
			var err error
			diff, base, compare, err = gitDiff(s, c.JSON, baseFlag)
			if err != nil {
				return err
			}
			if !c.JSON {
				s.Println(s.Dim("Comparing: " + *compare))
			}
		}

		diff = cli.TrimJS(diff)
		if diff == "" {
			return s.Fail(c.JSON, "pr-summary: no diff found.")
		}
		diff = truncateUTF16(diff, prSummaryLimit)

		result, err := stream(cmd.Context(), s, c, ai.Request{System: prSummarySystem, Prompt: diff, Temperature: c.Temperature(0.4)}, defaultSpinner)
		if err != nil {
			return err
		}

		if c.JSON {
			s.PrintJSON(struct {
				Input   string  `json:"input"`
				Source  string  `json:"source"`
				Base    *string `json:"base"`
				Compare *string `json:"compare"`
				basicOutput
			}{diff, source, base, compare, newOutput(result)})
		}
		return nil
	}
	return cmd
}

// gitDiff diffs the working tree against the merge-base with the base branch,
// falling back to a plain "git diff" when no base is usable (CONTRACT #26, #27).
func gitDiff(s *cli.IO, jsonOut bool, base string) (string, *string, *string, error) {
	if _, ok := git("rev-parse", "--git-dir"); !ok {
		return "", nil, nil, s.Fail(jsonOut, "pr-summary: not inside a git repository.")
	}

	explicit := base != ""
	if explicit {
		if !refExists(base) {
			return "", nil, nil, s.Fail(jsonOut, "pr-summary: base branch not found: "+base)
		}
	} else {
		base = autoDetectBase()
	}

	reason := "no base branch detected"
	if base != "" {
		if mergeBase, ok := git("merge-base", "HEAD", base); ok {
			diff, ok := git("diff", cli.TrimJS(mergeBase))
			if !ok {
				return "", nil, nil, s.Fail(jsonOut, "pr-summary: git diff failed.")
			}
			compare := base + "..HEAD"
			return diff, &base, &compare, nil
		}
		if explicit {
			return "", nil, nil, s.Fail(jsonOut, "pr-summary: could not compute merge-base with '"+base+"' (no shared history?).")
		}
		reason = "could not compute merge-base with '" + base + "'"
	}

	diff, ok := git("diff")
	if !ok {
		return "", nil, nil, s.Fail(jsonOut, "pr-summary: git diff failed.")
	}
	compare := "working-tree (" + reason + " — pass --base to diff against a branch)"
	return diff, nil, &compare, nil
}
