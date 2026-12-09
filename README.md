<p align="center">
  <img src="assets/banner.svg" alt="WpMapper — WordPress inventory and HTTPS audit toolkit" width="100%">
</p>

<p align="center">
  <strong>Clear, reproducible WordPress security assessment reports from a lightweight Go CLI.</strong>
</p>

<p align="center">
  <a href="https://github.com/AmpedWasTaken/WpMapper/actions/workflows/ci.yml"><img src="https://github.com/AmpedWasTaken/WpMapper/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.22+">
  <img src="https://img.shields.io/badge/status-early%20development-blue" alt="Early development">
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> · <a href="#capabilities">Capabilities</a> · <a href="#reports">Reports</a> · <a href="#limitations">Limitations</a> · <a href="#development">Development</a>
</p>

## Overview

WpMapper is a small WordPress inventory and HTTPS configuration review utility for security professionals, application security engineers and site owners conducting authorized assessments.

Its goal is straightforward: collect clearly defined observations, report them consistently, and make gaps in coverage visible. It does not label missing headers, inaccessible APIs or unknown component versions as confirmed vulnerabilities.

- **Simple:** one executable, one installation URL.
- **Portable:** written in Go with no third-party runtime dependencies.
- **Predictable:** read-only requests, bounded API response bodies, request timeouts and no automatic redirect following.
- **Transparent:** explicit coverage, original component version strings and clear limitations.
- **Automation-friendly:** terminal tables and structured JSON.

## Quick start

Build from source with Go 1.22 or later:

```sh
go build -o wpmapper .
./wpmapper -url https://wordpress.example
```

On Windows, build with `go build -o wpmapper.exe .` and run the executable from PowerShell.

The default public check sends a single HTTPS HEAD request to the supplied URL. No account or API key is required for this check.

## Capabilities

| Capability | Public check | Authorized administrative inventory |
|---|---|---|
| HTTP response status | Yes | Yes |
| Verified TLS and certificate expiry | Yes | Yes |
| Security header presence | Yes | Yes |
| Plugins and themes | Not available | Subject to API permissions |
| Component versions and requirements | Not available | When returned by the API |
| User API HEAD status | Not checked | Yes, no user list collected |
| Inventory validation | Not applicable | Yes |
| Terminal and JSON output | Yes | Yes |

Header presence is an observation, not proof of correct policy enforcement. A HEAD status does not establish whether user data can be retrieved.

## Reports

```sh
./wpmapper -url https://wordpress.example -format json
```

Use the default terminal table for a quick review or JSON for downstream reporting. Reports identify the mode, target, recorded observations, coverage and limitations.

Illustrative public-mode output (synthetic data):

```text
WpMapper | https://wordpress.example
Mode: public
Coverage: [transport]

HTTP status: 200
TLS verified: true
Certificate expiry: 2027-03-01T00:00:00Z
Strict-Transport-Security: present
Content-Security-Policy: not observed
```

The example is intentionally abbreviated. No vulnerability or installation identity is established by this result.

## Authorized administrative inventory

For installations you administer, configure a revocable WordPress Application Password with the required permissions. Set these environment variables locally:

| Variable | Purpose |
|---|---|
| WPMAPPER_AUTH_URL | Exact HTTPS installation URL |
| WPMAPPER_USER | Authorized account name |
| WPMAPPER_APP_PASSWORD | Application Password |

The same CLI command selects the extended inventory automatically when the installation URL matches the configured URL. Credentials are not sent to other targets and are not included in reports. Keep inventory reports confidential.

Invalid or duplicate component identifiers cause the corresponding inventory to be rejected rather than presented as complete. Missing values are displayed as unknown in the terminal. Version strings, including pre-release suffixes, are preserved.

## Limitations

WpMapper is in early development. Public mode currently reviews transport and header presence only. It does not confirm WordPress identity, discover plugins or themes without credentials, enumerate users or hidden endpoints, tokenize remote HTML, determine core versions or validate exploits. Administrative inventory depends on WordPress REST API access and permissions.

The project has local HTTP fixtures and cross-platform CI, but live WordPress integration and comparative scanner accuracy have not been established. Consult the CI status before relying on a build.

## Development

```sh
go vet ./...
go test ./...
go build ./...
```

CI is configured for Linux, Windows and macOS with an additional Go race-detector job. Contributions that improve correctness, accessibility, reporting, test coverage and safe handling of unexpected responses are welcome.

## Responsible use

Use only against systems you own or have permission to assess. Respect the agreed scope and handle collected information as confidential.

WpMapper is an independent project and is not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress trademark and logo guidance](https://wordpress.org/about/logos/).
