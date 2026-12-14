// Package cabinet is Sinistar as an ebiten.Game that other programs can
// run: the standalone sinistar command and the MonroeWorld's Arcade++
// collection both use it. Update returns ebiten.Termination when the player
// quits (in a host, Esc first ends a game in progress, back to the attract
// mode).
//
// Sinistar - Williams' 1982 arcade game, running natively in Go in a
// widescreen layout, with the Sinistar+ statistics.
//
// The game needs the original ROM set (sinistar.zip) for its program and
// speech; none of Williams' data is bundled with this program.
//
// Controls: arrows / WASD fly (the 49-way stick; a gamepad's left stick is
// analog), Z / Space / Left Ctrl fire, X / Left Alt / Left Shift sinibomb,
// 5 coin, 1 / 2 start, L widescreen / original upright, P Sinistar+ panels,
// F1 advance (the game's own settings), F2 auto-up / manual-down, F3 reset,
// F11 full screen, Esc quit.
package cabinet

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/darkuni/sinistar-arcade-recomp/internal/achieve"
	"github.com/darkuni/sinistar-arcade-recomp/internal/hiscore"
	"image"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/darkuni/sinistar-arcade-recomp/internal/assets"
	"github.com/darkuni/sinistar-arcade-recomp/internal/board"
	"github.com/darkuni/sinistar-arcade-recomp/internal/stats"
	"github.com/darkuni/sinistar-arcade-recomp/internal/video"
)

type Cabinet struct {
	b      *board.Board
	up     *image.RGBA
	land   *image.RGBA
	screen *ebiten.Image
	coin   int
	view   int // 0 widescreen, 1 original upright
	plus   bool
	pad    padTracker
	ring   *ring
	tr     *stats.Tracker
	frames int
	toast  string
	toastT int

	autoUp  bool // the coin door's Auto Up / Manual Down switch
	freshNV bool // no saved battery RAM: the game will ask for Advance

	// where the last picture went on the window, for mouse clicks
	k, ox, oy float64
	cw, ch    int
	mouseX    int
	mouseY    int
	idle      int
	prevBoth  bool
	player    *audio.Player
	// embedded: running inside a host program (Arcade++)
	embedded bool
	nvPath   string // the battery RAM (high scores and the game's settings)
	ach      *achieve.Engine
	run      achRun // this game's achievement progress
}

// ring is a small stereo sample FIFO between the emulation and the audio device.
type ring struct {
	mu  sync.Mutex
	buf []float32
	max int // samples kept at most (stereo pairs x 2)
}

func (r *ring) write(s []float32) {
	r.mu.Lock()
	r.buf = append(r.buf, s...)
	if over := len(r.buf) - r.max; over > 0 { // keep latency under 250 ms
		r.buf = r.buf[over&^1:]
	}
	r.mu.Unlock()
}

// Read streams the FIFO as 16-bit stereo little-endian samples.
func (r *ring) Read(out []byte) (int, error) {
	n := len(out) / 4
	r.mu.Lock()
	for i := 0; i < n; i++ {
		var lv, rv float32
		if len(r.buf) >= 2 {
			lv, rv = r.buf[0], r.buf[1]
			r.buf = r.buf[2:]
		}
		if lv > 1 {
			lv = 1
		} else if lv < -1 {
			lv = -1
		}
		if rv > 1 {
			rv = 1
		} else if rv < -1 {
			rv = -1
		}
		l, rr := int16(lv*30000), int16(rv*30000)
		out[4*i], out[4*i+1] = byte(l), byte(uint16(l)>>8)
		out[4*i+2], out[4*i+3] = byte(rr), byte(uint16(rr)>>8)
	}
	r.mu.Unlock()
	return n * 4, nil
}

func (a *Cabinet) say(s string) { a.toast, a.toastT = s, 120 }

// canvas converts a window position to canvas pixels.
func (a *Cabinet) canvas(x, y int) (int, int) {
	if a.k == 0 {
		return -1, -1
	}
	return int((float64(x) - a.ox) / a.k), int((float64(y) - a.oy) / a.k)
}

