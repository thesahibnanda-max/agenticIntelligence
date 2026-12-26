package logfile

type Position struct {
	Offset     int64  `json:"offset"`
	HeadLength int64  `json:"head_length"`
	HeadHash   string `json:"head_hash"`
	ModifiedAt int64  `json:"modified_at"`
}

type ReadParams struct {
	Path     string
	Position Position
	Handle   func(line []byte) (keepReading bool)
}

type ReadResult struct {
	Position     Position
	WasReplaced  bool
	HasMore      bool
	SkippedLines uint
}
