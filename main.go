package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
)

// --- Scene Elements (toggle on/off) ---

var (
	ShowStars     = true
	ShowMoon      = true
	ShowMountains = true
	ShowGround    = true
	ShowGrass     = true
	ShowTrees     = true
	ShowBushes    = true
	ShowBirds     = true
	ShowAnimals   = false
	ShowOwl       = false
	ShowLeaves    = true
	ShowFireflies = true
)

// Deterministic hash for stable textures (no per-frame flicker)
func texHash(x, y int) int {
	h := x*374761393 + y*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h = h ^ (h >> 16)
	if h < 0 {
		h = -h
	}
	return h
}

// --- Color Palette (foreground only) ---

var (
	starDim    = tcell.NewRGBColor(100, 100, 130)
	starBright = tcell.NewRGBColor(200, 200, 240)

	moonColor = tcell.NewRGBColor(255, 255, 200)

	mountain1Color = tcell.NewRGBColor(50, 50, 80)
	mountain2Color = tcell.NewRGBColor(40, 65, 50)
	mountain3Color = tcell.NewRGBColor(35, 75, 45)

	trunkColor = tcell.NewRGBColor(100, 65, 30)

	canopyDark   = tcell.NewRGBColor(25, 70, 20)
	canopyMid    = tcell.NewRGBColor(40, 100, 30)
	canopyLight  = tcell.NewRGBColor(60, 130, 45)
	canopyAccent = tcell.NewRGBColor(80, 150, 55)

	bushDark  = tcell.NewRGBColor(20, 60, 20)
	bushLight = tcell.NewRGBColor(40, 90, 35)

	groundColor = tcell.NewRGBColor(50, 75, 35)
	dirtColor   = tcell.NewRGBColor(80, 60, 30)

	grassDark  = tcell.NewRGBColor(30, 80, 25)
	grassMid   = tcell.NewRGBColor(50, 110, 40)
	grassLight = tcell.NewRGBColor(70, 130, 50)

	deerBody  = tcell.NewRGBColor(170, 120, 65)
	deerLight = tcell.NewRGBColor(200, 155, 90)
	rabbitCol = tcell.NewRGBColor(175, 155, 135)
	foxBody   = tcell.NewRGBColor(210, 110, 35)
	foxTail   = tcell.NewRGBColor(240, 190, 140)
	owlBody   = tcell.NewRGBColor(140, 110, 75)
	owlEyes   = tcell.NewRGBColor(255, 230, 60)

	birdColor  = tcell.NewRGBColor(60, 55, 70)
	birdColor2 = tcell.NewRGBColor(90, 70, 60)

	leafColors = []tcell.Color{
		tcell.NewRGBColor(60, 130, 40),
		tcell.NewRGBColor(80, 140, 35),
		tcell.NewRGBColor(110, 150, 45),
		tcell.NewRGBColor(140, 120, 35),
	}

	fireflyColor = tcell.NewRGBColor(210, 255, 120)
)

// --- Data Structures ---

type Star struct {
	x, y    int
	bright  bool
	twinkle float64
	speed   float64
}

type MountainLayer struct {
	heights []float64
	color   tcell.Color
	speed   float64
	fill    rune
}

type GrassBlade struct {
	x, y int
	ch   rune
	col  tcell.Color
}

type Tree struct {
	x       int
	groundY int
	height  int
	width   int
	style   int // 0=round, 1=pine, 2=oak
	sway    float64
	swayAmp float64
	phase   float64
	layer   int // 0=back, 1=mid, 2=front
	seed    int // for deterministic canopy texture
}

type Bird struct {
	x, y      float64
	vx, vy    float64
	wingPhase float64
	wingSpeed float64
	style     int
}

type Animal struct {
	x, y      float64
	species   int // 0=deer, 1=rabbit, 2=fox
	direction int // -1 left, 1 right
	state     int // 0=walking, 1=idle, 2=eating
	frame     int
	timer     int
	speed     float64
}

type Leaf struct {
	x, y   float64
	vx, vy float64
	life   int
	color  tcell.Color
	char   rune
}

type Firefly struct {
	x, y      float64
	phase     float64
	speed     float64
	amplitude float64
	baseY     float64
}

type Bush struct {
	x     int
	y     int
	width int
	seed  int
}

type World struct {
	width, height int
	tick          int
	wind          float64
	windTarget    float64
	windTimer     int

	stars      []Star
	mountains  []MountainLayer
	grass      []GrassBlade
	trees      []Tree
	birds      []Bird
	animals    []Animal
	leaves     []Leaf
	fireflies  []Firefly
	bushes     []Bush

	groundLine int
}

// --- World Generation ---

func NewWorld(w, h int) *World {
	world := &World{
		width:      w,
		height:     h,
		groundLine: h - 6,
		wind:       0,
		windTarget: 0,
	}

	if ShowStars {
		world.generateStars()
	}
	if ShowMountains {
		world.generateMountains()
	}
	if ShowGrass {
		world.generateGrass()
	}
	if ShowTrees {
		world.generateTrees()
	}
	if ShowBushes {
		world.generateBushes()
	}
	if ShowBirds {
		world.spawnInitialBirds()
	}
	if ShowAnimals {
		world.spawnInitialAnimals()
	}
	if ShowFireflies {
		world.generateFireflies()
	}

	return world
}

func (w *World) generateStars() {
	skyH := w.groundLine / 2
	count := (w.width * skyH) / 30
	w.stars = make([]Star, count)
	for i := range w.stars {
		w.stars[i] = Star{
			x:       rand.Intn(w.width),
			y:       rand.Intn(skyH),
			bright:  rand.Float64() < 0.2,
			twinkle: rand.Float64() * math.Pi * 2,
			speed:   0.001 + rand.Float64()*0.002, // very slow
		}
	}
}

