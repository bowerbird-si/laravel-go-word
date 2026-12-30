package word

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
)

// ODT writes an OpenDocument text package with automatic character styles.
func (d *Document) ODT() ([]byte, error) {
	if e := d.checkNumbering(); e != nil {
		return nil, e
	}
	od, err := d.odContent()
	if err != nil {
		return nil, err
	}
	styles, body, manifest, objects := &od.styles, &od.body, &od.manifest, od.objects
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	write := func(name, value string, method uint16) error {
		w, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if e != nil {
			return e
		}
		_, e = w.Write([]byte(value))
		return e
	}
	// ODF sniffers expect the MIME value immediately after a complete local header.
	mime := []byte(odMime)
	w, e := z.CreateRaw(&zip.FileHeader{Name: "mimetype", Method: zip.Store, ReaderVersion: 10, CreatorVersion: 20, CRC32: crc32.ChecksumIEEE(mime), CompressedSize64: uint64(len(mime)), UncompressedSize64: uint64(len(mime))})
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(mime); e != nil {
		return nil, e
	}
	for i, p := range od.pictures {
		if e := write(fmt.Sprintf("Pictures/section_image%d.%s", i+1, p.kind), string(p.data), zip.Deflate); e != nil {
			return nil, e
		}
	}
	manifest.add("</manifest:manifest>")
	for id, xml := range objects {
		if e := write(fmt.Sprintf("Formula%d/content.xml", id), xml, zip.Deflate); e != nil {
			return nil, e
		}
	}
	if e := write("META-INF/manifest.xml", manifest.String(), zip.Deflate); e != nil {
		return nil, e
	}
	if e := write("content.xml", styles.String()+body.String(), zip.Deflate); e != nil {
		return nil, e
	}
	metadata, e := d.Properties.core(true)
	if e != nil {
		return nil, e
	}
	if e = write("meta.xml", metadata, zip.Deflate); e != nil {
		return nil, e
	}
	for _, n := range []string{"styles", "settings"} {
		if e := write(n+".xml", fmt.Sprintf("<office:document-%s %s><office:%s/></office:document-%s>", n, odNS, n, n), zip.Deflate); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}

// ReadODT reads paragraphs, spans, headings, tabs, line breaks and counted spaces.
func ReadODT(data []byte) (*Document, error) {
	return PackageLimits{}.ReadODT(data)
}

// ReadODT reads an OpenDocument text file with these package budgets.
func (l PackageLimits) ReadODT(data []byte) (*Document, error) {
	parts, e := l.unpack(data)
	if e != nil {
		return nil, e
	}
	if string(parts["mimetype"]) != odMime {
		return nil, errors.New("word: expected ODT")
	}
	d := new(Document)
	if e = d.Properties.read(parts["meta.xml"]); e != nil {
		return nil, e
	}
	if e = readOD(parts, d, l); e != nil {
		return nil, e
	}
	return d, nil
}
