package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

const proofreadUsage = `zaid proofread "<text>" [--style <style>] [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`

// proofreadStyles keeps the choices in their documented order.
var proofreadStyles = []struct{ name, instruction string }{
	{"professional", "professional and business-appropriate — polished, clear, and suitable for workplace communication"},
	{"formal", "formal — structured, precise, and respectful with complete sentences and proper conventions"},
	{"friendly", "friendly and approachable — warm, conversational, and personable"},
	{"neutral", "neutral and objective — even, unbiased, and matter-of-fact"},
	{"empathetic", "empathetic and supportive — understanding, compassionate, and considerate of the reader's perspective"},
	{"assertive", "assertive and confident — direct, clear, and self-assured without being aggressive"},
}

const proofreadSystem = "You are an expert proofreader. Apply minimal edits: correct grammar, spelling, and punctuation; improve clarity only when necessary. Preserve the author's meaning, point of view, and general structure. Do not recast the text into another genre or rewrite for flow unless a phrase is genuinely unclear. " +
	"Replace any vulgar, offensive, or slang words with professional, polite, or neutral equivalents. Preserve the intended meaning. Do not repeat or echo inappropriate language in your output. " +
	"Preserve the full input: if the text includes a salutation, sign-off, or other framing, keep it. Do not strip greetings or closings. " +
	"Preserve the input's format exactly: if the input contains HTML tags, output clean HTML; if it is Markdown (headings, bullet lists, numbered lists, bold, italic, etc.), output Markdown preserving all structural elements; if it is plain text, output plain text. Never introduce HTML tags that are not already present in the original input. "

const proofreadPrompt = `Proofread the following text with minimal changes. Correct errors and improve clarity only where needed; preserve structure, meaning, and the author's voice and point of view (including first- and second-person usage as written).

Return only the corrected text. Preserve the original format: if the input is plain text, return plain text; if it contains HTML, return clean HTML; if it is Markdown, return Markdown with all headings, bullets, and structure intact. Do not wrap the output in code fences.

`

// Proofread builds "zaid proofread".
func Proofread(s *cli.IO) *cobra.Command {
	cmd, c := newCommand("proofread", "Proofread text and return corrected output, preserving format.",
		`zaid proofread "Their are many reasons why this is importent."`,
		`zaid proofread "hey sorry i missed your email" --style formal`,
		`cat draft.md | zaid proofread`)

	choices := make([]string, len(proofreadStyles))
	for i, style := range proofreadStyles {
		choices[i] = style.name
	}

	var style string
	cmd.Flags().StringVar(&style, "style", "", "Rewrite in a specific tone while proofreading (choices: "+joinChoices(choices)+")")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if err := checkChoice(cmd, "style", style, choices); err != nil {
			return err
		}

		input, err := s.GetInput(args, c.JSON, "Usage: "+proofreadUsage)
		if err != nil {
			return err
		}

		toneLine := "Tone: must match the original tone."
		for _, st := range proofreadStyles {
			if st.name == style {
				toneLine = "Style target: " + style + " — rewrite in a " + st.instruction + " tone while preserving meaning."
			}
		}

		req := ai.Request{System: proofreadSystem + toneLine, Prompt: proofreadPrompt + input, Temperature: c.Temperature(0.2)}
		result, err := complete(cmd.Context(), s, c, req, "Proofreading...")
		if err != nil {
			return err
		}

		if c.JSON {
			var styleOut *string
			if style != "" {
				styleOut = &style
			}
			s.PrintJSON(struct {
				Input string  `json:"input"`
				Style *string `json:"style"`
				basicOutput
			}{input, styleOut, newOutput(result)})
			return nil
		}

		s.EchoInput(input)
		s.Println(result.Content)
		return nil
	}
	return cmd
}
