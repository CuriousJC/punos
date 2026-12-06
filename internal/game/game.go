// Package game handles game selection, input, and rendering.
package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/curiousjc/punos/assets"
	"github.com/curiousjc/punos/internal/maze"
	"github.com/curiousjc/punos/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
)

const Width, Height = play.Width, play.Height
const header = 74

type screen uint8

const (
	screenMenu screen = iota
	screenGames
	screenGame
	screenMaze
	screenCredits
	screenSettings
)

const (
	settingsSize      = 40
	settingsX         = Width - settingsSize - 12
	settingsY         = 12
	panelWidth        = 342
	panelHeight       = 92
	panelX            = Width - panelWidth - 14
	panelY            = header + 6
	sliderX           = panelX + 74
	sliderY           = panelY + 54
	sliderWidth       = 130
	muteX             = panelX + 270
	muteY             = panelY + 40
	muteWidth         = 58
	muteHeight        = 28
	menuButtonX       = (Width - 2*240 - 36) / 2
	menuButtonY       = 210
	menuButtonW       = 240
	menuButtonH       = 120
	menuButtonGapX    = 36
	menuButtonGapY    = 24
	gamesListX        = (Width - 500) / 2
	gamesListY        = 146
	gamesListW        = 500
	gamesListH        = 60
	gamesListGap      = 16
	gamesBackY        = 454
	backButtonX       = (Width - 220) / 2
	backButtonY       = 418
	backButtonW       = 220
	backButtonH       = 50
	menuSliderX       = (Width - 360) / 2
	menuSliderY       = 280
	menuSliderW       = 360
	menuMuteX         = (Width - 160) / 2
	menuMuteY         = 330
	menuMuteW         = 160
	menuMuteH         = 44
	mazeColumns       = 17
	mazeRows          = 11
	mazeCellSize      = 34
	mazeGridX         = (Width - mazeColumns*mazeCellSize) / 2
	mazeGridY         = 82
	mazeBackX         = 18
	mazeBackY         = 14
	mazeBackW         = 110
	mazeBackH         = 34
	landingFrameCount = 7
)

const landingFrameDuration = 100 * time.Millisecond

var (
	navy  = color.RGBA{20, 34, 46, 255}
	slate = color.RGBA{53, 73, 84, 255}
	ivory = color.RGBA{249, 246, 225, 255}
	muted = color.RGBA{181, 200, 199, 255}
	gold  = color.RGBA{255, 209, 101, 255}
)

var musicContext struct {
	sync.Once
	context *audio.Context
}

type Game struct {
	round                                  play.Round
	bold, mono                             *text.GoTextFaceSource
	back, ground, legs, barrel, ball, shot *ebiten.Image
	trajectoryDot                          *ebiten.Image
	cannonAssetScale                       int
	renderScale                            float64
	fieldWidth                             int
	settingsIcon                           *ebiten.Image
	menuBackground                         *ebiten.Image
	menuButton                             *ebiten.Image
	landingFrames                          []*ebiten.Image
	music                                  *audio.Player
	maze                                   *maze.Maze
	path                                   []play.Point
	musicVolume                            float64
	ballAngle                              float64
	landingFrame                           int
	landingElapsed                         time.Duration
	landingUpdated                         time.Time
	settingsOpen, muted, mouseDown         bool
	screen                                 screen
}

func decodeSprite(data []byte, name string) (*ebiten.Image, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", name, err)
	}
	return ebiten.NewImageFromImage(img), nil
}

func decodeAnimation(data []byte, name string, frameCount int) ([]*ebiten.Image, error) {
	sheet, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", name, err)
	}
	bounds := sheet.Bounds()
	if frameCount <= 0 || bounds.Dx()%frameCount != 0 {
		return nil, fmt.Errorf("decode %s: width %d is not divisible into %d frames", name, bounds.Dx(), frameCount)
	}

	frameWidth := bounds.Dx() / frameCount
	hasVisiblePixels := false
	for frame := 0; frame < frameCount; frame++ {
		frameX := bounds.Min.X + frame*frameWidth
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := frameX; x < frameX+frameWidth; x++ {
				pixel := color.NRGBAModel.Convert(sheet.At(x, y)).(color.NRGBA)
				if pixel.A > 0 && (pixel.R != 0 || pixel.G != 0 || pixel.B != 0) {
					hasVisiblePixels = true
				}
			}
		}
	}
	if !hasVisiblePixels {
		return nil, fmt.Errorf("decode %s: no visible frame pixels", name)
	}

	frames := make([]*ebiten.Image, frameCount)
	for frame := 0; frame < frameCount; frame++ {
		frameX := bounds.Min.X + frame*frameWidth
		frameImage := image.NewNRGBA(image.Rect(0, 0, frameWidth, bounds.Dy()))
		for y := 0; y < bounds.Dy(); y++ {
			for x := 0; x < frameWidth; x++ {
				pixel := color.NRGBAModel.Convert(sheet.At(frameX+x, bounds.Min.Y+y)).(color.NRGBA)
				frameImage.SetNRGBA(x, y, pixel)
			}
		}
		frames[frame] = ebiten.NewImageFromImage(frameImage)
	}
	return frames, nil
}

