package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	_ "embed"

	"golang.org/x/net/html"
)

//go:embed signatures/plugins.json
var pluginSignatureData []byte

//go:embed signatures/wpprobe-endpoints.jsonl
var pluginEndpointSignatureData []byte

//go:embed signatures/wpprobe-plugin-files.txt
var pluginFileSignatureData []byte

//go:embed signatures/wpprobe-plugin-slugs.txt
var pluginSlugCatalogData []byte

const (
	maxFingerprintAssets      = 24
	maxFingerprintAssetBytes  = 512 << 10
	maxFingerprintTotalBytes  = 4 << 20
	maxFingerprintInlineBytes = 256 << 10
	maxRESTIndexBytes         = 2 << 20
)

type PluginFingerprintReport struct {
	SignatureCount         int                "json:\"signature_count\""
	WPProbeSlugCount       int                "json:\"wpprobe_slug_count\""
	PluginCatalogCount     int                "json:\"plugin_catalog_count\""
	FilePathSignatureCount int                "json:\"file_path_signature_count\""
	EndpointSignatureCount int                "json:\"endpoint_signature_count\""
	Plugins                []PluginDetection  "json:\"plugins\""
	Assets        []FingerprintAsset "json:\"assets,omitempty\""
	RESTEndpoints []string           "json:\"rest_endpoints,omitempty\""
	Coverage      []string           "json:\"coverage\""
	Limitations   []string           "json:\"limitations\""
}

type PluginDetection struct {
	Slug            string                "json:\"slug\""
	Name            string                "json:\"name\""
	Confidence      int                   "json:\"confidence\""
	ConfidenceLabel string                "json:\"confidence_label\""
	Ambiguous       bool                  "json:\"ambiguous,omitempty\""
	Evidence        []FingerprintEvidence "json:\"evidence\""
}

type FingerprintEvidence struct {
	Type   string "json:\"type\""
	Source string "json:\"source,omitempty\""
	Match  string "json:\"match\""
}

type FingerprintAsset struct {
	URL      string "json:\"url\""
	Type     string "json:\"type\""
	Status   int    "json:\"http_status,omitempty\""
	Bytes    int    "json:\"bytes,omitempty\""
	Analysis string "json:\"analysis\""
}

type pluginSignature struct {
	Slug           string   "json:\"slug\""
	Name           string   "json:\"name\""
	Aliases        []string "json:\"aliases,omitempty\""
	ExactEndpoints []string "json:\"exact_endpoints,omitempty\""
	FilePaths      []string "json:\"file_paths,omitempty\""
	HTML           []string "json:\"html,omitempty\""
	JavaScript  []string "json:\"javascript,omitempty\""
	Stylesheet  []string "json:\"stylesheet,omitempty\""
	Endpoints   []string "json:\"endpoints,omitempty\""
	AJAXActions []string "json:\"ajax_actions,omitempty\""
}

type fingerprintMaterial struct {
	kind    string
	source  string
	content string
}

type pluginPathEvidence struct {
	source string
	match  string
}

var (
	pluginPathPattern = regexp.MustCompile("(?i)wp-content/plugins/([a-z0-9][a-z0-9_-]*)(?:/([^?#\\\"'[:space:]<>]+))?")
	restRoutePattern  = regexp.MustCompile("(?i)(?:/wp-json/|wp-json/)([a-z0-9_-]+(?:/[a-z0-9_-]+)*)")
)

var (
	pluginSignatureOnce sync.Once
	cachedPluginSignatures []pluginSignature
	pluginSignatureLoadErr error
	cachedPluginCatalogCount int
	cachedFilePathSignatureCount int
	cachedWPProbeSlugCount int
)

func loadPluginSignatures() ([]pluginSignature, error) {
	pluginSignatureOnce.Do(func() {
		cachedPluginSignatures, pluginSignatureLoadErr = decodePluginSignatures()
	})
	return cachedPluginSignatures, pluginSignatureLoadErr
}

