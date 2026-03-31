package trading_system

import (
	"github.com/stretchr/testify/assert"
	"log"
	"os"
	"testing"
)

// TestMain runs before all tests and handles setup/teardown
func TestMain(m *testing.M) {
	var err error

	// Setup test database
	testDB, err = SetupTestDB()
	if err != nil {
		log.Fatalf("Failed to setup test database: %v", err)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	if err := CleanupTestDB(testDB); err != nil {
		log.Printf("Failed to cleanup test database: %v", err)
	}

	os.Exit(code)
}

func Test1(t *testing.T) {
	println("test")
}

// In your test file
func TestCoreWorkflow(t *testing.T) {
	// Get test database connection
	db := GetTestDB()
	helper := NewDBHelper(db)

	// Insert test data
	err := helper.InsertSecurity("AAPL", "stock", "common", "Apple Inc.")
	assert.NoError(t, err)

	// Verify security exists
	exists, err := helper.SecurityExists("AAPL")
	assert.NoError(t, err)
	assert.True(t, exists)
}