func sprite(name string) (*ebiten.Image, error) {
	data, err := assets.Cannon.ReadFile("cannon/" + name + ".png")
	if err != nil {
		return nil, err
	}
	return decodeSprite(data, name)
}

func getMusicContext() *audio.Context {
	musicContext.Do(func() {
		musicContext.context = audio.NewContext(44100)
	})
	return musicContext.context
}

func newMenuBackground() *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, 1, Height))
	top := color.RGBA{9, 25, 48, 255}
	bottom := color.RGBA{48, 103, 151, 255}
	for y := 0; y < Height; y++ {
		t := float64(y) / float64(Height-1)
		img.SetRGBA(0, y, color.RGBA{
			R: uint8(float64(top.R) + float64(int(bottom.R)-int(top.R))*t),
			G: uint8(float64(top.G) + float64(int(bottom.G)-int(top.G))*t),
			B: uint8(float64(top.B) + float64(int(bottom.B)-int(top.B))*t),
			A: 255,
		})
	}
	return ebiten.NewImageFromImage(img)
}

func New() (*Game, error) {
	g := &Game{round: play.New(), musicVolume: 0.6, screen: screenMenu, renderScale: 1, fieldWidth: Width}
	g.menuBackground = newMenuBackground()
	var err error
	g.bold, err = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return nil, err
	}
	g.mono, err = text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, err
	}
	icon, err := assets.UI.ReadFile("ui/settings.png")
	if err != nil {
		return nil, err
	}
	g.settingsIcon, err = decodeSprite(icon, "settings")
	if err != nil {
		return nil, err
	}
	button, err := assets.UI.ReadFile("ui/menu_button.png")
	if err != nil {
		return nil, err
	}
	g.menuButton, err = decodeSprite(button, "menu button")
	if err != nil {
		return nil, err
	}
	landing, err := assets.UI.ReadFile("ui/landing.png")
	if err != nil {
		return nil, err
	}
	g.landingFrames, err = decodeAnimation(landing, "landing animation", landingFrameCount)
	if err != nil {
		return nil, err
	}
	track, err := assets.Music.ReadFile("music/background.mp3")
	if err != nil {
		return nil, err
	}
	stream, err := mp3.DecodeWithSampleRate(44100, bytes.NewReader(track))
	if err != nil {
		return nil, fmt.Errorf("decode background music: %w", err)
	}
	loop := audio.NewInfiniteLoop(stream, stream.Length())
	g.music, err = getMusicContext().NewPlayer(loop)
	if err != nil {
		return nil, fmt.Errorf("create background music player: %w", err)
	}
	g.applyMusicVolume()
	g.music.Play()

	for name, dest := range map[string]**ebiten.Image{"Background": &g.back, "Ground": &g.ground, "Ball": &g.ball, "Cannon_Ball": &g.shot} {
		*dest, err = sprite(name)
		if err != nil {
			return nil, err
		}
	}
	g.trajectoryDot, err = sprite("Trajectory_Dot")
	if err != nil {
		return nil, err
	}
	cannon, err := sprite("Cannon")
	if err != nil {
		return nil, err
	}
	cannonBounds := cannon.Bounds()
	if cannonBounds.Dx() != cannonBounds.Dy() || cannonBounds.Dx()%32 != 0 {
		return nil, fmt.Errorf("decode cannon: expected square canvas with width divisible by 32, got %dx%d", cannonBounds.Dx(), cannonBounds.Dy())
	}
	g.cannonAssetScale = cannonBounds.Dx() / 32
	// Keep the wooden stand level while aiming the original barrel.
	g.legs = cannon.SubImage(image.Rect(7*g.cannonAssetScale, 17*g.cannonAssetScale, 17*g.cannonAssetScale, 21*g.cannonAssetScale)).(*ebiten.Image)
	g.barrel = cannon.SubImage(image.Rect(2*g.cannonAssetScale, 9*g.cannonAssetScale, 22*g.cannonAssetScale, 17*g.cannonAssetScale)).(*ebiten.Image)
	g.path = g.round.Trajectory(nil)
	return g, nil
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	// Keep an exact 16:9 render target and rasterize UI at the window's pixel density.
	pixelScale := ebiten.Monitor().DeviceScaleFactor()
	units := int(min(float64(outsideWidth)/16, float64(outsideHeight)/9) * pixelScale)
	units = max(Width/16, min(4*Width/16, units))
	g.renderScale = float64(units*16) / Width
	renderWidth := units * 16
	g.fieldWidth = Width
	if g.screen == screenGame && outsideHeight > 0 {
		// Extend the visible range for wide windows at the same world scale.
		renderWidth = int(math.Ceil(max(float64(renderWidth), float64(units*9)*float64(outsideWidth)/float64(outsideHeight))))
		g.fieldWidth = int(float64(renderWidth) / g.renderScale)
	}
	return renderWidth, units * 9
}

