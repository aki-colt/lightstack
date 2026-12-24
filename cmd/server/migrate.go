package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/aki-colt/lightstack/internal/app"
)

func offline(command string, args []string) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	var m app.Migration
	flags.StringVar(&m.Media, "media", "", "frozen media root")
	ctx := context.Background()
	if command == "inventory" {
		out := flags.String("out", "", "new private JSON inventory outside media")
		prefix := flags.String("prefix", "", "optional legacy @NAS namespace prefix")
		if flags.Parse(args) != nil || flags.NArg() != 0 || m.Media == "" || *out == "" {
			return 2
		}
		if app.Inventory(ctx, m.Media, *prefix, *out) != nil {
			fmt.Fprintln(os.Stderr, "inventory failed: use frozen Linux media and a new output outside it")
			return 1
		}
		return 0
	}
	flags.StringVar(&m.Legacy, "legacy", "", "isolated record.json copy")
	flags.StringVar(&m.Inventory, "inventory", "", "frozen inventory JSON")
	flags.StringVar(&m.State, "state", "", "new SQLite database outside media")
	flags.StringVar(&m.Account, "account", "", "owner of imported private state")
	flags.StringVar(&m.Apply, "apply", "", "reviewed preview fingerprint")
	flags.BoolVar(&m.AllowPartial, "allow-partial", false, "allow reported omissions")
	if flags.Parse(args) != nil || flags.NArg() != 0 {
		return 2
	}
	report, e := app.Migrate(ctx, m)
	if report.Fingerprint != "" {
		if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
			return 1
		}
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, "migration stopped: check copied inputs, new destination, review fingerprint and omissions")
		return 1
	}
	return 0
}
