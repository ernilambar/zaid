package commands

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

const renameImageUsage = `zaid rename-image <file> [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`

const renameImageSystem = "You name image files. Reply with only a kebab-case filename stem: lowercase ASCII letters, digits, and single hyphens. " +
	"No extension, no path, no quotes, no explanation. Use 3-4 words describing the image's main subject."

const renameImagePrompt = "Suggest a filename for this image."

const maxImageStem = 80

var (
	kebabNameRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	nameSplitRE = regexp.MustCompile(`[\s_]+`)
	nameDashRE  = regexp.MustCompile(`-+`)
	imageExtSet = map[string]bool{".bmp": true, ".gif": true, ".jpeg": true, ".jpg": true, ".png": true, ".tif": true, ".tiff": true, ".webp": true}
	renameArrow = " -> "
)

// RenameImage builds "zaid rename-image".
func RenameImage(s *cli.IO) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename-image <file>",
		Short: "Rename an image file to an AI-suggested kebab-case name.",
		Args:  cobra.MaximumNArgs(1),
		Example: "  zaid rename-image photo.jpg\n" +
			"  zaid rename-image screenshot.png --json",
	}
	c := cli.AddCommon(cmd)

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// Config is checked before any input handling (CONTRACT #9).
		if _, err := ai.RequireAIConfig(c.Model); err != nil {
			return s.Fail(c.JSON, err.Error())
		}

		path := ""
		if len(args) == 1 {
			path = args[0]
		}
		if path == "" {
			input, err := s.GetInput(nil, c.JSON, "Usage: "+renameImageUsage)
			if err != nil {
				return err
			}
			path = input
		}
		path = filepath.Clean(path)

		if !isFile(path) {
			return s.Fail(c.JSON, "rename-image: not a valid file: "+path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return s.Fail(c.JSON, "rename-image: "+err.Error())
		}

		mediaType := http.DetectContentType(data)
		if i := strings.IndexByte(mediaType, ';'); i >= 0 {
			mediaType = mediaType[:i]
		}
		if !strings.HasPrefix(mediaType, "image/") {
			return s.Fail(c.JSON, "rename-image: unsupported image type: "+path+" ("+mediaType+")")
		}

		result, err := complete(cmd.Context(), s, c, ai.Request{
			System:      renameImageSystem,
			Prompt:      renameImagePrompt,
			Images:      []ai.Image{{MediaType: mediaType, Data: data}},
			Temperature: c.Temperature(0.2),
		}, "Naming...")
		if err != nil {
			return err
		}

		stem, ok := imageStem(result.Content)
		if !ok {
			content := truncateUTF16(cli.Trim(result.Content), 200)
			if content == "" {
				return s.Fail(c.JSON, "rename-image: model returned an empty filename.")
			}
			return s.Fail(c.JSON, "rename-image: model returned an invalid filename: "+content)
		}

		target, err := renameToFreeName(path, stem, filepath.Ext(path))
		if err != nil {
			return s.Fail(c.JSON, "rename-image: "+err.Error())
		}

		if c.JSON {
			s.PrintJSON(struct {
				Path   string `json:"path"`
				Target string `json:"target"`
				basicOutput
			}{path, target, newOutput(result)})
			return nil
		}
		s.Println(path + renameArrow + target)
		return nil
	}
	return cmd
}

// imageStem turns the model reply into a valid kebab-case stem. Surrounding
// quotes, an echoed image extension, mixed case and whitespace separators are
// normalised; anything else is rejected.
func imageStem(content string) (string, bool) {
	name := cli.Trim(content)
	name = strings.Trim(name, "`\"'")
	name = strings.ToLower(name)
	if ext := filepath.Ext(name); imageExtSet[ext] {
		name = strings.TrimSuffix(name, ext)
	}
	name = nameSplitRE.ReplaceAllString(name, "-")
	name = nameDashRE.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")

	if name == "" || len(name) > maxImageStem || !kebabNameRE.MatchString(name) {
		return "", false
	}
	return name, true
}

// renameToFreeName renames src to stem+ext in the same directory. A taken
// name gets -2, -3, and so on; an existing file is never replaced.
func renameToFreeName(src, stem, ext string) (string, error) {
	dir := filepath.Dir(src)
	for n := 1; ; n++ {
		name := stem + ext
		if n > 1 {
			name = fmt.Sprintf("%s-%d%s", stem, n, ext)
		}
		target := filepath.Join(dir, name)
		if target == src {
			return src, nil
		}
		err := moveNoOverwrite(src, target)
		if err == nil {
			return target, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
}

// moveNoOverwrite renames src to target without replacing an existing target.
// It hard-links first so a taken target fails with fs.ErrExist; filesystems
// without hard links fall back to an existence check plus rename.
func moveNoOverwrite(src, target string) error {
	if err := os.Link(src, target); err == nil {
		if err := os.Remove(src); err != nil {
			_ = os.Remove(target)
			return err
		}
		return nil
	} else if errors.Is(err, fs.ErrExist) {
		return err
	}

	if _, err := os.Lstat(target); err == nil {
		return fs.ErrExist
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Rename(src, target)
}