func (a *Cabinet) Update() error {
	pd := a.pad.poll()
	if pd.quit {
		return a.quit()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) || pd.reset {
		a.b.Reset()
		a.say("RESET")
	}
	// show the mouse pointer only while it is being used
	cx, cy := ebiten.CursorPosition()
	if cx != a.mouseX || cy != a.mouseY || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		a.idle = 0
	} else {
		a.idle++
	}
	a.mouseX, a.mouseY = cx, cy
	if a.idle > 120 {
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	} else {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	}

	var in1, in2 byte
	sx, sy := 0, 0
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return a.quit()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyL) || pd.view {
		a.view = (a.view + 1) % 2
		a.saveSettings()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) || pd.plus {
		a.plus = !a.plus
		if a.plus {
			a.say("SINISTAR+ ON")
		} else {
			a.say("SINISTAR+ OFF")
		}
		a.saveSettings()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		a.autoUp = !a.autoUp
		if a.autoUp {
			a.say("SERVICE: MANUAL DOWN")
		} else {
			a.say("SERVICE: AUTO UP")
		}
	}
	down := ebiten.IsKeyPressed
	// the 49-way stick: keys give full deflection, a gamepad stick is analog
	if down(ebiten.KeyLeft) || down(ebiten.KeyA) {
		sx = -3
	}
	if down(ebiten.KeyRight) || down(ebiten.KeyD) {
		sx = 3
	}
	if down(ebiten.KeyUp) || down(ebiten.KeyW) {
		sy = -3
	}
	if down(ebiten.KeyDown) || down(ebiten.KeyS) {
		sy = 3
	}
	if pd.sx != 0 || pd.sy != 0 {
		sx, sy = pd.sx, pd.sy
	}
	if down(ebiten.KeyZ) || down(ebiten.KeySpace) || down(ebiten.KeyControlLeft) || pd.fire {
		in1 |= board.Fire
	}
	if down(ebiten.KeyX) || down(ebiten.KeyAltLeft) || down(ebiten.KeyShiftLeft) || pd.bomb {
		in1 |= board.Sinibomb
	}
	if down(ebiten.Key1) || pd.start1 {
		in1 |= board.Start1
	}
	if down(ebiten.Key2) || pd.start2 {
		in1 |= board.Start2
	}
	if inpututil.IsKeyJustPressed(ebiten.Key5) || pd.coin {
		a.coin = 4
	}
	if a.coin > 0 {
		in2 |= board.Coin1
		a.coin--
	}
	if down(ebiten.Key6) {
		in2 |= board.Coin2
	}
	if down(ebiten.KeyF1) {
		in2 |= board.Advance
	}
	if a.autoUp {
		in2 |= board.AutoUp
	}
	// first run: the game restores its factory settings and waits for the
	// Advance button; press it for the player
	if a.freshNV && a.frames >= 800 && a.frames < 806 {
		in2 |= board.Advance
	}
	a.b.IN1, a.b.IN2 = in1, in2
	a.b.StickX, a.b.StickY = sx, sy

	a.b.RunFrame()
	a.ring.write(a.b.DrainSamples())
	a.tr.Frame()
	a.updateAchievements()
	if a.frames%600 == 599 {
		a.saveNV()
	}
	a.frames++
	if a.toastT > 0 {
		a.toastT--
	}
	if a.frames%600 == 0 {
		a.saveStats()
	}
	return nil
}

func (a *Cabinet) Draw(screen *ebiten.Image) {
	pal := board.Palette()
	var img *image.RGBA
	video.Upright(a.up, a.b.Frame[:], pal)
	if a.view == 0 {
		video.Landscape(a.land, a.up)
		if a.plus {
			stats.DrawPanels(a.land, a.tr)
		}
		a.drawAchievements(a.land, video.SideW)
		img = a.land
	} else {
		a.drawAchievements(a.up, 0)
		img = a.up
	}
	if a.toastT > 0 {
		stats.DrawToast(img, a.toast)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if a.screen == nil || a.screen.Bounds().Dx() != w || a.screen.Bounds().Dy() != h {
		a.screen = ebiten.NewImage(w, h)
	}
	a.screen.WritePixels(img.Pix)
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	k := float64(sw) / float64(w)
	if ky := float64(sh) / float64(h); ky < k {
		k = ky
	}
	if k >= 1 {
		k = float64(int(k))
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	a.ox, a.oy = (float64(sw)-k*float64(w))/2, (float64(sh)-k*float64(h))/2
	a.k, a.cw, a.ch = k, w, h
	op.GeoM.Translate(a.ox, a.oy)
	screen.DrawImage(a.screen, op)
}

func (a *Cabinet) Layout(outW, outH int) (int, int) {
	// work in device pixels so the picture can be scaled by whole numbers
	s := ebiten.Monitor().DeviceScaleFactor()
	return int(float64(outW) * s), int(float64(outH) * s)
}

// ---- settings ----------------------------------------------------------------

type settings struct {
	View int
	Plus bool
}

func configFile(name string) string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "sinistar", name)
}

func (a *Cabinet) saveSettings() {
	f := configFile("settings.json")
	if f == "" {
		return
	}
	d, _ := json.MarshalIndent(settings{View: a.view, Plus: a.plus}, "", " ")
	_ = os.MkdirAll(filepath.Dir(f), 0o755)
	_ = os.WriteFile(f, d, 0o644)
}

func loadSettings() settings {
	s := settings{View: 0, Plus: true}
	if f := configFile("settings.json"); f != "" {
		if d, err := os.ReadFile(f); err == nil {
			_ = json.Unmarshal(d, &s)
		}
	}
	if s.View < 0 || s.View > 1 {
		s.View = 0
	}
	return s
}

func (a *Cabinet) saveStats() {
	if f := configFile("stats.json"); f != "" && a.tr.Dirty {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = a.tr.Save(f)
	}
}

