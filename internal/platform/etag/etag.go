package etag

import (
	"crypto/sha1"
	"encoding/hex"
)

func WeakFromIDs[T any](items []T, idFn func(T) int64) string {
	h := sha1.New()
	for _, it := range items {
		id := idFn(it)
		var b [8]byte
		for i := range 8 {
			b[i] = byte(id >> (8 * i))
		}
		_, _ = h.Write(b[:])
	}
	return `W/"` + hex.EncodeToString(h.Sum(nil)) + `"`
}

func WeakFromInt64s(ids ...int64) string {
	h := sha1.New()
	for _, id := range ids {
		var b [8]byte
		for i := range 8 {
			b[i] = byte(id >> (8 * i))
		}
		_, _ = h.Write(b[:])
	}
	return `W/"` + hex.EncodeToString(h.Sum(nil)) + `"`
}
