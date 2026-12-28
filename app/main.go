package main

import (
	"banking-architecture/bootstrap"
	"go.laravel.com"
)

func main() {
	laravel.Run(bootstrap.Options())
}
