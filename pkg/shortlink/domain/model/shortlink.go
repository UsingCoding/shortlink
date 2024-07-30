package model

import stderrors "errors"

var ErrShortLinkNotFound = stderrors.New("short link not found")

type ShortLink struct {
	ID              int64
	Token           string
	Destination     string
	DestinationHash []byte
}

type ShortLinkSpecification struct {
	ID              *int64
	DestinationHash *[]byte
	Token           *string
}

type ShortLinkRepository interface {
	NextID() (int64, error)
	Store(shortLink ShortLink) error
	Find(spec ShortLinkSpecification) (*ShortLink, error)
	Remove(id int64) error
}