func (w *World) generateMountains() {
	w.mountains = make([]MountainLayer, 3)

	// Layer 0: far distant range — tall, gentle peaks
	// Layer 1: mid range — medium, more defined
	// Layer 2: near foothills — lower, rolling
	baseHeights := []float64{0.25, 0.38, 0.52}
	amplitudes := []float64{0.12, 0.10, 0.06}
	colors := []tcell.Color{mountain1Color, mountain2Color, mountain3Color}
	speeds := []float64{0.002, 0.005, 0.01}
	fills := []rune{'.', ':', '#'}

	for layer := 0; layer < 3; layer++ {
		size := w.width + 200
		heights := make([]float64, size)
		// Multi-octave noise for natural-looking ridgeline
		for i := range heights {
			fi := float64(i)
			seed := float64(layer) * 137.0
			h := baseHeights[layer]
			// Broad shape
			h += amplitudes[layer] * 0.6 * math.Sin(fi*0.008+seed)
			// Medium features — gives distinct peaks
			h += amplitudes[layer] * 0.25 * math.Sin(fi*0.025+seed*2.3)
			// Fine detail
			h += amplitudes[layer] * 0.1 * math.Sin(fi*0.06+seed*5.7)
			// Sharp peaks: occasionally push up
			peakiness := math.Sin(fi*0.012+seed*3.1) * math.Sin(fi*0.019+seed*0.7)
			if peakiness > 0.3 {
				h -= amplitudes[layer] * (peakiness - 0.3) * 1.5
			}
			heights[i] = h
		}
		w.mountains[layer] = MountainLayer{
			heights: heights,
			color:   colors[layer],
			speed:   speeds[layer],
			fill:    fills[layer],
		}
	}
}

func (w *World) generateGrass() {
	// Pre-generate grass so it doesn't flicker
	for x := 0; x < w.width; x++ {
		h := texHash(x, 9999)
		if h%10 < 7 { // 70% coverage
			chars := []rune{'|', '/', '\\', '|', ':', ';', '!'}
			ch := chars[h%len(chars)]
			colors := []tcell.Color{grassDark, grassMid, grassLight}
			col := colors[(h/7)%len(colors)]
			w.grass = append(w.grass, GrassBlade{
				x:  x,
				y:  w.groundLine - 1,
				ch: ch,
				col: col,
			})
		}
	}
}

func (w *World) generateTrees() {
	// Back layer
	for i := 0; i < w.width/8; i++ {
		x := rand.Intn(w.width)
		w.trees = append(w.trees, Tree{
			x: x, groundY: w.groundLine - 2 - rand.Intn(2),
			height: 5 + rand.Intn(4), width: 4 + rand.Intn(3),
			style: rand.Intn(3), swayAmp: 0.05 + rand.Float64()*0.05,
			phase: rand.Float64() * math.Pi * 2, layer: 0,
			seed: rand.Intn(10000),
		})
	}
	// Mid layer
	for i := 0; i < w.width/6; i++ {
		x := rand.Intn(w.width)
		w.trees = append(w.trees, Tree{
			x: x, groundY: w.groundLine + rand.Intn(2),
			height: 7 + rand.Intn(6), width: 5 + rand.Intn(5),
			style: rand.Intn(3), swayAmp: 0.08 + rand.Float64()*0.07,
			phase: rand.Float64() * math.Pi * 2, layer: 1,
			seed: rand.Intn(10000),
		})
	}
	// Front layer
	for i := 0; i < w.width/12; i++ {
		x := rand.Intn(w.width)
		w.trees = append(w.trees, Tree{
			x: x, groundY: w.groundLine + 2 + rand.Intn(2),
			height: 10 + rand.Intn(6), width: 7 + rand.Intn(5),
			style: rand.Intn(3), swayAmp: 0.1 + rand.Float64()*0.1,
			phase: rand.Float64() * math.Pi * 2, layer: 2,
			seed: rand.Intn(10000),
		})
	}
}

func (w *World) generateBushes() {
	for i := 0; i < w.width/6; i++ {
		w.bushes = append(w.bushes, Bush{
			x:     rand.Intn(w.width),
			y:     w.groundLine + rand.Intn(3),
			width: 3 + rand.Intn(5),
			seed:  rand.Intn(10000),
		})
	}
}

func (w *World) spawnInitialBirds() {
	for i := 0; i < 2+rand.Intn(2); i++ {
		w.birds = append(w.birds, w.newBird())
	}
}

func (w *World) newBird() Bird {
	dir := 1.0
	startX := float64(-5)
	if rand.Float64() < 0.5 {
		dir = -1.0
		startX = float64(w.width + 5)
	}
	return Bird{
		x: startX, y: float64(2 + rand.Intn(w.groundLine/3)),
		vx: dir * (0.06 + rand.Float64()*0.08),
		vy: (rand.Float64() - 0.5) * 0.01,
		wingPhase: rand.Float64() * math.Pi * 2,
		wingSpeed: 0.03 + rand.Float64()*0.02,
		style:     rand.Intn(2),
	}
}

func (w *World) spawnInitialAnimals() {
	for i := 0; i < 1+rand.Intn(2); i++ {
		w.animals = append(w.animals, w.newAnimal())
	}
}

func (w *World) newAnimal() Animal {
	species := rand.Intn(3)
	dir := 1
	startX := float64(-10)
	if rand.Float64() < 0.5 {
		dir = -1
		startX = float64(w.width + 10)
	}
	speed := 0.02 + rand.Float64()*0.02
	if species == 1 {
		speed = 0.025 + rand.Float64()*0.025
	}
	return Animal{
		x: startX, y: float64(w.groundLine + 1 + rand.Intn(3)),
		species: species, direction: dir, state: 0,
		timer: 200 + rand.Intn(400), speed: speed,
	}
}

