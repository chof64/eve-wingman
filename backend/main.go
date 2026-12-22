package main

import (
	laravel "go.laravel.com"

	"github.com/chof64/eve-wingman/app"
)

func main() {
	laravel.Run(app.Options())
}
