# Fill a Word template

```sh
go get github.com/bowerbird-si/laravel-go-word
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

A limit of -1 replaces every occurrence. A positive limit applies separately to the body and each header and footer. With a positive limit, `$0` and `\0` insert the matched placeholder. Use `-1` for literal dollar signs and backslashes. The package escapes XML characters and converts line endings into Word line breaks.

## Build a document for download

Create a document, add a section, and append text as in the first two lines of the example function. Serialize it before sending any headers. Return the resulting bytes as the response body with these headers.

```http
Content-Type: application/vnd.openxmlformats-officedocument.wordprocessingml.document
Content-Disposition: attachment; filename="order.docx"
```

Choose the filename in your application. Treat templates as trusted files. Editing keeps unrelated parts, which may contain external links and embedded objects.

## Laravel downloads and storage

Set `WORD_FORMAT` to `Word2007`, `ODText`, `RTF` or `HTML`. The default is `Word2007`. Supply a filename stem using letters, digits, hyphens and underscores. The download method adds the extension.

Import the `laravelword` subpackage. Read configuration with `laravelword.FromEnv(env)`. In a handler, check the error from `cfg.Download(&doc, "order")` before returning the response. Save a copy with `cfg.Store(ctx, disk, "orders/order.docx", &doc)`.

## Repeat a block from a file

Put `${items}` and `${/items}` in separate paragraphs. Between them, put `${qty} × ${item}`. Each set of values produces one copy of the interior. Placeholders outside the block stay untouched.

```go
package orders

import "github.com/bowerbird-si/laravel-go-word"

func fillOrder() error {
    order, err := word.OpenTemplateFile("order-template.docx")
    if err != nil {
        return err
    }
    if err := order.FillBlock("items", []map[string]string{
        {"item": "Pen", "qty": "2"},
        {"item": "Book", "qty": "1"},
    }); err != nil {
        return err
    }
    return order.SaveAs("order.docx")
}
```

The package writes a private temporary file in the destination directory and renames it into place after serialization. Choose both paths in your application.

## Images and repeated values

Use `SetImage` to replace one image and `SetImages` to replace several. Pass an application-owned supplier of PNG, JPEG or GIF bytes. A name such as `${logo:60x40}` requests a box in pixels. The image keeps its proportions by default. A missing name never calls the supplier. If there are fewer option records than names, the first source supplies the remaining names. An error leaves the batch uncommitted.

Block names and delimiters are literal. A block name matches regardless of case, and the markers must be in the main document. `CloneBlock` reports whether it found the block. The ordinary text replacement methods also search headers and footers.

## Convert a document

Read a document through `Format.Read` and select DOCX, ODT, HTML or RTF on the writer. Word 97 is input only. Use template editing when you need untouched Word parts to survive. A conversion reconstructs the content model and can lose page layout, drawing details and embedded objects.

The DOCX reader accepts DOCM, DOTX and DOTM main parts. Writing the imported model creates a new DOCX without VBA. Saving an edited template preserves unrelated parts and can retain VBA. Use trusted templates.

The reader unwraps content controls and takes the first markup compatibility choice, or the fallback if no choice exists. Grouped text boxes share a frame. A page break or text box sharing a paragraph with text becomes a separate block. Links keep HTTP, HTTPS, mail, telephone and bookmark targets. Other links become plain text.

Missing notes and unreadable embedded images are skipped. Unsupported chart and settings details can be omitted. Package integrity checks still apply to optional parts. Invalid XML, forbidden directives, checksum errors and resource limits can stop the import.

The binary DOC reader extracts the main Word 97–2003 story and direct bold formatting. It keeps field results, drops object and note markers, and turns cell, row and column boundaries into paragraphs. It omits secondary stories and embedded objects. Word 6/95 and encrypted documents are unsupported.

HTML skips print headers and footers by default. Set `HTMLOptions.IncludeHeadersAndFooters` to include the default stories in header and footer elements around each section. Fields display their stored result. Page counters without a result stay empty. Formulas use MathML with a readable alternative in HTML, an embedded formula in ODT and linear text in RTF. ODT and HTML use nested lists. RTF records list levels and numbering in the document list table.

## Next

See [Migrating from PHP](migrating-from-php.md) for the behavioural contract.
