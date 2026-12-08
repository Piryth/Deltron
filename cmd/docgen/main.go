// Command docgen writes the iascli reference: one Markdown page per command,
// in the same layout as github.com/spf13/cobra/doc (which pulls man page
// dependencies this project does not need).
// Run it through `make docs`; `make docs-check` fails when the result differs
// from what is committed.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"piryth/ias/internal/cli"

	"github.com/spf13/cobra"
)

func main() {
	out := flag.String("out", "docs/reference/cli", "output directory")
	flag.Parse()

	if err := generate(cli.Root(), *out); err != nil {
		log.Fatalf("docgen: %v", err)
	}
}

func generate(root *cobra.Command, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	// Remove previous pages so a deleted command does not leave a stale file
	stale, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return err
	}
	for _, f := range stale {
		if err := os.Remove(f); err != nil {
			return err
		}
	}

	return writeTree(root, dir)
}

func writeTree(cmd *cobra.Command, dir string) error {
	for _, c := range documented(cmd) {
		if err := writeTree(c, dir); err != nil {
			return err
		}
	}
	path := filepath.Join(dir, pageName(cmd))
	return os.WriteFile(path, render(cmd), 0o644)
}

// documented returns the visible subcommands, sorted by name.
func documented(cmd *cobra.Command) []*cobra.Command {
	var cmds []*cobra.Command
	for _, c := range cmd.Commands() {
		if c.IsAvailableCommand() && !c.IsAdditionalHelpTopicCommand() {
			cmds = append(cmds, c)
		}
	}
	sort.Slice(cmds, func(i, j int) bool { return cmds[i].Name() < cmds[j].Name() })
	return cmds
}

func pageName(cmd *cobra.Command) string {
	return strings.ReplaceAll(cmd.CommandPath(), " ", "_") + ".md"
}

func render(cmd *cobra.Command) []byte {
	cmd.InitDefaultHelpFlag()
	buf := new(bytes.Buffer)

	fmt.Fprintf(buf, "## %s\n\n%s\n\n", cmd.CommandPath(), cmd.Short)

	if cmd.Long != "" {
		fmt.Fprintf(buf, "### Synopsis\n\n%s\n\n", cmd.Long)
	}
	if cmd.Runnable() {
		fmt.Fprintf(buf, "```\n%s\n```\n\n", cmd.UseLine())
	}
	if len(cmd.Aliases) > 0 {
		fmt.Fprintf(buf, "### Aliases\n\n```\n%s\n```\n\n", strings.Join(cmd.Aliases, ", "))
	}
	if cmd.Example != "" {
		fmt.Fprintf(buf, "### Examples\n\n```\n%s\n```\n\n", cmd.Example)
	}

	if flags := cmd.NonInheritedFlags(); flags.HasAvailableFlags() {
		fmt.Fprintf(buf, "### Options\n\n```\n%s```\n\n", flags.FlagUsages())
	}
	if flags := cmd.InheritedFlags(); flags.HasAvailableFlags() {
		fmt.Fprintf(buf, "### Options inherited from parent commands\n\n```\n%s```\n\n", flags.FlagUsages())
	}

	if cmd.HasParent() || len(documented(cmd)) > 0 {
		buf.WriteString("### SEE ALSO\n\n")
		if cmd.HasParent() {
			p := cmd.Parent()
			fmt.Fprintf(buf, "* [%s](%s)\t - %s\n", p.CommandPath(), pageName(p), p.Short)
		}
		for _, c := range documented(cmd) {
			fmt.Fprintf(buf, "* [%s](%s)\t - %s\n", c.CommandPath(), pageName(c), c.Short)
		}
		buf.WriteString("\n")
	}

	return append(bytes.TrimRight(buf.Bytes(), "\n"), '\n')
}
