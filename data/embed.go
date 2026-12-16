package data

import _ "embed"

//go:embed seed.jsonl
var seedJSONL []byte

func SeedJSONL() []byte { return seedJSONL }

//go:embed bench_corpus.jsonl
var benchCorpusJSONL string

func BenchCorpusJSONL() string { return benchCorpusJSONL }