func decodePluginSignatures() ([]pluginSignature, error) {
	var signatures []pluginSignature
	if err := json.Unmarshal(pluginSignatureData, &signatures); err != nil {
		return nil, errors.New("embedded plugin signature database is invalid")
	}
	bySlug := make(map[string]int, len(signatures)+15000)
	for i := range signatures {
		signatures[i].Slug = strings.ToLower(strings.TrimSpace(signatures[i].Slug))
		if !validPluginSlug(signatures[i].Slug) || signatures[i].Name == "" {
			return nil, errors.New("embedded plugin signature has no valid identity")
		}
		bySlug[signatures[i].Slug] = i
		for _, alias := range signatures[i].Aliases {
			bySlug[strings.ToLower(strings.TrimSpace(alias))] = i
		}
	}
	ensureSignature := func(slug string) int {
		slug = strings.ToLower(strings.TrimSpace(slug))
		if index, exists := bySlug[slug]; exists {
			return index
		}
		index := len(signatures)
		signatures = append(signatures, pluginSignature{Slug: slug, Name: displayPluginSlug(slug)})
		bySlug[slug] = index
		return index
	}

	catalogSlugs := make(map[string]bool, 10000)
	wpProbeSlugs := make(map[string]bool, 15000)
	for _, line := range strings.Split(string(pluginSlugCatalogData), "\n") {
		slug := strings.ToLower(strings.TrimSpace(line))
		if !validPluginSlug(slug) {
			continue
		}
		ensureSignature(slug)
		catalogSlugs[slug] = true
		wpProbeSlugs[slug] = true
	}
	cachedPluginCatalogCount = len(catalogSlugs)

	seenFilePaths := make(map[string]bool, 12500)
	for _, line := range strings.Split(string(pluginFileSignatureData), "\n") {
		entry := strings.ToLower(strings.TrimSpace(line))
		separator := strings.IndexByte(entry, '/')
		if separator <= 0 || separator == len(entry)-1 {
			continue
		}
		slug, relative := entry[:separator], entry[separator+1:]
		if !validPluginSlug(slug) || relative == "" || strings.Contains(relative, "\\") || path.IsAbs(relative) || path.Clean(relative) != relative || relative == "." || strings.HasPrefix(relative, "../") {
			continue
		}
		index := ensureSignature(slug)
		wpProbeSlugs[slug] = true
		key := slug + "\x00" + relative
		if seenFilePaths[key] {
			continue
		}
		seenFilePaths[key] = true
		signatures[index].FilePaths = append(signatures[index].FilePaths, relative)
	}
	cachedFilePathSignatureCount = len(seenFilePaths)

	decoder := json.NewDecoder(bytes.NewReader(pluginEndpointSignatureData))
	for {
		var entry map[string][]string
		err := decoder.Decode(&entry)
		if err == io.EOF {
			break
		}
		if err != nil || len(entry) != 1 {
			return nil, errors.New("embedded WPProbe endpoint catalog is invalid")
		}
		for slug, endpoints := range entry {
			slug = strings.ToLower(strings.TrimSpace(slug))
			if !validPluginSlug(slug) || len(endpoints) == 0 {
				continue
			}
			index := ensureSignature(slug)
			wpProbeSlugs[slug] = true
			for _, endpoint := range endpoints {
				endpoint = strings.TrimSpace(endpoint)
				if endpoint == "" {
					continue
				}
				duplicate := false
				for _, current := range signatures[index].ExactEndpoints {
					if current == endpoint {
						duplicate = true
						break
					}
				}
				if !duplicate {
					signatures[index].ExactEndpoints = append(signatures[index].ExactEndpoints, endpoint)
				}
			}
		}
	}
	cachedWPProbeSlugCount = len(wpProbeSlugs)
	return signatures, nil
}

