package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

type ID string

func NewID(prefix string) ID {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(fmt.Sprintf("generate id: %v", err))
	}
	prefix = strings.Trim(strings.ToLower(prefix), "- ")
	return ID(prefix + "-" + hex.EncodeToString(raw[:]))
}

func ParseID(value string) (ID, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 96 {
		return "", fmt.Errorf("%w: id length", ErrInvalidArgument)
	}
	for _, r := range value {
		if !(r == '-' || r == '_' || r == '.' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return "", fmt.Errorf("%w: invalid id %q", ErrInvalidArgument, value)
		}
	}
	return ID(value), nil
}

func (id ID) String() string { return string(id) }

func (id ID) Empty() bool { return strings.TrimSpace(string(id)) == "" }
