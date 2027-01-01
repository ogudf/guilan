package plugin

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DataDir is the folder of the plugin, created on the first call.
func (c *Context) DataDir() (string, error) {
	root := c.Env.DataDir
	if root == "" {
		root = "plugins"
	}
	dir := filepath.Join(root, strings.ToLower(c.api.Name))
	return dir, os.MkdirAll(dir, 0o755)
}

// Config reads config.json of DataDir into v, which holds the defaults: fields
// the file does not have keep them. A missing file is written with them.
func (c *Context) Config(v any) error {
	dir, err := c.DataDir()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return c.SaveConfig(v)
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// SaveConfig replaces config.json with v.
func (c *Context) SaveConfig(v any) error {
	dir, err := c.DataDir()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "config.json")
	// A name of its own: saves may run at the same time.
	f, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // no-op after the rename
	_, err = f.Write(append(b, '\n'))
	if err = errors.Join(err, f.Chmod(0o644), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