func (w *World) generateFireflies() {
	count := w.width / 12
	for i := 0; i < count; i++ {
		w.fireflies = append(w.fireflies, Firefly{
			x:     float64(rand.Intn(w.width)),
			baseY: float64(w.groundLine - 5 + rand.Intn(8)),
			y:     float64(w.groundLine - 5 + rand.Intn(8)),
			phase: rand.Float64() * math.Pi * 2,
			speed: 0.008 + rand.Float64()*0.012,
			amplitude: 1.0 + rand.Float64()*2.0,
		})
	}
}

// --- Update ---

func (w *World) Update() {
	w.tick++

	// Very gentle wind
	w.windTimer--
	if w.windTimer <= 0 {
		w.windTarget = (rand.Float64() - 0.4) * 0.5
		w.windTimer = 400 + rand.Intn(600)
	}
	w.wind += (w.windTarget - w.wind) * 0.002

	// Stars
	for i := range w.stars {
		w.stars[i].twinkle += w.stars[i].speed
	}

	// Tree sway — very slow
	for i := range w.trees {
		w.trees[i].sway = w.wind * w.trees[i].swayAmp *
			math.Sin(float64(w.tick)*0.005+w.trees[i].phase)
	}

	// Birds
	for i := range w.birds {
		w.birds[i].x += w.birds[i].vx
		w.birds[i].y += w.birds[i].vy + math.Sin(float64(w.tick)*0.005)*0.008
		w.birds[i].wingPhase += w.birds[i].wingSpeed
		if rand.Float64() < 0.003 {
			w.birds[i].vy = (rand.Float64() - 0.5) * 0.02
		}
		if w.birds[i].y < 1 {
			w.birds[i].vy = 0.02
		}
		if w.birds[i].y > float64(w.groundLine/2) {
			w.birds[i].vy = -0.02
		}
	}

	// Remove off-screen birds
	alive := w.birds[:0]
	for _, b := range w.birds {
		if b.x > -10 && b.x < float64(w.width+10) {
			alive = append(alive, b)
		}
	}
	w.birds = alive
	if rand.Float64() < 0.003 && len(w.birds) < 5 {
		w.birds = append(w.birds, w.newBird())
	}
	if rand.Float64() < 0.0005 && len(w.birds) < 3 {
		flockSize := 3 + rand.Intn(3)
		baseB := w.newBird()
		for j := 0; j < flockSize; j++ {
			b := baseB
			b.x += float64(j*3) * -baseB.vx / math.Abs(baseB.vx)
			b.y += float64(rand.Intn(3) - 1)
			b.wingPhase += float64(j) * 0.5
			w.birds = append(w.birds, b)
		}
	}

	// Animals
	for i := range w.animals {
		a := &w.animals[i]
		a.timer--
		a.frame++
		switch a.state {
		case 0:
			a.x += float64(a.direction) * a.speed
			if a.timer <= 0 {
				if rand.Float64() < 0.4 {
					a.state = 1
					a.timer = 150 + rand.Intn(300)
				} else {
					a.state = 2
					a.timer = 100 + rand.Intn(200)
				}
			}
		case 1:
			if a.timer <= 0 {
				a.state = 0
				a.timer = 200 + rand.Intn(400)
				if rand.Float64() < 0.3 {
					a.direction = -a.direction
				}
			}
		case 2:
			if a.timer <= 0 {
				a.state = 0
				a.timer = 200 + rand.Intn(400)
			}
		}
	}

	aliveAnimals := w.animals[:0]
	for _, a := range w.animals {
		if a.x > -15 && a.x < float64(w.width+15) {
			aliveAnimals = append(aliveAnimals, a)
		}
	}
	w.animals = aliveAnimals
	if rand.Float64() < 0.002 && len(w.animals) < 4 {
		w.animals = append(w.animals, w.newAnimal())
	}

	// Leaves
	if math.Abs(w.wind) > 0.15 && rand.Float64() < math.Abs(w.wind)*0.04 {
		if len(w.trees) > 0 {
			t := w.trees[rand.Intn(len(w.trees))]
			leafChars := []rune{'.', ',', '\'', '`', '~'}
			w.leaves = append(w.leaves, Leaf{
				x:  float64(t.x) + t.sway + float64(rand.Intn(max(t.width, 1))-t.width/2),
				y:  float64(t.groundY - t.height + rand.Intn(max(t.height/2, 1))),
				vx: w.wind*0.15 + (rand.Float64()-0.5)*0.1,
				vy: 0.05 + rand.Float64()*0.08,
				life:  120 + rand.Intn(180),
				color: leafColors[rand.Intn(len(leafColors))],
				char:  leafChars[rand.Intn(len(leafChars))],
			})
		}
	}
	for i := range w.leaves {
		w.leaves[i].x += w.leaves[i].vx + w.wind*0.05
		w.leaves[i].y += w.leaves[i].vy
		w.leaves[i].vx += (rand.Float64() - 0.5) * 0.02
		w.leaves[i].life--
	}
	aliveLeaves := w.leaves[:0]
	for _, l := range w.leaves {
		if l.life > 0 && l.y < float64(w.height) {
			aliveLeaves = append(aliveLeaves, l)
		}
	}
	w.leaves = aliveLeaves

	// Fireflies
	for i := range w.fireflies {
		f := &w.fireflies[i]
		f.phase += f.speed
		f.y = f.baseY + math.Sin(f.phase)*f.amplitude
		f.x += math.Sin(f.phase*0.7) * 0.06
		if f.x < 0 {
			f.x = float64(w.width)
		}
		if f.x > float64(w.width) {
			f.x = 0
		}
	}
}

// --- Renderer (foreground only, no background colors) ---

type Renderer struct {
	screen     tcell.Screen
	w, h       int
	brightness float64 // 0.1 to 2.0, default 1.0
}

func NewRenderer(screen tcell.Screen, w, h int) *Renderer {
	return &Renderer{screen: screen, w: w, h: h, brightness: 1.0}
}

