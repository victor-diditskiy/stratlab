package store

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/google/uuid"
)

var testRunID = uuid.NewString()

// testFixturePrefix даёт каждой функции-тесту scope, независимый между процессами и повторами.
func testFixturePrefix(t testing.TB) string {
	t.Helper()
	rootTestName := strings.SplitN(t.Name(), "/", 2)[0]
	sum := sha256.Sum256([]byte(testRunID + "/" + rootTestName))
	return hex.EncodeToString(sum[:8])
}

func testFixtureInvocationPrefix(t testing.TB) string {
	t.Helper()
	sum := sha256.Sum256([]byte(testRunID + "/" + t.Name()))
	return hex.EncodeToString(sum[:8])
}

func testFixtureTicker(t testing.TB, prefix string) string {
	t.Helper()
	ticker := strings.ToUpper(prefix + testFixturePrefix(t)[:8])
	if len(ticker) > 12 {
		ticker = ticker[:12]
	}
	return ticker
}
