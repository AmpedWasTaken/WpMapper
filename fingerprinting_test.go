package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFingerprintRecognizesPluginAssetPaths(t *testing.T) {
	pathEvidence := map[string][]pluginPathEvidence{}
	addPluginPathEvidence(pathEvidence, "https://example.test/wp-content/plugins/custom-widget/assets/app.js?ver=1", "https://example.test/")
	detections := buildPluginDetections(nil, nil, nil, pathEvidence)
	if len(detections) != 1 {
		t.Fatalf("expected one path-based candidate, got %+v", detections)
	}
	got := detections[0]
	if got.Slug != "custom-widget" || got.ConfidenceLabel != "high" || got.Confidence != 95 || got.Evidence[0].Type != "asset_path" {
		t.Fatalf("unexpected path fingerprint: %+v", got)
	}
}

func TestFingerprintCombinesIndependentSources(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil || len(signatures) < 20 {
		t.Fatalf("signature catalog unavailable: %d %v", len(signatures), err)
	}
	materials := []fingerprintMaterial{
		{kind: "inline_javascript", source: "https://example.test/", content: "window.elementorFrontendConfig = {};"},
		{kind: "stylesheet", source: "https://example.test/wp-content/cache/site.css", content: ".elementor-element { display:block }"},
	}
	routes := map[string]string{"/elementor/v1/globals": "https://example.test/wp-json/"}
	detections := buildPluginDetections(signatures, materials, routes, map[string][]pluginPathEvidence{})
	var found *PluginDetection
	for i := range detections {
		if detections[i].Slug == "elementor" {
			found = &detections[i]
			break
		}
	}
	if found == nil || found.ConfidenceLabel != "high" || len(found.Evidence) < 3 {
		t.Fatalf("independent fingerprints were not combined: %+v", found)
	}
}

func TestRESTRouteMatchingUsesNamespaceBoundaries(t *testing.T) {
	if !routeMatches("/wc/v3/products", "/wc/v3") {
		t.Fatal("expected a namespaced route to match")
	}
	if routeMatches("/wc/v30/products", "/wc/v3") || routeMatches("/other/wc/v3/products", "/wc/v3") {
		t.Fatal("a route with only a substring match was accepted")
	}
}
func TestElementorFreeMarkupDoesNotImplyPro(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	body := "<div class=\"elementor-element\" data-elementor-type=\"section\"></div><script>elementorFrontendConfig = {};</script>"
	materials := []fingerprintMaterial{{kind: "html", source: "https://example.test/", content: htmlFingerprintText([]byte(body))}, {kind: "inline_javascript", source: "https://example.test/", content: "elementorFrontendConfig = {};"}}
	detections := buildPluginDetections(signatures, materials, nil, map[string][]pluginPathEvidence{})
	for _, detection := range detections {
		if detection.Slug == "elementor-pro" {
			t.Fatalf("free Elementor markers falsely identified Elementor Pro: %+v", detection)
		}
	}
}
func TestEndpointCatalogLoadsThousandsOfPlugins(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	if len(signatures) < 5000 {
		t.Fatalf("expected the embedded endpoint catalog to contain thousands of plugins, got %d", len(signatures))
	}
	endpointCount := 0
	for _, signature := range signatures {
		endpointCount += len(signature.ExactEndpoints)
	}
	if endpointCount < 45000 {
		t.Fatalf("expected tens of thousands of exact endpoint signatures, got %d", endpointCount)
	}
	for _, signature := range signatures {
		if signature.Slug == "woocommerce" {
			if len(signature.ExactEndpoints) == 0 {
				t.Fatal("WooCommerce endpoint signatures were not merged into the curated signature")
			}
			return
		}
	}
	t.Fatal("WooCommerce signature missing from merged catalog")
}

