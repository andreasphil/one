package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreasphil/one/lib/config"
	"github.com/google/go-cmp/cmp"
)

var (
	savedNote   = config.Saved{Kind: config.KindNote, Value: "groceries"}
	savedTag    = config.Saved{Kind: config.KindTag, Value: "books"}
	savedSearch = config.Saved{Kind: config.KindSearch, Value: "milk"}
)

func TestSavedValid(t *testing.T) {
	type testcase struct {
		name  string
		saved config.Saved
		want  bool
	}

	tests := []testcase{
		{name: "note", saved: savedNote, want: true},
		{name: "tag", saved: savedTag, want: true},
		{name: "search", saved: savedSearch, want: true},
		{name: "unknown kind", saved: config.Saved{Kind: "folder", Value: "x"}, want: false},
		{name: "empty value", saved: config.Saved{Kind: config.KindTag}, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.saved.Valid(); got != tc.want {
				t.Errorf("Valid() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWithSavedAppendsInOrder(t *testing.T) {
	c := config.Config{}.WithSaved(savedNote).WithSaved(savedTag)

	if diff := cmp.Diff([]config.Saved{savedNote, savedTag}, c.Saved); diff != "" {
		t.Errorf("Saved mismatch (-want +got):\n%s", diff)
	}
}

func TestWithSavedIgnoresDuplicates(t *testing.T) {
	c := config.Config{}.WithSaved(savedNote).WithSaved(savedNote)

	if len(c.Saved) != 1 {
		t.Errorf("len(Saved) = %d, want 1", len(c.Saved))
	}
}

func TestWithoutSavedRemovesItem(t *testing.T) {
	c := config.Config{Saved: []config.Saved{savedNote, savedTag, savedSearch}}

	got := c.WithoutSaved(savedTag)

	if diff := cmp.Diff([]config.Saved{savedNote, savedSearch}, got.Saved); diff != "" {
		t.Errorf("Saved mismatch (-want +got):\n%s", diff)
	}

	if len(c.Saved) != 3 {
		t.Errorf("original config was modified, len(Saved) = %d, want 3", len(c.Saved))
	}
}

func TestIsSavedDistinguishesKinds(t *testing.T) {
	c := config.Config{Saved: []config.Saved{savedTag}}

	if !c.IsSaved(savedTag) {
		t.Errorf("IsSaved(tag) = false, want true")
	}

	if c.IsSaved(config.Saved{Kind: config.KindSearch, Value: savedTag.Value}) {
		t.Errorf("IsSaved(search with same value) = true, want false")
	}
}

func TestReadEmptyInputIsEmptyConfig(t *testing.T) {
	c, err := config.Read(strings.NewReader(""))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if len(c.Saved) != 0 {
		t.Errorf("len(Saved) = %d, want 0", len(c.Saved))
	}
}

func TestReadRejectsMalformedInput(t *testing.T) {
	if _, err := config.Read(strings.NewReader("{")); err == nil {
		t.Errorf("Read() error = nil, want an error")
	}
}

func TestReadDropsInvalidSavedItems(t *testing.T) {
	input := `{"saved": [
		{"kind": "folder", "value": "x"},
		{"kind": "", "value": ""},
		{"kind": "tag", "value": ""},
		{"kind": "tag", "value": "books"}
	]}`

	c, err := config.Read(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if diff := cmp.Diff([]config.Saved{savedTag}, c.Saved); diff != "" {
		t.Errorf("Saved mismatch (-want +got):\n%s", diff)
	}
}

func TestLoadMissingFileIsEmptyConfig(t *testing.T) {
	c, err := config.Load(filepath.Join(t.TempDir(), "one.config.json"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(c.Saved) != 0 {
		t.Errorf("len(Saved) = %d, want 0", len(c.Saved))
	}
}

func TestWriteThenLoadRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "one.config.json")
	want := config.Config{Saved: []config.Saved{savedNote, savedTag, savedSearch}}

	if err := config.Write(path, want); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	got, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("config mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteStoresSavedItemsUnderSavedProperty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "one.config.json")

	if err := config.Write(path, config.Config{Saved: []config.Saved{savedTag}}); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	want := "{\n  \"saved\": [\n    {\n      \"kind\": \"tag\",\n      \"value\": \"books\"\n    }\n  ]\n}\n"
	if diff := cmp.Diff(want, string(raw)); diff != "" {
		t.Errorf("file mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteLeavesNoTemporaryFiles(t *testing.T) {
	dir := t.TempDir()

	if err := config.Write(filepath.Join(dir, "one.config.json"), config.Config{}); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("directory has %d entries, want only the config file", len(entries))
	}
}
