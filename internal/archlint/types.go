package archlint

type Rule struct {
	Dir   string
	Allow []string
}

type Violation struct {
	Path   string
	Import string
}
