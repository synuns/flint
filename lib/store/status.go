package store

const (
	StatusPending     = "pending"
	StatusActive      = "active"
	StatusInvalidated = "invalidated"
)

func StatusVocabulary() []string {
	return []string{StatusPending, StatusActive, StatusInvalidated}
}

func IsValidStatus(s string) bool {
	for _, v := range StatusVocabulary() {
		if s == v {
			return true
		}
	}
	return false
}
