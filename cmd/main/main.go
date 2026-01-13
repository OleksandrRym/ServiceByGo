package main

import (
	"awesomeProject3/internal/pkg/app"
	"fmt"
)

func main() {

	a, err := app.New()
	if err != nil {
		fmt.Print("Error init")
	}
	err = a.Run()
	if err != nil {
		fmt.Print("Error run")
	}
}
