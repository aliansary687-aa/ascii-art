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
	// Each printable character takes nine lines in the banner file: a blank
	// separator line, then its eight rows of glyph. Printable ASCII starts at
	// 32, so the glyph for c begins one line after (c-32)*9.
	startLine := int((c-32))*9 + 1
	endline := startLine + 7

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
			if row < 7 {
				result.WriteString("\n")
			}
		}
	}

	return result.String()
}

func validateInput(input string) (bool, rune) {
	for _, ch := range input {
		// Real newlines are allowed; the banner files only cover printable
		// ASCII, 32 to 126.
		if ch == '\n' {
			continue
		}

		if ch < 32 || ch >= 127 {
			return false, ch
		}
	}
	return true, 0
}
