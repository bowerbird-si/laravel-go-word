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

## Next

See [Migrating from PHP](migrating-from-php.md) for the behavioural contract.