func (g *Game) cursorPosition() (int, int) {
	x, y := ebiten.CursorPosition()
	return int(math.Floor(float64(x) / g.renderScale)), int(math.Floor(float64(y) / g.renderScale))
}

func (g *Game) Update() error {
	switch g.screen {
	case screenGame:
		return g.updateCannon()
	case screenMaze:
		return g.updateMaze()
	default:
		return g.updateMenu()
	}
}

func (g *Game) updateCannon() error {
	g.updateLandingAnimation()
	g.updateSettings()
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.settingsOpen {
			g.settingsOpen = false
		} else {
			g.screen = screenGames
		}
		return nil
	}
	key := ebiten.IsKeyPressed
	input := play.Input{
		Left:      key(ebiten.KeyA) || key(ebiten.KeyArrowLeft),
		Right:     key(ebiten.KeyD) || key(ebiten.KeyArrowRight),
		Jump:      key(ebiten.KeyW) || key(ebiten.KeyArrowUp),
		Drop:      key(ebiten.KeyS) || key(ebiten.KeyArrowDown),
		Space:     key(ebiten.KeySpace),
		ViewWidth: g.fieldWidth,
	}
	playerX, wasLanded := g.round.Player.X, g.round.Landed
	g.round.Step(input)
	if wasLanded && !g.round.Landed {
		g.ballAngle = 0
	} else {
		g.ballAngle = math.Mod(g.ballAngle+(g.round.Player.X-playerX)/play.PlayerRadius, 2*math.Pi)
	}
	g.path = g.round.Trajectory(g.path)
	return nil
}

func (g *Game) updateLandingAnimation() {
	now := time.Now()
	if g.landingUpdated.IsZero() {
		g.landingUpdated = now
		return
	}
	g.landingElapsed += now.Sub(g.landingUpdated)
	g.landingUpdated = now
	if g.landingElapsed >= landingFrameDuration {
		steps := int((g.landingElapsed / landingFrameDuration) % time.Duration(len(g.landingFrames)))
		g.landingFrame = (g.landingFrame + steps) % len(g.landingFrames)
		g.landingElapsed %= landingFrameDuration
	}
}

