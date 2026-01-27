package main

import (
	"os"

	"github.com/Racuwcka/service-courier/internal/app"
)

func main() {
	code := app.NewApp()
	os.Exit(code)
}
