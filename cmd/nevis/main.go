package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "nevis:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("nevis", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	showVersion := flags.Bool("version", false, "Print version information")

	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: nevis [options] [files...]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Options:")

		flags.VisitAll(func(f *flag.Flag) {
			fmt.Fprintf(stderr, "  -%s\n        %s\n", f.Name, f.Usage)
		})
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if *showVersion {
		fmt.Fprintf(stdout, "nevis version %s\n", version)
		return nil
	}

	files := flags.Args()

	if len(files) == 0 {
		fmt.Fprintln(stdout, "Nevis: no files specified")
		return nil
	}

	for _, file := range files {
		fmt.Fprintln(stdout, file)
	}

	return nil
}
