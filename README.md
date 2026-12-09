<p align="center">
  <img src="assets/banner.svg" alt="WpMapper — WordPress inventory and HTTPS audit toolkit" width="100%">
</p>
<p align="center"><strong>Inspect HTTPS configuration and inventory WordPress components using a single CLI.</strong></p>

## Features

| Feature | Public mode | Authenticated mode |
|---|---|---|
| HTTPS status and certificate expiry | Yes | Yes |
| Security header presence | Yes | Yes |
| Plugin and theme inventory | No | Yes, subject to API permissions |
| User API HEAD status (no user list) | No | Yes |
| Component versions and requirements | No | When exposed by the API |
| JSON and terminal reports | Yes | Yes |

## Quick start

Requires Go 1.22 or later.

```sh
go build -o wpmapper .
wpmapper -url https://wordpress.example
```

Public mode sends one HTTPS HEAD request to the supplied URL. It does not require credentials, query the REST API, follow redirects or crawl the site. Missing headers are observations, not confirmed vulnerabilities. It does not confirm that a site runs WordPress.

## Authenticated inventory

For a WordPress installation you administer, create a revocable Application Password with appropriate permissions. Set `WPMAPPER_AUTH_URL` to the exact HTTPS installation URL, and set `WPMAPPER_USER` and `WPMAPPER_APP_PASSWORD` in your local environment. The CLI automatically selects authenticated inventory for that installation; no mode flag is needed. A different target uses public mode and does not receive those credentials.

```sh
wpmapper -url https://wordpress.example
wpmapper -url https://wordpress.example -format json
```

The authenticated mode verifies identity using the official API, requests plugin and theme inventory, and checks HTTPS configuration. It also records the authenticated user collection HEAD response status without fetching a user list. HEAD acceptance does not prove that user data can be read. Restricted inventories are reported as unavailable. Credentials are never included in the report.

## Limitations

This is an inventory and configuration review utility, not an exploit scanner. Public mode does not enumerate components or hidden endpoints. Core version detection is not implemented. Authenticated results depend on account permissions and REST API availability. No live WordPress integration test has yet been performed.

## Development

```sh
go test ./...
go vet ./...
```

### Inventory accuracy fixtures

```sh
go test -run TestFixture -v
go test -run '^, not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress logo resources and trademark guidance](https://wordpress.org/about/logos/).
 -bench BenchmarkFixtureAccuracy -benchmem
```

The test-only synthetic inventory contains 60 components. The metric helper distinguishes missing and unexpected components, duplicate entries, unknown or conflicting versions, and exact version matches. These tests validate the measurement logic, not the discovery accuracy of a live website scanner. Pre-release version strings remain distinct.

WpMapper is an independent project, not affiliated with WordPress. The banner includes the WordPress mark from [Simple Icons](https://github.com/simple-icons/simple-icons/blob/develop/icons/wordpress.svg); see the [WordPress logo resources and trademark guidance](https://wordpress.org/about/logos/).
