# Third-party notices

## WPProbe plugin fingerprint datasets

The following data files are derived from [Chocapikk/WpProbe](https://github.com/Chocapikk/wpprobe), pinned to source commit:

https://github.com/Chocapikk/wpprobe/commit/651a3a9cd7e9af41f45cb4fd4379df4d487d4b0c

| WpMapper data file | WPProbe source file | Imported data |
|---|---|---|
| `signatures/wpprobe-endpoints.jsonl` | `internal/file/files/scanned_plugins.json` | 5,344 plugin slugs; 46,623 exact REST endpoint signatures |
| `signatures/wpprobe-plugin-files.txt` | `internal/file/files/plugin_fingerprints.txt` | 12,493 exact plugin-relative file paths across 7,131 slugs |
| `signatures/wpprobe-plugin-slugs.txt` | `internal/file/files/wordpress_plugins.txt` | 9,988 unique plugin slugs |

The union of these three datasets contains 14,215 unique plugin slugs. WpMapper uses the endpoint dataset for exact public REST route matching, the file-path dataset only to recognize paths already exposed in fetched HTML/JavaScript/CSS, and the slug list as an additional plugin-name catalog. It does not import WPProbe scanner source code or use its file-path list to make brute-force requests.

Copyright (c) 2025 Valentin Lobstein (Chocapikk) <balgogan@protonmail.com>

MIT License

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
