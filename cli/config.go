package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"sync"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/util"
)

type fileConfigStore struct {
	path string
	logw io.Writer

	mu sync.Mutex
}

func newFileConfigStore(input string, logw io.Writer) *fileConfigStore {
	path := filepath.Join(filepath.Dir(input), "one.config.json")
	util.Debugf(logw, "using config at %v", path)

	return &fileConfigStore{path: path, logw: logw}
}

func (s *fileConfigStore) Config() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, err := config.Load(s.path)
	if err != nil {
		util.Warnf(s.logw, "failed to read %v, using empty config: %v", s.path, err)
		return config.Config{}
	}

	return c
}

func (s *fileConfigStore) UpdateConfig(update func(config.Config) config.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, err := config.Load(s.path)
	if err != nil {
		return fmt.Errorf("failed to read %v: %w", s.path, err)
	}

	if err := config.Write(s.path, update(c)); err != nil {
		return fmt.Errorf("failed to write %v: %w", s.path, err)
	}

	return nil
}
