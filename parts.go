package word

const wordNS = `http://schemas.openxmlformats.org/wordprocessingml/2006/main`
const relNS = `http://schemas.openxmlformats.org/officeDocument/2006/relationships`
const typesStart = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>`
const relsStart = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
const docStart = `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>`
const contentType = `application/vnd.openxmlformats-officedocument.wordprocessingml.`