func (g *Game) updateMenu() error {
	x, y := g.cursorPosition()
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	clicked := pressed && !g.mouseDown

	switch g.screen {
	case screenMenu:
		if clicked {
			for i, target := range []screen{screenGames, screenCredits, screenSettings} {
				buttonX, buttonY := mainMenuButtonPosition(i)
				if inside(x, y, buttonX, buttonY, menuButtonW, menuButtonH) {
					g.screen = target
					break
				}
			}
			buttonX, buttonY := mainMenuButtonPosition(3)
			if inside(x, y, buttonX, buttonY, menuButtonW, menuButtonH) {
				g.mouseDown = pressed
				return ebiten.Termination
			}
		}
	case screenGames:
		if clicked {
			for i := 0; i < 4; i++ {
				buttonX, buttonY := gameListItemPosition(i)
				if inside(x, y, buttonX, buttonY, gamesListW, gamesListH) {
					switch i {
					case 0:
						g.screen = screenGame
					case 1:
						rng := rand.New(rand.NewSource(time.Now().UnixNano()))
						var err error
						g.maze, err = maze.Generate(mazeColumns, mazeRows, rng)
						if err != nil {
							return fmt.Errorf("generate maze: %w", err)
						}
						g.screen = screenMaze
					}
					break
				}
			}
			if inside(x, y, backButtonX, gamesBackY, backButtonW, backButtonH) {
				g.screen = screenMenu
			}
		}
	case screenCredits:
		if clicked && inside(x, y, backButtonX, backButtonY, backButtonW, backButtonH) {
			g.screen = screenMenu
		}
	case screenSettings:
		if pressed && inside(x, y, menuSliderX-6, menuSliderY-12, menuSliderW+12, 24) {
			g.musicVolume = math.Max(0, math.Min(1, float64(x-menuSliderX)/menuSliderW))
			g.applyMusicVolume()
		}
		if clicked && inside(x, y, menuMuteX, menuMuteY, menuMuteW, menuMuteH) {
			g.muted = !g.muted
			g.applyMusicVolume()
		}
		if clicked && inside(x, y, backButtonX, backButtonY, backButtonW, backButtonH) {
			g.screen = screenMenu
		}
	}
	g.mouseDown = pressed
	return nil
}

func (g *Game) updateMaze() error {
	if g.maze == nil {
		return fmt.Errorf("maze screen has no generated maze")
	}

	x, y := g.cursorPosition()
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	clicked := pressed && !g.mouseDown
	g.updateSettings()
	if clicked && inside(x, y, mazeBackX, mazeBackY, mazeBackW, mazeBackH) {
		g.screen = screenGames
	}
	if g.screen != screenMaze {
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.settingsOpen {
			g.settingsOpen = false
			return nil
		}
		g.screen = screenGames
		return nil
	}
	if g.settingsOpen || g.maze.Won() {
		return nil
	}

	var direction maze.Direction
	moved := true
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyW), inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
		direction = maze.North
	case inpututil.IsKeyJustPressed(ebiten.KeyD), inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		direction = maze.East
	case inpututil.IsKeyJustPressed(ebiten.KeyS), inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
		direction = maze.South
	case inpututil.IsKeyJustPressed(ebiten.KeyA), inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		direction = maze.West
	default:
		moved = false
	}
	if moved {
		previous := g.maze.Player()
		if g.maze.Move(direction) {
			current := g.maze.Player()
			dx := current.X - previous.X
			dy := current.Y - previous.Y
			delta := float64(dx-dy) / play.PlayerRadius
			g.ballAngle = math.Mod(g.ballAngle+delta, 2*math.Pi)
		}
	}
	return nil
}

func (g *Game) applyMusicVolume() {
	if g.muted {
		g.music.SetVolume(0)
		return
	}
	g.music.SetVolume(g.musicVolume)
}

func (g *Game) settingsOffset() (int, int) {
	if g.screen == screenGame {
		return g.fieldWidth - Width, header
	}
	return 0, 0
}

func (g *Game) updateSettings() {
	x, y := g.cursorPosition()
	offsetX, offsetY := g.settingsOffset()
	x, y = x-offsetX, y-offsetY
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	clicked := pressed && !g.mouseDown

	if clicked && inside(x, y, settingsX, settingsY, settingsSize, settingsSize) {
		g.settingsOpen = !g.settingsOpen
	} else if clicked && g.settingsOpen && !inside(x, y, panelX, panelY, panelWidth, panelHeight) {
		g.settingsOpen = false
	}

	if g.settingsOpen {
		if pressed && inside(x, y, sliderX-5, sliderY-10, sliderWidth+10, 20) {
			g.musicVolume = math.Max(0, math.Min(1, float64(x-sliderX)/sliderWidth))
			g.applyMusicVolume()
		}
		if clicked && inside(x, y, muteX, muteY, muteWidth, muteHeight) {
			g.muted = !g.muted
			g.applyMusicVolume()
		}
	}
	g.mouseDown = pressed
}

func inside(x, y, left, top, width, height int) bool {
	return x >= left && x < left+width && y >= top && y < top+height
}

func (g *Game) rect(dst *ebiten.Image, x, y, w, h float64, ink color.Color) {
	vector.FillRect(dst, float32(x*g.renderScale), float32(y*g.renderScale), float32(w*g.renderScale), float32(h*g.renderScale), ink, false)
}

