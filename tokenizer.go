package main

import (
	"errors"
	"io"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

const (
	maxTokenBytes   = 128 << 10
	maxValueBytes   = 2048
	maxObservations = 256
)

func tokenizer(r io.Reader) *html.Tokenizer {
	z := html.NewTokenizer(r)
	z.SetMaxBuf(maxTokenBytes)
	return z
}

func httpReference(base *url.URL, value string) *url.URL {
	if value == "" || len(value) > maxValueBytes || strings.Contains(value, "\\") {
		return nil
	}
	ref, err := url.Parse(value)
	if err != nil {
		return nil
	}
	u := ref
	if base != nil {
		u = base.ResolveReference(ref)
	}
	if u.User != nil {
		return nil
	}
	if base == nil && u.Scheme == "" {
		return u
	} // Preserve a relative literal when the base is unknown.
	if u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil
	}
	return u
}

// Walk start tags in document order. Template contents are inert. Return
// early when the visitor has found what it needs. Token positions include
// text, end tags and comments, including tokens inside templates.
func walkHTML(r io.Reader, visit func(int, string, *html.Tokenizer, bool) bool) (int, error) {
	z := tokenizer(r)
	depth, comments := 0, 0
	for i := 1; ; i++ {
		switch z.Next() {
		case html.ErrorToken:
			return comments, z.Err()
		case html.CommentToken:
			if depth == 0 {
				comments++
			}
		case html.EndTagToken:
			tag, _ := z.TagName()
			if string(tag) == "template" && depth > 0 {
				depth--
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			tag, more := z.TagName()
			if string(tag) == "template" {
				depth++
				continue
			}
			if depth == 0 && visit(i, string(tag), z, more) {
				return comments, nil
			}
		}
	}
}

// A base href also applies to references occurring before it. If the first
// pass ends prematurely a later base could still change relative references.
func documentBase(r io.Reader, source *url.URL) *url.URL {
	base := source
	_, err := walkHTML(r, func(_ int, tag string, z *html.Tokenizer, more bool) bool {
		if tag != "base" {
			return false
		}
		value, found := attributes(z, more)["href"]
		if !found {
			return false
		}
		if value != "" {
			base = httpReference(source, value)
		}
		return true
	})
	if err != nil && !errors.Is(err, io.EOF) {
		return nil
	}
	return base
}

// Existing values win when a malformed start tag repeats an attribute.
func attributes(z *html.Tokenizer, more bool) map[string]string {
	attrs := make(map[string]string, 3)
	for more {
		var key, val []byte
		key, val, more = z.TagAttr()
		switch k := string(key); k {
		case "name", "content", "rel", "href", "src":
			if _, seen := attrs[k]; !seen {
				attrs[k] = strings.Trim(string(val), " \t\n\f\r")
			}
		}
	}
	return attrs
}

func htmlObservation(tag string, attrs map[string]string) Observation {
	switch tag {
	case "script":
		return Observation{Kind: "script", Element: tag, Attribute: "src", Value: attrs["src"]}
	case "link":
		for _, rel := range strings.FieldsFunc(attrs["rel"], func(r rune) bool { return strings.ContainsRune(" \t\n\f\r", r) }) {
			if strings.EqualFold(rel, "stylesheet") {
				return Observation{Kind: "stylesheet", Element: tag, Attribute: "href", Value: attrs["href"]}
			}
		}
	case "meta":
		switch name := strings.ToLower(attrs["name"]); name {
		case "generator", "description", "application-name":
			return Observation{Kind: "metadata", Element: tag, Attribute: "content", Name: name, Value: attrs["content"]}
		}
	}
	return Observation{}
}

type observationKey struct{ kind, name, value string }

func (p *PageAnalysis) record(o Observation, base *url.URL, token int, seen map[observationKey]int) {
	if o.Value == "" {
		return
	}
	if len(o.Value) > maxValueBytes {
		p.Analysis = "partial"
		return
	}
	key := observationKey{o.Kind, o.Name, o.Value}
	if o.Kind != "metadata" {
		u := httpReference(base, o.Value)
		if u == nil {
			return
		}
		if u.IsAbs() {
			o.URL = u.String()
			if len(o.URL) > maxValueBytes {
				p.Analysis = "partial"
				return
			}
			key.value = o.URL
		}
		for _, label := range u.Query()["ver"] {
			if label != "" && !slices.Contains(o.AssetVersionLabels, label) {
				o.AssetVersionLabels = append(o.AssetVersionLabels, label)
			}
		}
	}
	if i, ok := seen[key]; ok {
		p.Observations[i].Occurrences++
		return
	}
	if len(seen) == maxObservations {
		p.Analysis = "partial"
		return
	}
	o.FirstToken, o.Occurrences = token, 1
	seen[key] = len(p.Observations)
	p.Observations = append(p.Observations, o)
}

func tokenize(r io.Reader, base *url.URL, p *PageAnalysis) {
	p.Analysis = "complete"
	seen := make(map[observationKey]int)
	comments, err := walkHTML(r, func(i int, tag string, z *html.Tokenizer, more bool) bool {
		switch tag {
		case "meta", "link", "script":
			p.record(htmlObservation(tag, attributes(z, more)), base, i, seen)
		}
		return false
	})
	p.Comments = comments
	switch {
	case err != nil && !errors.Is(err, io.EOF):
		p.Analysis = "partial"
		p.Limitation = "Tokenization stopped at a token limit or decoding error."
	case base == nil:
		p.Analysis = "partial"
		p.Limitation = "The document base could not be used to resolve relative URLs."
	case p.Analysis == "partial":
		p.Limitation = "Observation count or value length exceeded the reporting limit."
	}
}
