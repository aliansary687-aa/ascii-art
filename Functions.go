package main

import (
	"bufio"
	"os"
	"strings"
)

func loadBanner(filename string) ([]string, error) {
	// vlidate the input is 856
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	lines := make([]string, 0, 855)

	scanner := bufio.NewScanner(file) // limtes = ?????
	//64 KiB = 64 × 1024 = 65,536 bytes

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
	// add start line > 1
	// Collect the next 8 lines starting from startLine
	endline := startLine + 7

	// Return them as a slice
	return lines[startLine : endline+1]
}

func render(banner []string, input string) string {
	input = strings.ReplaceAll(input, `\n`, "\n")

	parts := strings.Split(input, "\n")

	var result strings.Builder

	result.Grow(len(input) * 8 * 10) //deep more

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
			if row < 7 {
				result.WriteString("\n")
			}
		}
	}

	return result.String()
}

// not pass lines just pass len(lines) only
func validateInput(input string, n int) (bool, rune) {
	//maxChar := (n / 9) + 32 // to neglect 127

	for _, ch := range input {
		// Allow real newlines (\n)
		if ch == '\n' { // ascii is 10
			continue
		}

		// Reject characters outside printable ASCII range [32, maxChar]
		if ch < 32 || ch >= 127 {
			return false, ch
		}
	}
	return true, 0
}
