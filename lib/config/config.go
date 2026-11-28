package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"

	"github.com/andreasphil/one/util"
)

type Kind string

const (
	KindNote   Kind = "note"
	KindTag    Kind = "tag"
	KindSearch Kind = "search"
)

type Saved struct {
	Kind  Kind   `json:"kind"`
	Value string `json:"value"`
}

func (s Saved) Valid() bool {
	switch s.Kind {
	case KindNote, KindTag, KindSearch:
		return s.Value != ""
	default:
		return false
	}
}

type Config struct {
	Saved []Saved `json:"saved"`
}

func (c Config) IsSaved(s Saved) bool {
	return slices.Contains(c.Saved, s)
}

func (c Config) WithSaved(s Saved) Config {
	if c.IsSaved(s) {
		return c
	}

	c.Saved = append(slices.Clone(c.Saved), s)
	return c
}

func (c Config) WithoutSaved(s Saved) Config {
	c.Saved = slices.DeleteFunc(slices.Clone(c.Saved), func(i Saved) bool { return i == s })
	return c
}

func Read(r io.Reader) (Config, error) {
	var c Config

	if err := json.NewDecoder(r).Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("failed to parse config: %w", err)
	}

	c.Saved = slices.DeleteFunc(c.Saved, func(s Saved) bool { return !s.Valid() })
	return c, nil
}

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	} else if err != nil {
		return Config{}, err
	}
	defer f.Close()

	return Read(f)
}

func Write(path string, c Config) error {
	if c.Saved == nil {
		c.Saved = []Saved{}
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}

	return util.WriteTextFile(string(data)+"\n", path, 0o644)
}
