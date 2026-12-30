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
	if err := os.WriteFile(path+".tmp", append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