func validPluginSlug(slug string) bool {
	if slug == "" {
		return false
	}
	for i := 0; i < len(slug); i++ {
		c := slug[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || (i > 0 && (c == '_' || c == '-')) {
			continue
		}
		return false
	}
	return true
}

func fingerprintPlugins(c *http.Client, base *url.URL, page PageAnalysis) PluginFingerprintReport {
	report := PluginFingerprintReport{
		Plugins:     []PluginDetection{},
		Assets:      []FingerprintAsset{},
		Coverage:    []string{},
		Limitations: []string{"Public fingerprint matches describe exposed references, code or routes; they do not prove that a plugin is currently installed or active."},
	}
	if len(page.sourceBody) == 0 {
		report.Limitations = append(report.Limitations, "HTML source was unavailable for fingerprint analysis.")
		return report
	}

	signatures, err := loadPluginSignatures()
	if err != nil {
		report.Limitations = append(report.Limitations, "Plugin signature database could not be loaded.")
		return report
	}
	report.SignatureCount = len(signatures)
	report.WPProbeSlugCount = cachedWPProbeSlugCount
	report.PluginCatalogCount = cachedPluginCatalogCount
	report.FilePathSignatureCount = cachedFilePathSignatureCount
	for _, signature := range signatures {
		report.EndpointSignatureCount += len(signature.ExactEndpoints)
	}
	report.Coverage = append(report.Coverage, "plugin_slug_catalog", "plugin_file_path_catalog", "plugin_endpoint_catalog")

	materials := []fingerprintMaterial{{kind: "html", source: page.Source, content: htmlFingerprintText(page.sourceBody)}}
	report.Coverage = append(report.Coverage, "html_plugin_paths")

	inlineScripts, inlineStyles := extractInlineCode(page.sourceBody)
	for _, source := range inlineScripts {
		materials = append(materials, fingerprintMaterial{kind: "inline_javascript", source: page.Source, content: source})
	}
	for _, source := range inlineStyles {
		materials = append(materials, fingerprintMaterial{kind: "inline_stylesheet", source: page.Source, content: source})
	}
	if len(inlineScripts) > 0 {
		report.Coverage = append(report.Coverage, "inline_javascript")
	}
	if len(inlineStyles) > 0 {
		report.Coverage = append(report.Coverage, "inline_stylesheet")
	}

	assets, assetMaterials, assetLimitations, sawSameOriginAsset := fetchFingerprintAssets(c, base, page)
	report.Assets = assets
	materials = append(materials, assetMaterials...)
	report.Limitations = append(report.Limitations, assetLimitations...)
	if sawSameOriginAsset {
		report.Coverage = append(report.Coverage, "same_origin_assets")
	}
	report.Limitations = append(report.Limitations, "Only same-origin JavaScript and CSS assets are fetched. Third-party CDN assets are not requested.")

	pathEvidence := make(map[string][]pluginPathEvidence)
	extractPluginPathsFromHTML(page.sourceBody, page.Source, pathEvidence)
	for _, material := range materials {
		if material.kind != "html" {
			addPluginPathEvidence(pathEvidence, material.content, material.source)
		}
	}
	for _, observation := range page.Observations {
		if observation.URL != "" {
			addPluginPathEvidence(pathEvidence, observation.URL, observation.URL)
		}
	}
	if len(pathEvidence) > 0 {
		report.Coverage = append(report.Coverage, "plugin_asset_paths")
	}

	routes := make(map[string]string)
	for _, material := range materials {
		if material.kind != "html" && material.kind != "javascript" && material.kind != "inline_javascript" {
			continue
		}
		for _, route := range extractRESTRoutes(material.content) {
			if _, exists := routes[route]; !exists {
				routes[route] = material.source
			}
		}
	}
	restRoutes, restSource, restOK := fetchPublicRESTRoutes(c, base)
	if restOK {
		report.Coverage = append(report.Coverage, "public_rest_routes")
		for _, route := range restRoutes {
			if _, exists := routes[route]; !exists {
				routes[route] = restSource
			}
		}
	} else {
		report.Limitations = append(report.Limitations, "The public WordPress REST route index was unavailable; endpoint-based recognition may be incomplete.")
	}

	for route := range routes {
		if !isCoreRESTRoute(route) {
			report.RESTEndpoints = append(report.RESTEndpoints, route)
		}
	}
	sort.Strings(report.RESTEndpoints)
	report.Plugins = buildPluginDetections(signatures, materials, routes, pathEvidence)
	return report
}

func buildPluginDetections(
	signatures []pluginSignature,
	materials []fingerprintMaterial,
	routes map[string]string,
	pathEvidence map[string][]pluginPathEvidence,
) []PluginDetection {
	routeOwners := make(map[string]int, len(routes))
	for _, signature := range signatures {
		matchedRoutes := make(map[string]bool)
		for _, endpoint := range signature.ExactEndpoints {
			if _, exists := routes[endpoint]; exists && !matchedRoutes[endpoint] {
				routeOwners[endpoint]++
				matchedRoutes[endpoint] = true
			}
		}
		if len(signature.Endpoints) > 0 {
			for route := range routes {
				if matchedRoutes[route] {
				continue
			}
				for _, marker := range signature.Endpoints {
					if routeMatches(route, marker) {
						routeOwners[route]++
						break
					}
				}
			}
		}
	}

	knownSlugs := make(map[string]bool, len(signatures))
	detections := make([]PluginDetection, 0)
	for _, signature := range signatures {
		knownSlugs[signature.Slug] = true
		for _, alias := range signature.Aliases {
			knownSlugs[alias] = true
		}
		detection := detectPluginSignature(signature, materials, routes, pathEvidence, routeOwners)
		if detection != nil {
			detections = append(detections, *detection)
		}
	}

	for slug, evidence := range pathEvidence {
		if knownSlugs[slug] {
			continue
		}
		items := make([]FingerprintEvidence, 0, len(evidence))
		for _, item := range evidence {
			items = append(items, FingerprintEvidence{Type: "asset_path", Source: item.source, Match: item.match})
		}
		detections = append(detections, PluginDetection{
			Slug: slug, Name: displayPluginSlug(slug), Confidence: 95,
			ConfidenceLabel: "high", Evidence: items,
		})
	}

	sort.Slice(detections, func(i, j int) bool {
		if detections[i].Confidence != detections[j].Confidence {
			return detections[i].Confidence > detections[j].Confidence
		}
		return detections[i].Slug < detections[j].Slug
	})
	return detections
}

func detectPluginSignature(
	signature pluginSignature,
	materials []fingerprintMaterial,
	routes map[string]string,
	pathEvidence map[string][]pluginPathEvidence,
	routeOwners map[string]int,
) *PluginDetection {
	evidence := make([]FingerprintEvidence, 0, 8)
	seen := make(map[string]bool)
	add := func(kind, source, match string) {
		key := kind + "|" + source + "|" + match
		if match == "" || seen[key] {
			return
		}
		seen[key] = true
		evidence = append(evidence, FingerprintEvidence{Type: kind, Source: source, Match: match})
	}

	pathSlugs := append([]string{signature.Slug}, signature.Aliases...)
	for _, slug := range pathSlugs {
		for _, item := range pathEvidence[slug] {
			evidenceType := "asset_path"
			if pluginFilePathMatches(signature.FilePaths, slug, item.match) {
				evidenceType = "asset_file_path"
			}
			add(evidenceType, item.source, item.match)
		}
	}

	for _, material := range materials {
		content := strings.ToLower(material.content)
		switch material.kind {
		case "html":
			for _, marker := range signature.HTML {
				if strings.Contains(content, strings.ToLower(marker)) {
					add("html_marker", material.source, marker)
				}
			}
		case "javascript", "inline_javascript":
			evidenceType := "javascript"
			if material.kind == "inline_javascript" {
				evidenceType = "inline_javascript"
			}
			for _, marker := range signature.JavaScript {
				if strings.Contains(content, strings.ToLower(marker)) {
					add(evidenceType, material.source, marker)
				}
			}
			for _, marker := range signature.AJAXActions {
				if strings.Contains(content, strings.ToLower(marker)) {
					add("ajax_action", material.source, marker)
				}
			}
		case "stylesheet", "inline_stylesheet":
			evidenceType := "stylesheet"
			if material.kind == "inline_stylesheet" {
				evidenceType = "inline_stylesheet"
			}
			for _, marker := range signature.Stylesheet {
				if strings.Contains(content, strings.ToLower(marker)) {
					add(evidenceType, material.source, marker)
				}
			}
		}
	}

	ambiguous := false
	exactEndpoints := make(map[string]bool, len(signature.ExactEndpoints))
	for _, endpoint := range signature.ExactEndpoints {
		exactEndpoints[endpoint] = true
	}
	for route, source := range routes {
		matched := exactEndpoints[route]
		if !matched {
			for _, marker := range signature.Endpoints {
				if routeMatches(route, marker) {
					matched = true
					break
				}
			}
		}
		if !matched {
			continue
		}
		evidenceType := "rest_endpoint"
		if routeOwners[route] > 1 {
			evidenceType = "rest_endpoint_shared"
			ambiguous = true
		}
		add(evidenceType, source, route)
	}
	uniqueEndpointCount, sharedEndpointCount, nonEndpointCount := 0, 0, 0
	for _, item := range evidence {
		switch item.Type {
		case "rest_endpoint":
			uniqueEndpointCount++
		case "rest_endpoint_shared":
			sharedEndpointCount++
		default:
			nonEndpointCount++
		}
	}
	if nonEndpointCount == 0 && uniqueEndpointCount == 0 && sharedEndpointCount < 2 {
		return nil
	}
	if len(evidence) == 0 {
		return nil
	}

	confidence := fingerprintConfidence(evidence)
	if ambiguous && confidence < 80 {
		confidence -= 15
		if confidence < 30 {
			confidence = 30
		}
	}
	label := "low"
	if confidence >= 80 {
		label = "high"
	} else if confidence >= 50 {
		label = "medium"
	}
	return &PluginDetection{
		Slug: signature.Slug, Name: signature.Name, Confidence: confidence,
		ConfidenceLabel: label, Ambiguous: ambiguous, Evidence: evidence,
	}
}

func fingerprintConfidence(evidence []FingerprintEvidence) int {
	weights := map[string]int{
		"asset_path": 95, "asset_file_path": 95, "rest_endpoint": 35, "rest_endpoint_shared": 18, "ajax_action": 45,
		"javascript": 42, "inline_javascript": 42,
		"stylesheet": 38, "inline_stylesheet": 35, "html_marker": 28,
	}
	categoryScore := make(map[string]int)
	categorySources := make(map[string]map[string]bool)
	categories := make(map[string]bool)
	uniqueRouteCount, sharedRouteCount := 0, 0
	for _, item := range evidence {
		category := item.Type
		if category == "asset_file_path" {
			category = "asset_path"
		}
		if category == "inline_javascript" {
			category = "javascript"
		}
		if category == "inline_stylesheet" {
			category = "stylesheet"
		}
		if category == "rest_endpoint_shared" {
			category = "rest_endpoint"
		}
		if item.Type == "rest_endpoint" {
			uniqueRouteCount++
		}
		if item.Type == "rest_endpoint_shared" {
			sharedRouteCount++
		}
		weight := weights[item.Type]
		if weight > categoryScore[category] {
			categoryScore[category] = weight
		}
		categories[category] = true
		if categorySources[category] == nil {
			categorySources[category] = make(map[string]bool)
		}
		categorySources[category][item.Source] = true
	}
	score := 0
	for category, weight := range categoryScore {
		score += weight
		if count := len(categorySources[category]); count > 1 {
			bonus := (count - 1) * 5
			if bonus > 10 {
				bonus = 10
			}
			score += bonus
		}
	}
	if uniqueRouteCount > 1 {
		bonus := (uniqueRouteCount - 1) * 8
		if bonus > 24 {
			bonus = 24
		}
		score += bonus
	}
	if sharedRouteCount > 1 {
		bonus := (sharedRouteCount - 1) * 4
		if bonus > 12 {
			bonus = 12
		}
		score += bonus
	}
	if len(categories) >= 2 {
		score += 8
	}
	if len(categories) >= 3 {
		score += 8
	}
	if score > 99 {
		score = 99
	}
	return score
}

func htmlFingerprintText(body []byte) string {
	var output strings.Builder
	z := html.NewTokenizer(bytes.NewReader(body))
	templateDepth := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			return output.String()
		case html.StartTagToken, html.SelfClosingTagToken:
			tag, more := z.TagName()
			if string(tag) == "template" {
				templateDepth++
				continue
			}
			if templateDepth > 0 {
				continue
			}
			output.WriteString(strings.ToLower(string(tag)))
			output.WriteByte(' ')
			for more {
				key, value, next := z.TagAttr()
				output.WriteString(strings.ToLower(string(key)))
				output.WriteByte(' ')
				output.WriteString(strings.ToLower(string(value)))
				output.WriteByte(' ')
				more = next
			}
		case html.EndTagToken:
			tag, _ := z.TagName()
			if string(tag) == "template" && templateDepth > 0 {
				templateDepth--
			}
		}
	}
}

