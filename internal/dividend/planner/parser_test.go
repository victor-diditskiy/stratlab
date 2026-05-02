package planner

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser_Parse_HappyPath(t *testing.T) {
	testDataPath := filepath.Join("testdata", "dividends.html")
	htmlContent, err := os.ReadFile(testDataPath)
	require.NoError(t, err)

	parser := NewParser()
	dividends, err := parser.Parse(bytes.NewReader(htmlContent))
	require.NoError(t, err)

	// Total 29 dividends in test file
	require.Len(t, dividends, 29)

	// Check first dividend (LKOH)
	assert.Equal(t, "LKOH", dividends[0].Ticker)
	assert.Equal(t, "ЛУКОЙЛ", dividends[0].CompanyName)
	assert.Equal(t, 278.0, dividends[0].Amount)
	assert.Equal(t, "RUB", dividends[0].Currency)
	assert.Equal(t, time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), dividends[0].CutOffDate)
	require.NotNil(t, dividends[0].PaymentDate)
	assert.Equal(t, time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC), *dividends[0].PaymentDate)
	require.NotNil(t, dividends[0].LastTradingDate)
	assert.Equal(t, time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC), *dividends[0].LastTradingDate)
	assert.Equal(t, "4кв 2025", dividends[0].Quarter)

	// Check second dividend (TTLK)
	assert.Equal(t, "TTLK", dividends[1].Ticker)
	assert.Equal(t, "Таттел. ао", dividends[1].CompanyName)
}

func TestParser_Parse_EmptyTable(t *testing.T) {
	html := `<html><body><table class="simple-little-table trades-table"><tr><th>Header</th></tr></table></body></html>`

	parser := NewParser()
	_, err := parser.Parse(bytes.NewReader([]byte(html)))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no data rows")
}

func TestParser_Parse_TableNotFound(t *testing.T) {
	html := `<html><body><p>No table here</p></body></html>`

	parser := NewParser()
	_, err := parser.Parse(bytes.NewReader([]byte(html)))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "table not found")
}

func TestParser_parseDate(t *testing.T) {
	parser := &dividendParser{}

	tests := []struct {
		name    string
		dateStr string
		want    time.Time
		wantErr bool
	}{
		{"DD.MM.YYYY format", "15.06.2026", time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), false},
		{"DD.MM.YY format", "15.06.26", time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), false},
		{"invalid format", "2026-06-15", time.Time{}, true},
		{"empty string", "", time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.parseDate(tt.dateStr)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestParser_parseAmount(t *testing.T) {
	parser := &dividendParser{}

	tests := []struct {
		name    string
		amount  string
		want    float64
		wantErr bool
	}{
		{"Russian format", "278,50", 278.50, false},
		{"English format", "278.50", 278.50, false},
		{"With spaces", "1 234.56", 1234.56, false},
		{"Empty", "", 0, true},
		{"Invalid", "abc", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.parseAmount(tt.amount)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func Test_extractTicker(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{"valid ticker", `<a href="/q/LKOH/">LKOH</a>`, "LKOH"},
		{"ticker in middle", `<td><a href="/q/SBER/">SBER</a></td>`, "SBER"},
		{"no ticker", `<a href="/company/lkoh">LKOH</a>`, ""},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractTicker(tt.html)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_extractText(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{"simple text", `<td>Hello</td>`, "Hello"},
		{"with nbsp", `<td>Hello&nbsp;World</td>`, "Hello World"},
		{"with tags", `<td><b>Bold</b> text</td>`, "Bold text"},
		{"empty", `<td></td>`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractText(tt.html)
			assert.Equal(t, tt.want, got)
		})
	}
}
