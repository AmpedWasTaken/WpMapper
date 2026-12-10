<p align="center">
  <img src="assets/banner.svg" alt="WpMapper" width="100%">
</p>

<p align="center">
  <strong>Fast, passive WordPress reconnaissance in one Go binary.</strong>
</p>

<p align="center">
  <a href="https://github.com/AmpedWasTaken/WpMapper/actions/workflows/ci.yml"><img src="https://github.com/AmpedWasTaken/WpMapper/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.26+">
</p>

## Quick start

**Requirements:** Go 1.26+

```sh
git clone https://github.com/AmpedWasTaken/WpMapper.git
cd WpMapper
go build -o wpmapper .
./wpmapper -url https://example.com
```

Export JSON:

```sh
./wpmapper -url https://example.com -format json > report.json
```

**Windows (PowerShell):**

```powershell
go build -o wpmapper.exe .
.\wpmapper.exe -url https://example.com
```

## What it detects

- HTTPS status, certificate details and security headers.
- WordPress assets, HTML metadata, JavaScript and CSS fingerprints.
- Public WordPress REST routes and likely plugins.
- Plugin and theme versions when authenticated inventory is available.

### Fingerprint coverage

WpMapper combines curated frontend signatures with all three datasets from [WPProbe](https://github.com/Chocapikk/wpprobe):

| Fingerprints | Coverage |
|---|---:|
| Unique plugin slugs | 14,215 |
| Plugin file paths | 12,493 |
| REST endpoints | 46,623 |

File-path fingerprints are matched only against paths already exposed in HTML, JavaScript or CSS. WpMapper does not request those paths or brute-force plugin directories.

## Public vs. authenticated scans

By default, WpMapper performs a public, read-only scan. Fingerprints are candidates, not proof that a plugin is installed or active.

For confirmed plugin/theme inventory, provide a WordPress Application Password:

```sh
export WPMAPPER_AUTH_URL=https://example.com
export WPMAPPER_USER=your-user
export WPMAPPER_APP_PASSWORD=your-application-password

./wpmapper -url https://example.com
```

Use a dedicated account with the permissions required to read the inventory. Credentials are sent only to the configured WordPress installation.

## Notes

- Only the supplied page, the public REST index and a bounded number of same-origin assets are inspected.
- JavaScript and CSS are analyzed as text; they are never executed.
- Redirects are not followed. Include the WordPress subdirectory in `-url` when applicable.
- Public asset references can be stale or cached. Review JSON reports before sharing them.

## Development

```sh
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./...
```

Use only on systems you own or have permission to assess. WpMapper is independent and is not affiliated with WordPress. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for attribution and licenses.
