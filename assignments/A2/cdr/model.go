package cdr

type CDR struct {
	ID       string
	Caller   string
	Callee   string
	Duration int
}

type Summary struct {
	TotalRecords  int
	TotalDuration int
	ShortCalls    int
	LongCalls     int
}
