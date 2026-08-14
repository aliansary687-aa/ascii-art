package main

import (
	"bufio"
	"os"
	"strings"
)

func loadBanner(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	lines := make([]string, 0, 855)

	scanner := bufio.NewScanner(file)

for scanner.Scan() {
		lines = append(lines, strings.TrimSuffix(scanner.Text(), "\r"))
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func getCharLines(lines []string, c rune) []string {
	// Calculate the start line index using the formula
	startLine := int((c-32))*9 + 1

	// Collect the next 8 lines starting from startLine
	endline := startLine + 7

	// Return them as a slice
	return lines[startLine : endline+1]
}

func render(banner []string, input string) string {
	input = strings.ReplaceAll(input, `\n`, "\n")

	parts := strings.Split(input, "\n")

	var result strings.Builder

	result.Grow(len(input) * 8 * 10)

	for i, part := range parts {
		if part == "" {
			if i < len(parts)-1 {
				result.WriteString("\n")
			}
			continue
		}

		for row := 0; row <= 7; row++ {
			for _, ch := range part {
				charLines := getCharLines(banner, ch)
				result.WriteString(charLines[row])
			}
			result.WriteString("\n")
		}
	}

	return result.String()
}

func validateInput(input string, lines []string) (bool, rune) {
	maxChar := (len(lines) / 9) + 32

	for _, ch := range input {
		// Allow real newlines (\n)
		if ch == '\n' {
			continue
		}

		// Reject characters outside printable ASCII range [32, maxChar]
		if ch < 32 || ch > rune(maxChar) {
			return false, ch
		}
	}
	return true, 0
}
