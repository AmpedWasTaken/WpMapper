package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

func pageResult(body []byte, media string, status int) PageAnalysis {
	u, _ := url.Parse("https://example.test/blog/")
	return analyzePage(&http.Response{StatusCode: status, Header: http.Header{"Content-Type": {media}}, ContentLength: -1, Body: io.NopCloser(bytes.NewReader(body))}, u)
}

func TestPageThroughHTTPS(t *testing.T) {
	const document = `<!doctype html><!-- <script src="comment.js"></script> -->
	<SCRIPT SRC='widget.js?ver=44&amp;x=y' src="wrong.js">const fake='<link rel=stylesheet href="fake.css">'</SCRIPT>
	<template><base href="/wrong/"><script src="inert"></script></template><base HREF='/cdn/'><base href='/second/'>
	<script src='/cdn/widget.js?ver=44&amp;x=y'></script>
	<link REL="alternate StyleSheet" href=style.css>
	<link rel=icon href=ignore><script src='javascript:void(0)'></script>
	<META NAME=generator content="Lab &amp; Co"><p><b>unclosed`
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/blog/" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, document)
	}))
	defer s.Close()
	u, _ := targetURL(s.URL + "/blog/")
	report, err := inspectTransport(s.Client(), u)
	if err != nil {
		t.Fatal(err)
	}
	p := report.Page
	if p.Source != u.String() || p.Method != "GET" || p.Status != 200 || p.Analysis != "complete" || p.Charset != "utf-8" || p.Comments != 1 || len(p.Observations) != 3 {
		t.Fatalf("page: %+v", p)
	}
	js, css, meta := p.Observations[0], p.Observations[1], p.Observations[2]
	if js.URL != s.URL+"/cdn/widget.js?ver=44&x=y" || js.Value != "widget.js?ver=44&x=y" || js.FirstToken != 4 || js.Occurrences != 2 || js.Association != nil || !slices.Equal(js.AssetVersionLabels, []string{"44"}) {
		t.Errorf("script: %+v", js)
	}
	if css.URL != s.URL+"/cdn/style.css" || css.Element != "link" || css.Attribute != "href" || css.Kind != "stylesheet" {
		t.Errorf("stylesheet: %+v", css)
	}
	if meta.Value != "Lab & Co" || meta.Name != "generator" {
		t.Errorf("metadata: %+v", meta)
	}
}

func TestResponseClassification(t *testing.T) {
	for _, tc := range []struct {
		name, ctype, body string
		status            int
		kind              string
	}{
		{"missing header html", "", "<html><script src='found'></script>", 200, "html"},
		{"missing header json", "", `{"value":"<script src='skip'>"}`, 200, "json"},
		{"vendor json", "application/vnd.api+json", "{}", 200, "json"},
		{"json declared html", "text/html", `"<link rel=stylesheet href='skip'>"`, 200, "json"},
		{"html declared json", "application/json", "<html>", 200, "invalid_json"},
		{"unrecognized type", "application/octet-stream", "<html>", 200, "other"},
		{"invalid header", "text/html; ==bad", "<html>", 200, "unknown"},
		{"blank", "text/html", "  ", 200, "empty"},
		{"redirect", "text/html", "<html>", 302, "redirect"},
		{"forbidden", "text/html", "<html>", 403, "http_error"},
		{"server error", "text/html", "<html>", 503, "http_error"},
		{"partial", "text/html", "<html>", 206, "partial_content"},
		{"no content", "text/html", "", 204, "no_body"},
		{"not modified", "text/html", "", 304, "no_body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := pageResult([]byte(tc.body), tc.ctype, tc.status)
			if p.Kind != tc.kind || (tc.kind == "html") != (p.Analysis == "complete") || (tc.kind != "html" && len(p.Observations) > 0) {
				t.Fatalf("%+v", p)
			}
		})
	}
}

func TestHTMLCharacterEncoding(t *testing.T) {
	latin := []byte("<meta charset=windows-1252><META name=description content='Caf\xe9 &amp; th\xe9'>")
	p := pageResult(latin, "text/html", 200)
	if p.Charset != "windows-1252" || len(p.Observations) != 1 || p.Observations[0].Value != "Café & thé" {
		t.Fatalf("legacy encoding: %+v", p)
	}
	bom := []byte{0xff, 0xfe}
	for _, c := range utf16.Encode([]rune("<html><meta name=description content='東京'>")) {
		bom = append(bom, byte(c), byte(c>>8))
	}
	p = pageResult(bom, "text/html; charset=windows-1252", 200)
	if p.Charset != "utf-16le" || len(p.Observations) != 1 || p.Observations[0].Value != "東京" {
		t.Fatalf("BOM precedence: %+v", p)
	}
}