func (r *Renderer) fgStyle(col tcell.Color) tcell.Style {
	cr, cg, cb := col.RGB()
	br := r.brightness
	nr := int32(math.Min(255, float64(cr)*br))
	ng := int32(math.Min(255, float64(cg)*br))
	nb := int32(math.Min(255, float64(cb)*br))
	return tcell.StyleDefault.Foreground(tcell.NewRGBColor(nr, ng, nb))
}

func (r *Renderer) Clear() {
	for y := 0; y < r.h; y++ {
		for x := 0; x < r.w; x++ {
			r.screen.SetContent(x, y, ' ', nil, tcell.StyleDefault)
		}
	}
}

func (r *Renderer) Set(x, y int, ch rune, style tcell.Style) {
	if y >= 0 && y < r.h && x >= 0 && x < r.w {
		r.screen.SetContent(x, y, ch, nil, style)
	}
}

func (r *Renderer) DrawStars(w *World) {
	for _, s := range w.stars {
		brightness := (math.Sin(s.twinkle) + 1.0) / 2.0
		var ch rune
		var col tcell.Color
		if s.bright {
			col = lerpColor(starDim, starBright, 0.5+brightness*0.5)
			if brightness > 0.85 {
				ch = '*'
			} else {
				ch = '+'
			}
		} else {
			// Most stars are steady dots
			col = lerpColor(starDim, starBright, 0.3+brightness*0.3)
			ch = '.'
		}
		r.Set(s.x, s.y, ch, r.fgStyle(col))
	}
}

func lerpColor(a, b tcell.Color, t float64) tcell.Color {
	ar, ag, ab := a.RGB()
	br, bg, bb := b.RGB()
	t = math.Max(0, math.Min(1, t))
	return tcell.NewRGBColor(
		int32(float64(ar)+float64(br-ar)*t),
		int32(float64(ag)+float64(bg-ag)*t),
		int32(float64(ab)+float64(bb-ab)*t),
	)
}

func (r *Renderer) DrawMoon(w *World) {
	// Moon center in cell coordinates
	mcx := w.width / 5
	mcy := 4

	// Radius in braille dot-space (each cell = 2 dots wide, 4 dots tall)
	// Braille dots are roughly square since cell is ~2:1 aspect ratio
	dotRadius := 14.0

	// Center in dot-space
	centerX := float64(mcx)*2.0 + 1.0
	centerY := float64(mcy)*4.0 + 2.0

	// Braille dot bit positions: [row][col]
	dotBits := [4][2]rune{
		{0x01, 0x08},
		{0x02, 0x10},
		{0x04, 0x20},
		{0x40, 0x80},
	}

	cellRadiusX := int(dotRadius/2) + 2
	cellRadiusY := int(dotRadius/4) + 2

	for cy := mcy - cellRadiusY; cy <= mcy+cellRadiusY; cy++ {
		for cx := mcx - cellRadiusX; cx <= mcx+cellRadiusX; cx++ {
			var pattern rune
			for row := 0; row < 4; row++ {
				for col := 0; col < 2; col++ {
					dx := float64(cx*2+col) - centerX
					dy := float64(cy*4+row) - centerY
					if dx*dx+dy*dy <= dotRadius*dotRadius {
						pattern |= dotBits[row][col]
					}
				}
			}
			if pattern != 0 {
				r.Set(cx, cy, 0x2800+pattern, r.fgStyle(moonColor))
			}
		}
	}
}

func (r *Renderer) DrawMountains(w *World) {
	for li, ml := range w.mountains {
		offset := int(float64(w.tick) * ml.speed)
		for x := 0; x < w.width; x++ {
			idx := (x + offset) % len(ml.heights)
			if idx < 0 {
				idx += len(ml.heights)
			}
			peakY := int(float64(w.height) * ml.heights[idx])

			// Previous and next for slope detection
			pi := (x - 1 + offset) % len(ml.heights)
			if pi < 0 {
				pi += len(ml.heights)
			}
			ni := (x + 1 + offset) % len(ml.heights)
			if ni < 0 {
				ni += len(ml.heights)
			}
			prevY := int(float64(w.height) * ml.heights[pi])
			nextY := int(float64(w.height) * ml.heights[ni])

			// Ridgeline character based on slope
			if peakY > 0 && peakY < w.height {
				slope := nextY - prevY
				var ch rune
				if slope < -1 {
					ch = '/'
				} else if slope > 1 {
					ch = '\\'
				} else if peakY <= prevY && peakY <= nextY {
					ch = '^'
				} else {
					ch = '_'
				}
				r.Set(x, peakY, ch, r.fgStyle(ml.color))
			}

			// Sparse fill below the ridgeline — fades out with distance
			bottomY := w.groundLine + 2
			for y := peakY + 1; y < bottomY; y++ {
				distFromTop := y - peakY
				totalH := bottomY - peakY
				if totalH < 1 {
					totalH = 1
				}

				h := texHash(x, y)
				topFrac := float64(distFromTop) / float64(totalH)

				// Density drops off quickly from ridgeline
				// Near the ridge: ~40% fill, fading to ~5% at bottom
				fillChance := 0.0
				switch li {
				case 0: // Far mountains — very sparse
					fillChance = 0.25 * (1.0 - topFrac*0.9)
				case 1: // Mid mountains
					fillChance = 0.30 * (1.0 - topFrac*0.85)
				case 2: // Near foothills
					fillChance = 0.35 * (1.0 - topFrac*0.8)
				}

				// Use hash to decide if we place a char (deterministic)
				if float64(h%100)/100.0 > fillChance {
					continue
				}

				var ch rune
				col := ml.color

				if li == 0 && distFromTop <= 2 {
					// Snow caps on far range
					snowChars := []rune{'*', '.', '\'', '^'}
					ch = snowChars[h%len(snowChars)]
					col = tcell.NewRGBColor(140, 140, 170)
				} else {
					// Pick char based on distance: denser chars near top
					if topFrac < 0.2 {
						chars := []rune{':', '*', '.', ':', '.'}
						ch = chars[h%len(chars)]
					} else if topFrac < 0.5 {
						chars := []rune{'.', ',', '.', ':', '.'}
						ch = chars[h%len(chars)]
					} else {
						chars := []rune{'.', ',', '.', ' ', '.'}
						ch = chars[h%len(chars)]
						if ch == ' ' {
							continue
						}
					}
				}
				r.Set(x, y, ch, r.fgStyle(col))
			}
		}
	}
}

