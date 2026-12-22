package main

import (
	laravel "go.laravel.com"

	"github.com/chof64/eve-wingman/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