// ---- ROM lookup ------------------------------------------------------------------

func searchDirs() []string {
	dirs := []string{"."}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		dirs = append(dirs, d, filepath.Join(d, "roms"), filepath.Join(d, "..", "Resources"), filepath.Join(d, "..", "..", ".."))
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, home)
	}
	return dirs
}

// FindROMs returns the ROM sets it can find: sinistar.zip next to
// the program, in a "roms" folder there, the working directory or home.
func FindROMs() []string {
	var out []string
	seen := map[string]bool{}
	for _, d := range searchDirs() {
		for _, n := range []string{"sinistar.zip"} {
			c, _ := filepath.Abs(filepath.Join(d, n))
			if seen[c] {
				continue
			}
			if _, err := os.Stat(c); err == nil {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}

// romProblem explains a ROM loading failure, for the error New returns.
func romProblem(err error, paths []string) string {
	var me *assets.MissingError
	switch {
	case len(paths) == 0:
		return "ROM set not found.\n\nPut sinistar.zip next to\nsinistar.exe, or drag the zip\nonto the exe."
	case errors.As(err, &me):
		m := "Found:\n"
		for _, p := range paths {
			m += "  " + filepath.Base(p) + "\n"
		}
		m += "\nbut these files are missing:\n"
		for i, n := range me.Missing {
			m += " " + n
			if i%3 == 2 {
				m += "\n"
			}
		}
		return m
	}
	return fmt.Sprintf("Could not load the ROMs:\n%v", err)
}

// Name is the game's title; ROMZips the MAME sets it can use.
const Name = "Sinistar"

var ROMZips = []string{"sinistar.zip"}

// Options for New.
type Options struct {
	// ROMPaths are the ROM zips; empty searches the usual places (FindROMs).
	ROMPaths []string
	// Classic: the plain original, upright and no read-outs. Plus forces the
	// widescreen Sinistar+ view. Neither: the remembered view.
	Classic, Plus bool
	// Audio is the host's audio context. Nil makes one at board.SampleRate.
	Audio *audio.Context
	// Embedded means a host owns the window.
	Embedded bool
}

// New loads the ROMs, boots the machine and starts its sound. A ROM problem
// comes back as an error whose text explains it.
func New(opt Options) (*Cabinet, error) {
	paths := opt.ROMPaths
	if len(paths) == 0 {
		paths = FindROMs()
	}
	roms, err := assets.Load(paths...)
	if err != nil {
		return nil, errors.New(romProblem(err, paths))
	}
	ctx := opt.Audio
	if ctx == nil {
		ctx = audio.NewContext(board.SampleRate)
	}
	b := board.New(roms)
	st := loadSettings()
	if opt.Classic {
		st.View, st.Plus = 1, false // the plain original: upright, no read-outs
	} else if opt.Plus {
		st.View, st.Plus = 0, true
	}
	a := &Cabinet{
		embedded: opt.Embedded,
		b:        b,
		up:       image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH)),
		land:     image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH)),
		ring:     &ring{max: ctx.SampleRate() / 2},
		view:     st.View,
		plus:     st.Plus,
		tr:       stats.New(),
	}
	if f := configFile("stats.json"); f != "" {
		a.tr.Load(f)
	}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, ctx)
	// the battery RAM, kept where the collection keeps high scores (so its
	// "Reset high scores" clears it)
	a.nvPath = hiscore.Path("sinistar")
	if nv, err := os.ReadFile(a.nvPath); err == nil && len(nv) == len(b.NVRAM) {
		copy(b.NVRAM[:], nv)
		b.Reset()
	} else {
		a.freshNV = true
	}
	a.player, err = ctx.NewPlayer(a.ring)
	if err != nil {
		return nil, err
	}
	a.player.SetBufferSize(70 * time.Millisecond)
	a.player.Play()
	return a, nil
}

// WindowSize is the window size the standalone program opens with.
func WindowSize() (int, int) { return video.LandW * 3, video.LandH * 3 }

// Close stops the sound and saves statistics and settings.
func (a *Cabinet) Close() {
	if a.player != nil {
		a.player.Pause()
		_ = a.player.Close()
		a.player = nil
	}
	a.saveStats()
	a.saveSettings()
	a.saveNV()
}

// saveNV writes the battery RAM.
func (a *Cabinet) saveNV() {
	if a.nvPath == "" || !a.b.NVDirty {
		return
	}
	_ = os.MkdirAll(filepath.Dir(a.nvPath), 0o755)
	_ = os.WriteFile(a.nvPath, a.b.NVRAM[:], 0o644)
	a.b.NVDirty = false
}

// quit is Esc or the Select+Start hold. Standalone it closes the program. In
// a host it first ends a game in progress with a PCB reset, which brings the
// attract mode back; from there it hands control back to the host.
func (a *Cabinet) quit() error {
	if a.embedded && a.tr.Active {
		a.b.Reset()
		a.tr.Active = false
		return nil
	}
	return ebiten.Termination
}
