package word

import (
	"encoding/xml"
	"strings"
)

// ExtractVariables reads trimmed default macros from direct body paragraphs in order, including duplicates.
func ExtractVariables(data []byte) ([]string, error) {
	t, e := PackageLimits{}.openPackage(data, false)
	if e != nil {
		return nil, e
	}
	names := []string{}
	var text strings.Builder
	var stack []string
	e = walkXML(t.parts[t.stories[0]], func(tok xml.Token, _, _ int) error {
		switch v := tok.(type) {
		case xml.StartElement:
			tag := ""
			if v.Name.Space == wordNS {
				tag = v.Name.Local
			}
			stack = append(stack, tag)
		case xml.CharData:
			if len(stack) == 5 && stack[1] == "body" && stack[2] == "p" && stack[3] == "r" && stack[4] == "t" {
				text.Write(v)
			}
		case xml.EndElement:
			if len(stack) == 3 && stack[1] == "body" && stack[2] == "p" {
				rest := text.String()
				for {
					_, after, ok := strings.Cut(rest, "${")
					if !ok {
						break
					}
					name, tail, ok := strings.Cut(after, "}")
					if !ok {
						break
					}
					if name != "" && !strings.ContainsAny(name, "\r\n") {
						names = append(names, strings.TrimSpace(name))
					}
					rest = tail
				}
				text.Reset()
			}
			stack = stack[:len(stack)-1]
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	return names, nil
}