func (g *Game) stamp(dst, src *ebiten.Image, x, y, w, h float64) {
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	left, top := math.Round(x*g.renderScale), math.Round(y*g.renderScale)
	right, bottom := math.Round((x+w)*g.renderScale), math.Round((y+h)*g.renderScale)
	op.GeoM.Scale((right-left)/float64(src.Bounds().Dx()), (bottom-top)/float64(src.Bounds().Dy()))
	op.GeoM.Translate(left, top)
	dst.DrawImage(src, op)
}

func (g *Game) stampRotated(dst, src *ebiten.Image, x, y, w, h, angle float64) {
	bounds := src.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(bounds.Dx())/2, -float64(bounds.Dy())/2)
	op.GeoM.Scale(w/float64(bounds.Dx()), h/float64(bounds.Dy()))
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(math.Round(x+w/2), math.Round(y+h/2))
	op.GeoM.Scale(g.renderScale, g.renderScale)
	dst.DrawImage(src, op)
}

func (g *Game) label(dst *ebiten.Image, s string, x, y, size float64, font *text.GoTextFaceSource, ink color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	op.GeoM.Translate(x*g.renderScale, y*g.renderScale)
	op.ColorScale.ScaleWithColor(ink)
	text.Draw(dst, s, &text.GoTextFace{Source: font, Size: size * g.renderScale}, op)
}

func (g *Game) Draw(dst *ebiten.Image) {
	if g.screen == screenMaze {
		g.drawMaze(dst)
		return
	}
	if g.screen != screenGame {
		g.drawMenu(dst)
		return
	}
	dst.Fill(color.Black)
	camera := g.round.CameraX()
	fieldWidth := float64(dst.Bounds().Dx()) / g.renderScale
	backgroundHeight := float64(play.GroundY - header + 1)
	backgroundWidth := backgroundHeight * float64(g.back.Bounds().Dx()) / float64(g.back.Bounds().Dy())
	for x := -math.Mod(camera*0.2, backgroundWidth); x < fieldWidth; x += backgroundWidth {
		g.stamp(dst, g.back, x, header, backgroundWidth, backgroundHeight)
	}
	for x := -math.Mod(camera, 192); x < fieldWidth; x += 192 {
		g.stamp(dst, g.ground, x, play.GroundY-92*1.5, 192, 192)
	}
	const spacing = 25 * play.PixelsPerMeter
	for i := max(0, int((camera-play.MuzzleX())/spacing)); ; i++ {
		x := play.MuzzleX() + float64(i*spacing) - camera
		if x > fieldWidth {
			break
		}
		g.rect(dst, x, play.GroundY+20, 2, 8, muted)
		g.label(dst, fmt.Sprintf("%d m", i*25), x+6, play.GroundY+26, 12, g.mono, ivory, text.AlignStart)
	}
	if len(g.path) > 1 {
		g.drawArc(dst, camera)
	}
	g.stamp(dst, g.legs, play.PivotX-camera-5*play.CannonScale, play.PivotY+play.CannonScale, 10*play.CannonScale, 4*play.CannonScale)
	charge := float64(g.round.Charge) / play.FullCharge
	barrelAngle := play.BarrelAngle - 0.25*charge
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-10*float64(g.cannonAssetScale), -7*float64(g.cannonAssetScale))
	op.GeoM.Scale(play.CannonScale/float64(g.cannonAssetScale), play.CannonScale/float64(g.cannonAssetScale))
	op.GeoM.Rotate(barrelAngle)
	op.GeoM.Translate(play.PivotX-camera, play.PivotY)
	op.GeoM.Scale(g.renderScale, g.renderScale)
	dst.DrawImage(g.barrel, op)

	p := g.round.Player
	p.X -= camera
	shadow := math.Max(7, 18-(play.GroundY-play.PlayerRadius-p.Y)*0.07)
	g.rect(dst, p.X-shadow, play.GroundY-1, 2*shadow, 3, color.RGBA{32, 45, 32, 150})
	g.stampRotated(dst, g.ball, p.X-play.PlayerRadius, p.Y-play.PlayerRadius, 2*play.PlayerRadius, 2*play.PlayerRadius, g.ballAngle)
	if g.round.Flying || g.round.Landed {
		s := g.round.Shot
		g.stamp(dst, g.shot, s.X-camera-play.ShotRadius, s.Y-play.ShotRadius, 2*play.ShotRadius, 2*play.ShotRadius)
	}
	if ticks := g.round.ImpactTicks; ticks > 0 {
		progress := float64(18-ticks) / 18
		for i := -2; i <= 2; i++ {
			g.rect(dst, g.round.Impact.X-camera+float64(i)*(3+8*progress), play.GroundY-3-math.Sin(progress*math.Pi)*float64(13-3*abs(i)), 3, 3, gold)
		}
	}
	if g.round.BounceTicks > 0 {
		y := p.Y - 43 - float64(32-g.round.BounceTicks)/3
		g.rect(dst, p.X-44, y-13, 88, 26, navy)
		g.label(dst, "BOUNCE!", p.X, y, 14, g.mono, gold, text.AlignCenter)
	}
	score := fmt.Sprintf("%d m", g.round.Score)
	const scoreSize = 22
	right := float64(g.fieldWidth - settingsSize - 24)
	face := &text.GoTextFace{Source: g.bold, Size: scoreSize}
	scoreWidth, _ := text.Measure(score, face, 0)
	g.rect(dst, right-scoreWidth-24, header+settingsY, scoreWidth+24, settingsSize, navy)
	g.label(dst, score, right-12, header+settingsY+settingsSize/2, scoreSize, g.bold, gold, text.AlignEnd)
	g.drawSettings(dst)
}

