// Package envfile reads the settings of a game from a .env file; variables of
// the environment take precedence.
package envfile

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// Env is the settings read.
type Env struct {
	prefix string
	file   map[string]string
}

// Load reads path (a missing file is empty). prefix is put before each name
// when looking in the environment, so that servers of one process differ.
// defaults are used for what neither has.
func Load(path, prefix string, defaults map[string]string) (*Env, error) {
	e := &Env{prefix: prefix, file: map[string]string{}}
	for k, v := range defaults {
		e.file[k] = v
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return e, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) > 1 && v[0] == v[len(v)-1] && (v[0] == '"' || v[0] == '\'') {
			v = v[1 : len(v)-1]
		}
		e.file[strings.TrimSpace(k)] = v
	}
	return e, nil
}

// String value of a name.
func (e *Env) String(name string) string {
	if v, ok := os.LookupEnv(e.prefix + name); ok {
		return v
	}
	return e.file[name]
}

// Int value, 0 if it is not a number.
func (e *Env) Int(name string) int {
	n, _ := strconv.Atoi(e.String(name))
	return n
}

// Bool value, false if it is not one.
func (e *Env) Bool(name string) bool {
	b, _ := strconv.ParseBool(e.String(name))
	return b
}

// List splits a value at the commas.
func (e *Env) List(name string) (out []string) {
	for _, s := range strings.Split(e.String(name), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