func TestExactEndpointSignaturesDoNotPrefixMatch(t *testing.T) {
	signature := pluginSignature{Slug: "example-plugin", Name: "Example Plugin", ExactEndpoints: []string{"/example/v1"}}
	routes := map[string]string{"/example/v1/extra": "https://example.test/wp-json/"}
	if detections := buildPluginDetections([]pluginSignature{signature}, nil, routes, nil); len(detections) != 0 {
		t.Fatalf("an exact endpoint signature matched a child route: %+v", detections)
	}
	routes["/example/v1"] = "https://example.test/wp-json/"
	detections := buildPluginDetections([]pluginSignature{signature}, nil, routes, nil)
	if len(detections) != 1 || detections[0].ConfidenceLabel != "low" {
		t.Fatalf("exact endpoint was not reported as low-confidence evidence: %+v", detections)
	}
}

func TestSingleSharedEndpointDoesNotCreatePluginCandidates(t *testing.T) {
	signatures := []pluginSignature{
		{Slug: "plugin-one", Name: "Plugin One", ExactEndpoints: []string{"/shared/v1"}},
		{Slug: "plugin-two", Name: "Plugin Two", ExactEndpoints: []string{"/shared/v1"}},
	}
	routes := map[string]string{"/shared/v1": "https://example.test/wp-json/"}
	if detections := buildPluginDetections(signatures, nil, routes, nil); len(detections) != 0 {
		t.Fatalf("one ambiguous route produced candidates: %+v", detections)
	}
}
func TestFingerprintIgnoresUnmatchedGenericText(t *testing.T) {
	materials := []fingerprintMaterial{{kind: "html", source: "https://example.test/", content: "<p>We like WooCommerce and WordPress plugins.</p>"}}
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	detections := buildPluginDetections(signatures, materials, nil, map[string][]pluginPathEvidence{})
	if len(detections) != 0 {
		t.Fatalf("generic page text caused a plugin match: %+v", detections)
	}
}

func TestRESTIndexDiscoveryAndSameOriginAssetFetch(t *testing.T) {
	var assetRequests, restRequests int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/site/wp-json/":
			restRequests++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{\"routes\":{\"/wp/v2/posts\":{},\"/contact-form-7/v1/contact-forms\":{},\"/wc/store/v1/cart\":{}}}"))
		case "/site/wp-content/plugins/contact-form-7/includes/js/index.js":
			assetRequests++
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("var wpcf7 = {};"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	base, err := targetURL(server.URL + "/site/")
	if err != nil {
		t.Fatal(err)
	}
	page := PageAnalysis{
		Source: server.URL + "/site/",
		Observations: []Observation{
			{Kind: "script", URL: server.URL + "/site/wp-content/plugins/contact-form-7/includes/js/index.js"},
		},
	}
	assets, materials, limitations, sameOrigin := fetchFingerprintAssets(server.Client(), base, page)
	if !sameOrigin || len(assets) != 1 || len(materials) != 1 || len(limitations) != 0 || assetRequests != 1 {
		t.Fatalf("unexpected asset fetch: %+v %+v %v", assets, materials, limitations)
	}
	routes, source, ok := fetchPublicRESTRoutes(server.Client(), base)
	if !ok || source != server.URL+"/site/wp-json/" || restRequests != 1 {
		t.Fatalf("REST index not discovered: %v %q %v", ok, source, routes)
	}
	if !containsString(routes, "/contact-form-7/v1/contact-forms") || !containsString(routes, "/wc/store/v1/cart") {
		t.Fatalf("plugin routes missing: %v", routes)
	}
}

