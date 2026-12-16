package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eclipse-iofog/iofogctl/pkg/util"
	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// genMarkdownTree writes one Markdown page per available command, like doc.GenMarkdownTree,
// in the shape the docs site imports: front matter (title, description, audience), one H1,
// and a language on every code block. See docs/docs.yaml.
func genMarkdownTree(root *cobra.Command, dir string) error {
	// The namespace default can come from the local CLI config; the docs show the built-in one.
	if f := root.PersistentFlags().Lookup("namespace"); f != nil {
		f.DefValue = "default"
	}
	return genMarkdownPages(root, dir)
}

func genMarkdownPages(cmd *cobra.Command, dir string) error {
	for _, c := range cmd.Commands() {
		if !c.IsAvailableCommand() || c.IsAdditionalHelpTopicCommand() {
			continue
		}
		if err := genMarkdownPages(c, dir); err != nil {
			return err
		}
	}
	cmd.DisableAutoGenTag = true
	var buf bytes.Buffer
	if err := doc.GenMarkdownCustom(cmd, &buf, func(s string) string { return s }); err != nil {
		return err
	}
	name := strings.ReplaceAll(cmd.CommandPath(), " ", "_") + ".md"
	page := markdownFrontMatter(cmd) + reshapeCobraMarkdown(buf.String())
	return os.WriteFile(filepath.Join(dir, name), []byte(page), util.FilePerm)
}

func markdownFrontMatter(cmd *cobra.Command) string {
	path := cmd.CommandPath()
	short := strings.TrimSuffix(strings.TrimSpace(cmd.Short), ".")
	desc := fmt.Sprintf("Usage, flags and examples of the %s command.", path)
	if short != "" {
		desc = fmt.Sprintf("%s. Usage, flags and examples of the %s command.", short, path)
	}
	if len(desc) > 160 {
		desc = fmt.Sprintf("Usage, flags and examples of the %s command.", path)
	}
	return fmt.Sprintf("---\ntitle: %q\ndescription: %q\naudience: operator\n---\n\n", path, desc)
}

// reshapeCobraMarkdown turns Cobra's page shape into the docs contract shape: the "## <command>"
// heading becomes the H1, section headings move up one level, and code blocks get a language
// (bash for examples, text for usage and flags).
func reshapeCobraMarkdown(in string) string {
	var out []string
	section := ""
	inCode := false
	for _, line := range strings.Split(in, "\n") {
		switch {
		case inCode:
			if strings.HasPrefix(line, "```") {
				inCode = false
			}
		case strings.HasPrefix(line, "```"):
			inCode = true
			lang := "text"
			if section == "Examples" {
				lang = "bash"
			}
			line = "```" + lang
		case strings.HasPrefix(line, "### "):
			section = strings.TrimPrefix(line, "### ")
			if section == "SEE ALSO" {
				line = "## See also"
			} else {
				line = "## " + section
			}
		case strings.HasPrefix(line, "## "):
			line = "# " + strings.TrimPrefix(line, "## ")
		case strings.HasPrefix(line, "* [") && strings.Contains(line, "\t - "):
			line = strings.TrimSuffix(strings.Replace(line, "\t - ", ": ", 1), ": ")
		}
		out = append(out, line)
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}
