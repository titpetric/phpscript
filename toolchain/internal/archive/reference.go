// Package archive fetches and unpacks application archives.
package archive

import (
	"errors"
	"net/url"
	"strings"
)

// Reference strips the scheme, parameters and archive extension from a URL.
func Reference(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if parsed.Host == "" {
		return "", errors.New("archive URL names no host: " + raw)
	}
	path := strings.TrimSuffix(parsed.Path, "/")
	for _, ext := range []string{".tar.gz", ".tgz", ".tar"} {
		if strings.HasSuffix(path, ext) {
			path = strings.TrimSuffix(path, ext)
			break
		}
	}
	return parsed.Host + path, nil
}
