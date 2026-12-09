package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strings"
)

// decodeJSONResponse accepts only JSON and does not include remote response
// content in errors. This prevents HTML error pages from being reported as
// successful API inventory responses.
func decodeJSONResponse(contentType string, body []byte, dest any) error {
	if len(bytes.TrimSpace(body)) == 0 {
		return errors.New("empty API response")
	}
	if contentType == "" {
		return errors.New("API response missing Content-Type")
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return errors.New("invalid API response Content-Type")
	}
	mediaType = strings.ToLower(mediaType)
	if mediaType == "text/html" || mediaType == "application/xhtml+xml" ||
		strings.HasPrefix(http.DetectContentType(body), "text/html") {
		return errors.New("HTML returned instead of API JSON")
	}
	if mediaType != "application/json" && !(strings.HasPrefix(mediaType, "application/") && strings.HasSuffix(mediaType, "+json")) {
		return errors.New("unexpected API response Content-Type")
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return errors.New("invalid API JSON")
	}
	return nil
}
