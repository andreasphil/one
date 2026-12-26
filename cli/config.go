package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"sync"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/util"
)

type fileConfigProvider struct {
	path string
	logw io.Writer

	mu sync.Mutex
}

func newFileConfigProvider(input string, logw io.Writer) *fileConfigProvider {
	path := filepath.Join(filepath.Dir(input), "one.config.json")
	util.Debugf(logw, "using config at %v", path)

	return &fileConfigProvider{path: path, logw: logw}
}

func (p *fileConfigProvider) Config() config.Config {
	p.mu.Lock()
	defer p.mu.Unlock()

	c, err := config.Load(p.path)
	if err != nil {
		util.Warnf(p.logw, "failed to read %v, using empty config: %v", p.path, err)
		return config.Config{}
	}

	return c
}

func (p *fileConfigProvider) UpdateConfig(update func(config.Config) config.Config) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	c, err := config.Load(p.path)
	if err != nil {
		return fmt.Errorf("failed to read %v: %w", p.path, err)
	}

	if err := config.Write(p.path, update(c)); err != nil {
		return fmt.Errorf("failed to write %v: %w", p.path, err)
	}

	return nil
}
