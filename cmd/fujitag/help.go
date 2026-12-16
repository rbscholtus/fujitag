package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// parseFlags parses a command's flags. For -h it prints the command's help
// with the everyday flags, for -help-all with all of them, and returns true:
// there is nothing left to do. A nil everyday means there are no others.
func parseFlags(fs *flag.FlagSet, args []string, help string, everyday []string, stdout io.Writer) (bool, error) {
	var flags []*flag.Flag
	fs.VisitAll(func(f *flag.Flag) { flags = append(flags, f) })
	helpAll := fs.Bool("help-all", false, "show all flags")

	fs.SetOutput(io.Discard) // the flag package would print errors and all flags itself
	err := fs.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp) || (err == nil && *helpAll):
		printHelp(stdout, fs.Name(), help, flags, everyday, err == nil)
		return true, nil
	case err != nil:
		return false, fmt.Errorf("%s: %w (run \"fujitag %s -h\" for help)", fs.Name(), err, fs.Name())
	}
	return false, nil
}

func printHelp(w io.Writer, command, help string, flags []*flag.Flag, everyday []string, all bool) {
	common, advanced := flags, []*flag.Flag(nil)
	if everyday != nil {
		common = nil
		for _, name := range everyday {
			common = append(common, flags[slices.IndexFunc(flags, func(f *flag.Flag) bool { return f.Name == name })])
		}
		for _, f := range flags {
			if !slices.Contains(everyday, f.Name) {
				advanced = append(advanced, f)
			}
		}
	}
	fmt.Fprintf(w, "%s\nFlags:\n", help)
	printFlags(w, common)
	switch {
	case len(advanced) == 0:
	case all:
		fmt.Fprint(w, "\nAdvanced flags:\n")
		printFlags(w, advanced)
	default:
		fmt.Fprintf(w, "\nAll flags: fujitag %s -help-all\n", command)
	}
}

// printFlags prints one line per flag: its name, value and description.
func printFlags(w io.Writer, flags []*flag.Flag) {
	names := make([]string, len(flags))
	width := 0
	for i, f := range flags {
		value, _ := flag.UnquoteUsage(f)
		names[i] = strings.TrimSpace("-" + f.Name + " " + value)
		width = max(width, len(names[i]))
	}
	home, _ := os.UserHomeDir()
	for i, f := range flags {
		_, usage := flag.UnquoteUsage(f)
		if d := f.DefValue; d != "" && d != "false" && d != "0" {
			if rest, ok := strings.CutPrefix(d, home+string(os.PathSeparator)); ok && home != "" {
				d = "~/" + rest
			}
			usage += " (default " + d + ")"
		}
		fmt.Fprintf(w, "  %-*s  %s\n", width, names[i], usage)
	}
}
