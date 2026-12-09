package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html/charset"
)

const maxPageBytes = 2 << 20
const maxDecodedBytes = 3 * maxPageBytes

// Token positions and occurrence counts refer to this GET response only.
type PageAnalysis struct {
	Source       string        `json:"source"`
	Method       string        `json:"method"`
	Status       int           `json:"status"`
	MediaType    string        `json:"media_type,omitempty"`
	Kind         string        `json:"kind"`
	Analysis     string        `json:"analysis"`
	Limitation   string        `json:"limitation,omitempty"`
	Charset      string        `json:"charset,omitempty"`
	Comments     int           `json:"comments"`
	Observations []Observation `json:"observations,omitempty"`
}

type Observation struct {
	Kind               string       `json:"kind"`
	Element            string       `json:"element"`
	Attribute          string       `json:"attribute"`
	Name               string       `json:"name,omitempty"`
	Value              string       `json:"first_value"`
	URL                string       `json:"resolved_url,omitempty"`
	FirstToken         int          `json:"first_token"`
	Occurrences        int          `json:"occurrences"`
	AssetVersionLabels []string     `json:"asset_version_labels,omitempty"`
	Association        *Association `json:"inventory_association,omitempty"`
}

func jsonMedia(media string) bool {
	return media == "application/json" || (strings.HasPrefix(media, "application/") && strings.HasSuffix(media, "+json"))
}

func classifyPage(status int, media string) string {
	switch {
	case status == http.StatusNotModified, status == http.StatusNoContent, status == http.StatusResetContent:
		return "no_body"
	case status >= 300 && status < 400:
		return "redirect"
	case status >= 400:
		return "http_error"
	case status == http.StatusPartialContent:
		return "partial_content"
	case status < 200:
		return "other"
	case media == "text/html":
		return "html"
	case jsonMedia(media):
		return "json"
	case media == "":
		return "unknown"
	default:
		return "other"
	}
}

func analyzePage(resp *http.Response, source *url.URL) PageAnalysis {
	header := resp.Header.Get("Content-Type")
	media, _, err := mime.ParseMediaType(header)
	if err != nil {
		media = ""
	}
	page := PageAnalysis{Source: source.String(), Method: http.MethodGet, Status: resp.StatusCode, MediaType: media, Analysis: "skipped"}
	page.Kind = classifyPage(resp.StatusCode, media)
	if page.Kind != "html" && page.Kind != "unknown" && page.Kind != "json" {
		return page
	}
	if header != "" && err != nil {
		page.Limitation = "Invalid Content-Type."
		return page
	}
	if resp.ContentLength > maxPageBytes {
		page.Limitation = "Response exceeds 2 MiB."
		return page
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes+1))
	switch {
	case err != nil:
		page.Limitation = "Response body could not be read completely."
		return page
	case len(body) > maxPageBytes:
		page.Limitation = "Response exceeds 2 MiB."
		return page
	case len(bytes.TrimSpace(body)) == 0:
		page.Kind = "empty"
		return page
	}
	// Decode once for both tokenizer passes. The second ceiling also bounds
	// expansion of legacy multibyte encodings.
	enc, name, _ := charset.DetermineEncoding(body, header)
	decoded, err := io.ReadAll(io.LimitReader(enc.NewDecoder().Reader(bytes.NewReader(body)), maxDecodedBytes+1))
	if err != nil || len(decoded) > maxDecodedBytes {
		page.Limitation = "Decoded response unreadable or exceeds 6 MiB."
		return page
	}
	decoded = bytes.TrimPrefix(decoded, []byte("\xef\xbb\xbf"))
	if json.Valid(decoded) {
		page.Kind = "json"
		return page
	}
	if page.Kind == "json" {
		page.Kind = "invalid_json"
		return page
	}
	if media == "" && !strings.HasPrefix(http.DetectContentType(bytes.TrimSpace(decoded)), "text/html") {
		return page
	}
	page.Kind = "html"
	page.Charset = name
	base := documentBase(bytes.NewReader(decoded), source)
	tokenize(bytes.NewReader(decoded), base, &page)
	return page
}
