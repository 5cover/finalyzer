package compiledb

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/shlex"
)

// Entry mirrors the schema of compile_commands.json.
type entry struct {
	Directory string   `json:"directory"`
	File      string   `json:"file"`
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

// Command is a normalized compile command entry.
type Command struct {
	Directory string
	File      string
	Args      []string
}

// AbsFile resolves the translation unit path to an absolute location.
func (c Command) AbsFile() (string, error) {
	if filepath.IsAbs(c.File) {
		return c.File, nil
	}
	if c.Directory == "" {
		return filepath.Abs(c.File)
	}
	return filepath.Abs(filepath.Join(c.Directory, c.File))
}

// ArgsWithoutCompiler removes the compiler binary from the command arguments.
func (c Command) ArgsWithoutCompiler() []string {
	if len(c.Args) == 0 {
		return nil
	}
	return append([]string{}, c.Args[1:]...)
}

// Load reads and normalizes compile_commands.json entries.
func Load(path string) ([]Command, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open compile database: %w", err)
	}
	defer f.Close()

	var raw []entry
	if err := json.NewDecoder(f).Decode(&raw); err != nil {
		return nil, fmt.Errorf("parse compile database: %w", err)
	}

	commands := make([]Command, 0, len(raw))
	for _, item := range raw {
		args := item.Arguments
		if len(args) == 0 && item.Command != "" {
			parsed, err := shlex.Split(item.Command)
			if err != nil {
				return nil, fmt.Errorf("split command for %s: %w", item.File, err)
			}
			args = parsed
		}
		if len(args) == 0 {
			continue
		}
		if !isCSource(item.File) {
			continue
		}
		commands = append(commands, Command{
			Directory: item.Directory,
			File:      item.File,
			Args:      args,
		})
	}
	return commands, nil
}

func isCSource(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".c")
}
