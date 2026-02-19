package renderer

import (
	"image/color"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"

	"carbonizer/internal/highlighter"
)

type Config struct {
	FontSize   float64
	Padding    float64
	BgColor    string
	Width      float64
	LineHeight float64
	FileName   string
}

type Renderer struct {
	config    Config
	dc        *gg.Context
	highlight *highlighter.Highlighter
	fontFace  font.Face
}

const (
	headerHeight = 48.0
)

func New(code string, highlight *highlighter.Highlighter, config Config) (*Renderer, error) {
	lines := strings.Split(code, "\n")

	contentHeight := float64(len(lines)) * config.LineHeight
	imgHeight := headerHeight + contentHeight + (config.Padding * 2)

	dc := gg.NewContext(int(config.Width), int(imgHeight))

	return &Renderer{
		config:    config,
		dc:        dc,
		highlight: highlight,
	}, nil
}

func (r *Renderer) SetFont(fontBytes []byte) error {
	parsedFont, err := truetype.Parse(fontBytes)
	if err != nil {
		return err
	}

	face := truetype.NewFace(parsedFont, &truetype.Options{
		Size:    r.config.FontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})

	r.fontFace = face
	r.dc.SetFontFace(face)

	return nil
}

func (r *Renderer) Render(code string) error {
	r.drawBackground()
	r.drawHeader()
	r.drawCode(code)

	return nil
}

func (r *Renderer) drawBackground() {
	r.dc.SetHexColor(r.config.BgColor)
	r.dc.Clear()
}

func (r *Renderer) drawHeader() {
	headerBg := darkenColor(r.config.BgColor, 0.1)
	r.dc.SetHexColor(headerBg)
	r.dc.DrawRectangle(0, 0, r.config.Width, headerHeight)
	r.dc.Fill()

	squareSize := headerHeight - 2
	squareX := 1.0
	rightX := squareX + squareSize

	r.dc.SetHexColor("#444444")
	r.dc.SetLineWidth(1)
	r.dc.DrawLine(rightX, 1, rightX, squareSize+1)
	r.dc.Stroke()

	r.dc.SetHexColor("#888888")
	r.dc.DrawString(">", squareX+squareSize/4, headerHeight/2+r.config.FontSize/3)

	fileNameX := squareX + squareSize + r.config.FontSize
	if r.config.FileName != "" {
		r.dc.SetHexColor("#666666")
		fontSize := r.config.FontSize * 0.85
		r.dc.DrawString(r.config.FileName, fileNameX, headerHeight/2+fontSize/3)
	}

	r.dc.SetHexColor("#333333")
	r.dc.SetLineWidth(1)
	r.dc.DrawLine(0, headerHeight, r.config.Width, headerHeight)
	r.dc.Stroke()
}

func (r *Renderer) drawCode(code string) error {
	tokens, err := r.highlight.Tokenize(code)
	if err != nil {
		return err
	}

	x := r.config.Padding
	y := headerHeight + r.config.Padding + r.config.FontSize

	for _, token := range tokens {
		if strings.Contains(token.Value, "\n") {
			lines := strings.Split(token.Value, "\n")
			for i, line := range lines {
				if line != "" {
					colorHex := r.highlight.GetColor(token.Type)
					r.dc.SetHexColor(colorHex)
					r.dc.DrawString(line, x, y)
					w, _ := r.dc.MeasureString(line)
					x += w
				}
				if i < len(lines)-1 {
					x = r.config.Padding
					y += r.config.LineHeight
				}
			}
			continue
		}

		if token.Value == "\t" {
			tabWidth := r.config.FontSize * 4
			x += tabWidth
			continue
		}

		if strings.TrimSpace(token.Value) == "" {
			w, _ := r.dc.MeasureString(token.Value)
			x += w
			continue
		}

		colorHex := r.highlight.GetColor(token.Type)
		r.dc.SetHexColor(colorHex)
		r.dc.DrawString(token.Value, x, y)

		w, _ := r.dc.MeasureString(token.Value)
		x += w
	}

	return nil
}

func (r *Renderer) SavePNG(path string) error {
	return r.dc.SavePNG(path)
}

func darkenColor(hexColor string, factor float64) string {
	c, err := parseHexColor(hexColor)
	if err != nil {
		return hexColor
	}

	r := float64(c.R) * (1 - factor)
	g := float64(c.G) * (1 - factor)
	b := float64(c.B) * (1 - factor)

	return toHexColor(uint8(r), uint8(g), uint8(b))
}

func parseHexColor(hex string) (color.RGBA, error) {
	var c color.RGBA
	c.A = 0xff

	if len(hex) == 7 && hex[0] == '#' {
		_, err := hexToBytes(hex[1:3], &c.R)
		if err != nil {
			return c, err
		}
		_, err = hexToBytes(hex[3:5], &c.G)
		if err != nil {
			return c, err
		}
		_, err = hexToBytes(hex[5:7], &c.B)
		if err != nil {
			return c, err
		}
	}

	return c, nil
}

func hexToBytes(hex string, b *uint8) (int, error) {
	var val uint8
	for _, c := range hex {
		val <<= 4
		switch {
		case '0' <= c && c <= '9':
			val |= uint8(c - '0')
		case 'a' <= c && c <= 'f':
			val |= uint8(c - 'a' + 10)
		case 'A' <= c && c <= 'F':
			val |= uint8(c - 'A' + 10)
		}
	}
	*b = val
	return 2, nil
}

func toHexColor(r, g, b uint8) string {
	const hexDigits = "0123456789abcdef"
	return "#" + string([]byte{
		hexDigits[r>>4], hexDigits[r&0xf],
		hexDigits[g>>4], hexDigits[g&0xf],
		hexDigits[b>>4], hexDigits[b&0xf],
	})
}

func GetTokenColor(style *chroma.Style, tokenType chroma.TokenType) string {
	entry := style.Get(tokenType)
	if entry.Colour.IsSet() {
		return "#" + entry.Colour.String()
	}
	return "#ffffff"
}
