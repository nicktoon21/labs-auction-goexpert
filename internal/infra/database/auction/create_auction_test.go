package auction

import (
	"os"
	"testing"
	"time"
)

func TestAuctionIntervalFromEnv(t *testing.T) {
	// Testa diferentes valores de intervalo
	testCases := []struct {
		envValue    string
		expected    time.Duration
		description string
	}{
		{"5m", time.Minute * 5, "5 minutes"},
		{"1h", time.Hour, "1 hour"},
		{"30s", time.Second * 30, "30 seconds"},
		{"", time.Minute * 5, "default value"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			if tc.envValue != "" {
				os.Setenv("AUCTION_INTERVAL", tc.envValue)
			} else {
				os.Unsetenv("AUCTION_INTERVAL")
			}

			interval := getAuctionInterval()
			if interval != tc.expected {
				t.Errorf("Expected interval %v, got %v", tc.expected, interval)
			}
		})
	}
}

func TestAuctionIntervalParsing(t *testing.T) {
	// Testa parsing de diferentes formatos de tempo
	testCases := []struct {
		input       string
		shouldError bool
		description string
	}{
		{"5m", false, "5 minutes"},
		{"1h30m", false, "1 hour 30 minutes"},
		{"30s", false, "30 seconds"},
		{"invalid", true, "invalid format"},
		{"", false, "empty string (uses default)"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			os.Setenv("AUCTION_INTERVAL", tc.input)

			interval := getAuctionInterval()

			if tc.shouldError {
				// Para entradas inválidas, deve usar o valor padrão
				if interval != time.Minute*5 {
					t.Errorf("Expected default interval for invalid input, got %v", interval)
				}
			} else if tc.input != "" {
				// Para entradas válidas, deve fazer o parsing correto
				expected, _ := time.ParseDuration(tc.input)
				if interval != expected {
					t.Errorf("Expected %v, got %v", expected, interval)
				}
			}
		})
	}
}

func TestDefaultInterval(t *testing.T) {
	// Remove a variável de ambiente para testar o valor padrão
	os.Unsetenv("AUCTION_INTERVAL")

	interval := getAuctionInterval()
	expected := time.Minute * 5

	if interval != expected {
		t.Errorf("Expected default interval %v, got %v", expected, interval)
	}
}
