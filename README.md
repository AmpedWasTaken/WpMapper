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

WpMapper inspects the HTTPS response from a WordPress installation URL and can compare page assets with an authenticated component inventory. It ships as a single Go executable for Windows, Linux and macOS.

## Quick start

Build with Go 1.26 or later.

```sh
go build -o wpmapper .
./wpmapper -url https://wordpress.example/
./wpmapper -url https://wordpress.example/ -format json
```

On Windows, build with `go build -o wpmapper.exe .`. Public mode sends one GET to the supplied URL. The client verifies TLS, uses a 15-second request timeout and leaves redirects for the operator to review. A subdirectory installation should include its installation path.

## Capabilities

| Observation | Evidence |
|---|---|
| HTTPS, status and security header presence | Status, certificate expiry and headers from the page GET |
| Script and stylesheet references | `script[src]` and `link[href]` with a `stylesheet` relation |
| Document metadata | Named generator, application-name and description values, detected character encoding and comment count |
| Plugin and theme inventory | Validated JSON from the authenticated WordPress REST API |
| Installed versions, activation state and requirements | Fields returned for each inventory entry |
| User API availability | Authenticated HEAD status on the users route |

The HTML tokenizer reads the response body directly. It decodes character sets and HTML entities, handles unclosed markup, skips template contents and resolves relative references against the first document base. Referenced files stay unfetched. Inline JavaScript, comment text and event handlers are never executed or saved.

## Reports

In JSON, `transport.page` identifies the source URL, method, HTTP status, media type, response kind and analysis status. Each observation records its element and attribute, the first decoded value, the first token position and the occurrence count. Equivalent resolved URLs for the same kind of reference share one observation. Metadata is deduplicated by name and value. The terminal prints the observations and their source.

| Evidence state | Meaning |
|---|---|
| Confirmed | A validated authenticated inventory supplied the identifier, version or status. Each field has its own state. |
| Inferred | A same-origin asset path matches the directory of one known inventory entry. |
| Conflicting | Multiple known plugins share the asset directory. Attribution is ambiguous. |
| Unknown | The inventory omitted a value or the asset has no matching inventory entry. |

For example, the WordPress lab plugin serves `example.js?ver=44` and reports installed version `1.4.0-rc.2`. JSON stores `44` in the observation’s `asset_version_labels` and `1.4.0-rc.2` in the plugin inventory’s `version`. A cached reference can also point to an inactive component. Each successful inventory collection includes its request URL in `inventory_sources`.

## Authorized administrative inventory

Configure a revocable WordPress Application Password for an account with the required permissions.

| Environment variable | Purpose |
|---|---|
| `WPMAPPER_AUTH_URL` | Exact HTTPS installation URL |
| `WPMAPPER_USER` | WordPress account name |
| `WPMAPPER_APP_PASSWORD` | Application Password |

Run the same CLI command. Credentials go to the REST routes for the configured installation. The page GET remains anonymous. Invalid or duplicate inventory identifiers cause the affected collection to be rejected. Check `coverage` and `limitations` before interpreting an empty list. Reports can include sensitive asset query strings and administrative inventory.

## Limitations

- Coverage is one response. Public HTML provides document observations. Plugin and theme attribution uses a validated inventory and the standard same-origin installation directories. CDN URLs, custom content directories and single-file plugins without a dedicated asset directory can remain unattributed.
- The parser accepts `text/html` and recognizable HTML with a missing media type. JSON, redirects, HTTP errors, partial content and unsupported formats are skipped. A server can return a login or error page with HTTP 200. Its observations describe that page.
- A page body is limited to 2 MiB after HTTP decompression and 6 MiB after character decoding. An oversized body is skipped. HTML tokens are limited to 128 KiB, reported values to 2,048 bytes and unique observations to 256. Token and observation limits mark analysis as partial. Administrative API responses retain their separate 8 MiB limit.
- Generator metadata and asset labels are publisher-controlled. Installed core versions, vulnerability status and the completeness of an account’s inventory require independent evidence.

## Development

```sh
go vet ./...
go test -count=1 -cover ./...
go test -race ./...
go build ./...
```

CI runs vet, tests and a build on Linux, Windows and macOS, with a separate Linux race job.

### Live WordPress regression

The opt-in test exercises the CLI in both modes over HTTPS. Use a disposable loopback WordPress 6.8.3 installation with Twenty Twenty-Five 1.3 active, working REST routes and a TLS certificate trusted by Go. Copy `testdata/evidence-lab` into `wp-content/plugins/`, activate Evidence Lab, and set the three administrative environment variables above. Use a loopback IP in the installation URL. Then run the following command (POSIX shell).

```sh
WPMAPPER_TEST_WORDPRESS=1 go test -count=1 -v -run '^TestWordPressLab$' .
```

The test checks the plugin version and active theme version independently of their asset labels. The ordinary test suite uses local TLS fixtures and requires no WordPress installation.

## Responsible use

Use only against systems you own or have permission to assess. Respect the agreed scope and handle collected information as confidential.

WpMapper is an independent project and is not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress trademark and logo guidance](https://wordpress.org/about/logos/).
