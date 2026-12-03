// Package pisano/pkg/tui is a terminal viewer for the designs, built on
// bubbletea and running in the alternate screen.
//
// The walk never finishes. An open path drifts forever by its nature, and a
// closed one is walked again from where it left off — retracing exactly the
// same figure, but in the next color, so the loop sweeps round rather than
// sitting there finished. Either way the drawing keeps only its most recent
// stretch: the oldest of it is dropped as the turtle moves on, which is what
// lets it run indefinitely at a fixed size in a fixed amount of memory.
package tui

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/0magnet/pisano/pkg/pisano"
)

// frame is the animation tick. Fast enough to look continuous, slow enough
// that the redraw cost stays invisible.
const frame = 40 * time.Millisecond

// holdFrames is how long the completed circular figure stays on screen before
// the trace starts over — about a second.
const holdFrames = 25

// FrameInterval is how often a driver should call Advance.
const FrameInterval = frame

// View modes.
const (
	viewTurtle = iota
	viewCircle
	numViews
)

// Render modes. Box drawing is the default: one lattice step is one row or two
// columns, which is the figure at its true size and the reason the characters
// join up cleanly. Braille trades those joins for an arbitrary scale.
const (
	modeBox = iota
	modeBraille
	numModes
)

// Camera modes. Auto is the default because the right answer differs by figure
// and is not a matter of taste: an open path has a head that runs away from
// you, so the view has to keep up, while a closed one wants to sit still and be
// looked at.
//
// Follow, scroll and page all keep up, in increasing order of how much they
// leave alone:
//
//   - follow pins the head to the center, so the entire drawing slides under it
//     on every frame. It is exact and unwatchable: nothing ever holds still, and
//     the head's wandering within a motif shakes the whole screen.
//   - scroll leaves the view where it is until the head reaches a margin of the
//     edge, then moves by the least it can to keep it inside. Wandering within
//     the motif moves nothing; only the net drift does, and only along the axis
//     it drifts on.
//   - page does the same but shoves the view most of a screen at a time, so it
//     is perfectly still for a long stretch and then jumps once.
const (
	camAuto = iota
	camFit
	camFollow
	camScroll
	camPage
	numCams
)

// brailleScale is how many dots one lattice step spans when the view is not
// scaling to fit.
const brailleScale = 6

// trails is how much of the path stays on screen, cycled with t. Zero means
// keep the whole figure: for a closed path that is exactly one full circuit, so
// the shape stands still while the color sweeps around it; for an open path
// there is no such thing, so it falls back to the memory limit.
var trails = []struct {
	name string
	n    int
}{
	{"whole", 0},
	{"long", 1500},
	{"short", 400},
	{"comet", 90},
}

type seqEntry struct {
	name  string
	build func(mul int) pisano.Sequence
}

// sequences is the cycle order for the s key. Fibonacci first because it is
// the one the construction is usually shown with.
var sequences = []seqEntry{
	{"fib", func(mul int) pisano.Sequence {
		if mul > 1 {
			return pisano.Scaled(mul)
		}
		return pisano.Fibonacci()
	}},
	{"lucas", func(int) pisano.Sequence { return pisano.Lucas() }},
	{"tri", func(int) pisano.Sequence { return pisano.Triangular() }},
	{"nat", func(int) pisano.Sequence { return pisano.Naturals() }},
	{"prime", func(int) pisano.Sequence { return pisano.Primes() }},
}

