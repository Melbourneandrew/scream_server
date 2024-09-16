package tests

import (
	"os"
	"testing"
)

// loaded before any test
func TestMain(m *testing.M) {
	// Run the tests
	code := m.Run()

	// Exit with the test code
	os.Exit(code)
}
