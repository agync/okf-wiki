package main

import (
	"net/http"
	"strings"

	"github.com/agync/okf-wiki/internal/wiki"
)

// forwardedBase is the public URL of the local render base as a trusted proxy
// reports it, or "" when trust is off or the headers do not name a usable
// scheme and host. Nothing is guessed: without both, links stay paths.
func (s *mcpServer) forwardedBase(h http.Header) string {
	if !s.trustForwarded || len(s.specs) == 0 {
		return ""
	}
	proto, host := forwardedProtoHost(h)
	if !validForwardedHost(host) {
		return ""
	}
	prefix := firstValue(h.Get("X-Forwarded-Prefix"))
	if !validForwardedPrefix(prefix) {
		return ""
	}
	u, err := wiki.ParseBaseURL(proto + "://" + host + strings.TrimSuffix(prefix, "/") + s.specs[0].basePath)
	if err != nil {
		return ""
	}
	return u.String()
}

// forwardedProtoHost reads the first hop, the one nearest the client, from
// X-Forwarded-Host and -Proto, or from an RFC 7239 Forwarded header when no
// X-Forwarded-Host is set. The X-Forwarded pair comes first because common
// proxies such as Caddy overwrite it but pass a client's Forwarded header on.
func forwardedProtoHost(h http.Header) (proto, host string) {
	if xfh := h.Get("X-Forwarded-Host"); xfh != "" {
		return firstValue(h.Get("X-Forwarded-Proto")), firstValue(xfh)
	}
	if fwd := h.Get("Forwarded"); fwd != "" {
		first, _, _ := strings.Cut(fwd, ",")
		for _, pair := range strings.Split(first, ";") {
			key, value, ok := strings.Cut(strings.TrimSpace(pair), "=")
			if !ok {
				continue
			}
			value = strings.Trim(value, `"`)
			switch strings.ToLower(key) {
			case "proto":
				proto = value
			case "host":
				host = value
			}
		}
	}
	return proto, host
}

func firstValue(v string) string {
	first, _, _ := strings.Cut(v, ",")
	return strings.TrimSpace(first)
}

// validForwardedHost accepts a host name or address with an optional port and
// nothing else, so a header cannot smuggle a path, credentials or a second URL
// into a link.
func validForwardedHost(host string) bool {
	if host == "" {
		return false
	}
	for _, r := range host {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(".-_:[]", r)) {
			return false
		}
	}
	return true
}

// validForwardedPrefix accepts an empty prefix or a clean absolute path. A dot
// segment, literal or percent-encoded, would let the header move links outside
// the prefix it names.
func validForwardedPrefix(prefix string) bool {
	if prefix == "" {
		return true
	}
	if !strings.HasPrefix(prefix, "/") || strings.ContainsAny(prefix, "?#%\\ \t") || strings.Contains(prefix, "//") {
		return false
	}
	for _, seg := range strings.Split(prefix, "/") {
		if seg == "." || seg == ".." {
			return false
		}
	}
	return true
}
