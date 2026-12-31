package portfolio

// HistoryDateLayout is the layout of HistoryPoint.Date.
const HistoryDateLayout = "2006-01-02"

// HistoryPoint is a daily record of a portfolio's market value and the net
// money put into it (buys minus sale proceeds, plus cost corrections).
type HistoryPoint struct {
	Date        string  `json:"date"`
	Value       float64 `json:"value"`
	Contributed float64 `json:"contributed"`
}