func TestModuleAndPreloadAssetsAreFetched(t *testing.T) {
	var javascriptRequests, stylesheetRequests int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/assets/module.mjs":
			javascriptRequests++
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.moduleLoaded = true;"))
		case "/assets/dynamic.php":
			javascriptRequests++
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.dynamicScript = true;"))
		case "/assets/preloaded.css":
			stylesheetRequests++
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(".preloaded { display:block }"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	base, err := targetURL(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	page := PageAnalysis{Observations: []Observation{
		{Kind: "modulepreload", URL: server.URL + "/assets/module.mjs"},
		{Kind: "script", URL: server.URL + "/assets/dynamic.php"},
		{Kind: "preload_style", URL: server.URL + "/assets/preloaded.css"},
	}}
	assets, materials, limitations, ok := fetchFingerprintAssets(server.Client(), base, page)
	if !ok || len(assets) != 3 || len(materials) != 3 || len(limitations) != 0 || javascriptRequests != 2 || stylesheetRequests != 1 {
		t.Fatalf("preload assets were not analyzed: assets=%+v materials=%+v limitations=%v", assets, materials, limitations)
	}
}
func TestFingerprintAssetDoesNotFollowRedirect(t *testing.T) {
	requests := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Redirect(w, r, "/real.js", http.StatusFound)
	}))
	defer server.Close()
	asset, body := fetchFingerprintAsset(server.Client(), server.URL+"/app.js", "javascript")
	if len(body) != 0 || asset.Analysis != "redirect_not_followed" || asset.Status != http.StatusFound || requests != 1 {
		t.Fatalf("redirect was followed or accepted: %+v body=%q requests=%d", asset, body, requests)
	}
}

func TestExtractInlineCodeAndRESTPaths(t *testing.T) {
	source := []byte("<script>window.wpcf7 = {};</script><style>.wpcf7 { color:red }</style><template><script>window.fakePlugin = true;</script></template>")
	scripts, styles := extractInlineCode(source)
	if len(scripts) != 1 || !strings.Contains(scripts[0], "wpcf7") || len(styles) != 1 || !strings.Contains(styles[0], ".wpcf7") {
		t.Fatalf("inline sources not extracted correctly: scripts=%v styles=%v", scripts, styles)
	}
	routes := extractRESTRoutes("window.api = \"/wp-json/contact-form-7/v1/contact-forms\";")
	if len(routes) != 1 || routes[0] != "/contact-form-7/v1/contact-forms" {
		t.Fatalf("unexpected route extraction: %v", routes)
	}
}

func TestHTMLFingerprintingUsesRealAttributesOnly(t *testing.T) {
	body := []byte("<!-- <div class='elementor-element'> --><template><div class='elementor-element' data-elementor-type='section'></div></template><div class='content'></div>")
	materials := []fingerprintMaterial{{kind: "html", source: "https://example.test/", content: htmlFingerprintText(body)}}
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	if detections := buildPluginDetections(signatures, materials, nil, map[string][]pluginPathEvidence{}); len(detections) != 0 {
		t.Fatalf("comment or template markup created a false positive: %+v", detections)
	}

	active := []byte("<div class='elementor-element' data-elementor-type='section'></div>")
	materials[0].content = htmlFingerprintText(active)
	detections := buildPluginDetections(signatures, materials, nil, map[string][]pluginPathEvidence{})
	if len(detections) == 0 || detections[0].Slug != "elementor" {
		t.Fatalf("real HTML attributes were not recognized: %+v", detections)
	}
}

func TestPluginPathsIgnoreTemplateMarkup(t *testing.T) {
	body := []byte("<script src='/wp-content/plugins/live-plugin/app.js'></script><template><script src='/wp-content/plugins/inert-plugin/app.js'></script></template>")
	paths := map[string][]pluginPathEvidence{}
	extractPluginPathsFromHTML(body, "https://example.test/", paths)
	if len(paths["live-plugin"]) != 1 || len(paths["inert-plugin"]) != 0 {
		t.Fatalf("unexpected template path handling: %+v", paths)
	}
}

