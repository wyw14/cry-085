package platform

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
)

type IDGenerator interface{ NewID() string }
type RandomIDs struct{}

func (RandomIDs) NewID() string {
	var data [12]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "id-fallback"
	}
	return hex.EncodeToString(data[:])
}

type SequenceIDs struct {
	Prefix string
	Next   int64
}

func (s *SequenceIDs) NewID() string { s.Next++; return s.Prefix + "-" + strconv.FormatInt(s.Next, 10) }
