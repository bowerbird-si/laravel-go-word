# Document recipes

Fill an order with repeating lines, store a copy before returning a Laravel response, or convert an uploaded DOCX file to ODT.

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

## Save and download an order

Register `Download` as a GET handler in Laravel for Go. Configure a writable default disk. This example uses a fixed order number. Choose a unique storage key for each real order.

```go
package orders

import (
    "github.com/bowerbird-si/laravel-go-word"
    "github.com/bowerbird-si/laravel-go-word/laravelword"
    "go.laravel.com/storage"
    "go.laravel.com/web"
)

func Download(r *web.Request) *web.Response {
    var doc word.Document
    doc.Section().Text("Order A-42")
    cfg := laravelword.Config{}
    if err := cfg.Store(r, storage.From(r), "orders/A-42.docx", &doc); err != nil {
        return web.Fail(err)
    }
    response, err := cfg.Download(&doc, "A-42")
    if err != nil {
        return web.Fail(err)
    }
    return response
}
```

The handler saves the document before building the response. A storage error stops the download. Pass a filename without its extension to the download method.

## Convert an upload to ODT

Bind the multipart request with `r.Bind[input]()` using an input struct with a `*web.Upload` field. Check that the upload is present, open it with `Open()` and close the file after conversion.

Pass a DOCX reader and a writable destination. Use the [upload limits](security.md#package-read-limits) when accepting files from users.

```go
package orders

import (
    "io"
    "github.com/bowerbird-si/laravel-go-word"
)

func convert(upload io.Reader, output io.Writer) error {
    doc, err := word.Word2007.Read(upload)
    if err != nil {
        return err
    }
    return (word.Writer{Format: word.ODText}).Write(output, doc)
}
```

The conversion creates a new file. Keep the DOCX when you need its original layout, macros or embedded objects.
