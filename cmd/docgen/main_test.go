package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func testRoot() *cobra.Command {
	root := &cobra.Command{Use: "tool", Short: "Root short", Long: "Root long", Run: func(*cobra.Command, []string) {}}
	group := &cobra.Command{Use: "group", Aliases: []string{"g"}, Short: "Group short"}
	leaf := &cobra.Command{Use: "leaf", Short: "Leaf short", Run: func(*cobra.Command, []string) {}}
	leaf.Flags().String("id", "", "only this id")
	hidden := &cobra.Command{Use: "secret", Hidden: true, Run: func(*cobra.Command, []string) {}}
	group.AddCommand(leaf)
	root.AddCommand(group, hidden)
	return root
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, "tool_removed.md")
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := generate(testRoot(), dir); err != nil {
		t.Fatalf("generate: %v", err)
	}

	got, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range got {
		names = append(names, filepath.Base(f))
	}
	want := "tool.md,tool_group.md,tool_group_leaf.md"
	if strings.Join(names, ",") != want {
		t.Errorf("pages = %v, want %s (stale and hidden pages excluded)", names, want)
	}

	leaf, err := os.ReadFile(filepath.Join(dir, "tool_group_leaf.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		"## tool group leaf\n",
		"tool group leaf [flags]",
		"--id string",
		"* [tool group](tool_group.md)\t - Group short",
	} {
		if !strings.Contains(string(leaf), s) {
			t.Errorf("leaf page misses %q:\n%s", s, leaf)
		}
	}
	if !strings.HasSuffix(string(leaf), "\n") || strings.HasSuffix(string(leaf), "\n\n") {
		t.Errorf("leaf page must end with exactly one newline")
	}

	root, err := os.ReadFile(filepath.Join(dir, "tool.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(root), "secret") {
		t.Errorf("hidden command documented:\n%s", root)
	}
}
