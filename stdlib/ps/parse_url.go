package ps

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
)

// parseURLError reports a rejected component identifier under ValueError.
type parseURLError struct {
	message string
}

func (e *parseURLError) Error() string { return e.message }

func (e *parseURLError) ThrowableClass() string { return "ValueError" }

type parsedURL struct {
	scheme, host, user, pass, path, query, fragment string
	port                                            int64
	hasScheme, hasHost, hasPort                     bool
	hasUser, hasPass, hasPath                       bool
	hasQuery, hasFragment                           bool
}

func phpParseURL(rawURL string, component ...any) (any, error) {
	parsed, ok := parseURL(rawURL)
	if !ok {
		return false, nil
	}
	if len(component) == 0 || component[0] == nil {
		return parsed.array(), nil
	}
	which := phpval.Int(component[0])
	if which > 7 {
		return nil, &parseURLError{message: fmt.Sprintf("parse_url(): Argument #2 ($component) must be a valid URL component identifier, %d given", which)}
	}
	if which < 0 {
		return parsed.array(), nil
	}
	switch which {
	case 0:
		if parsed.hasScheme {
			return parsed.scheme, nil
		}
	case 1:
		if parsed.hasHost {
			return parsed.host, nil
		}
	case 2:
		if parsed.hasPort {
			return parsed.port, nil
		}
	case 3:
		if parsed.hasUser {
			return parsed.user, nil
		}
	case 4:
		if parsed.hasPass {
			return parsed.pass, nil
		}
	case 5:
		if parsed.hasPath {
			return parsed.path, nil
		}
	case 6:
		if parsed.hasQuery {
			return parsed.query, nil
		}
	case 7:
		if parsed.hasFragment {
			return parsed.fragment, nil
		}
	}
	return nil, nil
}

func (u parsedURL) array() *model.Array {
	out := model.NewArraySize(8)
	if u.hasScheme {
		out.Set("scheme", u.scheme)
	}
	if u.hasHost {
		out.Set("host", u.host)
	}
	if u.hasPort {
		out.Set("port", u.port)
	}
	if u.hasUser {
		out.Set("user", u.user)
	}
	if u.hasPass {
		out.Set("pass", u.pass)
	}
	if u.hasPath {
		out.Set("path", u.path)
	}
	if u.hasQuery {
		out.Set("query", u.query)
	}
	if u.hasFragment {
		out.Set("fragment", u.fragment)
	}
	return out
}

func parseURL(raw string) (parsedURL, bool) {
	var u parsedURL
	rest := raw
	authority := ""
	hasAuthority := false
	base := rest

	if strings.HasPrefix(rest, "//") {
		authority = rest[2:]
		hasAuthority = true
		base = ""
	} else if colon := colonBeforeDelimiter(rest); colon > 0 && isSchemePrefix(rest[:colon]) {
		prefix, after := rest[:colon], rest[colon+1:]
		switch {
		case strings.HasPrefix(after, "//"):
			u.scheme, u.hasScheme = prefix, true
			authority = after[2:]
			hasAuthority = true
			base = ""
		case isDigitsUntilDelimiter(after):
			authority = rest
			hasAuthority = true
			base = ""
		default:
			u.scheme, u.hasScheme = prefix, true
			base = after
		}
	}

	remainder := base
	if hasAuthority {
		if cut := strings.IndexAny(authority, "/?#"); cut >= 0 {
			remainder = authority[cut:]
			authority = authority[:cut]
		}
		if !parseURLAuthority(authority, &u) {
			return parsedURL{}, false
		}
	}

	parseURLPath(remainder, &u, hasAuthority)
	return u, true
}

func parseURLAuthority(authority string, u *parsedURL) bool {
	if authority == "" {
		return false
	}
	hostport := authority
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		userinfo := authority[:at]
		hostport = authority[at+1:]
		u.hasUser = true
		if colon := strings.IndexByte(userinfo, ':'); colon >= 0 {
			u.user, u.pass = userinfo[:colon], userinfo[colon+1:]
			u.hasPass = true
		} else {
			u.user = userinfo
		}
	}

	host := hostport
	portText := ""
	hasPort := false
	if strings.HasPrefix(hostport, "[") {
		if close := strings.IndexByte(hostport, ']'); close >= 0 {
			switch {
			case close == len(hostport)-1:
				host = hostport
			case close+1 < len(hostport) && hostport[close+1] == ':':
				host = hostport[:close+1]
				portText, hasPort = hostport[close+2:], true
			default:
				if colon := strings.LastIndexByte(hostport, ':'); colon >= 0 {
					host, portText, hasPort = hostport[:colon], hostport[colon+1:], true
				}
			}
		} else if colon := strings.LastIndexByte(hostport, ':'); colon >= 0 {
			host, portText, hasPort = hostport[:colon], hostport[colon+1:], true
		}
	} else if colon := strings.LastIndexByte(hostport, ':'); colon >= 0 {
		host, portText, hasPort = hostport[:colon], hostport[colon+1:], true
	}
	if host == "" {
		return false
	}
	u.host, u.hasHost = host, true

	if hasPort && strings.TrimSpace(portText) != "" {
		port, ok := parseURLPort(portText)
		if !ok {
			return false
		}
		u.port, u.hasPort = port, true
	}
	return true
}

func parseURLPort(text string) (int64, bool) {
	text = strings.TrimLeft(text, " \t\n\r\v\f")
	sign := int64(1)
	if text != "" && (text[0] == '+' || text[0] == '-') {
		if text[0] == '-' {
			sign = -1
		}
		text = text[1:]
	}
	digits := 0
	for digits < len(text) && text[digits] >= '0' && text[digits] <= '9' {
		digits++
	}
	if digits == 0 {
		return 0, false
	}
	port, err := strconv.ParseInt(text[:digits], 10, 64)
	if err != nil {
		return 0, false
	}
	port *= sign
	if port < 0 || port > 65535 {
		return 0, false
	}
	return port, true
}

func isSchemePrefix(prefix string) bool {
	if prefix == "" {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		c := prefix[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		if c != '+' && c != '.' && c != '-' {
			return false
		}
	}
	return true
}

func parseURLPath(remainder string, u *parsedURL, hasAuthority bool) {
	pathPart := remainder
	if hash := strings.IndexByte(pathPart, '#'); hash >= 0 {
		u.fragment, u.hasFragment = pathPart[hash+1:], true
		pathPart = pathPart[:hash]
	}
	if question := strings.IndexByte(pathPart, '?'); question >= 0 {
		u.query, u.hasQuery = pathPart[question+1:], true
		pathPart = pathPart[:question]
	}
	u.path = pathPart
	u.hasPath = pathPart != "" || (!hasAuthority && !u.hasScheme && !u.hasQuery && !u.hasFragment)
}

func colonBeforeDelimiter(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ':':
			return i
		case '/', '?', '#':
			return -1
		}
	}
	return -1
}

func isDigitsUntilDelimiter(s string) bool {
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