func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, geoM ebiten.GeoM) {
	op := &ebiten.DrawImageOptions{
		GeoM:   geoM,
		Filter: ebiten.FilterLinear,
	}
	screen.DrawImage(offscreen, op)
}

func (g *Game) drawMenuBackground(dst *ebiten.Image) {
	g.stamp(dst, g.menuBackground, 0, 0, Width, Height)
}

func (g *Game) drawMenuButton(dst *ebiten.Image, label string, x, y, w, h float64) {
	mouseX, mouseY := g.cursorPosition()
	hovered := inside(mouseX, mouseY, int(x), int(y), int(w), int(h))
	fill, edge, ink := color.RGBA{13, 36, 64, 255}, slate, ivory
	if hovered {
		fill, edge, ink = color.RGBA{25, 58, 91, 255}, gold, gold
	}
	g.rect(dst, x, y, w, h, fill)
	g.rect(dst, x, y, w, 2, edge)
	g.rect(dst, x, y+h-2, w, 2, edge)
	g.label(dst, label, x+w/2, y+h/2, 20, g.bold, ink, text.AlignCenter)
}

func mainMenuButtonPosition(index int) (int, int) {
	return menuButtonX + index%2*(menuButtonW+menuButtonGapX),
		menuButtonY + index/2*(menuButtonH+menuButtonGapY)
}

func gameListItemPosition(index int) (int, int) {
	return gamesListX, gamesListY + index*(gamesListH+gamesListGap)
}

func (g *Game) drawMainMenuButton(dst *ebiten.Image, label string, index int) {
	x, y := mainMenuButtonPosition(index)
	g.drawGameButton(dst, label, x, y, true)
}

func (g *Game) drawGameButton(dst *ebiten.Image, label string, x, y int, enabled bool) {
	g.stamp(dst, g.menuButton, float64(x), float64(y), menuButtonW, menuButtonH)
	ink := color.RGBA{12, 34, 32, 255}
	if !enabled {
		g.rect(dst, float64(x), float64(y), menuButtonW, menuButtonH, color.RGBA{12, 34, 32, 150})
		ink = muted
	}
	mouseX, mouseY := g.cursorPosition()
	if enabled && inside(mouseX, mouseY, x, y, menuButtonW, menuButtonH) {
		ink = ivory
	}
	g.label(dst, label, float64(x+menuButtonW/2), float64(y+menuButtonH/2), 20, g.bold, ink, text.AlignCenter)
}

func (g *Game) drawGameListItem(dst *ebiten.Image, label string, index int, enabled bool) {
	x, y := gameListItemPosition(index)
	mouseX, mouseY := g.cursorPosition()
	hovered := enabled && inside(mouseX, mouseY, x, y, gamesListW, gamesListH)
	fill, edge, ink := color.RGBA{13, 36, 64, 255}, slate, muted
	if enabled {
		ink = ivory
	}
	if hovered {
		fill, edge, ink = color.RGBA{25, 58, 91, 255}, gold, gold
	}
	g.rect(dst, float64(x), float64(y), gamesListW, gamesListH, fill)
	g.rect(dst, float64(x), float64(y), gamesListW, 2, edge)
	g.rect(dst, float64(x), float64(y+gamesListH-2), gamesListW, 2, edge)
	g.label(dst, label, float64(x+24), float64(y+gamesListH/2), 18, g.bold, ink, text.AlignStart)
	if enabled {
		g.label(dst, "PLAY", float64(x+gamesListW-24), float64(y+gamesListH/2), 14, g.mono, ink, text.AlignEnd)
	}
}

