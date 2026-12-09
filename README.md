<p align="center">
  <img src="assets/banner.svg" alt="WpMapper — WordPress inventory and HTTPS audit toolkit" width="100%">
</p>
<p align="center"><img src="https://s.w.org/style/images/about/WordPress-logotype-wmark.png?0=" width="64" alt="WordPress logo"></p>
<p align="center"><strong>Inspect HTTPS configuration and inventory WordPress components using a single CLI.</strong></p>

## Features

| Feature | Public mode | Authenticated mode |
|---|---|---|
| HTTPS status and certificate expiry | Yes | Yes |
| Security header presence | Yes | Yes |
| Plugin and theme inventory | No | Yes, subject to API permissions |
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

For a WordPress installation you administer, create a revocable Application Password with appropriate permissions. Set `WPMAPPER_USER` and `WPMAPPER_APP_PASSWORD` in your local environment.

```sh
wpmapper -url https://wordpress.example -mode authenticated
wpmapper -url https://wordpress.example -mode authenticated -format json
```

The authenticated mode verifies identity using the official API, requests plugin and theme inventory, and checks HTTPS configuration. Restricted inventories are reported as unavailable. Credentials are never included in the report.

## Limitations

This is an inventory and configuration review utility, not an exploit scanner. Public mode does not enumerate components or hidden endpoints. Core version detection is not implemented. Authenticated results depend on account permissions and REST API availability. No live WordPress integration test has yet been performed.

## Development

```sh
go test ./...
go vet ./...
```

WpMapper is an independent project, not affiliated with WordPress. The WordPress logo is from the [official logo resources](https://wordpress.org/about/logos/).
