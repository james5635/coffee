package repository

import (
	"os"
	"testing"

	"github.com/james5635/coffee/backend/testutil"
)

// TestMain stops the shared PostgreSQL test container after the suite.
func TestMain(m *testing.M) {
	code := m.Run()
	testutil.Terminate()
	os.Exit(code)
}