func (g *Game) drawMenu(dst *ebiten.Image) {
	g.drawMenuBackground(dst)
	switch g.screen {
	case screenMenu:
		g.label(dst, "CANNON", Width/2, 106, 42, g.bold, ivory, text.AlignCenter)
		g.label(dst, "BOUNCE THE SHOT", Width/2, 150, 15, g.mono, muted, text.AlignCenter)
		for i, label := range []string{"PLAY", "CREDITS", "SETTINGS", "QUIT"} {
			g.drawMainMenuButton(dst, label, i)
		}
	case screenGames:
		g.label(dst, "GAMES", Width/2, 92, 34, g.bold, ivory, text.AlignCenter)
		for i, label := range []string{"CANNON", "MAZE", "COMING SOON", "COMING SOON"} {
			g.drawGameListItem(dst, label, i, i < 2)
		}
		g.drawMenuButton(dst, "BACK", backButtonX, gamesBackY, backButtonW, backButtonH)
	case screenCredits:
		g.label(dst, "CREDITS", Width/2, 105, 36, g.bold, ivory, text.AlignCenter)
		g.label(dst, "Lorem ipsum dolor sit amet, consectetur adipiscing elit.", Width/2, 220, 16, g.bold, ivory, text.AlignCenter)
		g.label(dst, "Integer nec odio. Praesent libero. Sed cursus ante dapibus diam.", Width/2, 252, 16, g.bold, ivory, text.AlignCenter)
		g.label(dst, "Sed nisi. Nulla quis sem at nibh elementum imperdiet.", Width/2, 284, 16, g.bold, ivory, text.AlignCenter)
		g.drawMenuButton(dst, "BACK", backButtonX, backButtonY, backButtonW, backButtonH)
	case screenSettings:
		g.label(dst, "SETTINGS", Width/2, 105, 36, g.bold, ivory, text.AlignCenter)
		g.label(dst, "BACKGROUND MUSIC", Width/2, menuSliderY-40, 16, g.mono, muted, text.AlignCenter)
		g.rect(dst, menuSliderX, menuSliderY-4, menuSliderW, 8, navy)
		g.rect(dst, menuSliderX, menuSliderY-4, menuSliderW*g.musicVolume, 8, gold)
		g.rect(dst, menuSliderX+menuSliderW*g.musicVolume-8, menuSliderY-12, 16, 24, ivory)
		g.label(dst, fmt.Sprintf("%d%%", int(math.Round(g.musicVolume*100))), Width/2, menuSliderY+28, 14, g.mono, ivory, text.AlignCenter)
		muteLabel := "MUTE MUSIC"
		if g.muted {
			muteLabel = "UNMUTE MUSIC"
		}
		g.drawMenuButton(dst, muteLabel, menuMuteX, menuMuteY, menuMuteW, menuMuteH)
		g.drawMenuButton(dst, "BACK", backButtonX, backButtonY, backButtonW, backButtonH)
	}
}