func (r *Renderer) DrawGround(w *World) {
	// Ground line
	for x := 0; x < w.width; x++ {
		h := texHash(x, w.groundLine)
		chars := []rune{'_', '-', '_', '~', '-'}
		ch := chars[h%len(chars)]
		r.Set(x, w.groundLine, ch, r.fgStyle(groundColor))
	}

	// Ground fill below
	for y := w.groundLine + 1; y < w.height; y++ {
		for x := 0; x < w.width; x++ {
			h := texHash(x, y)
			if h%6 < 2 {
				ch := '.'
				if h%9 == 0 {
					ch = ','
				}
				col := groundColor
				if h%4 == 0 {
					col = dirtColor
				}
				r.Set(x, y, ch, r.fgStyle(col))
			}
		}
	}
}

func (r *Renderer) DrawGrass(w *World) {
	for _, g := range w.grass {
		// Very subtle sway based on wind
		sway := int(w.wind * 0.1 * math.Sin(float64(g.x)*0.3+float64(w.tick)*0.005))
		r.Set(g.x+sway, g.y, g.ch, r.fgStyle(g.col))
	}
}

func (r *Renderer) DrawBushes(w *World) {
	bushChars := []rune{'@', '#', '%', '&', '*'}
	for _, b := range w.bushes {
		sway := int(w.wind * 0.05 * math.Sin(float64(b.x)*0.5+float64(w.tick)*0.005))
		for dx := 0; dx < b.width; dx++ {
			x := b.x + dx + sway
			y := b.y
			h := texHash(dx+b.seed, b.y)
			ch := bushChars[h%len(bushChars)]
			col := bushDark
			if h%3 == 0 {
				col = bushLight
			}
			r.Set(x, y, ch, r.fgStyle(col))

			// Top of bush
			if dx > 0 && dx < b.width-1 {
				h2 := texHash(dx+b.seed, b.y-1)
				topCh := bushChars[h2%len(bushChars)]
				r.Set(x, y-1, topCh, r.fgStyle(bushDark))
			}
		}
	}
}

func (r *Renderer) DrawTrees(w *World, layer int) {
	for _, t := range w.trees {
		if t.layer != layer {
			continue
		}
		switch t.style {
		case 0:
			r.drawRoundTree(w, t)
		case 1:
			r.drawPineTree(w, t)
		case 2:
			r.drawOakTree(w, t)
		}
	}
}

func (r *Renderer) drawRoundTree(w *World, t Tree) {
	swayI := int(math.Round(t.sway))

	// Trunk
	for dy := 0; dy < t.height/2+1; dy++ {
		y := t.groundY - dy
		x := t.x
		if dy > t.height/3 {
			x += swayI
		}
		r.Set(x, y, '|', r.fgStyle(trunkColor))
	}

	// Round canopy
	cx := float64(t.x) + t.sway
	cy := float64(t.groundY-t.height) + float64(t.height)/4.0
	rx := float64(t.width) / 2.0
	ry := float64(t.height) / 3.0

	canopyChars := []rune{'@', '#', '%', '&', '*', 'o'}

	for dy := int(-ry - 1); dy <= int(ry+1); dy++ {
		for dx := int(-rx - 1); dx <= int(rx+1); dx++ {
			ex := float64(dx) / rx
			ey := float64(dy) / ry
			dist := ex*ex + ey*ey
			if dist > 1.2 {
				continue
			}

			x := int(cx) + dx
			y := int(cy) + dy
			if y < 0 || y >= r.h || x < 0 || x >= r.w {
				continue
			}

			h := texHash(dx+t.seed, dy+t.seed*7)

			var col tcell.Color
			var ch rune
			if dist > 1.0 {
				// Edge
				ch = '.'
				col = canopyDark
			} else if dist > 0.7 {
				ch = canopyChars[h%len(canopyChars)]
				col = canopyDark
			} else if dist > 0.3 {
				ch = canopyChars[h%len(canopyChars)]
				if dy < 0 {
					col = canopyLight
				} else {
					col = canopyMid
				}
			} else {
				ch = canopyChars[h%len(canopyChars)]
				col = canopyMid
			}

			if h%8 == 0 && dy <= 0 {
				col = canopyAccent
			}

			r.Set(x, y, ch, r.fgStyle(col))
		}
	}
}

func (r *Renderer) drawPineTree(w *World, t Tree) {
	swayI := int(math.Round(t.sway))

	for dy := 0; dy < t.height/3+1; dy++ {
		y := t.groundY - dy
		r.Set(t.x, y, '|', r.fgStyle(trunkColor))
	}

	baseY := t.groundY - t.height/3
	tipY := t.groundY - t.height
	pineH := baseY - tipY
	pineChars := []rune{'#', '%', '&', '*'}

	for dy := 0; dy <= pineH; dy++ {
		y := tipY + dy
		halfW := (dy * t.width) / (pineH * 2)
		if dy%3 == 0 && dy > 0 {
			halfW--
		}

		for dx := -halfW; dx <= halfW; dx++ {
			x := t.x + dx + swayI
			if y < 0 || y >= r.h || x < 0 || x >= r.w {
				continue
			}

			if dx == 0 && dy == 0 {
				r.Set(x, y, '^', r.fgStyle(canopyLight))
				continue
			}

			h := texHash(dx+t.seed, dy+t.seed*3)
			col := canopyDark
			if abs(dx) == halfW {
				col = canopyDark
			} else if dy < pineH/3 {
				col = canopyLight
			} else if dy < pineH*2/3 {
				col = canopyMid
			}
			if h%13 == 0 {
				col = canopyAccent
			}

			var ch rune
			if abs(dx) == halfW {
				ch = '.'
			} else {
				ch = pineChars[h%len(pineChars)]
			}
			r.Set(x, y, ch, r.fgStyle(col))
		}
	}
}

