package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"github.com/chof64/eve-wingman/features/sde"
)

// EveSDEImport loads EVE static data from a Fuzzwork SQLite dump.
type EveSDEImport struct{}

func (*EveSDEImport) Name() string { return "eve:sde-import" }
func (*EveSDEImport) Description() string {
	return "Import EVE static data from a Fuzzwork SQLite dump"
}

func (*EveSDEImport) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "dump", Description: "Path to the sqlite-latest.sqlite dump file", Required: true},
	}
}

func (*EveSDEImport) Run(ctx context.Context, c *console.Console) error {
	counts, err := sde.Import(ctx, c.Args[0], func(table string, rows int) {
		c.Linef("%s: %d rows", table, rows)
	})
	if err != nil {
		return err
	}

	total := 0
	for _, rows := range counts {
		total += rows
	}
	c.Infof("Imported %d static rows.", total)

	return nil
}
