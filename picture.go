package word

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strconv"
)

// Frame controls a picture or text box. Dimensions and offsets default to points.
type Frame struct {
	Float                                string
	Width, Height, MarginLeft, MarginTop float64
	Positioning, WrappingStyle           string
	Pixels                               bool
}

// Picture holds a snapshot of a raster image. Set Watermark for a header watermark.
type Picture struct {
	Alt string
	Frame
	Watermark     bool
	data          []byte
	kind          string
	width, height int
}

// NewPicture checks the image dimensions and decodes the first frame.
func NewPicture(raw []byte, frame Frame) (*Picture, error) {
	return (PackageLimits{}).NewPicture(raw, frame)
}

// NewPicture checks the caller's budgets before decoding the first frame.
func (l PackageLimits) NewPicture(raw []byte, frame Frame) (*Picture, error) {
	l = l.effective()
	if len(raw) > l.ImageBytes {
		return nil, &LimitError{"image bytes", l.ImageBytes}
	}
	cfg, kind, e := image.DecodeConfig(bytes.NewReader(raw))
	if e != nil || (kind != "png" && kind != "jpeg" && kind != "gif") {
		return nil, errors.New("word: invalid image")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > l.Pixels/cfg.Height {
		return nil, &LimitError{"pixels", l.Pixels}
	}
	if _, _, e = image.Decode(bytes.NewReader(raw)); e != nil {
		return nil, e
	}
	return &Picture{Frame: frame, data: bytes.Clone(raw), kind: kind, width: cfg.Width, height: cfg.Height}, nil
}

// Bytes returns an independent copy of the original encoded image.
func (p *Picture) Bytes() []byte { return bytes.Clone(p.data) }

// Dimensions returns the display size, preserving aspect ratio when one side is set.
func (p *Picture) Dimensions() (float64, float64) {
	w, h := p.Width, p.Height
	if w == 0 && h == 0 {
		return float64(p.width), float64(p.height)
	}
	if w == 0 {
		w = h * float64(p.width) / float64(p.height)
	}
	if h == 0 {
		h = w * float64(p.height) / float64(p.width)
	}
	return w, h
}

type pictures struct {
	targets map[string]string
	parts   map[string][]byte
	types   *markup
	total   *int
	count   int
}

func (m *markup) dimensions(f Frame) {
	u := "pt"
	if f.Pixels {
		u = "px"
	}
	for i, n := range []float64{f.Width, f.Height, f.MarginLeft, f.MarginTop} {
		if math.IsNaN(n) || math.Abs(n) > 1000000 || i < 2 && n <= 0 {
			m.err = errors.New("word: invalid frame dimensions")
			return
		}
		m.add([]string{"width", " height", " margin-left", " margin-top"}[i] + ":" + strconv.FormatFloat(n, 'f', -1, 64) + u + ";")
	}
}
func (m *markup) frame(f Frame) {
	m.dimensions(f)
	switch f.Positioning {
	case "absolute", "relative":
		m.add(" position:" + f.Positioning + ";")
	case "":
	default:
		m.err = errors.New("word: invalid position")
		return
	}
	if f.Float == "left" || f.Float == "right" {
		m.add(" mso-position-horizontal:" + f.Float + "; mso-position-vertical:top; mso-position-horizontal-relative:margin; mso-position-vertical-relative:line;")
	} else {
		m.add(" mso-position-horizontal:left; mso-position-vertical:top; mso-position-horizontal-relative:char; mso-position-vertical-relative:line;")
	}
	wrap := f.WrappingStyle
	if wrap == "" {
		wrap = "inline"
	}
	switch wrap {
	case "behind":
		m.add(` z-index:-2147483647;">`)
		return
	case "infront":
		m.add(` z-index:2147483647;">`)
		return
	case "inline", "tight", "through", "square", "topAndBottom":
	default:
		m.err = errors.New("word: invalid wrapping")
		return
	}
	m.add(`"><w10:wrap type="` + wrap + `"`)
	if f.Float == "left" || f.Float == "right" {
		m.add(` anchorx="margin"`)
	} else if f.Positioning == "absolute" {
		m.add(` anchorx="page" anchory="page"`)
	}
	m.add("/>")
}

const pictStart = `<w:r><w:pict xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:w10="urn:schemas-microsoft-com:office:word" xmlns:r="` + relNS + `">`

func (m *markup) picture(p *Picture) {
	store := m.pictures
	if store == nil || m.rels == nil || len(p.data) == 0 {
		m.err = errors.New("word: picture needs an owning package")
		return
	}
	store.count++
	id := fmt.Sprintf("picture%d", store.count)
	target := store.targets[string(p.data)]
	if target == "" {
		if len(store.parts) >= 4092 || len(p.data) > maxOutput-*store.total {
			m.err = ErrLimit
			return
		}
		target = "media/" + id + "." + p.kind
		if store.targets == nil {
			store.targets = make(map[string]string)
		}
		store.targets[string(p.data)] = target
		*store.total += len(p.data)
		store.parts["word/"+target] = p.data
		store.types.format(`<Override PartName="/word/%s" ContentType="image/%s"/>`, target, p.kind)
	}
	m.rels.add(relationship(id, "image", target))
	f := p.Frame
	f.Width, f.Height = p.Dimensions()
	if p.Watermark {
		f.Positioning = "absolute"
	}
	m.add(pictStart + `<v:shape type="#_x0000_t75" stroked="f"`)
	if p.Alt != "" {
		m.add(` alt="`)
		m.literal(p.Alt)
		m.add(`"`)
	}
	m.add(` style="`)
	m.frame(f)
	m.format(`<v:imagedata r:id="%s" o:title=""/></v:shape></w:pict></w:r>`, id)
}

func (l PackageLimits) checkImage(data []byte, total *int) error {
	if len(data) > l.ImageBytes {
		return &LimitError{"image bytes", l.ImageBytes}
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e == nil && cfg.Height > 0 {
		if cfg.Width > l.Pixels/cfg.Height {
			return &LimitError{"pixels", l.Pixels}
		}
		size := cfg.Width * cfg.Height
		if size > l.DocumentPixels-*total {
			return &LimitError{"document pixels", l.DocumentPixels}
		}
		*total += size
	}
	return nil
}