func (r *Renderer) drawOakTree(w *World, t Tree) {
	swayI := int(math.Round(t.sway))

	// Thick trunk
	for dy := 0; dy < t.height*2/3; dy++ {
		y := t.groundY - dy
		r.Set(t.x, y, '|', r.fgStyle(trunkColor))
		if dy < t.height/4 {
			r.Set(t.x-1, y, '|', r.fgStyle(trunkColor))
		}
		if dy == t.height/2 {
			r.Set(t.x-2+swayI, y, '-', r.fgStyle(trunkColor))
			r.Set(t.x+2+swayI, y, '-', r.fgStyle(trunkColor))
		}
	}

	// Irregular canopy blobs
	cx := float64(t.x) + t.sway
	cy := float64(t.groundY-t.height) + float64(t.height)/5.0
	rx := float64(t.width) / 1.8
	ry := float64(t.height) / 3.5

	blobs := [][3]float64{
		{cx - rx*0.5, cy - ry*0.3, rx * 0.7},
		{cx + rx*0.5, cy - ry*0.2, rx * 0.65},
		{cx, cy - ry*0.6, rx * 0.5},
		{cx - rx*0.3, cy + ry*0.2, rx * 0.6},
		{cx + rx*0.4, cy + ry*0.3, rx * 0.55},
	}

	oakChars := []rune{'@', '#', '%', '&', '*', 'o'}

	for dy := int(-ry - 2); dy <= int(ry+2); dy++ {
		for dx := int(-rx - 2); dx <= int(rx+2); dx++ {
			x := int(cx) + dx
			y := int(cy) + dy
			if y < 0 || y >= r.h || x < 0 || x >= r.w {
				continue
			}

			inside := false
			minDist := 999.0
			for _, blob := range blobs {
				ddx := float64(x) - blob[0]
				ddy := float64(y) - blob[1]
				dist := math.Sqrt(ddx*ddx+ddy*ddy*4) / blob[2]
				if dist < 1.0 {
					inside = true
				}
				if dist < minDist {
					minDist = dist
				}
			}

			h := texHash(dx+t.seed, dy+t.seed*5)

			if !inside {
				if minDist < 1.15 {
					r.Set(x, y, '.', r.fgStyle(canopyDark))
				}
				continue
			}

			col := canopyMid
			if minDist < 0.5 {
				col = canopyLight
			} else if minDist > 0.8 {
				col = canopyDark
			}
			if h%9 == 0 {
				col = canopyAccent
			}

			ch := oakChars[h%len(oakChars)]
			r.Set(x, y, ch, r.fgStyle(col))
		}
	}
}

func (r *Renderer) DrawBirds(w *World) {
	for _, b := range w.birds {
		x := int(b.x)
		y := int(b.y)
		wing := math.Sin(b.wingPhase)

		if y < 0 || y >= r.h {
			continue
		}

		col := birdColor
		if b.style == 1 {
			col = birdColor2
		}

		// Body
		if b.vx > 0 {
			r.Set(x, y, '>', r.fgStyle(col))
		} else {
			r.Set(x, y, '<', r.fgStyle(col))
		}

		// Wings
		var wingL, wingR rune
		if wing > 0.3 {
			wingL = '/'
			wingR = '\\'
		} else if wing < -0.3 {
			wingL = '\\'
			wingR = '/'
		} else {
			wingL = '-'
			wingR = '-'
		}

		wingY := y
		if wing > 0.5 {
			wingY = y - 1
		} else if wing < -0.5 {
			wingY = y + 1
		}

		r.Set(x-1, wingY, wingL, r.fgStyle(col))
		r.Set(x+1, wingY, wingR, r.fgStyle(col))
	}
}

func (r *Renderer) DrawAnimals(w *World) {
	for _, a := range w.animals {
		x := int(a.x)
		y := int(a.y)
		switch a.species {
		case 0:
			r.drawDeer(x, y, a)
		case 1:
			r.drawRabbit(x, y, a)
		case 2:
			r.drawFox(x, y, a)
		}
	}
}

type sprite struct {
	dx, dy int
	ch     rune
	col    tcell.Color
}

func (r *Renderer) drawSprites(x, y int, sprites []sprite) {
	for _, s := range sprites {
		r.Set(x+s.dx, y+s.dy, s.ch, r.fgStyle(s.col))
	}
}

