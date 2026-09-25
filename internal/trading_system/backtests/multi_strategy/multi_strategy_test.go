package multi_strategy

import (
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
	"time"
)

func TestDate(t *testing.T) {
	d := "2026-07-31 00:00:00 +0000 UTC"
	strings.Replace(d, " 00:00:00 +0000 UTC", "", 1)
	tm, err := time.Parse(time.RFC3339, d)
	require.NoError(t, err)
	println(tm.Format(time.RFC3339))
}
