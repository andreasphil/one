package cli_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/andreasphil/one/cli"
	"github.com/andreasphil/one/lib/config"
)

func TestFileConfigStoreUsesConfigNextToInput(t *testing.T) {
	dir := t.TempDir()
	store := cli.NewFileConfigStore(filepath.Join(dir, "one.md"), io.Discard)

	saved := config.Saved{Kind: config.KindTag, Value: "books"}
	if err := store.UpdateConfig(func(c config.Config) config.Config { return c.WithSaved(saved) }); err != nil {
		t.Fatalf("UpdateConfig() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "one.config.json")); err != nil {
		t.Errorf("Stat(one.config.json) error = %v, want the config file to exist", err)
	}

	if !store.Config().IsSaved(saved) {
		t.Errorf("Config().IsSaved() = false, want true")
	}
}

func TestFileConfigStoreWithMalformedFileIsEmpty(t *testing.T) {
	dir := t.TempDir()
	writeNotes(t, filepath.Join(dir, "one.config.json"), "{")

	store := cli.NewFileConfigStore(filepath.Join(dir, "one.md"), io.Discard)

	if got := store.Config(); len(got.Saved) != 0 {
		t.Errorf("len(Saved) = %d, want 0", len(got.Saved))
	}
}

func TestFileConfigStoreDoesNotOverwriteMalformedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "one.config.json")
	writeNotes(t, path, "{")

	store := cli.NewFileConfigStore(filepath.Join(dir, "one.md"), io.Discard)

	err := store.UpdateConfig(func(c config.Config) config.Config {
		return c.WithSaved(config.Saved{Kind: config.KindTag, Value: "books"})
	})
	if err == nil {
		t.Errorf("UpdateConfig() error = nil, want an error")
	}

	raw, _ := os.ReadFile(path)
	if string(raw) != "{" {
		t.Errorf("config file = %q, want it unchanged", raw)
	}
}
