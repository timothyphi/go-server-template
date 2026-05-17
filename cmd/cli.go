package cmd

import (
	"embed"
	"flag"
	"fmt"
	"os"
)

// Execute is the entry point for all CLI commands.
// It parses the first argument as a subcommand and delegates accordingly.
func Execute(args []string, queryFS embed.FS) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "serve":
		return runServe(args[1:], queryFS)
	case "migrate":
		return runMigrate(args[1:])
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n\n", args[0])
		printUsage()
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printUsage() {
	fmt.Println(`Usage: app <command> [flags]

Commands:
  serve     Start the HTTP server
  migrate   Run database migrations

	help | -h | --help
	          prints this help menu`)
	flag.PrintDefaults()
}
