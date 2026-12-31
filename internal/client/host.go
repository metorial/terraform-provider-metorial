package client

import (
	"encoding/json"
	"math/big"
	"net/url"
	"regexp"
	"strings"
)

const (
	defaultHost    = "https://api.metorial.com"
	base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var keyWithHost = regexp.MustCompile(`^metorial_[a-z]+_[A-Za-z0-9]{60}([A-Za-z0-9]+)v[12]$`)

// hostOfKey reads the host that is part of a key. The SDK does the same, but only for its own
// endpoints: `Fetch` wants a complete address.
func hostOfKey(key string) string {
	match := keyWithHost.FindStringSubmatch(key)
	if match == nil {
		return defaultHost
	}

	value, base := new(big.Int), big.NewInt(62)
	for _, character := range match[1] {
		value.Mul(value, base)
		value.Add(value, big.NewInt(int64(strings.IndexRune(base62Alphabet, character))))
	}

	var config []string
	if json.Unmarshal(value.Bytes(), &config) != nil || len(config) != 2 {
		return defaultHost
	}

	parsed, err := url.Parse(config[0])
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return defaultHost
	}
	return strings.TrimRight(config[0], "/")
}
