package domain

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
)

type cursor struct {
	Offset   int64  `json:"offset"`
	Checksum string `json:"checksum"`
}

func fingerprint(query string) string {
	sum := sha256.Sum256([]byte(query))
	return hex.EncodeToString(sum[:8])
}

func EncodeCursor(offset int64, query string) string {
	data, _ := json.Marshal(cursor{Offset: offset, Checksum: fingerprint(query)})
	return base64.RawURLEncoding.EncodeToString(data)
}

func DecodeCursor(text, query string) (int64, error) {
	if text == "" {
		return 0, nil
	}
	var c cursor
	data, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil || json.Unmarshal(data, &c) != nil || c.Offset < 0 || c.Checksum != fingerprint(query) {
		return 0, Reason{Kind: ErrCursor, Message: "The cursor is malformed or was issued for other filters, sort, search or limit; start again from the first page"}
	}
	return c.Offset, nil
}
