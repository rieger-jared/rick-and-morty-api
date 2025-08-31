package httpx

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SetPageLinks sets RFC 8288 Link headers for pagination using offset/limit.
func SetPageLinks(w http.ResponseWriter, base string, offset, limit, total int, q url.Values) {
	if limit <= 0 {
		return
	}
	// Ensure we don't mutate caller's values
	clone := url.Values{}
	for k, v := range q {
		vv := make([]string, len(v))
		copy(vv, v)
		clone[k] = vv
	}

	build := func(o int) string {
		clone.Set("offset", strconv.Itoa(o))
		clone.Set("limit", strconv.Itoa(limit))
		var sb strings.Builder
		sb.WriteString(base)
		if enc := clone.Encode(); enc != "" {
			if strings.Contains(base, "?") {
				sb.WriteByte('&')
			} else {
				sb.WriteByte('?')
			}
			sb.WriteString(enc)
		}
		return sb.String()
	}

	var links []string

	// first
	if total > 0 && offset > 0 {
		links = append(links, "<"+build(0)+">; rel=\"first\"")
	}
	// prev
	if offset > 0 {
		prev := offset - limit
		if prev < 0 {
			prev = 0
		}
		links = append(links, "<"+build(prev)+">; rel=\"prev\"")
	}
	// next
	next := offset + limit
	if next < total {
		links = append(links, "<"+build(next)+">; rel=\"next\"")
	}
	// last
	if total > 0 {
		lastOffset := total - (total % limit)
		if total%limit == 0 {
			lastOffset = total - limit
			if lastOffset < 0 {
				lastOffset = 0
			}
		}
		if lastOffset >= 0 {
			links = append(links, "<"+build(lastOffset)+">; rel=\"last\"")
		}
	}

	if len(links) > 0 {
		w.Header().Set("Link", strings.Join(links, ", "))
	}
}