// Model is the viewer state.
type Model struct {
	w, h int

	seqIdx int
	mul    int
	mod    int
	noMod  bool // read the sequence with no modulus at all

	period pisano.Period
	shape  pisano.Shape
	design pisano.Design

	// A zero term moves the turtle nowhere, so a pass contributes fewer
	// points than it has terms. movesPerPass is what turns a circuit count
	// into a point count.
	movesPerPass int

	walk    *pisano.Walker
	pts     []pisano.Pt
	ptTint  []int // the color index of the step that reached each point
	tinter  *pisano.Tinter
	tintIx  int // which tint mode, an index into pisano.TintModes()
	dropped int // points aged out of the trail

	// head and hold belong to the circular view, which traces a fixed figure
	// rather than walking an open-ended one.
	head int
	hold int

	// The scrolling camera is the one piece of view state that has to persist
	// between frames: its whole point is to stay where it was put.
	camX, camY int
	camSet     bool

	playing bool
	speed   int

	// cycleEvery counts frames, not time: the tick is the only clock the
	// model has, and keeping it in frames means pausing pauses the cycling
	// too, which is what anyone would expect of a paused viewer.
	cycleEvery int
	cycleFor   int
	// cycleStep is how far cycle() moves the modulus; always at least 1, so a
	// zero or negative Step cannot leave the viewer stuck on one figure while
	// claiming to be cycling.
	cycleStep int

	view    int
	mode    int
	cam     int
	trailIx int
	color   bool
	help    bool

	maxPts int
	note   string
	quit   bool
}

// Options configure the viewer's starting state.
type Options struct {
	Seq    string
	Mul    int
	Mod    int
	NoMod  bool
	Speed  int
	MaxPts int
	Mono   bool
	Render string // box, braille
	Cam    string // auto, fit, follow, scroll, page
	Trail  string // whole, long, short, comet
	Tint   string // what a color means; see pisano.TintNames
	Circle bool
	Paused bool
	Cycle  time.Duration // advance the modulus on its own every so often
	Random bool          // start on a random odd modulus, overriding Mod

	// Step is how far --cycle moves the modulus each time, default 1.
	//
	// A step of 2 from an odd modulus visits only odd moduli, which is the
	// point of it: the turtle path of an even modulus closes on itself, so a
	// run through every modulus spends half its time on shut boxes that look
	// much alike, while the open figures are all on the odd ones.
	Step int
}

// New builds a viewer.
func New(opt Options) Model {
	m := Model{
		mul:     max(1, opt.Mul),
		mod:     max(1, opt.Mod),
		noMod:   opt.NoMod,
		playing: !opt.Paused,
		speed:   max(1, opt.Speed),
		color:   !opt.Mono,
		maxPts:  opt.MaxPts,
	}
	if m.maxPts <= 0 {
		m.maxPts = 60000
	}
	for i, s := range sequences {
		if s.name == opt.Seq {
			m.seqIdx = i
		}
	}
	if opt.Render == "braille" {
		m.mode = modeBraille
	}
	switch opt.Cam {
	case "fit":
		m.cam = camFit
	case "follow":
		m.cam = camFollow
	case "scroll":
		m.cam = camScroll
	case "page":
		m.cam = camPage
	}
	for i, t := range trails {
		if t.name == opt.Trail {
			m.trailIx = i
		}
	}
	if mode, err := pisano.ParseTint(opt.Tint); err == nil {
		for i, t := range pisano.TintModes() {
			if t == mode {
				m.tintIx = i
			}
		}
	}
	if opt.Circle {
		m.view = viewCircle
	}
	m.cycleEvery = int(opt.Cycle / frame)
	m.cycleStep = max(1, opt.Step)
	if opt.Random {
		m.mod = RandomOddMod(m.sequence(), randomLo, randomHi, rand.IntN)
		m.noMod = false
	}
	m.reload()
	return m
}

// The range --random draws from. Below 5 there is hardly a figure, and past 99
// the periods are long enough that a first frame takes a while to fill.
const (
	randomLo = 5
	randomHi = 99
)

// RandomOddMod picks an odd modulus in [lo, hi], preferring one whose turtle
// path never closes, since those drift and animate where a closed one just
// retraces a box. intn is rand.IntN-shaped so a test can pin it. When no odd
// modulus in range is open it settles for any odd one.
func RandomOddMod(s pisano.Sequence, lo, hi int, intn func(int) int) int {
	if lo%2 == 0 {
		lo++
	}
	var odd, open []int
	for m := lo; m <= hi; m += 2 {
		odd = append(odd, m)
		if !pisano.Classify(pisano.Compute(s, m, 0).Terms).Closed {
			open = append(open, m)
		}
	}
	if len(odd) == 0 {
		return max(1, lo)
	}
	if len(open) > 0 {
		return open[intn(len(open))]
	}
	return odd[intn(len(odd))]
}

