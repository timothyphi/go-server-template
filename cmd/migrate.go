package cmd

import (
	"flag"
	"fmt"
)

func runMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)

	direction := fs.String("direction", "up", "migration direction: up or down")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// TODO: implement your migration logic here.
	fmt.Printf("running migrations: direction=%s\n", *direction)

	return nil
}