func (r *Renderer) drawDeer(x, y int, a Animal) {
	dir := a.direction
	walking := a.state == 0
	eating := a.state == 2
	frame := a.frame / 30 % 2

	var sp []sprite

	if dir > 0 {
		// Antlers
		sp = append(sp,
			sprite{5, -4, '/', deerLight}, sprite{6, -4, '\\', deerLight},
			sprite{7, -4, '/', deerLight}, sprite{8, -4, '\\', deerLight},
		)
		if eating {
			// Head low
			sp = append(sp,
				sprite{1, -2, '(', deerBody}, sprite{2, -2, 'o', deerLight}, sprite{3, -2, ')', deerBody},
			)
			// Body
			sp = append(sp,
				sprite{1, -1, '/', deerBody}, sprite{2, -1, '#', deerBody}, sprite{3, -1, '#', deerBody},
				sprite{4, -1, '#', deerBody}, sprite{5, -1, '#', deerBody}, sprite{6, -1, '#', deerBody},
				sprite{7, -1, '#', deerBody}, sprite{8, -1, '\\', deerBody},
			)
			sp = append(sp, sprite{3, 0, '|', deerBody}, sprite{7, 0, '|', deerBody})
		} else {
			// Head up
			sp = append(sp,
				sprite{6, -3, '(', deerBody}, sprite{7, -3, 'o', deerLight}, sprite{8, -3, ')', deerBody},
			)
			// Neck + body
			sp = append(sp,
				sprite{2, -2, '/', deerBody}, sprite{3, -2, '#', deerBody}, sprite{4, -2, '#', deerBody},
				sprite{5, -2, '#', deerBody}, sprite{6, -2, '#', deerBody}, sprite{7, -2, '#', deerBody},
				sprite{8, -2, '\\', deerBody},
			)
			// Legs
			if walking && frame == 0 {
				sp = append(sp, sprite{3, -1, '/', deerBody}, sprite{7, -1, '\\', deerBody})
			} else if walking && frame == 1 {
				sp = append(sp, sprite{3, -1, '\\', deerBody}, sprite{7, -1, '/', deerBody})
			} else {
				sp = append(sp, sprite{3, -1, '|', deerBody}, sprite{7, -1, '|', deerBody})
			}
		}
	} else {
		// Left-facing
		sp = append(sp,
			sprite{-8, -4, '/', deerLight}, sprite{-7, -4, '\\', deerLight},
			sprite{-6, -4, '/', deerLight}, sprite{-5, -4, '\\', deerLight},
		)
		if eating {
			sp = append(sp,
				sprite{-3, -2, '(', deerBody}, sprite{-2, -2, 'o', deerLight}, sprite{-1, -2, ')', deerBody},
			)
			sp = append(sp,
				sprite{-8, -1, '/', deerBody}, sprite{-7, -1, '#', deerBody}, sprite{-6, -1, '#', deerBody},
				sprite{-5, -1, '#', deerBody}, sprite{-4, -1, '#', deerBody}, sprite{-3, -1, '#', deerBody},
				sprite{-2, -1, '#', deerBody}, sprite{-1, -1, '\\', deerBody},
			)
			sp = append(sp, sprite{-7, 0, '|', deerBody}, sprite{-3, 0, '|', deerBody})
		} else {
			sp = append(sp,
				sprite{-8, -3, '(', deerBody}, sprite{-7, -3, 'o', deerLight}, sprite{-6, -3, ')', deerBody},
			)
			sp = append(sp,
				sprite{-8, -2, '/', deerBody}, sprite{-7, -2, '#', deerBody}, sprite{-6, -2, '#', deerBody},
				sprite{-5, -2, '#', deerBody}, sprite{-4, -2, '#', deerBody}, sprite{-3, -2, '#', deerBody},
				sprite{-2, -2, '\\', deerBody},
			)
			if walking && frame == 0 {
				sp = append(sp, sprite{-7, -1, '\\', deerBody}, sprite{-3, -1, '/', deerBody})
			} else if walking && frame == 1 {
				sp = append(sp, sprite{-7, -1, '/', deerBody}, sprite{-3, -1, '\\', deerBody})
			} else {
				sp = append(sp, sprite{-7, -1, '|', deerBody}, sprite{-3, -1, '|', deerBody})
			}
		}
	}
	r.drawSprites(x, y, sp)
}

func (r *Renderer) drawRabbit(x, y int, a Animal) {
	dir := a.direction
	hopping := a.state == 0 && (a.frame/25%2 == 0)
	hopOff := 0
	if hopping {
		hopOff = -1
	}

	var sp []sprite
	if dir > 0 {
		sp = []sprite{
			{1, -2 + hopOff, '/', rabbitCol}, {2, -2 + hopOff, '\\', rabbitCol},
			{0, -1 + hopOff, '(', rabbitCol}, {1, -1 + hopOff, 'o', rabbitCol}, {2, -1 + hopOff, '.', rabbitCol}, {3, -1 + hopOff, ')', rabbitCol},
			{0, 0 + hopOff, '(', rabbitCol}, {1, 0 + hopOff, '#', rabbitCol}, {2, 0 + hopOff, '#', rabbitCol}, {3, 0 + hopOff, ')', rabbitCol}, {4, 0 + hopOff, 'o', rabbitCol},
		}
	} else {
		sp = []sprite{
			{-2, -2 + hopOff, '/', rabbitCol}, {-1, -2 + hopOff, '\\', rabbitCol},
			{-3, -1 + hopOff, '(', rabbitCol}, {-2, -1 + hopOff, '.', rabbitCol}, {-1, -1 + hopOff, 'o', rabbitCol}, {0, -1 + hopOff, ')', rabbitCol},
			{-4, 0 + hopOff, 'o', rabbitCol}, {-3, 0 + hopOff, '(', rabbitCol}, {-2, 0 + hopOff, '#', rabbitCol}, {-1, 0 + hopOff, '#', rabbitCol}, {0, 0 + hopOff, ')', rabbitCol},
		}
	}
	r.drawSprites(x, y, sp)
}

