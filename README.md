# WpMapper

URL-based, authenticated WordPress inventory audit for site administrators.

## Build

Go 1.22 or later:

```sh
go build -o wpmapper .
go test ./...
```

## Usage

Create a revocable WordPress Application Password for an account permitted to inspect plugins and themes. Set the environment variables `WPMAPPER_USER` and `WPMAPPER_APP_PASSWORD` locally. Do not commit credentials.

```sh
wpmapper -url https://wordpress.example
wpmapper -url https://wordpress.example -format json
```

The URL may include a WordPress installation subdirectory.

The tool verifies authentication and reads official REST inventory endpoints using HTTPS GET requests. It reports plugins, themes, versions, activation status and minimum runtime requirements when exposed by the API. Missing access is reported explicitly, not treated as an empty inventory.

No redirects are followed; credentials are not included in reports. This version does not support unauthenticated component discovery, hidden endpoint probing, exploit testing, or WordPress core version detection. A real WordPress integration test is still needed. The older offline inventory and diff commands are removed.
