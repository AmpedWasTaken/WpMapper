<p align="center">
  <img src="assets/banner.svg" alt="WpMapper — WordPress inventory and HTTPS audit toolkit" width="100%">
</p>

<p align="center">
  <strong>Clear, reproducible WordPress security assessment reports from a lightweight Go CLI.</strong>
</p>

<p align="center">
  <a href="https://github.com/AmpedWasTaken/WpMapper/actions/workflows/ci.yml"><img src="https://github.com/AmpedWasTaken/WpMapper/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/status-early%20development-blue" alt="Early development">
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> · <a href="#capabilities">Capabilities</a> · <a href="#reports">Reports</a> · <a href="#limitations">Limitations</a> · <a href="#development">Development</a>
</p>

## Overview

WpMapper inspects a WordPress installation using bounded, read-only HTTPS requests. It combines public HTML, same-origin JavaScript and CSS, and the public WordPress REST API index to identify likely plugins. An optional authenticated inventory remains the authoritative source for installed component identity, version and activation state.

The project ships as a single Go executable for Windows, Linux and macOS.

## Quick start

Build with Go 1.26 or later.

```sh
go build -o wpmapper .
./wpmapper -url https://wordpress.example/
./wpmapper -url https://wordpress.example/ -format json
```

A public scan fetches the supplied page, a bounded set of same-origin script/style assets, and up to two public REST API index URLs. Redirects are not followed. A subdirectory installation should include its installation path.

## Capabilities

| Observation | Evidence |
|---|---|
| HTTPS, status and security header presence | Status, certificate expiry and headers from the page GET |
| HTML asset references | Script, stylesheet, image and resource-hint observations |
| Plugin asset paths | Public references containing **wp-content/plugins/{slug}/** |
| Inline and external JavaScript/CSS | Known plugin-specific namespaces, configuration objects, selectors and class names |
| Public REST endpoints | Plugin-specific namespaces from **/wp-json/** or **?rest_route=/** |
| Plugin fingerprints | Weighted evidence from independent sources, with confidence and ambiguity indicators |
| Must-use plugins and drop-ins | Optional administrator inventory, including files with no front-end assets |
| Document metadata | Named generator, application-name and description values |
| Plugin and theme inventory | Validated JSON from the authenticated WordPress REST API |
| Installed versions, activation state and requirements | Fields returned for each authenticated inventory entry |

The HTML tokenizer reads the response body directly. It decodes character sets and HTML entities, handles unclosed markup, skips template contents and resolves relative references against the first document base. Referenced JavaScript and CSS files are fetched only when they are same-origin, with per-file, total-byte and request-count limits. Inline JavaScript and CSS are inspected as text; they are never executed.

## Plugin recognition

The embedded signature catalog starts with commonly encountered plugins, including WooCommerce, Elementor, Elementor Pro, Yoast SEO, Rank Math, Contact Form 7, WPForms, Gravity Forms, Advanced Custom Fields, Jetpack, WPML, Polylang, Wordfence, LiteSpeed Cache, WP Rocket, The Events Calendar, GiveWP, Easy Digital Downloads, and popular form, gallery, builder and cookie plugins.

The catalog is intentionally data-driven. New signatures can be added to **signatures/plugins.json** without changing the scanner engine.

Each candidate includes:
- A confidence score and low/medium/high label.
- The exact matched marker and its source.
- The evidence category (asset path, JavaScript, stylesheet, HTML marker, AJAX action or REST endpoint).
- An ambiguity indicator when an endpoint signature is shared.

A plugin directory path is strong evidence that a public asset references that plugin slug. JavaScript/CSS markers and REST routes are supporting fingerprints. Public fingerprints are candidates, not proof that a plugin is currently installed or active. A cached asset, stale HTML, copied script or shared endpoint can produce a match.

## Reports

Public reports explicitly mark installed component inventory as **not_assessed**. A public fingerprint does not populate the authenticated plugin inventory. Empty plugin and theme arrays in public mode do not mean the installation has no plugins or themes.

In JSON, **plugin_fingerprinting.plugins** contains the public candidates and their evidence. **plugin_fingerprinting.assets** lists each same-origin asset request and whether it was analyzed. **plugin_fingerprinting.rest_endpoints** contains discovered non-core REST routes. Query strings and fragments are removed from exported asset URLs and evidence sources.

| Evidence state | Meaning |
|---|---|
| Confirmed | A validated authenticated inventory supplied the identifier, version or status. |
| Inferred | A same-origin asset path matches the directory of one known inventory entry. |
| Conflicting | Multiple known plugins share the asset directory. |
| Fingerprint candidate | Public code, path or route evidence matches an embedded plugin signature. |
| Unknown | The inventory omitted a value or the asset has no matching inventory entry. |
| Invalid | A nonempty inventory value contains surrounding whitespace or unsafe control characters; it is not confirmed. |

### Authenticated inventory

Configure a revocable WordPress Application Password for an account with the required permissions.

| Environment variable | Purpose |
|---|---|
| WPMAPPER_AUTH_URL | Exact HTTPS installation URL |
| WPMAPPER_USER | WordPress account name |
| WPMAPPER_APP_PASSWORD | Application Password |

Run the usual CLI command. Credentials go only to the REST routes for the configured installation. The page and public fingerprint requests remain anonymous. Invalid or duplicate inventory identifiers cause the affected collection to be rejected. Check **coverage** and **limitations** before interpreting an empty list.

### Must-use plugins and drop-ins

On a site you administer, copy **wordpress/wpmapper-inventory/** to **wp-content/plugins/** and activate **WpMapper Extended Inventory**. Run the usual authenticated CLI command. The helper adds an explicitly requested field to the existing current-user REST response. On single-site WordPress it requires **manage_options**. On multisite it requires **manage_network_plugins**.

The JSON report lists the files separately under **must_use_plugins** and **drop_ins**. The table shows their file names and declared versions. A missing version or runtime activation state is shown as unknown.

## Limitations

- Public fingerprints identify exposed references and code, not definitive installed-component inventory. Plugins with no public assets, no recognizable inline code and no public REST routes may not be detected.
- Only same-origin JavaScript and CSS assets are fetched. Third-party CDN assets are not requested. Redirects are not followed.
- The scanner does not brute-force plugin directories or probe arbitrary plugin-specific endpoints.
- The REST index may be disabled, filtered, cached or incomplete. Endpoint signatures can be shared by multiple plugins.
- Public asset version query parameters are not treated as installed plugin versions. Exact installed versions and activation state require authenticated inventory evidence.
- Coverage is limited to the supplied page and bounded asset set; dynamically loaded assets, pages behind authentication and assets loaded only on other routes may be missed.
- Page bodies are limited to 2 MiB after HTTP decompression and 6 MiB after character decoding. Fingerprint assets are limited to 512 KiB each, 4 MiB total and 24 same-origin files. REST index responses are limited to 2 MiB.
- Generator metadata and asset labels are publisher-controlled. Review exported reports before sharing.

## Development

```sh
go vet ./...
go test -count=1 -cover ./...
go test -race -count=1 ./...
go build ./...
```

CI runs vet, tests and a build on Linux, Windows and macOS, with a separate Linux race job.

### Live WordPress regression

The opt-in test exercises the CLI in both modes over HTTPS. Use a disposable loopback WordPress installation with working REST routes and a TLS certificate trusted by Go. The ordinary test suite uses local TLS fixtures and requires no WordPress installation.

## Responsible use

Use only against systems you own or have permission to assess. Respect the agreed scope and handle collected information as confidential.

WpMapper is an independent project and is not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress trademark and logo guidance](https://wordpress.org/about/logos/).
