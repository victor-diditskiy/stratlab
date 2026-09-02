package helper

type SymbolCode string

const (
	Futures = "@RTSX"
	Fund    = "@MISX"
)

func CreateSymbolByTicker(ticker string, code SymbolCode) string {
	return ticker + string(code)
}