func extractPluginPathsFromHTML(body []byte, source string, dst map[string][]pluginPathEvidence) {
	z := html.NewTokenizer(bytes.NewReader(body))
	templateDepth := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			return
		case html.StartTagToken, html.SelfClosingTagToken:
			tag, more := z.TagName()
			if string(tag) == "template" {
				templateDepth++
				continue
			}
			if templateDepth > 0 {
				continue
			}
			for more {
				_, value, next := z.TagAttr()
				addPluginPathEvidence(dst, string(value), source)
				more = next
			}
		case html.EndTagToken:
			tag, _ := z.TagName()
			if string(tag) == "template" && templateDepth > 0 {
				templateDepth--
			}
		}
	}
}

func addPluginPathEvidence(dst map[string][]pluginPathEvidence, content, source string) {
	for _, match := range pluginPathPattern.FindAllStringSubmatch(content, -1) {
		if len(match) < 2 {
			continue
		}
		slug := strings.ToLower(match[1])
		if slug == "" {
			continue
		}
		matchedPath := "wp-content/plugins/" + slug
		if len(match) > 2 && match[2] != "" {
			relative := strings.TrimRight(match[2], ".,;:)]}")
			if relative != "" {
				matchedPath += "/" + relative
			}
		}
		evidence := pluginPathEvidence{source: source, match: matchedPath}
		already := false
		for _, existing := range dst[slug] {
			if existing.source == evidence.source && existing.match == evidence.match {
				already = true
				break
			}
		}
		if !already {
			dst[slug] = append(dst[slug], evidence)
		}
	}
}

