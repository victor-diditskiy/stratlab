package planner

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:generate go run go.uber.org/mock/mockgen -destination=mocks/parser_mock.go -package=mock_planner -source=parser.go

// DividendParser парсит HTML таблицу дивидендов
type DividendParser interface {
	// Parse парсит HTML и возвращает список дивидендов
	Parse(r io.Reader) ([]*ParsedDividend, error)
}

// ParsedDividend представляет спарсенный дивиденд
type ParsedDividend struct {
	Ticker          string
	CompanyName     string
	Amount          float64
	Currency        string
	CutOffDate      time.Time
	PaymentDate     *time.Time
	LastTradingDate *time.Time
	Quarter         string
}

// dividendParser реализация DividendParser
type dividendParser struct{}

// NewParser создает новый парсер
func NewParser() DividendParser {
	return &dividendParser{}
}

// Parse парсит HTML таблицу дивидендов
func (p *dividendParser) Parse(r io.Reader) ([]*ParsedDividend, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read content: %w", err)
	}

	html := string(content)

	// Find the table (classes can be in any order) - use (?s) for DOTALL to match across newlines
	tableRegex := regexp.MustCompile(`(?s)<table[^>]*class="[^"]*simple-little-table[^"]*trades-table[^"]*"[^>]*>(.*?)</table>`)
	tableMatch := tableRegex.FindStringSubmatch(html)
	if len(tableMatch) < 2 {
		return nil, fmt.Errorf("table not found")
	}
	tableContent := tableMatch[1]

	// Parse rows (skip header) - use (?s) for DOTALL to match across newlines
	// Use <tr[^>]*> to match tr with optional attributes
	rowRegex := regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	rows := rowRegex.FindAllStringSubmatch(tableContent, -1)

	if len(rows) < 2 {
		return nil, fmt.Errorf("no data rows found")
	}

	var dividends []*ParsedDividend

	// Skip header row (index 0)
	for i := 1; i < len(rows); i++ {
		row := rows[i][1]
		dividend, err := p.parseRow(row)
		if err != nil {
			continue // Skip invalid rows
		}
		dividends = append(dividends, dividend)
	}

	return dividends, nil
}

// parseRow парсит одну строку таблицы
func (p *dividendParser) parseRow(row string) (*ParsedDividend, error) {
	// Extract cells
	// Use (?s) for DOTALL to match across newlines, handle whitespace
	cellRegex := regexp.MustCompile(`(?s)\s*<td[^>]*>(.*?)</td>`)
	cells := cellRegex.FindAllStringSubmatch(row, -1)

	// Expected structure from smart-lab.ru:
	// Cell 0: Company name (text or link)
	// Cell 1: Ticker (plain text)
	// Cell 2: Quarter
	// Cell 3: Amount (in <strong> tag)
	// Cell 4: Yield (процент)
	// Cell 5: Empty
	// Cell 6: Cut-off date
	// Cell 7: Payment date
	// Cell 8: Last trading date
	// Cell 9+: Additional columns (ignore)

	if len(cells) < 7 {
		return nil, fmt.Errorf("invalid row: not enough cells")
	}

	// Cell 0: Company name
	companyName := extractText(cells[0][1])

	// Cell 1: Ticker (plain text)
	ticker := extractText(cells[1][1])
	if ticker == "" {
		return nil, fmt.Errorf("ticker not found")
	}

	// Cell 2: Quarter
	quarter := extractText(cells[2][1])

	// Cell 3: Amount (extract from <strong> tag if present)
	amount, err := p.parseAmount(extractText(cells[3][1]))
	if err != nil {
		return nil, fmt.Errorf("parse amount: %w", err)
	}

	// Cell 6: Cut-off date
	cutOffDate, err := p.parseDate(extractText(cells[6][1]))
	if err != nil {
		return nil, fmt.Errorf("parse cut_off_date: %w", err)
	}

	// Cell 7: Payment date (optional)
	var paymentDate *time.Time
	if text := extractText(cells[7][1]); text != "" && text != "-" {
		pd, err := p.parseDate(text)
		if err == nil {
			paymentDate = &pd
		}
	}

	// Cell 8: Last trading date (optional)
	var lastTradingDate *time.Time
	if text := extractText(cells[8][1]); text != "" && text != "-" {
	ltd, err := p.parseDate(text)
		if err == nil {
			lastTradingDate = &ltd
		}
	}

	return &ParsedDividend{
		Ticker:          ticker,
		CompanyName:     companyName,
		Amount:          amount,
		Currency:        "RUB",
		CutOffDate:      cutOffDate,
		PaymentDate:     paymentDate,
		LastTradingDate: lastTradingDate,
		Quarter:         quarter,
	}, nil
}

// extractText извлекает текст из HTML
func extractText(html string) string {
	// Remove all tags
	re := regexp.MustCompile(`<[^>]+>`)
	text := re.ReplaceAllString(html, "")
	// Decode HTML entities
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	// Trim whitespace
	text = strings.TrimSpace(text)
	return text
}

// extractTicker извлекает тикер из ссылки
func extractTicker(html string) string {
	// Match href="/q/TICKER/"
	re := regexp.MustCompile(`/q/([A-Z]+)/`)
	match := re.FindStringSubmatch(html)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

// parseDate парсит дату в формате DD.MM.YYYY
func (p *dividendParser) parseDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)

	// Try DD.MM.YYYY format
	formats := []string{
		"02.01.2006",
		"02.01.06",
	}

	for _, format := range formats {
		t, err := time.Parse(format, dateStr)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid date format: %s", dateStr)
}

// parseAmount парсит сумму дивиденда
func (p *dividendParser) parseAmount(amountStr string) (float64, error) {
	// Replace comma with dot for Russian format
	amountStr = strings.ReplaceAll(amountStr, ",", ".")
	// Remove whitespace and currency symbols
	re := regexp.MustCompile(`[^\d.]`)
	amountStr = re.ReplaceAllString(amountStr, "")

	if amountStr == "" {
		return 0, fmt.Errorf("empty amount")
	}

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parse amount: %w", err)
	}

	return amount, nil
}