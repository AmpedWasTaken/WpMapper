package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

type Component struct {
	IdentityState string "json:\"identity_state,omitempty\""
	VersionState  string "json:\"version_state,omitempty\""
	StatusState   string "json:\"status_state,omitempty\""
	Plugin        string "json:\"plugin,omitempty\""
	Stylesheet    string "json:\"stylesheet,omitempty\""
	Version       string "json:\"version,omitempty\""
	Status        string "json:\"status,omitempty\""
	RequiresWP    string "json:\"requires_wp,omitempty\""
	RequiresPHP   string "json:\"requires_php,omitempty\""
}

type Report struct {
	ComponentInventoryStatus string "json:\"component_inventory_status,omitempty\""
	MustUsePlugins            []Component                  "json:\"must_use_plugins,omitempty\""
	DropIns                   []Component                  "json:\"drop_ins,omitempty\""
	InventorySources          map[string]string            "json:\"inventory_sources,omitempty\""
	Target                    string                       "json:\"target\""
	Mode                      string                       "json:\"mode\""
	Transport                 *TransportReport             "json:\"transport,omitempty\""
	PluginFingerprinting      *PluginFingerprintReport     "json:\"plugin_fingerprinting,omitempty\""
	UserAPI                   *UserAPIObservation          "json:\"user_api,omitempty\""
	Plugins                   []Component                  "json:\"plugins\""
	Themes                    []Component                  "json:\"themes\""
	Coverage                  []string                     "json:\"coverage\""
	Limitations               []string                     "json:\"limitations\""
}

func targetURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return nil, errors.New("target must be an HTTPS WordPress installation URL without credentials, query or fragment")
	}
	return u, nil
}

func client() *http.Client {
	return &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func inventoryURL(base *url.URL, route string, query url.Values) url.URL {
	u := *base
	u.Path = strings.TrimRight(base.Path, "/") + "/wp-json/wp/v2/" + route
	u.RawPath = ""
	u.RawQuery = query.Encode()
	return u
}

func readAPI(c *http.Client, u url.URL, username, password string, dest any) error {
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return errors.New("could not construct request")
	}
	req.SetBasicAuth(username, password)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "WpMapper/0.3")
	resp, err := c.Do(req)
	if err != nil {
		return errors.New("HTTPS request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	const maxBytes = 8 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(body) > maxBytes {
		return errors.New("response unreadable or exceeds 8 MiB")
	}
	return decodeJSONResponse(resp.Header.Get("Content-Type"), body, dest)
}

func audit(c *http.Client, base *url.URL, username, password string) (Report, error) {
	r := Report{Target: base.String(), Plugins: []Component{}, Themes: []Component{}, Coverage: []string{}, Limitations: []string{"Core version is not reported by this inventory API.", "Results are limited to components exposed to the authenticated account."}}
	var identity struct {
		ID       int             "json:\"id\""
		Extended json.RawMessage "json:\"wpmapper_plugin_inventory\""
	}
	if username == "" || password == "" {
		return r, errors.New("WordPress application credentials are required")
	}
	identityURL := inventoryURL(base, "users/me", url.Values{"_fields": {"id,wpmapper_plugin_inventory"}})
	if err := readAPI(c, identityURL, username, password, &identity); err != nil || identity.ID <= 0 {
		return r, errors.New("WordPress authentication could not be verified")
	}
	userAPI, err := inspectUserAPI(c, base, username, password)
	if err != nil {
		r.Limitations = append(r.Limitations, "Authenticated user API status unavailable.")
	} else {
		r.UserAPI = &userAPI
		r.Coverage = append(r.Coverage, "user_api_status")
	}
	r.InventorySources = make(map[string]string)
	r.addExtendedInventory(identity.Extended, identityURL.String())
	var plugins []Component
	pluginsURL := inventoryURL(base, "plugins", url.Values{"context": {"edit"}, "_fields": {"plugin,version,status,requires_wp,requires_php"}})
	if err := readAPI(c, pluginsURL, username, password, &plugins); err != nil || validateInventory(plugins, false) != nil {
		r.Limitations = append(r.Limitations, "Plugin inventory unavailable, invalid or insufficient permissions.")
	} else {
		r.Plugins = confirmedInventory(plugins)
		r.InventorySources["plugins"] = pluginsURL.String()
		r.Coverage = append(r.Coverage, "plugins")
	}
	var themes []Component
	themesURL := inventoryURL(base, "themes", url.Values{"status[]": {"active", "inactive"}, "_fields": {"stylesheet,version,status,requires_wp,requires_php"}})
	if err := readAPI(c, themesURL, username, password, &themes); err != nil || validateInventory(themes, true) != nil {
		r.Limitations = append(r.Limitations, "Theme inventory unavailable, invalid or insufficient permissions.")
	} else {
		r.Themes = confirmedInventory(themes)
		r.InventorySources["themes"] = themesURL.String()
		r.Coverage = append(r.Coverage, "themes")
	}
	return r, nil
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
}

