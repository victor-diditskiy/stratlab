package tools

import "regexp"

var (
	tickerFindRegexp = regexp.MustCompile(`^([^@]+)@`)
)

func GetTickerFromSymbol(symbol string) string {
	// Регулярное выражение: захватывает все символы до первого символа @
	matches := tickerFindRegexp.FindStringSubmatch(symbol)

	if len(matches) > 1 {
		ticker := matches[1]
		return ticker
	}

	return ""
}