func TestKnownPluginDirectoryAliases(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string][]pluginPathEvidence{
		"sitepress-multilingual-cms": {{source: "https://example.test/", match: "wp-content/plugins/sitepress-multilingual-cms"}},
		"sfwd-lms": {{source: "https://example.test/", match: "wp-content/plugins/sfwd-lms"}},
		"bb-plugin": {{source: "https://example.test/", match: "wp-content/plugins/bb-plugin"}},
	}
	detections := buildPluginDetections(signatures, nil, nil, paths)
	found := map[string]bool{}
	for _, detection := range detections {
		found[detection.Slug] = detection.ConfidenceLabel == "high"
	}
	for _, slug := range []string{"sitepress-multilingual-cms", "sfwd-lms", "bb-plugin"} {
		if !found[slug] {
			t.Errorf("canonical plugin slug %q was not detected", slug)
		}
	}
}
func TestWPProbeFingerprintCatalogsAreLoaded(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	if len(signatures) < 14215 {
		t.Fatalf("expected at least 14,215 merged plugin slugs, got %d", len(signatures))
	}
	if cachedWPProbeSlugCount < 14215 {
		t.Fatalf("expected at least 14,215 unique WPProbe slugs, got %d", cachedWPProbeSlugCount)
	}
	if cachedPluginCatalogCount < 9988 {
		t.Fatalf("expected at least 9,988 WPProbe catalog slugs, got %d", cachedPluginCatalogCount)
	}
	if cachedFilePathSignatureCount < 12493 {
		t.Fatalf("expected at least 12,493 file path signatures, got %d", cachedFilePathSignatureCount)
	}
	endpointCount := 0
	var woocommerce *pluginSignature
	for i := range signatures {
		endpointCount += len(signatures[i].ExactEndpoints)
		if signatures[i].Slug == "woocommerce" {
			woocommerce = &signatures[i]
		}
	}
	if endpointCount < 46623 {
		t.Fatalf("expected at least 46,623 REST endpoint signatures, got %d", endpointCount)
	}
	if woocommerce == nil || !containsString(woocommerce.FilePaths, "woocommerce.php") {
		t.Fatal("WooCommerce file path fingerprints were not loaded")
	}
}

func TestWPProbeFilePathFingerprintIsReportedAsSpecificEvidence(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string][]pluginPathEvidence{
		"woocommerce": {{
			source: "https://example.test/",
			match:  "wp-content/plugins/woocommerce/woocommerce.php",
		}},
	}
	detections := buildPluginDetections(signatures, nil, nil, paths)
	for _, detection := range detections {
		if detection.Slug != "woocommerce" {
			continue
		}
		for _, evidence := range detection.Evidence {
			if evidence.Type == "asset_file_path" && evidence.Match == "wp-content/plugins/woocommerce/woocommerce.php" {
				return
			}
		}
		t.Fatalf("known WPProbe file fingerprint was not used: %+v", detection)
	}
	t.Fatal("WooCommerce was not detected from its exposed file path")
}

func TestUnlistedPluginFilePathRemainsGenericEvidence(t *testing.T) {
	signatures, err := loadPluginSignatures()
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string][]pluginPathEvidence{
		"woocommerce": {{
			source: "https://example.test/",
			match:  "wp-content/plugins/woocommerce/custom-unlisted.php",
		}},
	}
	detections := buildPluginDetections(signatures, nil, nil, paths)
	for _, detection := range detections {
		if detection.Slug != "woocommerce" {
			continue
		}
		for _, evidence := range detection.Evidence {
			if evidence.Type == "asset_file_path" {
				t.Fatalf("unlisted file path was incorrectly treated as a WPProbe fingerprint: %+v", evidence)
			}
			if evidence.Type == "asset_path" {
				return
			}
		}
	}
	t.Fatal("generic plugin directory path was not detected")
}

func TestPluginPathEvidencePreservesKnownFilePath(t *testing.T) {
	paths := map[string][]pluginPathEvidence{}
	addPluginPathEvidence(paths, "https://example.test/wp-content/plugins/woocommerce/woocommerce.php?ver=9.9", "https://example.test/")
	if len(paths["woocommerce"]) != 1 || paths["woocommerce"][0].match != "wp-content/plugins/woocommerce/woocommerce.php" {
		t.Fatalf("full plugin file path was not preserved: %+v", paths)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
