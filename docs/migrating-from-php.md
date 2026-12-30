# Migrating from PHP

Use a separate document or template instance per request. Value names are case-sensitive. Block names are case-insensitive. Pass -1 to replace every occurrence, or a positive number for a per-story limit.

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

Use literal unescaped values. Text is escaped by default. The HTML reader accepts HTML5 fragments. The RTF writer emits signed UTF-16 escapes. Word page dimensions round to integer twips. A block edit removes both marker paragraphs. A row deletion includes continuation rows and removes a table when the last row goes.

The readers focus on text. Keep the original file when you need to preserve unsupported features, including embedded objects. Editing restrictions are advisory. They do not encrypt documents.

## PDF

Pass exported HTML to an application renderer such as `laravel-go-pdf`. The renderer controls fonts and pagination. Disable remote resource loading when rendering user content.
