package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/util"
)

// Notes --------------------------------------------------

type fileNotesProvider struct {
	path string
	logw io.Writer

	mu      sync.Mutex
	notes   []note.Note
	modTime time.Time
	size    int64
}

func newFileNotesProvider(path string, logw io.Writer) (*fileNotesProvider, error) {
	notes, err := note.ParseFile(path)
	if err != nil {
		return nil, err
	}

	p := &fileNotesProvider{path: path, logw: logw, notes: notes}
	if info, err := os.Stat(path); err == nil {
		p.modTime, p.size = info.ModTime(), info.Size()
	}

	util.Infof(logw, "parsed %v notes", note.Count(notes))

	return p, nil
}

func (p *fileNotesProvider) Notes() []note.Note {
	p.mu.Lock()
	defer p.mu.Unlock()

	info, err := os.Stat(p.path)
	if err != nil {
		util.Warnf(p.logw, "failed to check %v for changes, serving previously parsed notes: %v", p.path, err)
		return p.notes
	}

	if info.ModTime().Equal(p.modTime) && info.Size() == p.size {
		util.Debugf(p.logw, "%v has not changed", p.path)
		return p.notes
	}

	notes, err := note.ParseFile(p.path)
	if err != nil {
		util.Warnf(p.logw, "failed to reparse %v, serving previously parsed notes: %v", p.path, err)
		return p.notes
	}

	p.notes, p.modTime, p.size = notes, info.ModTime(), info.Size()
	util.Infof(p.logw, "%v changed, reparsed %v notes", p.path, note.Count(notes))

	return p.notes
}

// Config -------------------------------------------------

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
