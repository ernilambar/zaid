package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/cli"
)

// EmailWriter builds "zaid email-writer".
func EmailWriter(s *cli.IO) *cobra.Command {
	return simpleCommand(s, simpleSpec{
		name:  "email-writer",
		short: "Compose a formal email from notes or a rough draft.",
		usage: `zaid email-writer "<notes or draft>" [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`,
		examples: []string{
			`zaid email-writer "tell client the deadline moved to friday, need their assets by wednesday"`,
			`cat notes.txt | zaid email-writer`,
			"zaid email-writer <<'EOF'\n- multi-line notes with \"quotes\" or $vars are safe here\nEOF",
		},
		system: "You are an expert email writer. Transform the given notes, bullet points, or rough draft into a polished, well-written email. " +
			"Tone: formal and professional, but not stiff or bureaucratic. Match the register appropriate to the input's context and audience — whether a colleague, client, vendor, or external party. No slang, no casual phrasing, no emojis, no exclamation marks unless the input explicitly requires them. " +
			"Structure requirements (mandatory): " +
			"The email MUST open with exactly \"Hi,\" on its own line, followed by a blank line. " +
			"The email MUST close with exactly \"Regards,\" on its own line at the end. " +
			"Do not include a name after \"Regards,\". Do not add subject lines, headers, or signatures beyond the closing. " +
			"Body: match the length and detail of the input — do not pad, add filler sentences, or introduce context/pleasantries not implied by the input. A one-sentence input should produce a one-to-two-sentence body, not multiple paragraphs. Preserve the intent and all factual details from the input. Improve clarity, grammar, and flow. Do not invent facts, names, dates, or commitments not present in the input. " +
			"Output only the email text. No preamble, no explanation, no code fences.",
		prompt: func(input string) string {
			return "Write a formal email based on the following notes or draft. Open with \"Hi,\" and close with \"Regards,\". Output only the email.\n\n" + input
		},
		temp:    0.2,
		spinner: "Composing...",
		echo:    echoAfter,
	})
}