// sequence builds the currently selected sequence.
func (m Model) sequence() pisano.Sequence {
	return sequences[m.seqIdx].build(m.mul)
}

// camera resolves auto to whichever mode suits the figure.
func (m Model) camera() int {
	if m.cam != camAuto {
		return m.cam
	}
	if m.shape.Closed {
		return camFit
	}
	return camScroll
}

// bodyH is the height of the drawing area: everything but the one-line header
// and the two-line footer.
func (m Model) bodyH() int { return max(1, m.h-3) }

// viewport is how much of the lattice fits on screen, in lattice steps. A cell
// is about twice as tall as it is wide, so box drawing spends two columns on a
// horizontal step and one row on a vertical one.
func (m Model) viewport() (int, int) {
	w, h := m.w, m.bodyH()
	if m.mode == modeBraille {
		return max(1, w*2/brailleScale), max(1, h*4/brailleScale)
	}
	return max(1, w/2), max(1, h)
}

// updateCamera moves the view, and only when it has to.
//
// The head is free to wander anywhere inside a margin of the edge without
// costing a single frame of movement — which is the whole difference from
// follow, where the head is pinned and everything else moves instead. Once it
// does cross the margin, scroll brings it back to that margin and no further,
// while page shoves the view on so the head lands at the opposite margin with a
// screen of room ahead of it.
func (m *Model) updateCamera() {
	cam := m.camera()
	if m.view != viewTurtle || (cam != camScroll && cam != camPage) || len(m.pts) == 0 {
		return
	}
	vw, vh := m.viewport()
	if vw < 4 || vh < 4 {
		return
	}
	head := m.pts[len(m.pts)-1]

	if !m.camSet {
		m.camX, m.camY = head.X-vw/2, head.Y-vh/2
		m.camSet = true
		return
	}

	mx, my := max(1, vw/8), max(1, vh/8)

	// near is where the head is put when it breaches the edge it is heading
	// for: the same margin it just crossed, or the far one for a page.
	nearX, farX := mx, vw-1-mx
	nearY, farY := my, vh-1-my
	if cam == camPage {
		nearX, farX = farX, nearX
		nearY, farY = farY, nearY
	}

	switch {
	case head.X < m.camX+mx:
		m.camX = head.X - nearX
	case head.X > m.camX+vw-1-mx:
		m.camX = head.X - farX
	}
	switch {
	case head.Y < m.camY+my:
		m.camY = head.Y - nearY
	case head.Y > m.camY+vh-1-my:
		m.camY = head.Y - farY
	}
}

// trailLen is how many points to keep. For a closed path "whole" is one full
// circuit exactly, so the figure stands complete and still while the color
// moves through it. An open path has no full circuit, so it keeps as much as
// memory allows and lets the camera do the rest.
func (m Model) trailLen() int {
	n := trails[m.trailIx].n
	if n == 0 {
		if m.shape.Closed && m.movesPerPass > 0 {
			n = m.movesPerPass*m.shape.Periods + 1
		} else {
			n = m.maxPts
		}
	}
	return min(n, m.maxPts)
}

// reload recomputes everything that depends on the sequence or the modulus and
// restarts the walk.
func (m *Model) reload() {
	s := m.sequence()
	m.note = ""

	if m.noMod {
		p, err := pisano.UnreducedPeriod(s)
		if err != nil {
			// Only reachable if a sequence is added without unreduced
			// support; fall back rather than leaving the viewer blank.
			m.noMod = false
			m.note = err.Error()
			m.reload()
			return
		}
		m.period = p
	} else {
		m.period = pisano.Compute(s, m.mod, 0)
	}

	m.shape = pisano.Classify(m.period.Terms)
	m.design = pisano.Circular(m.period)
	m.movesPerPass = countMoves(m.period.Terms)
	m.restart()
}

