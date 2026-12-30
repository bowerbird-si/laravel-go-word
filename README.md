# laravel-go-word

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-word/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-word/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-word) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-word/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20839%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Independent Go implementation of the behaviour of [`phpoffice/phpword`](https://github.com/PHPOffice/PHPWord). See [Differences from PHP](#differences-from-php) before migrating from PHPWord.

Create documents, fill DOCX templates, read and convert DOCX, ODT, RTF and HTML, and import Word 97 files.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-word@v0.1.0
```

Fill a template in memory. An existing DOCX file can supply the bytes instead.

```go
package word_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-word"
)

func Example() {
	var doc word.Document
	doc.Section().Text("Order ${number}")
	data, err := doc.DOCX()
	if err != nil {
		panic(err)
	}
	template, err := word.OpenTemplate(data)
	if err != nil {
		panic(err)
	}
	if err := template.SetValue("number", "A-42", -1); err != nil {
		panic(err)
	}
	out, err := template.Save()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(out) > 0)
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go). CI compiles it and checks the output.

## Build a document for download

Add text with `doc.Section().Text("Order A-42")`. In your handler, call `laravelword.Config{}.Download(&doc, "order")` and check its error before returning the response. See [Getting started](docs/getting-started.md) for storage, configuration and repeated template blocks.

## Convert documents

Read DOCX, DOCM, DOTX, DOTM, ODT, HTML, RTF or the main text of Word 97–2003 DOC files. Write DOCX, ODT, HTML or RTF. A new DOCX omits macros. Editing a template preserves untouched parts, including macros. See [Conversion limits](docs/getting-started.md#convert-a-document).

We tested 299 real files. All 120 readable DOCX-family files retained the full reference text. The reader opened about 83% of the 160 older `.doc` files (133). Some symbols, list labels and note markers can be lost. Keep the original file if layout or embedded objects matter.

## PHP parity

<!-- kit:parity -->
Follows [phpoffice/phpword](https://github.com/PHPOffice/PHPWord) 1.4.0 (commit `6d75328229bc`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 157 | 66 | 91 | 0 | 839 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-word/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

The [migration guide](docs/migrating-from-php.md) maps PHPWord calls to this API. The [parity matrix](parity.toml) lists each intentional difference.

- A batch of template values runs once. A placeholder inside a replacement stays literal.
- Each imported HTML list starts its own counter, even when two lists share a style.
- Unsupported fields become their stored text on conversion. Template edits keep the original field markup.
- PDF rendering stays with an external renderer because PHP delegates it too.
- RTF uses signed UTF-16 units so supplementary characters can round trip.
- Word pages use integer twips. Page references use actual bookmark names.
- Word styles have explicit identifiers and review IDs are numeric so references resolve.
- Scatter charts use numeric X values for a numeric axis.
- Template edits replace whole marker paragraphs to keep the XML well formed.
- Deleting a merged row includes all continuation rows regardless of XML whitespace.
  Removing the last data row removes the table to avoid an empty grid.
- Escape ordinary text by default. Insert literal text without pre-escaping it.
- Accept HTML5 fragments, including missing body tags and unclosed paragraphs.
- Keep Unicode RTF text, OpenDocument table and link text, and Office Math runs when reading.

## Provenance

This package is an independent implementation of the behaviour of
[phpoffice/phpword](https://github.com/PHPOffice/PHPWord), which is licensed under LGPL-3.0-only. It was written from
public specifications and from the observed behaviour of the PHP package, and contains no code from it.
The parity fixtures are outputs recorded by running the PHP package.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-word/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-word` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
87 tests · 839 PHP fixtures · 4 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-word`](https://github.com/bowerbird-si/laravel-rust-word): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Follows the behaviour of [phpoffice/phpword](https://github.com/PHPOffice/PHPWord); see [Provenance](#provenance).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
