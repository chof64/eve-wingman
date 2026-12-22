package app

import (
	laravel "go.laravel.com"

	"github.com/chof64/eve-wingman/routes/sde"
)

// Commands lists the application's console commands.
var Commands = []laravel.Command{
	&sde.EveSDEImport{},
}