func pluginFilePathMatches(filePaths []string, slug, match string) bool {
	prefix := "wp-content/plugins/" + strings.ToLower(slug) + "/"
	value := strings.ToLower(match)
	if !strings.HasPrefix(value, prefix) {
		return false
	}
	relative := strings.TrimPrefix(value, prefix)
	for _, candidate := range filePaths {
		if candidate == relative {
			return true
		}
	}
	return false
}

func extractRESTRoutes(content string) []string {
	matches := restRoutePattern.FindAllStringSubmatch(content, -1)
	seen := make(map[string]bool)
	routes := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		route := "/" + strings.Trim(match[1], "/")
		if route == "/" || seen[route] {
			continue
		}
		seen[route] = true
		routes = append(routes, route)
	}
	return routes
}

func routeMatches(route, marker string) bool {
	route = strings.Trim(strings.ToLower(route), "/")
	marker = strings.Trim(strings.ToLower(marker), "/")
	return route == marker || strings.HasPrefix(route, marker+"/")
}

func isCoreRESTRoute(route string) bool {
	route = strings.ToLower("/" + strings.Trim(route, "/"))
	for _, prefix := range []string{
		"/wp/v2", "/oembed/1.0", "/wp-site-health/v1",
		"/wp-block-editor/v1", "/wp-pattern-directory/v1",
		"/wp-fonts/v1", "/wp-font-collections/v1",
	} {
		if route == prefix || strings.HasPrefix(route, prefix+"/") {
			return true
		}
	}
	return false
}

