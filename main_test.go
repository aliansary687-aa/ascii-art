package main

import (
	"strings"
	"testing"
)

// ==================== 1. TestLoadBanner ====================

func TestLoadBanner(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		wantErr  bool
	}{
		{"valid standard file", "standard.txt", false},
		{"missing file error", "non_existent.txt", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadBanner(tt.filename)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for file %q, got nil", tt.filename)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for file %q: %v", tt.filename, err)
			}
		})
	}
}

// ==================== 2. TestRenderIntegration ====================

func TestRenderIntegration(t *testing.T) {
	lines, err := loadBanner("standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard.txt: %v", err)
	}

	tests := []struct {
		name  string
		input string
	}{
		{"empty input", ""},
		{"only newline", "\\n"},
		{"simple hello", "Hello"},
		{"mixed case HeLlO", "HeLlO"},
		{"hello with space", "Hello There"},
		{"numbers and symbols", "1Hello 2There"},
		{"brackets and symbols", "{Hello There}"},
		{"newline separator", "Hello\\nThere"},
		{"multiple newlines", "Hello\\n\\nThere"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := render(lines, tt.input)

			if tt.input == "" {
				if result != "\n" && result != "" {
				}
			} else {
				if result == "" {
					t.Errorf("expected rendered output for input %q, got empty string", tt.input)
				}
			}
		})
	}
}

// ==================== 3. TestValidateInput ====================

func TestValidateInput(t *testing.T) {
	lines, err := loadBanner("standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard.txt: %v", err)
	}

	tests := []struct {
		name    string
		input   string
		isValid bool
		badChar rune
	}{
		{"standard ASCII text", "Hello World", true, 0},
		{"digits and symbols", "123!@#$%", true, 0},
		{"escaped newlines", "Hello\\nThere", true, 0},
		{"empty string", "", true, 0},
		{"arabic characters not allowed", "مرحبا", false, 'م'},
		{"emoji not allowed", "Hello😊", false, '😊'},
		{"tab character not allowed", "Hello\tWorld", false, '\t'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, badChar := validateInput(tt.input, lines)

			if valid != tt.isValid {
				t.Errorf("expected validity %v for %q, got %v", tt.isValid, tt.input, valid)
			}

			if badChar != tt.badChar {
				t.Errorf("expected bad character %q, got %q", tt.badChar, badChar)
			}
		})
	}
}

// ==================== 4. TestGetCharLines ====================

func TestGetCharLines(t *testing.T) {
	lines, err := loadBanner("standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard.txt: %v", err)
	}

	charLines := getCharLines(lines, 'A')
	if len(charLines) != 8 {
		t.Errorf("expected 8 lines for character 'A', got %d", len(charLines))
	}
}

// ==================== 5. TestRenderLine ====================

func TestRenderLine(t *testing.T) {
	lines, err := loadBanner("standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard.txt: %v", err)
	}

	res := renderLine(lines, "A")
	rows := strings.Split(strings.TrimSuffix(res, "\n"), "\n")
	if len(rows) != 8 {
		t.Errorf("expected 8 rows for single line render of 'A', got %d", len(rows))
	}
}
