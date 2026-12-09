# WpMapper

Offline WordPress inventory and audit reporting for site owners and authorized assessments.

WpMapper is a standalone Go CLI. It reads administrator-provided WordPress inventory exports and produces a reproducible report. It does not send network requests, execute PHP, or test remote endpoints.

## Build

Requires Go 1.22 or later.

```sh
go build -o wpmapper .
go test ./...
```

## Usage

Export component inventories from a WordPress installation you administer using WP-CLI:

```sh
wp plugin list --format=json > plugins.json
wp theme list --format=json > themes.json
wp core version > core.txt
```

Then run:

```sh
wpmapper -plugins plugins.json -themes themes.json -core core.txt
wpmapper -plugins plugins.json -themes themes.json -format json
```

The report lists component name, version, status and available update information. Updates are observations, not proof of vulnerabilities. Missing information remains unknown.

## Scope

- Local inventory imports (no active remote scanning)
- Deterministic output and input validation
- Human-readable table and JSON report
- No external dependencies or API keys

## Compare inventories

Save JSON snapshots at two points in time, then compare them:

```sh
wpmapper -plugins plugins.json -themes themes.json -format json > before.json
# After maintenance, export the inventories again.
wpmapper -plugins plugins.json -themes themes.json -format json > after.json
wpmapper diff -before before.json -after after.json
wpmapper diff -before before.json -after after.json -format json
```

The comparison reports added and removed components, version changes, status changes, and update information changes. Only groups explicitly imported in both reports are compared. An omitted inventory is not interpreted as an empty inventory. Older reports without coverage metadata must be regenerated.

Future work: administrator-provided configuration reports and evidence metadata.