func displayPluginSlug(slug string) string {
	parts := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
	for i, part := range parts {
		if part != "" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}

func extractInlineCode(body []byte) ([]string, []string) {
	var scripts, styles []string
	z := html.NewTokenizer(bytes.NewReader(body))
	mode := ""
	templateDepth := 0
	var current strings.Builder
	total := 0
	flush := func() {
		value := strings.TrimSpace(current.String())
		if value != "" {
			if mode == "script" {
				scripts = append(scripts, value)
			} else if mode == "style" {
				styles = append(styles, value)
			}
		}
		current.Reset()
		mode = ""
	}
	for {
		switch z.Next() {
		case html.ErrorToken:
			if mode != "" {
				flush()
			}
			return scripts, styles
		case html.StartTagToken, html.SelfClosingTagToken:
			tag, _ := z.TagName()
			switch string(tag) {
			case "template":
				templateDepth++
			case "script", "style":
				if templateDepth == 0 {
					if mode != "" {
						flush()
					}
					if string(tag) == "script" {
						mode = "script"
					} else {
						mode = "style"
					}
				}
			}
		case html.EndTagToken:
			tag, _ := z.TagName()
			if string(tag) == "template" && templateDepth > 0 {
				templateDepth--
			}
			if templateDepth == 0 && ((mode == "script" && string(tag) == "script") || (mode == "style" && string(tag) == "style")) {
				flush()
			}
		case html.TextToken:
			if mode != "" && templateDepth == 0 {
				value := z.Text()
				if total+len(value) <= maxFingerprintInlineBytes {
					current.Write(value)
					total += len(value)
				}
			}
		}
	}
}

func fetchFingerprintAssets(c *http.Client, base *url.URL, page PageAnalysis) ([]FingerprintAsset, []fingerprintMaterial, []string, bool) {
	assets := []FingerprintAsset{}
	materials := []fingerprintMaterial{}
	limitations := []string{}
	candidates := make([]struct{ raw, kind string }, 0)
	seen := make(map[string]bool)
	sawSameOrigin := false

	for _, observation := range page.Observations {
		scriptReference := observation.Kind == "script" || observation.Kind == "modulepreload" || observation.Kind == "preload_script"
		styleReference := observation.Kind == "stylesheet" || observation.Kind == "preload_style"
		if observation.URL == "" || (!scriptReference && !styleReference) {
			continue
		}
		u, err := url.Parse(observation.URL)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || httpsOrigin(u) != httpsOrigin(base) {
			continue
		}
		kind := ""
		if scriptReference {
			kind = "javascript"
		}
		if styleReference {
			kind = "stylesheet"
		}
		if kind == "" || seen[u.String()] {
			continue
		}
		seen[u.String()] = true
		sawSameOrigin = true
		candidates = append(candidates, struct{ raw, kind string }{u.String(), kind})
	}

	if len(candidates) > maxFingerprintAssets {
		candidates = candidates[:maxFingerprintAssets]
		limitations = append(limitations, "The same-origin asset limit was reached; some referenced files were not analyzed.")
	}

	totalBytes := 0
	for _, candidate := range candidates {
		if totalBytes >= maxFingerprintTotalBytes {
			limitations = append(limitations, "The total JavaScript/CSS analysis limit was reached.")
			break
		}
		asset, body := fetchFingerprintAsset(c, candidate.raw, candidate.kind)
		if len(body) > maxFingerprintTotalBytes-totalBytes {
			asset.Analysis = "total_size_limit"
			assets = append(assets, asset)
			limitations = append(limitations, "The total JavaScript/CSS analysis limit was reached.")
			break
		}
		assets = append(assets, asset)
		if len(body) == 0 {
			continue
		}
		totalBytes += len(body)
		materials = append(materials, fingerprintMaterial{kind: candidate.kind, source: candidate.raw, content: string(body)})
	}
	return assets, materials, limitations, sawSameOrigin
}

func fetchFingerprintAsset(c *http.Client, raw, kind string) (FingerprintAsset, []byte) {
	asset := FingerprintAsset{URL: raw, Type: kind, Analysis: "unavailable"}
	parsed, parseErr := url.Parse(raw)
	if parseErr != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" {
		asset.Analysis = "invalid_reference"
		return asset, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		asset.Analysis = "invalid_reference"
		return asset, nil
	}
	if kind == "javascript" {
		req.Header.Set("Accept", "application/javascript, text/javascript, */*;q=0.1")
	} else {
		req.Header.Set("Accept", "text/css, */*;q=0.1")
	}
	req.Header.Set("User-Agent", "WpMapper/0.3")
	resp, err := noRedirectClient(c).Do(req)
	if err != nil {
		asset.Analysis = "request_failed"
		return asset, nil
	}
	defer resp.Body.Close()
	asset.Status = resp.StatusCode
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		asset.Analysis = "redirect_not_followed"
		return asset, nil
	}
	if resp.StatusCode != http.StatusOK {
		asset.Analysis = "http_error"
		return asset, nil
	}
	if resp.ContentLength > maxFingerprintAssetBytes {
		asset.Analysis = "size_limit"
		return asset, nil
	}
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType == "text/html" || mediaType == "application/xhtml+xml" {
		asset.Analysis = "not_script_or_stylesheet"
		return asset, nil
	}
	ext := strings.ToLower(path.Ext(req.URL.Path))
	if kind == "javascript" && !strings.Contains(mediaType, "javascript") && ext != ".js" && ext != ".mjs" {
		asset.Analysis = "unsupported_content_type"
		return asset, nil
	}
	if kind == "stylesheet" && !strings.Contains(mediaType, "css") && ext != ".css" {
		asset.Analysis = "unsupported_content_type"
		return asset, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFingerprintAssetBytes+1))
	if err != nil {
		asset.Analysis = "read_error"
		return asset, nil
	}
	if len(body) > maxFingerprintAssetBytes {
		asset.Analysis = "size_limit"
		return asset, nil
	}
	asset.Bytes = len(body)
	asset.Analysis = "analyzed"
	return asset, body
}

