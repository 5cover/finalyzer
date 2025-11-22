package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/5cover/finalyzer/internal/analyze"
	"github.com/5cover/finalyzer/internal/merge"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "analyze":
		if err := runAnalyze(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "merge":
		if err := runMerge(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func runAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	var (
		compileCommands = fs.String("compile-commands", "", "Path to compile_commands.json")
		configID        = fs.String("config-id", "", "Identifier for the configuration")
		outputPath      = fs.String("out", "", "Destination JSON file")
		jobs            = fs.Int("jobs", 0, "Number of translation units to process in parallel (default: logical CPUs)")
	)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: finalyzer analyze [flags]\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	return analyze.Run(context.Background(), analyze.Options{
		CompileCommandsPath: *compileCommands,
		ConfigID:            *configID,
		OutputPath:          *outputPath,
		Jobs:                *jobs,
	})
}

func runMerge(args []string) error {
	fs := flag.NewFlagSet("merge", flag.ExitOnError)
	var outputPath = fs.String("out", "", "Destination Markdown file")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: finalyzer merge --out report.md report1.json [report2.json ...]\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	reportPaths := fs.Args()
	return merge.Run(merge.Options{
		OutputPath:  *outputPath,
		ReportPaths: reportPaths,
	})
}

func printUsage() {
	fmt.Println(`Finalyzer - analyze enums across Linux kernel configurations.

Usage:
  finalyzer analyze [flags]
  finalyzer merge [flags] report1.json [report2.json ...]

Use "finalyzer <command> --help" for more information about a command.`)
}
