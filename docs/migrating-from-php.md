# Migrating from PHP

Use a separate document or template instance per request. The table maps common PHPWord operations to their Go equivalents.

Value names are case-sensitive. Block names are case-insensitive. Pass -1 to replace every occurrence, or a positive number for a per-story limit.

| PHPWord | Go |
| --- | --- |
| `addSection` | `Section` |
| `addText` | `Text` |
| `addTextRun` | `Paragraph` |
| `getVariables` | `Variables` |
| `setValue` | `SetValue` |
| `setValues` | `SetValues` |
| `cloneBlock` | `CloneBlock` |
| `cloneRow` | `CloneRow` |
| `deleteRow` | `DeleteRow` |
| `setComplexValue` | `SetRich` |
| `setComplexBlock` | `SetTable` |
| `setCheckbox` | `SetCheckbox` |
| `setUpdateFields` | `SetUpdateFields` |
| `cloneRowAndSetValues` | `FillRows` |
| `cloneBlock with values` | `FillBlock` |
| `replaceBlock` | `ReplaceBlockXML` |
| `replaceXmlBlock` | `ReplaceXMLBlock` |
| `setImageValue` | `SetImage` |
| `setChart` | `SetChart` |
| `applyXslStyleSheet` | `TransformStories` |
| `saveAs` | `SaveAs` |

The transformation methods accept a callback. Your application supplies the engine and trusted stylesheet. Image methods receive PNG, JPEG or GIF bytes from a function and skip the function when the name is absent.

## Differences

`literal-batch-values` keeps replacement values literal across a batch. `imported-field-results` keeps the stored result of an unsupported field and removes the instruction. In particular, opening and converting a file with a FILENAME field does not cause the output file name to appear. Template edits preserve the original field XML.

Use literal unescaped values. Text is escaped by default. The HTML reader accepts HTML5 fragments. The RTF writer emits signed UTF-16 escapes. Word page dimensions round to integer twips. A block edit removes both marker paragraphs. A row deletion includes continuation rows and removes a table when the last row goes.

The readers focus on text. Keep the original file when you need to preserve unsupported features, including embedded objects. Editing restrictions are advisory. They do not encrypt documents.

Each imported HTML list starts a new counter. Use the same named numbering definition for lists you build that should continue across paragraphs. The [parity matrix](../parity.toml) records all supported operations and differences.

## PDF

Pass exported HTML to an application renderer such as `laravel-go-pdf`. The renderer controls fonts and pagination. Disable remote resource loading when rendering user content.