func countMoves(terms []int) int {
	n := 0
	for _, t := range terms {
		if t != 0 {
			n++
		}
	}
	return n
}

// restart rewinds the walk without recomputing the arithmetic.
func (m *Model) restart() {
	m.walk = pisano.NewWalker(m.period)
	m.pts = append(m.pts[:0], pisano.Pt{})
	m.ptTint = append(m.ptTint[:0], 0)
	m.newTinter()
	m.dropped = 0
	m.head = 0
	m.hold = 0
	m.camSet = false

	// Draw one circuit up front so a closed figure is whole the moment it
	// appears, rather than crawling into existence every time the modulus
	// changes. An open path has nothing to complete, so it starts bare.
	if m.shape.Closed && m.movesPerPass > 0 {
		m.advance(m.movesPerPass * m.shape.Periods)
	}
}

// newTinter starts the coloring over. A sweep of the palette spans one
// circuit, so the age gradient travels round a closed figure once per lap.
func (m *Model) newTinter() {
	span := m.movesPerPass
	if m.shape.Closed && m.shape.Periods > 0 {
		span = m.movesPerPass * m.shape.Periods
	}
	m.tinter = pisano.NewTinter(pisano.TintModes()[m.tintIx], len(passColors), span)
}

// retint changes what the colors mean, which means walking again.
//
// Two of the modes count what the walk has already done, so the color of a
// step on screen is a function of every step before it — including the ones
// that have already scrolled off. There is no recoloring the trail in place
// without replaying the whole walk, so it is replayed: the figure redraws from
// the start in the new reading, which for a closed path is instant.
func (m *Model) retint() {
	m.restart()
}

// advance walks n terms and drops whatever has aged out of the trail.
func (m *Model) advance(n int) {
	if m.view == viewCircle {
		// The circular figure is fixed, so tracing it loops. It rests on the
		// finished figure for a moment first — without the pause the design
		// is complete for a single frame and then gone, which is the one
		// frame you actually wanted to look at.
		total := len(m.period.Terms)
		if total == 0 {
			return
		}
		if m.head >= total {
			m.hold++
			if m.hold > holdFrames {
				m.head, m.hold = 0, 0
			}
			return
		}
		m.head = min(total, m.head+n)
		return
	}

	for i := 0; i < n; i++ {
		step, moved := m.walk.Next()
		if !moved {
			continue
		}
		m.pts = append(m.pts, step.To)
		m.ptTint = append(m.ptTint, m.tinter.Tint(step))
	}
	m.trim()
}

// trim discards the oldest of the path. It runs in batches rather than every
// frame: each trim shifts the whole slice down, so trimming one point at a
// time would copy the entire trail on every tick for the sake of one element.
func (m *Model) trim() {
	limit := m.trailLen()
	// The slack is a fraction of the trail, not a fixed count. A flat floor of
	// sixty-four points is nothing against a long trail and four whole circuits
	// against a short one: a closed figure asking for one circuit of seventeen
	// points was holding eighty-one, so five laps were on screen at once, in
	// five different colors, and the figure looked like a fixed patchwork
	// rather than something being redrawn.
	slack := max(4, limit/8)
	if len(m.pts) <= limit+slack {
		return
	}
	drop := len(m.pts) - limit
	m.pts = append(m.pts[:0], m.pts[drop:]...)
	m.ptTint = append(m.ptTint[:0], m.ptTint[drop:]...)
	m.dropped += drop
}

// cycle steps to the next modulus on its own once the dwell has elapsed. It is
// what a shell loop around the whole program would be reaching for, without the
// loop: one process, one terminal takeover, and a Ctrl-C that ends the whole
// thing rather than just the current modulus.
func (m *Model) cycle() {
	if m.cycleEvery <= 0 {
		return
	}
	m.cycleFor++
	if m.cycleFor < m.cycleEvery {
		return
	}
	m.cycleFor = 0
	m.noMod = false
	m.mod += max(1, m.cycleStep)
	m.reload()
}