func TestPageLimits(t *testing.T) {
	p := pageResult(bytes.Repeat([]byte{'a'}, maxPageBytes+1), "text/html", 200)
	if p.Analysis != "skipped" || p.Limitation == "" || len(p.Observations) != 0 {
		t.Fatal("oversize body accepted")
	}
	p = pageResult([]byte("<script src=a></script><!--"+strings.Repeat("x", maxTokenBytes)+"--><script src=b></script>"), "text/html", 200)
	if p.Analysis != "partial" || len(p.Observations) != 1 || p.Limitation == "" {
		t.Fatalf("oversize token: %+v", p)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<script src='%s'></script>", strings.Repeat("x", maxValueBytes+1))
	for i := 0; i <= maxObservations; i++ {
		fmt.Fprintf(&b, "<script src='/%d'></script>", i)
	}
	b.WriteString("<script src='/0'></script>")
	p = pageResult([]byte(b.String()), "text/html", 200)
	if p.Analysis != "partial" || len(p.Observations) != maxObservations || p.Observations[0].Value != "/0" || p.Observations[0].Occurrences != 2 {
		t.Fatal("observation bounds or deduplication failed")
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("connection lost") }

func TestFailedReadKeepsTransportOnly(t *testing.T) {
	u, _ := targetURL("https://example.test")
	p := analyzePage(&http.Response{StatusCode: 200, Body: io.NopCloser(brokenBody{}), Header: http.Header{"Content-Type": {"text/html"}}}, u)
	if p.Analysis != "skipped" || p.Limitation == "" || p.Status != 200 {
		t.Fatalf("unexpected result %+v", p)
	}
}

func TestRedirectUsesOnlySuppliedURL(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Error("redirect followed")
		}
		http.Redirect(w, r, "/other", 302)
	}))
	defer s.Close()
	c := client()
	c.Transport = s.Client().Transport
	u, _ := targetURL(s.URL)
	r, err := inspectTransport(c, u)
	if err != nil || r.Page.Kind != "redirect" || len(r.Page.Observations) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestUnsupportedBasePreservesOnlyRelativeLiterals(t *testing.T) {
	p := pageResult([]byte(`<base href="ftp://assets.example/"><script src="rel.js"></script><script src="javascript:bad()"></script><link rel="icon&nbsp;stylesheet" href="icon">`), "text/html", 200)
	if p.Analysis != "partial" || len(p.Observations) != 1 || p.Observations[0].URL != "" || p.Observations[0].Value != "rel.js" {
		t.Fatalf("unexpected base resolution %+v", p)
	}
}

func TestPluginMediaReferences(t *testing.T) {
	const markup = `<img loading=lazy src="/blog/wp-content/plugins/gallery/image.png">
	<img src="/blog/wp-content/plugins/gallery/image.png">
	<link rel="alternate PreLoad" as=FONT href="/blog/wp-content/plugins/gallery/font.woff2">
	<link rel="ModulePreload" href="/blog/wp-content/plugins/gallery/module.js">
	<script src="/blog/wp-content/plugins/gallery/module.js"></script>
	<link rel=preload as=fetch href="ignore"><template><img src="inert"></template>
	<link rel=preload as=script href="a"><link rel=preload as=style href="b"><link rel=preload as=image href="c">`
	p := pageResult([]byte(markup), "text/html", 200)
	u, _ := targetURL("https://example.test/blog")
	correlateInventory(&p, u, Report{Plugins: []Component{{Plugin: "gallery/main", Status: "inactive"}}})
	want := []string{"image", "preload_font", "modulepreload", "script", "preload_script", "preload_style", "preload_image"}
	if len(p.Observations) != len(want) || p.Observations[0].Occurrences != 2 {
		t.Fatalf("%+v", p.Observations)
	}
	for i, kind := range want {
		o := p.Observations[i]
		if o.Kind != kind || (i < 4 && (o.Association.Component != "gallery/main" || o.Association.State != "inferred")) {
			t.Errorf("observation %d: %+v", i, o)
		}
	}
}

func TestMediaLimitReservesScriptCoverage(t *testing.T) {
	var b strings.Builder
	for i := 0; i <= maxMediaObservations; i++ {
		fmt.Fprintf(&b, "<img src='/%d'>", i)
	}
	b.WriteString("<script src='keep.js'></script><img src='/0'>")
	p := pageResult([]byte(b.String()), "text/html", 200)
	if p.Analysis != "partial" || len(p.Observations) != maxMediaObservations+1 || p.Observations[maxMediaObservations].Value != "keep.js" || p.Observations[0].Occurrences != 2 {
		t.Fatal("media crowded out script evidence")
	}
}
