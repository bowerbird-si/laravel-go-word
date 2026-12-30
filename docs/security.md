# Working with documents

Use this development version with trusted templates and synthetic test files. The writers escape literal text. Editing a DOCX preserves unrelated parts, including embedded files, external references and potentially active content. A macro replacement is not a sanitization step.

Pass image bytes through the application. Do not turn a path or URL taken from a document into a filesystem read or a request. The image supplier is called only when a matching name is present.

Choose the download name and storage destination in application code. Finish serialization before sending response headers. If you need a password to open a file, use an encryption tool. Word editing modes only request restrictions from a compatible editor.

Only use the XML replacement methods with markup your application controls. The story transformation callback receives document XML. If you connect an XSLT engine, choose the stylesheet in your application, disable external documents, includes, file and network access and extension functions, and enforce time and output limits. Return an error to discard every edit in the batch.

## Package read limits

The default ceilings are 32 MiB for input, 32 MiB per expanded entry, 128 MiB of expanded data and 4,096 ZIP entries. Lower any of them for a particular read. Zero leaves the default in place.

For example, `limits := word.PackageLimits{InputBytes: 4 << 20, Entries: 256}` sets a 4 MiB input budget and a 256-entry maximum. Use `limits.OpenTemplate(data)`, `limits.ReadDOCX(data)` or `limits.ReadODT(data)`. Inspect failures with `errors.As` and a `*word.LimitError`.

The other ceilings are 128 nested elements or groups, 256 attributes per element, 100,000 relationships, 500,000 XML nodes, 150,000 imported document nodes, 32 MiB of text and copied data, 16 MiB per image, 32 million pixels per document and 128 MiB of serialized output. Repeated headers, notes and images count each time they appear. Each distinct image is decoded once. Formatting names in Word runs can have up to 255 characters. Smaller writer limits check the completed buffer before delivery. They do not cap process memory.

Use `PackageLimits.Read` to limit stream input, `PackageLimits.NewPicture` for image construction and `Writer.Limits` for delivery. To refuse declared external relationships, macros, controls, embedded packages, `altChunk` and DDE or INCLUDE fields, call `RejectActiveContent` before editing a template. This check cannot establish that an arbitrary upload is safe. Use `Part` for inspection and reserve `ReplacePart` for trusted package data.

To restrict editing, choose an editing mode and call `Settings.SetEditingPassword`. An omitted salt generates 16 random bytes. Zero selects 100,000 iterations. The SHA-1 verifier exists for compatibility with Word. It provides no confidentiality.

Report problems privately as described in [the security policy](../SECURITY.md).