func (g *Game) drawMaze(dst *ebiten.Image) {
	dst.Fill(navy)
	g.drawMenuButton(dst, "< GAMES", mazeBackX, mazeBackY, mazeBackW, mazeBackH)
	g.label(dst, "MAZE", Width/2, 25, 22, g.bold, ivory, text.AlignCenter)
	g.label(dst, "MOVE WITH WASD OR ARROWS", Width/2, 51, 13, g.mono, muted, text.AlignCenter)

	wall := color.RGBA{104, 139, 151, 255}
	floor := color.RGBA{24, 42, 55, 255}
	for y := 0; y < g.maze.Height(); y++ {
		for x := 0; x < g.maze.Width(); x++ {
			cellX := float64(mazeGridX + x*mazeCellSize)
			cellY := float64(mazeGridY + y*mazeCellSize)
			g.rect(dst, cellX, cellY, mazeCellSize, mazeCellSize, floor)
			if !g.maze.HasPassage(x, y, maze.North) {
				g.rect(dst, cellX, cellY, mazeCellSize, 3, wall)
			}
			if !g.maze.HasPassage(x, y, maze.East) {
				g.rect(dst, cellX+mazeCellSize-3, cellY, 3, mazeCellSize, wall)
			}
			if !g.maze.HasPassage(x, y, maze.South) {
				g.rect(dst, cellX, cellY+mazeCellSize-3, mazeCellSize, 3, wall)
			}
			if !g.maze.HasPassage(x, y, maze.West) {
				g.rect(dst, cellX, cellY, 3, mazeCellSize, wall)
			}
		}
	}

	exit := g.maze.Exit()
	exitX := float64(mazeGridX + exit.X*mazeCellSize)
	exitY := float64(mazeGridY + exit.Y*mazeCellSize)
	g.label(dst, "E", exitX+mazeCellSize/2, exitY+mazeCellSize/2, 19, g.bold, gold, text.AlignCenter)
	player := g.maze.Player()
	playerX := float64(mazeGridX + player.X*mazeCellSize)
	playerY := float64(mazeGridY + player.Y*mazeCellSize)
	g.stampRotated(dst, g.ball, playerX+5, playerY+5, mazeCellSize-10, mazeCellSize-10, g.ballAngle)

	message := "FIND THE EXIT | ESC OR GAMES TO RETURN"
	if g.maze.Won() {
		message = "MAZE COMPLETE!"
	}
	g.label(dst, message, Width/2, 493, 15, g.mono, gold, text.AlignCenter)
	g.drawSettings(dst)
}

func abs(i int) int { return max(i, -i) }

func (g *Game) drawArc(dst *ebiten.Image, camera float64) {
	end := g.path[len(g.path)-1]
	const dotSize = 8
	for _, pt := range g.path[1 : len(g.path)-1] {
		g.stamp(dst, g.trajectoryDot, pt.X-camera-dotSize/2, pt.Y-dotSize/2, dotSize, dotSize)
	}
	x, y := math.Round(end.X-camera), float64(play.GroundY)
	frame := g.landingFrames[g.landingFrame]
	width := 96.0
	height := width * float64(frame.Bounds().Dy()) / float64(frame.Bounds().Dx())
	g.stamp(dst, frame, x-width/2, y-height, width, height)
}

func (g *Game) drawSettings(dst *ebiten.Image) {
	offsetX, offsetY := g.settingsOffset()
	x, y := float64(offsetX), float64(offsetY)
	settingsX, settingsY := settingsX+x, settingsY+y
	panelX, panelY := panelX+x, panelY+y
	sliderX, sliderY := sliderX+x, sliderY+y
	muteX, muteY := muteX+x, muteY+y
	g.rect(dst, settingsX-2, settingsY-2, settingsSize+4, settingsSize+4, slate)
	g.stamp(dst, g.settingsIcon, settingsX, settingsY, settingsSize, settingsSize)
	if !g.settingsOpen {
		return
	}

	g.rect(dst, panelX, panelY, panelWidth, panelHeight, slate)
	g.rect(dst, panelX, panelY, panelWidth, 3, gold)
	g.label(dst, "AUDIO SETTINGS", panelX+15, panelY+20, 13, g.mono, ivory, text.AlignStart)
	g.rect(dst, panelX+14, panelY+32, panelWidth-28, 1, muted)
	g.label(dst, "MUSIC", panelX+15, sliderY+2, 12, g.mono, muted, text.AlignStart)
	g.rect(dst, sliderX, sliderY-3, sliderWidth, 6, navy)
	g.rect(dst, sliderX, sliderY-3, sliderWidth*g.musicVolume, 6, gold)
	g.rect(dst, sliderX+sliderWidth*g.musicVolume-5, sliderY-8, 10, 16, ivory)
	g.label(dst, fmt.Sprintf("%d%%", int(math.Round(g.musicVolume*100))), panelX+260, sliderY+2, 12, g.mono, ivory, text.AlignEnd)
	g.rect(dst, muteX, muteY, muteWidth, muteHeight, navy)
	muteLabel := "MUTE"
	if g.muted {
		muteLabel = "UNMUTE"
	}
	g.label(dst, muteLabel, muteX+muteWidth/2, muteY+muteHeight/2, 11, g.mono, gold, text.AlignCenter)
}