func noRedirectClient(c *http.Client) *http.Client {
	if c == nil {
		c = client()
	}
	clone := *c
	clone.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &clone
}

func fetchPublicRESTRoutes(c *http.Client, base *url.URL) ([]string, string, bool) {
	candidates := make([]url.URL, 0, 2)
	pretty := *base
	pretty.Path = strings.TrimRight(base.Path, "/") + "/wp-json/"
	pretty.RawPath = ""
	pretty.RawQuery = ""
	candidates = append(candidates, pretty)
	queryRoute := *base
	query := url.Values{}
	query.Set("rest_route", "/")
	queryRoute.RawQuery = query.Encode()
	candidates = append(candidates, queryRoute)

	for _, candidate := range candidates {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, candidate.String(), nil)
		if err != nil {
			cancel()
			continue
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "WpMapper/0.3")
		resp, err := noRedirectClient(c).Do(req)
		if err != nil {
			cancel()
			continue
		}
		if resp.StatusCode != http.StatusOK || resp.ContentLength > maxRESTIndexBytes {
			resp.Body.Close()
			cancel()
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxRESTIndexBytes+1))
		source := candidate.String()
		resp.Body.Close()
		cancel()
		if readErr != nil || len(body) > maxRESTIndexBytes {
			continue
		}
		var document struct {
			Routes map[string]json.RawMessage "json:\"routes\""
		}
		if json.Unmarshal(body, &document) != nil || len(document.Routes) == 0 {
			continue
		}
		routes := make([]string, 0, len(document.Routes))
		for route := range document.Routes {
			route = "/" + strings.Trim(route, "/")
			if route != "/" {
				routes = append(routes, route)
			}
		}
		sort.Strings(routes)
		return routes, source, true
	}
	return nil, "", false
}