func printReport(w io.Writer, r Report, format string) error {
	r = reportForExport(r)
	if r.Mode == "public" {
		r.ComponentInventoryStatus = "not_assessed"
	}
	if format == "json" {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(r)
	}
	output := &reportWriter{dest: w}
	if err := printBanner(output, bannerColorEnabled(w)); err != nil {
		return err
	}
	t := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)
	fmt.Fprintf(t, "WpMapper | %s\nMode: %s\nCoverage: %v\n\n", safe(r.Target), r.Mode, r.Coverage)
	if r.Transport != nil {
		printTransport(t, *r.Transport)
	}
	if r.PluginFingerprinting != nil {
		fmt.Fprintln(t, "\nPUBLIC PLUGIN FINGERPRINTS (candidates; not proof of installation)")
		if len(r.PluginFingerprinting.Plugins) == 0 {
			fmt.Fprintln(t, "No known plugin fingerprints matched the collected evidence.")
		}
		for _, plugin := range r.PluginFingerprinting.Plugins {
			fmt.Fprintf(t, "%s\t%s\t%d%% (%s)\t%d evidence item(s)\n",
				safe(plugin.Slug), safe(plugin.Name), plugin.Confidence, plugin.ConfidenceLabel, len(plugin.Evidence))
			for _, evidence := range plugin.Evidence {
				fmt.Fprintf(t, "  %s: %s | %s\n", safe(evidence.Type), safe(evidence.Match), safe(evidence.Source))
			}
		}
		analyzed := 0
		for _, asset := range r.PluginFingerprinting.Assets {
			if asset.Analysis == "analyzed" {
				analyzed++
			}
		}
		fmt.Fprintf(t, "Plugin signatures: %d (%d REST signatures) | Analyzed same-origin assets: %d | Public REST endpoints: %d\n",
			r.PluginFingerprinting.SignatureCount, r.PluginFingerprinting.EndpointSignatureCount, analyzed, len(r.PluginFingerprinting.RESTEndpoints))
	}
	if r.UserAPI != nil {
		fmt.Fprintf(t, "Authenticated user API HEAD: HTTP %d (%s)\n", r.UserAPI.Status, r.UserAPI.Interpretation)
	}
	for _, group := range []string{"plugins", "must_use_plugins", "drop_ins", "themes"} {
		if source := r.InventorySources[group]; source != "" {
			fmt.Fprintf(t, "%s inventory (confirmed): %s\n", group, safe(source))
		}
	}
	if r.Mode == "public" {
		fmt.Fprintln(t, "\nInstalled plugin/theme inventory: not assessed (HTML references are not proof of installation).")
	} else {
		fmt.Fprintln(t, "TYPE\tCOMPONENT\tVERSION\tSTATUS\tMIN WP\tMIN PHP")
		for _, group := range []struct {
			name string
			list []Component
		}{{"plugin", r.Plugins}, {"must-use", r.MustUsePlugins}, {"drop-in", r.DropIns}, {"theme", r.Themes}} {
			for _, x := range group.list {
				name := x.Plugin
				if group.name == "theme" {
					name = x.Stylesheet
				}
				fmt.Fprintf(t, "%s\t%s\t%s\t%s\t%s\t%s\n", group.name, safe(name), displayValue(x.Version), displayValue(x.Status), displayValue(x.RequiresWP), displayValue(x.RequiresPHP))
			}
		}
	}
	for _, s := range r.Limitations {
		fmt.Fprintln(t, s)
	}
	if err := t.Flush(); err != nil {
		return err
	}
	return output.err
}

func run(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("wpmapper", flag.ContinueOnError)
	fs.SetOutput(errOut)
	target := fs.String("url", "", "HTTPS WordPress installation URL")
	format := fs.String("format", "table", "table or json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *target == "" {
		return errors.New("provide -url")
	}
	if *format != "table" && *format != "json" {
		return errors.New("format must be table or json")
	}
	base, err := targetURL(*target)
	if err != nil {
		return err
	}
	username, password, useAuth, err := credentialsForTarget(base, os.Getenv("WPMAPPER_AUTH_URL"), os.Getenv("WPMAPPER_USER"), os.Getenv("WPMAPPER_APP_PASSWORD"))
	if err != nil {
		return err
	}
	c := client()
	r := Report{Target: base.String(), Plugins: []Component{}, Themes: []Component{}, Coverage: []string{}, Limitations: []string{}}
	if useAuth {
		r, err = audit(c, base, username, password)
		if err != nil {
			return err
		}
		r.Mode = "authenticated"
	} else {
		r.Mode = "public"
		r.Limitations = append(r.Limitations, "Public page references describe the returned document. Installed components and activation state require inventory evidence.")
	}
	transport, err := inspectTransport(c, base)
	if err != nil {
		r.Limitations = append(r.Limitations, "HTTPS configuration check unavailable.")
	} else {
		r.Transport = &transport
		r.Coverage = append(r.Coverage, "transport")
		if transport.Page.Analysis != "skipped" {
			r.Coverage = append(r.Coverage, "html")
			if useAuth {
				correlateInventory(&transport.Page, base, r)
			}
			if transport.Page.Kind == "html" {
				fingerprints := fingerprintPlugins(c, base, transport.Page)
				r.PluginFingerprinting = &fingerprints
				r.Coverage = append(r.Coverage, "plugin_fingerprinting")
				r.Limitations = append(r.Limitations, fingerprints.Limitations...)
			}
		}
	}
	if len(r.Coverage) == 0 {
		return errors.New("no audit data available")
	}
	return printReport(out, r, *format)
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "wpmapper:", err)
		os.Exit(1)
	}
}
