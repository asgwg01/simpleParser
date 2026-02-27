package models

import (
	"net/url"
	"time"
)

type ParsingStatus uint16

const (
	StatusNone ParsingStatus = iota
	StatusRunning
	StatusFinished
)

type Parsing struct {
	Id        int64
	Status    ParsingStatus
	URL       url.URL
	Category  string
	StartDate time.Time
	EndDate   time.Time
}
