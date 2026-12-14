package store

const (
	StatusPending     = "pending"
	StatusActive      = "active"
	StatusInvalidated = "invalidated"
	StatusHold        = "hold"
)

func StatusVocabulary() []string {
	return []string{StatusPending, StatusActive, StatusInvalidated, StatusHold}
}

func IsValidStatus(s string) bool {
	for _, v := range StatusVocabulary() {
		if s == v {
			return true
		}
	}
	return false
}
