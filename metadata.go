package word

import (
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const dcNS = "http://purl.org/dc/elements/1.1/"
const coreNS = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
const propsNS = "http://schemas.openxmlformats.org/officeDocument/2006/"

// Properties describes an office document.
type Properties struct {
	Creator, Title, Description, Subject, Keywords, Category, LastModifiedBy, Company, Manager string
	Custom                                                                                     []Property
}

// Property accepts string, bool, int32, float64 and time.Time values.
type Property struct {
	Name  string
	Value any
}

func (m *markup) element(tag, value string) {
	if value == "" {
		return
	}
	m.add("<" + tag + ">")
	m.literal(value)
	m.add("</" + tag + ">")
}
func (p Properties) core(odt bool) (string, error) {
	var x markup
	if odt {
		x.add(`<office:document-meta xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:dc="` + dcNS + `" office:version="1.2"><office:meta>`)
	} else {
		x.add(`<cp:coreProperties xmlns:cp="` + coreNS + `" xmlns:dc="` + dcNS + `">`)
	}
	x.element("dc:creator", p.Creator)
	x.element("dc:title", p.Title)
	x.element("dc:description", p.Description)
	x.element("dc:subject", p.Subject)
	if odt {
		x.add("</office:meta></office:document-meta>")
	} else {
		x.element("cp:keywords", p.Keywords)
		x.element("cp:category", p.Category)
		x.element("cp:lastModifiedBy", p.LastModifiedBy)
		x.add("</cp:coreProperties>")
	}
	return x.String(), x.err
}
func (p Properties) write(parts map[string][]byte, types *markup) error {
	var rels markup
	rels.add(strings.TrimSuffix(string(parts["_rels/.rels"]), "</Relationships>"))
	put := func(name, kind, mime, text string) {
		rels.format(`<Relationship Id="%s" Type="%s" Target="docProps/%s.xml"/>`, name, kind, name)
		types.format(`<Override PartName="/docProps/%s.xml" ContentType="application/vnd.openxmlformats-%s+xml"/>`, name, mime)
		parts["docProps/"+name+".xml"] = []byte(text)
	}
	core, e := p.core(false)
	if e != nil {
		return e
	}
	put("core", "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties", "package.core-properties", core)
	var app markup
	app.add(`<Properties xmlns="` + propsNS + `extended-properties">`)
	app.element("Company", p.Company)
	app.element("Manager", p.Manager)
	app.add("</Properties>")
	if app.err != nil {
		return app.err
	}
	put("app", relNS+"/extended-properties", "officedocument.extended-properties", app.String())
	if len(p.Custom) > 0 {
		var x markup
		x.add(`<Properties xmlns="` + propsNS + `custom-properties" xmlns:vt="` + propsNS + `docPropsVTypes">`)
		seen := map[string]bool{}
		for i, item := range p.Custom {
			if item.Name == "" || seen[item.Name] {
				return errors.New("word: invalid property name")
			}
			seen[item.Name] = true
			x.format(`<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="%d" name="`, i+2)
			x.literal(item.Name)
			x.add(`">`)
			var tag, value string
			switch v := item.Value.(type) {
			case string:
				tag, value = "lpwstr", v
			case bool:
				tag, value = "bool", strconv.FormatBool(v)
			case int32:
				tag, value = "i4", fmt.Sprint(v)
			case float64:
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return errors.New("word: invalid property number")
				}
				tag, value = "r8", strconv.FormatFloat(v, 'f', -1, 64)
			case time.Time:
				tag, value = "filetime", v.UTC().Format("2006-01-02T15:04:05-07:00")
			default:
				return errors.New("word: unsupported property type")
			}
			x.add("<vt:" + tag + ">")
			x.literal(value)
			x.add("</vt:" + tag + "></property>")
			if x.err != nil {
				return x.err
			}
		}
		x.add("</Properties>")
		put("custom", relNS+"/custom-properties", "officedocument.custom-properties", x.String())
	}
	rels.add("</Relationships>")
	parts["_rels/.rels"] = []byte(rels.String())
	return rels.err
}
func (p *Properties) read(data []byte) error {
	if data == nil {
		return nil
	}
	var dest *string
	var text strings.Builder
	return walkXML(data, func(tok xml.Token, _, _ int) error {
		switch el := tok.(type) {
		case xml.StartElement:
			dest = nil
			text.Reset()
			switch el.Name.Space {
			case dcNS:
				dest = map[string]*string{"title": &p.Title, "creator": &p.Creator, "description": &p.Description, "subject": &p.Subject}[el.Name.Local]
			case coreNS:
				dest = map[string]*string{"keywords": &p.Keywords, "category": &p.Category, "lastModifiedBy": &p.LastModifiedBy}[el.Name.Local]
			case propsNS + "extended-properties":
				dest = map[string]*string{"Manager": &p.Manager, "Company": &p.Company}[el.Name.Local]
			}
		case xml.CharData:
			if dest != nil {
				text.Write(el)
			}
		case xml.EndElement:
			if dest != nil {
				*dest = text.String()
				dest = nil
			}
		}
		return nil
	})
}