func (r *Renderer) drawFox(x, y int, a Animal) {
	dir := a.direction
	walking := a.state == 0
	frame := a.frame / 30 % 2

	var sp []sprite
	if dir > 0 {
		sp = append(sp,
			sprite{3, -3, '^', foxBody}, sprite{5, -3, '^', foxBody},
			sprite{2, -2, '(', foxBody}, sprite{3, -2, '*', foxBody}, sprite{4, -2, '.', foxBody}, sprite{5, -2, '*', foxBody}, sprite{6, -2, ')', foxBody},
			sprite{0, -1, '/', foxBody}, sprite{1, -1, '#', foxBody}, sprite{2, -1, '#', foxBody},
			sprite{3, -1, '#', foxBody}, sprite{4, -1, '#', foxBody}, sprite{5, -1, '#', foxBody},
			sprite{6, -1, '\\', foxBody}, sprite{7, -1, '~', foxTail}, sprite{8, -1, '~', foxTail},
		)
		if walking {
			if frame == 0 {
				sp = append(sp, sprite{1, 0, '/', foxBody}, sprite{5, 0, '\\', foxBody})
			} else {
				sp = append(sp, sprite{1, 0, '\\', foxBody}, sprite{5, 0, '/', foxBody})
			}
		} else {
			sp = append(sp, sprite{1, 0, '(', foxBody}, sprite{2, 0, '_', foxBody}, sprite{3, 0, '_', foxBody}, sprite{4, 0, '_', foxBody}, sprite{5, 0, ')', foxBody})
		}
	} else {
		sp = append(sp,
			sprite{-5, -3, '^', foxBody}, sprite{-3, -3, '^', foxBody},
			sprite{-6, -2, '(', foxBody}, sprite{-5, -2, '*', foxBody}, sprite{-4, -2, '.', foxBody}, sprite{-3, -2, '*', foxBody}, sprite{-2, -2, ')', foxBody},
			sprite{-8, -1, '~', foxTail}, sprite{-7, -1, '~', foxTail},
			sprite{-6, -1, '/', foxBody}, sprite{-5, -1, '#', foxBody}, sprite{-4, -1, '#', foxBody},
			sprite{-3, -1, '#', foxBody}, sprite{-2, -1, '#', foxBody}, sprite{-1, -1, '#', foxBody},
			sprite{0, -1, '\\', foxBody},
		)
		if walking {
			if frame == 0 {
				sp = append(sp, sprite{-5, 0, '\\', foxBody}, sprite{-1, 0, '/', foxBody})
			} else {
				sp = append(sp, sprite{-5, 0, '/', foxBody}, sprite{-1, 0, '\\', foxBody})
			}
		} else {
			sp = append(sp, sprite{-5, 0, '(', foxBody}, sprite{-4, 0, '_', foxBody}, sprite{-3, 0, '_', foxBody}, sprite{-2, 0, '_', foxBody}, sprite{-1, 0, ')', foxBody})
		}
	}
	r.drawSprites(x, y, sp)
}

func (r *Renderer) DrawLeaves(w *World) {
	for _, l := range w.leaves {
		x := int(l.x)
		y := int(l.y)
		r.Set(x, y, l.char, r.fgStyle(l.color))
	}
}

func (r *Renderer) DrawFireflies(w *World) {
	for _, f := range w.fireflies {
		x := int(f.x)
		y := int(f.y)
		brightness := (math.Sin(f.phase*2) + 1) / 2
		if brightness < 0.5 {
			continue
		}
		col := lerpColor(tcell.NewRGBColor(60, 80, 20), fireflyColor, brightness)
		ch := '.'
		if brightness > 0.8 {
			ch = '*'
		}
		r.Set(x, y, ch, r.fgStyle(col))
	}
}

func (r *Renderer) DrawOwl(w *World) {
	ox := w.width * 3 / 4
	oy := w.groundLine - 3

	eyeOpen := (w.tick/30)%25 != 0

	sp := []sprite{
		{0, -2, '/', owlBody}, {1, -2, '~', owlBody}, {2, -2, '\\', owlBody},
		{0, -1, '|', owlBody},
	}
	if eyeOpen {
		sp = append(sp, sprite{1, -1, 'O', owlEyes})
	} else {
		sp = append(sp, sprite{1, -1, '-', owlEyes})
	}
	sp = append(sp,
		sprite{2, -1, '|', owlBody},
		sprite{0, 0, '\\', owlBody}, sprite{1, 0, '#', owlBody}, sprite{2, 0, '/', owlBody},
	)
	r.drawSprites(ox, oy, sp)
}

// --- Helpers ---

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// --- Main ---

func run() error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("creating screen: %w", err)
	}
	if err := screen.Init(); err != nil {
		return fmt.Errorf("initializing screen: %w", err)
	}
	defer screen.Fini()

	screen.SetStyle(tcell.StyleDefault)
	screen.Clear()

	w, h := screen.Size()
	world := NewWorld(w, h)
	renderer := NewRenderer(screen, w, h)

	ticker := time.NewTicker(50 * time.Millisecond) // ~20 FPS
	defer ticker.Stop()

	eventCh := make(chan tcell.Event, 10)
	go func() {
		for {
			ev := screen.PollEvent()
			if ev == nil {
				return
			}
			eventCh <- ev
		}
	}()

	for {
		select {
		case ev := <-eventCh:
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC || ev.Rune() == 'q' {
					return nil
				}
				switch ev.Rune() {
				case '+', '=':
					renderer.brightness = math.Min(2.5, renderer.brightness+0.1)
				case '-', '_':
					renderer.brightness = math.Max(0.05, renderer.brightness-0.1)
				case '0':
					renderer.brightness = 1.0
				}
			case *tcell.EventResize:
				screen.Sync()
				w, h = screen.Size()
				oldBr := renderer.brightness
				world = NewWorld(w, h)
				renderer = NewRenderer(screen, w, h)
				renderer.brightness = oldBr
			}
		case <-ticker.C:
			world.Update()

			renderer.Clear()
			if ShowMountains {
				renderer.DrawMountains(world)
			}
			if ShowStars {
				renderer.DrawStars(world)
			}
			if ShowMoon {
				renderer.DrawMoon(world)
			}
			if ShowTrees {
				renderer.DrawTrees(world, 0)
			}
			if ShowGround {
				renderer.DrawGround(world)
			}
			if ShowGrass {
				renderer.DrawGrass(world)
			}
			if ShowBushes {
				renderer.DrawBushes(world)
			}
			if ShowTrees {
				renderer.DrawTrees(world, 1)
			}
			if ShowAnimals {
				renderer.DrawAnimals(world)
			}
			if ShowTrees {
				renderer.DrawTrees(world, 2)
			}
			if ShowOwl {
				renderer.DrawOwl(world)
			}
			if ShowBirds {
				renderer.DrawBirds(world)
			}
			if ShowLeaves {
				renderer.DrawLeaves(world)
			}
			if ShowFireflies {
				renderer.DrawFireflies(world)
			}
			screen.Show()
		}
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
