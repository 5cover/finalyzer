package analyze

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/5cover/finalyzer/internal/clangdriver"
	"github.com/5cover/finalyzer/internal/compiledb"
	"github.com/5cover/finalyzer/internal/model"
)

// Options encapsulates the inputs required by the analyze subcommand.
type Options struct {
	CompileCommandsPath string
	ConfigID            string
	OutputPath          string
	Jobs                int
}

// Run executes the analyze workflow and emits the JSON report.
func Run(ctx context.Context, opts Options) error {
	if opts.CompileCommandsPath == "" {
		return fmt.Errorf("--compile-commands is required")
	}
	if opts.ConfigID == "" {
		return fmt.Errorf("--config-id is required")
	}
	if opts.OutputPath == "" {
		return fmt.Errorf("--out is required")
	}

	commands, err := compiledb.Load(opts.CompileCommandsPath)
	if err != nil {
		return err
	}
	if len(commands) == 0 {
		return fmt.Errorf("no C translation units found in %s", opts.CompileCommandsPath)
	}

	workers := opts.Jobs
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	if workers > len(commands) {
		workers = len(commands)
	}

	logger := log.New(os.Stderr, "[finalyzer] ", log.LstdFlags)
	var (
		mu     sync.Mutex
		enums  []model.Enum
		wg     sync.WaitGroup
		jobsCh = make(chan compiledb.Command)
	)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			session := clangdriver.NewSession()
			defer session.Close()
			for {
				select {
				case <-ctx.Done():
					return
				case cmd, ok := <-jobsCh:
					if !ok {
						return
					}
					results, err := session.ExtractEnums(cmd)
					if err != nil {
						logger.Printf("TU failed (%s): %v", cmd.File, err)
						continue
					}
					mu.Lock()
					enums = append(enums, results...)
					mu.Unlock()
				}
			}
		}()
	}

	go func() {
		defer close(jobsCh)
		for _, cmd := range commands {
			select {
			case <-ctx.Done():
				return
			case jobsCh <- cmd:
			}
		}
	}()

	wg.Wait()

	sort.Slice(enums, func(i, j int) bool {
		a, b := enums[i], enums[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.TagName == nil && b.TagName != nil {
			return true
		}
		if a.TagName != nil && b.TagName == nil {
			return false
		}
		if a.TagName != nil && b.TagName != nil && *a.TagName != *b.TagName {
			return *a.TagName < *b.TagName
		}
		return false
	})

	report := model.EnumReport{
		ConfigID: opts.ConfigID,
		Enums:    enums,
	}
	return writeReport(opts.OutputPath, report)
}

func writeReport(path string, report model.EnumReport) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace output file: %w", err)
	}
	return nil
}
