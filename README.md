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
| Must-use plugins and drop-ins | Optional administrator inventory, including files with no front-end assets |
| Document metadata | Named generator, application-name and description values, detected character encoding and comment count |
| Plugin and theme inventory | Validated JSON from the authenticated WordPress REST API |
| Installed versions, activation state and requirements | Fields returned for each inventory entry |
| User API availability | Authenticated HEAD status on the users route |

The HTML tokenizer reads the response body directly. It decodes character sets and HTML entities, handles unclosed markup, skips template contents and resolves relative references against the first document base. Referenced JavaScript and CSS files are fetched only when they are same-origin, with per-file, total-byte and request-count limits. Inline JavaScript and CSS are inspected as text; they are never executed.

## Plugin recognition

The embedded, data-driven signature catalog covers 40 commonly encountered plugins, including WooCommerce, Elementor, Elementor Pro, Yoast SEO, Rank Math, Contact Form 7, WPForms, Gravity Forms, Advanced Custom Fields, Jetpack, WPML, Polylang, Wordfence, LiteSpeed Cache, WP Rocket, The Events Calendar, GiveWP, Easy Digital Downloads, and popular form, gallery, builder, analytics and cookie plugins.

New signatures can be added to **signatures/plugins.json** without changing the scanner engine.

WpMapper combines:
- **HTML attributes:** plugin-specific classes, IDs and data attributes.
- **Asset paths:** direct references to **wp-content/plugins/{slug}/**, including references found in markup and asset source.
- **JavaScript:** plugin namespaces, localized configuration objects and known AJAX action identifiers.
- **CSS:** plugin-specific selectors, class names and stylesheet markers.
- **REST API:** public plugin namespaces exposed by the WordPress route index, including the query-based fallback when pretty REST URLs are unavailable.

Each candidate includes:
- A confidence score and low/medium/high label.
- The exact matched marker and its source.
- The evidence category (asset path, JavaScript, stylesheet, HTML marker, AJAX action or REST endpoint).
- An ambiguity indicator when an endpoint signature is shared.

A plugin directory path is strong evidence that a public asset references that plugin slug. JavaScript/CSS markers and REST routes are supporting fingerprints. Public fingerprints are candidates, not proof that a plugin is currently installed or active. A cached asset, stale HTML, copied script or shared endpoint can produce a match.

The scanner does not brute-force plugin directories or probe arbitrary plugin-specific endpoints. Only the public REST index and referenced same-origin assets are fetched.

### Supported component recognition

Public fingerprints supplement the existing authenticated inventory; they do not replace it.

| Component type | Public fingerprinting | Authenticated inventory |
|---|---|---|
| Standard plugins | Asset paths, HTML/JS/CSS signatures and REST routes | Identity, version and status when returned |
| Single-file plugins | Only when public code or routes expose a signature | Identity, version and status when returned |
| Themes, including child themes | Public asset references | Identity, version and status when returned |
| Must-use plugins | Only if public output exposes a recognizable reference | Top-level files with the optional administrative helper |
| Drop-ins | Usually not publicly fingerprintable | Recognized files with the optional administrative helper |

### Named regression fixtures

The repository includes an opt-in local WordPress integration test for these known components:

| Component | Type | Expected installed version |
|---|---|---|
| Evidence Lab | Test plugin | 1.4.0-rc.2 |
| Twenty Twenty-Five | Theme | 1.3 |
| wpmapper-test-loader.php | Must-use fixture | 3.1-rc.2 |
| maintenance.php | Drop-in fixture | 2.4 |

These are test fixtures, not a catalog of public HTML fingerprints. Running the local integration test is required to verify these expectations against a live installation.

## Reports

Public reports explicitly mark installed component inventory as **not_assessed** (JSON: **component_inventory_status**). Empty plugin and theme arrays in this mode do not mean the installation has no plugins or themes. The terminal does not display an empty installed-component table in public mode.

Interactive terminal reports feature an ASCII WordPress-inspired glitch emblem with a blue-to-white ANSI truecolor gradient. Redirected output and unsupported consoles use plain ASCII. Set **NO_COLOR=1** to disable color, or **CLICOLOR_FORCE=1** to request ANSI color explicitly in a compatible terminal. JSON output never includes the banner or terminal color codes.

In JSON, **transport.page** identifies the source URL, method, HTTP status, media type, response kind and analysis status. Each observation records its element and attribute, the first decoded value (with query strings and fragments removed for asset references in reports), the first token position and the occurrence count. Equivalent resolved URLs for the same kind of reference share one observation. Metadata is deduplicated by name and value. The terminal prints the observations and their source.

The **plugin_fingerprinting** object contains:
- **plugins:** candidate plugin slugs, names, confidence, ambiguity and matched evidence.
- **signature_count** and **endpoint_signature_count:** the size of the merged plugin catalog and its exact REST route dataset.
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

For example, the WordPress lab plugin serves **example.js?ver=44** and reports installed version **1.4.0-rc.2**. JSON stores **44** in the observation's asset version labels and **1.4.0-rc.2** in the plugin inventory's version. A cached reference can also point to an inactive component. Each successful inventory collection includes its request URL in **inventory_sources**.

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

### Must-use plugins and drop-ins

On a site you administer, copy [wpmapper-inventory](wordpress/wpmapper-inventory/) to **wp-content/plugins/** and activate **WpMapper Extended Inventory**. Run the usual authenticated CLI command. The helper adds an explicitly requested field to the existing current-user REST response. On single-site WordPress it requires **manage_options**. On multisite it requires **manage_network_plugins**.

The JSON report lists the files separately under **must_use_plugins** and **drop_ins**. The table shows their file names and declared versions. A missing version or runtime activation state is shown as unknown. Each successful collection has a coverage entry, including an empty collection. Without the helper or the necessary permissions, coverage is limited to the standard inventory.

The must-use list covers top-level files recognized by WordPress. A loader that includes additional code from subdirectories produces one inventory entry for the loader. Drop-ins cover the special files recognized by that WordPress installation.

## Limitations

- Public fingerprints identify exposed references and code, not definitive installed-component inventory. Plugins with no public assets, no recognizable inline code and no public REST routes may not be detected.
- Only same-origin JavaScript and CSS assets are fetched. Third-party CDN assets are not requested. Redirects are not followed.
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

### Live WordPress regression

The opt-in test exercises the CLI in both modes over HTTPS. Use a disposable loopback WordPress 6.8.3 installation with Twenty Twenty-Five 1.3 active, working REST routes and a TLS certificate trusted by Go. Copy **testdata/evidence-lab** into **wp-content/plugins/**, activate Evidence Lab, and set the three administrative environment variables above. Use a loopback IP in the installation URL. Then run the following command (POSIX shell).

```sh
WPMAPPER_TEST_WORDPRESS=1 go test -count=1 -v -run '^TestWordPressLab$' .
```

The test checks the plugin version and active theme version independently of their asset labels. To include the extended inventory in the live test, activate the helper on the disposable site, copy the files from **testdata/extended/** into the corresponding locations under **wp-content/**, and also set **WPMAPPER_TEST_EXTENDED=1**. The assertions check both file versions and their authenticated provenance. The ordinary test suite uses local TLS fixtures and requires no WordPress installation.

## Responsible use

Use only against systems you own or have permission to assess. Respect the agreed scope and handle collected information as confidential.

WpMapper is an independent project and is not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress trademark and logo guidance](https://wordpress.org/about/logos/).
