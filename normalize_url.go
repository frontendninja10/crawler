package main

import (
	"fmt"
	"net/url"
	"strings"
)

func normalizeUrl(input string) (string, error) {
	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("couldn't parse URL: %w", err)
	}

	res := u.Host + u.Path

	res = strings.ToLower(res)
	res = strings.TrimRight(res, "/")

	return res, nil
}
