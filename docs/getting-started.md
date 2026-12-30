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

A limit of -1 replaces every occurrence. A positive limit applies separately to the body and each header and footer. Use literal text for values. The package escapes XML characters and converts line endings into Word line breaks.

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

## Next

See [Migrating from PHP](migrating-from-php.md) for the behavioural contract.
