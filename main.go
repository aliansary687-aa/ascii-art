package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	//  use flag  or
	if len(os.Args) < 2 || len(os.Args) > 3 {
		log.Fatal("Usage: go run . \"text\" [standard|shadow|thinkertoy]")
	}

	input := os.Args[1]

	bannerType := "standard"

	if len(os.Args) == 3 {
		bannerType = os.Args[2]
	}

	var banner string

	switch bannerType {
	case "standard":
		banner = "standard.txt"
	case "shadow":
		banner = "shadow.txt"
	case "thinkertoy":
		banner = "thinkertoy.txt"
	default:
		log.Fatal("Invalid banner. Use: standard, shadow or thinkertoy")
	}

	lines, err := loadBanner(banner)
	if err != nil {
		log.Fatal(err)
	}
	if len(lines) != 855 {
		log.Fatalf("the banner not has 856 lines")

	}
	valid, badChar := validateInput(input, len(lines))
	if !valid {
		log.Fatalf("unsupported character: %q", badChar)
	}

	output := render(lines, input)

	fmt.Print(output)
}
