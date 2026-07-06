package version

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// SetPackageJSONVersion returns package.json content with its top-level "version"
// field set to next. It rewrites only the version value's bytes, so key order,
// indentation, and any nested "version" key (such as a scripts.version lifecycle
// hook) are left untouched. It errors when there is no top-level version field.
func SetPackageJSONVersion(existing, next string) (string, error) {
	start, end, err := topLevelVersionSpan(existing)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return "", err
	}
	return existing[:start] + string(encoded) + existing[end:], nil
}

// topLevelVersionSpan returns the byte range of the top-level version value,
// including its surrounding quotes. It walks the JSON tokens tracking container
// depth and, within the root object, whether the next string is a key or a value,
// so a "version" that is a nested key or a string value is not mistaken for the
// top-level version field.
func topLevelVersionSpan(content string) (int, int, error) {
	dec := json.NewDecoder(strings.NewReader(content))

	depth := 0
	wantKey := false
	for {
		token, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return 0, 0, errors.New("package.json has no top-level version field")
		}
		if err != nil {
			return 0, 0, fmt.Errorf("parse package.json: %w", err)
		}

		if delim, ok := token.(json.Delim); ok {
			if delim == '{' || delim == '[' {
				depth++
			} else {
				depth--
			}
			// After a container opens or closes, the next token in the root object
			// is a key.
			wantKey = depth == 1
			continue
		}

		isRootKey := depth == 1 && wantKey
		wantKey = depth == 1 && !wantKey

		key, ok := token.(string)
		if !isRootKey || !ok || key != "version" {
			continue
		}
		return versionValueSpan(dec, content)
	}
}

// versionValueSpan reads the value token following the top-level version key and
// returns the byte range of its quoted string. The decoder's offset after the key
// and after the value bound the ": \"...\"" text; the value's opening quote is the
// first quote in that span.
func versionValueSpan(dec *json.Decoder, content string) (int, int, error) {
	afterKey := dec.InputOffset()
	if _, err := dec.Token(); err != nil {
		return 0, 0, fmt.Errorf("parse package.json version: %w", err)
	}
	afterValue := dec.InputOffset()

	openQuote := strings.IndexByte(content[afterKey:afterValue], '"')
	if openQuote < 0 {
		return 0, 0, errors.New("package.json version is not a string")
	}
	return int(afterKey) + openQuote, int(afterValue), nil
}
