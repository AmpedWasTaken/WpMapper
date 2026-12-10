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

On Windows, build with **go build -o wpmapper.exe .**. The client verifies TLS, uses a 15-second request timeout and leaves redirects for the operator to review. A public scan fetches the supplied page, a bounded set of same-origin script/style assets, and up to two public REST API index URLs. Redirects are not followed. A subdirectory installation should include its installation path.

## Capabilities

| Observation | Evidence |
|---|---|
| HTTPS, status and security header presence | Status, certificate expiry and headers from the page GET |
| Script and stylesheet references | Script, stylesheet and resource-hint observations |
| Images and resource hints | Images, module preloads, and preloads for scripts, styles, fonts and images |
| Plugin asset paths | Public references containing **wp-content/plugins/{slug}/** |
| Inline and external JavaScript/CSS | Plugin-specific namespaces, configuration objects, selectors and class names |
| Public REST endpoints | Plugin-specific namespaces from **/wp-json/** or **?rest_route=/** |
| Plugin fingerprints | Weighted evidence from independent sources, with confidence and ambiguity indicators |
| Document metadata | Named generator, application-name and description values, detected character encoding and comment count |
| Plugin and theme inventory | Validated JSON from the authenticated WordPress REST API |
| Installed versions, activation state and requirements | Fields returned for each inventory entry |
| User API availability | Authenticated HEAD status on the users route |

The HTML tokenizer reads the response body directly. It decodes character sets and HTML entities, handles unclosed markup, skips template contents and resolves relative references against the first document base. Referenced JavaScript and CSS files are fetched only when they are same-origin, with per-file, total-byte and request-count limits. Inline JavaScript and CSS are inspected as text; they are never executed.

## Plugin recognition

The embedded catalog combines 40 curated HTML/JavaScript/CSS signatures with all three WPProbe plugin datasets, pinned to source commit `651a3a9cd7e9af41f45cb4fd4379df4d487d4b0c`. WPProbe’s datasets together cover 14,215 unique plugin slugs, 12,493 exact plugin-file path fingerprints across 7,131 slugs, and 46,623 exact REST endpoint fingerprints across 5,344 slugs. Its popularity list contains 9,988 unique plugin slugs.

Curated frontend signatures can be added to **signatures/plugins.json** without changing the scanner engine. The imported WPProbe datasets are stored in **signatures/wpprobe-plugin-slugs.txt**, **signatures/wpprobe-plugin-files.txt**, and **signatures/wpprobe-endpoints.jsonl**. Their source and MIT attribution are documented in **THIRD_PARTY_NOTICES.md**.

WpMapper combines:
- **HTML attributes:** plugin-specific classes, IDs and data attributes.
- **Asset paths:** direct references to **wp-content/plugins/{slug}/**, including exact relative file paths from WPProbe when they are exposed in markup, JavaScript or CSS.
- **JavaScript:** plugin namespaces, localized configuration objects and known AJAX action identifiers.
- **CSS:** plugin-specific selectors, class names and stylesheet markers.
- **REST API:** public plugin namespaces exposed by the WordPress route index, including the query-based fallback when pretty REST URLs are unavailable.

Each candidate includes:
- A confidence score and low/medium/high label.
- The exact matched marker and its source.
- The evidence category (plugin directory path, known plugin file path, JavaScript, stylesheet, HTML marker, AJAX action or REST endpoint).
- An ambiguity indicator when an endpoint signature is shared.

A plugin directory path is strong evidence that a public asset references that plugin slug. JavaScript/CSS markers and REST routes are supporting fingerprints. Public fingerprints are candidates, not proof that a plugin is currently installed or active. A cached asset, stale HTML, copied script or shared endpoint can produce a match.

WPProbe file-path signatures are matched only against paths already exposed in the supplied HTML, JavaScript or CSS; WpMapper never requests those files as probes. The scanner does not brute-force plugin directories or probe arbitrary plugin-specific endpoints. Only the public REST index and referenced same-origin assets are fetched.

### Supported component recognition

Public fingerprints supplement the existing authenticated inventory; they do not replace it.

| Component type | Public fingerprinting | Authenticated inventory |
|---|---|---|
| Standard plugins | Asset paths, HTML/JS/CSS signatures and REST routes | Identity, version and status when returned |
| Single-file plugins | Only when public code or routes expose a signature | Identity, version and status when returned |
| Themes, including child themes | Public asset references | Identity, version and status when returned |

## Reports

Public reports explicitly mark installed component inventory as **not_assessed** (JSON: **component_inventory_status**). Empty plugin and theme arrays in this mode do not mean the installation has no plugins or themes. The terminal does not display an empty installed-component table in public mode.

Interactive terminal reports feature an ASCII WordPress-inspired glitch emblem with a blue-to-white ANSI truecolor gradient. Redirected output and unsupported consoles use plain ASCII. Set **NO_COLOR=1** to disable color, or **CLICOLOR_FORCE=1** to request ANSI color explicitly in a compatible terminal. JSON output never includes the banner or terminal color codes.

In JSON, **transport.page** identifies the source URL, method, HTTP status, media type, response kind and analysis status. Each observation records its element and attribute, the first decoded value (with query strings and fragments removed for asset references in reports), the first token position and the occurrence count. Equivalent resolved URLs for the same kind of reference share one observation. Metadata is deduplicated by name and value. The terminal prints the observations and their source.

The **plugin_fingerprinting** object contains:
- **plugins:** candidate plugin slugs, names, confidence, ambiguity and matched evidence.
- **signature_count:** the total number of merged plugin slugs.
- **wpprobe_slug_count:** unique slugs across all three imported WPProbe datasets.
- **plugin_catalog_count:** unique slugs in WPProbe’s popularity catalog.
- **file_path_signature_count:** exact plugin-relative file paths imported from WPProbe.
- **endpoint_signature_count:** exact REST endpoint signatures imported from WPProbe.
- **assets:** same-origin JavaScript/CSS request status, analyzed byte count and analysis result.
- **rest_endpoints:** discovered non-core REST routes.
- **coverage** and **limitations:** what was actually inspected and what was unavailable.

Query strings and fragments are removed from exported asset URLs and evidence sources. The report never copies complete JavaScript or CSS bodies into its output.

| Evidence state | Meaning |
|---|---|
| Confirmed | A validated authenticated inventory supplied the identifier, version or status. Each field has its own state. |
| Inferred | A same-origin asset path matches the directory of one known inventory entry. |
| Conflicting | Multiple known plugins share the asset directory. Attribution is ambiguous. |
| Fingerprint candidate | Public code, path or route evidence matches an embedded plugin signature. |
| Unknown | The inventory omitted a value or the asset has no matching inventory entry. |
| Invalid | A nonempty inventory value contains surrounding whitespace or unsafe control characters; it is not confirmed. |

Asset labels such as **?ver=44** are kept separate from installed plugin versions; a public cache-busting value is never treated as proof of the installed version. A cached asset can also refer to an inactive component. Each successful authenticated inventory collection includes its request URL in **inventory_sources**.

### Export reliability

A report write failure is returned to the CLI rather than silently accepting a truncated terminal export. Public mode remains usable without credentials. Public fingerprints remain separate from confirmed installed-component inventory.

## Authorized administrative inventory

Configure a revocable WordPress Application Password for an account with the required permissions.

| Environment variable | Purpose |
|---|---|
| WPMAPPER_AUTH_URL | Exact HTTPS installation URL |
| WPMAPPER_USER | WordPress account name |
| WPMAPPER_APP_PASSWORD | Application Password |

Run the same CLI command. Credentials go to the REST routes for the configured installation. The page and public fingerprint requests remain anonymous. Invalid or duplicate inventory identifiers cause the affected collection to be rejected. Check **coverage** and **limitations** before interpreting an empty list. Exported asset references omit URL query strings and fragments by default. Explicit asset version labels, path segments, metadata and administrative inventory can still contain sensitive information; review reports before sharing.

## Limitations

- Public fingerprints identify exposed references and code, not definitive installed-component inventory. Plugins with no public assets, no recognizable inline code and no public REST routes may not be detected.
- Only same-origin JavaScript and CSS assets are fetched. Third-party CDN assets are not requested. Redirects are not followed.
- WPProbe file-path signatures are passive evidence only; WpMapper does not request or probe those paths.
- The scanner does not brute-force plugin directories or probe arbitrary plugin-specific endpoints.
- The REST index may be disabled, filtered, cached or incomplete. Endpoint signatures can be shared by multiple plugins.
- Public asset version query parameters are not treated as installed plugin versions. Exact installed versions and activation state require authenticated inventory evidence.
- Coverage is limited to the supplied page and bounded asset set; dynamically loaded assets, pages behind authentication and assets loaded only on other routes may be missed.
- A page body is limited to 2 MiB after HTTP decompression and 6 MiB after character decoding. Fingerprint assets are limited to 512 KiB each, 4 MiB total and 24 same-origin files. REST index responses are limited to 2 MiB. Existing HTML token and observation limits still apply.
- Generator metadata and asset labels are publisher-controlled. Installed core versions, vulnerability status and the completeness of an account's inventory require independent evidence.

## Development

```sh
go vet ./...
go test -count=1 -cover ./...
go test -race -count=1 ./...
go build ./...
```

CI runs vet, tests and a build on Linux, Windows and macOS, with a separate Linux race job.

## Responsible use

Use only against systems you own or have permission to assess. Respect the agreed scope and handle collected information as confidential.

WpMapper is an independent project and is not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress trademark and logo guidance](https://wordpress.org/about/logos/).
