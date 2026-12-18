package query

const RankPendingPenalty = 1.0

func rankPendingPenalty(rows [][]any) []float64 {
	penalties := make([]float64, len(rows))
	idx := readColumnIndexOf("status")
	if idx < 0 {
		return penalties
	}
	for i, row := range rows {
		if idx >= len(row) {
			continue
		}
		if s, ok := row[idx].(string); ok && s == "pending" {
			penalties[i] = RankPendingPenalty
		}
	}
	return penalties
}