// --- the portable surface --------------------------------------------------
//
// Everything below is what a driver needs and all it needs: hand the model a
// size, a keystroke or a frame, and ask it for a picture. None of it knows what
// is delivering those. That is what lets the same viewer run under a terminal
// program on a desktop and inside a shell compiled to WebAssembly, drawing the
// identical figure from the identical code.

// Resize sets the viewport, in character cells.
func (m *Model) Resize(w, h int) {
	m.w, m.h = w, h
	m.updateCamera()
}

// Advance runs one animation frame. Drivers call it every FrameInterval.
func (m *Model) Advance() {
	if m.playing {
		m.advance(m.speed)
		m.cycle()
	}
	m.updateCamera()
}

// Key applies a keystroke, named the way Bubble Tea names them: single
// characters as themselves, and "left", "right", "up", "down", "pgup",
// "pgdown", "esc", "ctrl+c" for the rest. It reports whether the viewer should
// keep running.
func (m *Model) Key(name string) bool {
	m.apply(name)
	m.updateCamera()
	return !m.quit
}

func (m *Model) apply(name string) {
	switch name {
	case "q", "esc", "ctrl+c":
		m.quit = true

	case " ":
		m.playing = !m.playing

	case "a":
		if m.cycleEvery > 0 {
			m.cycleEvery = 0
		} else {
			m.cycleEvery = int(5 * time.Second / frame)
		}
		m.cycleFor = 0

	case "right", "l":
		m.noMod = false
		m.mod++
		m.cycleFor = 0
		m.reload()
	case "left", "h":
		m.noMod = false
		if m.mod > 1 {
			m.mod--
		}
		m.cycleFor = 0
		m.reload()
	case "pgdown", "L":
		m.noMod = false
		m.mod += 10
		m.reload()
	case "pgup", "H":
		m.noMod = false
		m.mod = max(1, m.mod-10)
		m.reload()

	case "up", "k":
		m.speed = min(512, m.speed*2)
	case "down", "j":
		m.speed = max(1, m.speed/2)

	case "o":
		// Jump to the next modulus whose turtle path never closes.
		m.noMod = false
		m.nextOpen()

	case "s":
		m.seqIdx = (m.seqIdx + 1) % len(sequences)
		m.reload()
	case "]":
		m.mul++
		m.reload()
	case "[":
		m.mul = max(1, m.mul-1)
		m.reload()

	case "0":
		m.noMod = !m.noMod
		m.reload()

	case "v":
		m.view = (m.view + 1) % numViews
		m.head, m.hold = 0, 0
	case "m":
		m.mode = (m.mode + 1) % numModes
		m.camSet = false // the viewport is a different size in lattice steps
	case "f":
		m.cam = (m.cam + 1) % numCams
		m.camSet = false
	case "t":
		m.trailIx = (m.trailIx + 1) % len(trails)
		m.trim()
	case "c":
		// One key for the whole question of color: step through the modes,
		// then off, then round again.
		if !m.color {
			m.color = true
			m.tintIx = 0
		} else if m.tintIx+1 < len(pisano.TintModes()) {
			m.tintIx++
		} else {
			m.color = false
		}
		m.retint()
	case "r":
		m.restart()
	case "?":
		m.help = !m.help
	}
}

// nextOpen walks forward to the next modulus with an open turtle path, giving
// up after a bounded search rather than scanning forever.
func (m *Model) nextOpen() {
	s := m.sequence()
	for i := 1; i <= 500; i++ {
		cand := m.mod + i
		if pisano.Classify(pisano.Compute(s, cand, 0).Terms).Closed {
			continue
		}
		m.mod = cand
		m.reload()
		return
	}
	m.note = fmt.Sprintf("no open path within 500 moduli of %d", m.mod)
}
