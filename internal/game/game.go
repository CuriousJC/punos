package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"

	"github.com/curiousjc/punos/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
)

const Width, Height = 720, 600

var (
	green       = color.RGBA{30, 91, 67, 255}
	cream       = color.RGBA{255, 246, 221, 255}
	palette     = []color.RGBA{cream, {255, 194, 107, 255}, {255, 179, 194, 255}, {165, 228, 255, 255}}
	colorButton = image.Rect(166, 502, 352, 554)
	catButton   = image.Rect(368, 502, 554, 554)
)

type Game struct {
	font                 *text.GoTextFaceSource
	cats                 []*ebiten.Image
	catIndex, colorIndex int
	ticks                int
}

func New() (*Game, error) {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return nil, err
	}
	g := &Game{font: font}
	for _, name := range []string{"tabby", "tuxedo", "white"} {
		data, err := assets.Cats.ReadFile("cats/" + name + ".jpg")
		if err != nil {
			return nil, err
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", name, err)
		}
		g.cats = append(g.cats, ebiten.NewImageFromImage(img))
	}
	return g, nil
}

func (g *Game) Layout(_, _ int) (int, int) { return Width, Height }

func (g *Game) Update() error {
	g.ticks = (g.ticks + 1) % 144
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		p := image.Pt(ebiten.CursorPosition())
		switch {
		case p.In(colorButton):
			g.colorIndex = (g.colorIndex + 1) % len(palette)
		case p.In(catButton):
			g.catIndex = (g.catIndex + 1) % len(g.cats)
		}
	}
	return nil
}

func (g *Game) label(screen *ebiten.Image, value string, x, y, size, scale float64, ink color.Color) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(ink)
	text.Draw(screen, value, &text.GoTextFace{Source: g.font, Size: size}, op)
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(green)
	pulse := 1 + 0.06*math.Sin(2*math.Pi*float64(g.ticks)/144)
	g.label(screen, "hello world", Width/2, 79, 60, pulse, palette[g.colorIndex])

	const side = 316
	const left, top = (Width - side) / 2, 148
	vector.FillRect(screen, left-5, top-5, side+10, side+10, cream, false)
	cat := g.cats[g.catIndex]
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(side)/float64(cat.Bounds().Dx()), float64(side)/float64(cat.Bounds().Dy()))
	op.GeoM.Translate(left, top)
	screen.DrawImage(cat, op)

	g.drawButton(screen, colorButton, "Change color")
	g.drawButton(screen, catButton, "Next cat")
}

func (g *Game) drawButton(screen *ebiten.Image, bounds image.Rectangle, title string) {
	fill := cream
	if image.Pt(ebiten.CursorPosition()).In(bounds) {
		fill = color.RGBA{255, 218, 155, 255}
	}
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Dx()), float32(bounds.Dy()), fill, false)
	center := bounds.Min.Add(bounds.Size().Div(2))
	g.label(screen, title, float64(center.X), float64(center.Y), 21, 1, green)
}
