package fields

import (
	"testing"
)

func TestValidateCadastralNumber(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "ValidStandardMoscow",
			input:    "77:01:0001001:1234",
			expected: true,
		},
		{
			name:     "ValidShortDistrict",
			input:    "50:2:0040305:102",
			expected: true,
		},
		{
			name:     "ValidMinimalObjectNumber",
			input:    "02:04:123456:1",
			expected: true,
		},
		{
			name:     "ValidSevenDigitQuarter",
			input:    "47:14:1234567:89",
			expected: true,
		},
		{
			name:     "InvalidEmptyString",
			input:    "",
			expected: false,
		},
		{
			name:     "InvalidShortRegion",
			input:    "1:01:0001001:1",
			expected: false,
		},
		{
			name:     "InvalidShortQuarter",
			input:    "77:01:12345:1",
			expected: false,
		},
		{
			name:     "InvalidCharacters",
			input:    "AA:BB:CCCCCC:DD",
			expected: false,
		},
		{
			name:     "InvalidDelimiters",
			input:    "77-01-0001001-1234",
			expected: false,
		},
		{
			name:     "InvalidWithSpaces",
			input:    " 77:01:0001001:1234 ",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateCadastralNumber(tt.input)
			if result != tt.expected {
				t.Errorf("ValidateCadastralNumber(%q) = %v; want %v", tt.input, result, tt.expected)
			}
		})
	}
}
