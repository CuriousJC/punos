// Package play resolves Cannon's game rules in logical screen coordinates.
package play

import "math"

const (
	Width          = 960
	Height         = 540
	GroundY        = 404
	PlayerRadius   = 23
	ShotRadius     = 9
	PivotX         = 85
	PivotY         = GroundY - 20
	BarrelAngle    = -0.63
	CannonScale    = 4
	gravity        = 0.27
	FullCharge     = 72
	PixelsPerMeter = 10
)

type Point struct{ X, Y float64 }
type Body struct {
	Point
	VX, VY float64
}
type Input struct {
	Left, Right, Jump, Drop, Space bool
	ViewWidth                      int
}

type Round struct {
	Player                         Body
	Shot                           Body
	Flying, Landed                 bool
	Charge, FiredCharge, Score     int
	Best, BounceTicks, ImpactTicks int
	Impact                         Point
	spaceHeld, charging, touching  bool
	viewWidth                      int
}

func New() Round {
	return Round{Player: Body{Point: Point{Width * 0.54, GroundY - PlayerRadius}}}
}

func launch(charge int) Body {
	s, c := math.Sincos(BarrelAngle)
	speed := 6.6 + 7.7*float64(charge)/FullCharge
	// The barrel mouth is ten sprite pixels right and three above its pivot.
	return Body{Point{PivotX + CannonScale*(10*c+3*s), PivotY + CannonScale*(10*s-3*c)}, speed * c, speed * s}
}

func (b Body) after(t float64) Body {
	b.X += b.VX * t
	b.Y += (b.VY + gravity*t/2) * t
	b.VY += gravity * t
	return b
}

// Advance to the next tick or the exact first ground contact, whichever occurs first.
func advance(shot Body) (Body, float64, bool) {
	end := float64(GroundY - ShotRadius)
	dy := shot.VY + gravity/2
	if shot.Y+dy >= end {
		// Solve the same constant-acceleration curve used between whole ticks.
		t := 2 * (end - shot.Y) / (shot.VY + math.Sqrt(shot.VY*shot.VY+2*gravity*(end-shot.Y)))
		shot = shot.after(t)
		shot.Y = end
		return shot, t, true
	}
	return shot.after(1), 1, false
}

func MuzzleX() float64 { return launch(0).X }

func (r *Round) CameraX() float64 {
	if r.Flying || r.Landed {
		return max(0, r.Shot.X-float64(max(Width, r.viewWidth))*0.58)
	}
	return 0
}

// Trajectory samples the actual shot simulation and always includes its landing point.
func (r *Round) Trajectory(points []Point) []Point {
	if r.Landed {
		return points[:0]
	}
	shot := launch(r.Charge)
	if r.Flying {
		shot = r.Shot
	}
	points = append(points[:0], shot.Point)
	for tick := 1; ; tick++ {
		next, _, landed := advance(shot)
		shot = next
		if landed || tick%3 == 0 {
			points = append(points, shot.Point)
		}
		if landed {
			return points
		}
	}
}

func (r *Round) Step(in Input) {
	r.viewWidth = max(Width, in.ViewWidth)
	if r.BounceTicks > 0 {
		r.BounceTicks--
	}
	if r.ImpactTicks > 0 {
		r.ImpactTicks--
	}
	if in.Space && !r.spaceHeld && !r.Flying {
		if r.Landed {
			r.Player = New().Player
			r.Landed = false
			r.BounceTicks, r.ImpactTicks = 0, 0
		}
		r.charging = true
	}
	playerStart := r.Player.Point
	if !r.Landed {
		r.movePlayer(in)
	}
	if r.charging {
		if in.Space {
			r.Charge = min(FullCharge, r.Charge+1)
		} else {
			r.Shot = launch(r.Charge)
			r.FiredCharge, r.Charge = r.Charge, 0
			r.Flying, r.charging = true, false
			r.Score, r.touching = 0, false
		}
	}
	r.spaceHeld = in.Space
	if !r.Flying {
		return
	}
	shot, dt, landed := advance(r.Shot)
	// Test relative movement so fast shots and fast-moving players cannot pass
	// through each other, including on the last fraction of a tick above grass.
	offset := Point{r.Shot.X - playerStart.X, r.Shot.Y - playerStart.Y}
	delta := Point{shot.X - r.Shot.X - (r.Player.X-playerStart.X)*dt, shot.Y - r.Shot.Y - (r.Player.Y-playerStart.Y)*dt}
	if math.Hypot(offset.X, offset.Y) > PlayerRadius+ShotRadius+1 {
		r.touching = false
	}
	if hit, ok := contact(offset, delta); ok && !r.touching {
		t := hit * dt
		shot = r.Shot.after(t)
		// The yellow ball acts like a spring. Rolling right adds range and
		// jumping adds lift. Keep the highest possible arc inside the playfield.
		shot.VX = min(13.5, max(8.0, shot.VX+0.8+max(0, r.Player.VX)*0.12))
		lift := 8.8 + max(0, -r.Player.VY)*0.25
		shot.VY = -min(lift, math.Sqrt(2*gravity*max(0, shot.Y-100)))
		shot = shot.after(1 - t)
		r.BounceTicks, r.touching = 32, true
	} else if landed {
		r.Flying, r.Landed = false, true
		r.Impact, r.ImpactTicks = shot.Point, 18
	}
	r.Shot = shot
	r.Score = int((shot.X - MuzzleX()) / PixelsPerMeter)
	if r.Landed {
		r.Best = max(r.Best, r.Score)
	}
}

// contact returns the first intersection of a relative motion segment with the
// circle formed by the two radii, as a fraction of that segment.
func contact(start, delta Point) (float64, bool) {
	const radius = PlayerRadius + ShotRadius
	c := start.X*start.X + start.Y*start.Y - radius*radius
	if c <= 0 {
		return 0, true
	}
	a := delta.X*delta.X + delta.Y*delta.Y
	b := start.X*delta.X + start.Y*delta.Y
	discriminant := b*b - a*c
	if b >= 0 || discriminant < 0 {
		return 0, false
	}
	t := c / (-b + math.Sqrt(discriminant))
	return t, t <= 1
}

func (r *Round) movePlayer(in Input) {
	p := &r.Player
	dir := 0
	if in.Left {
		dir--
	}
	if in.Right {
		dir++
	}
	acceleration := 1.1
	if r.Flying {
		acceleration = 2.9
	} // Let the player run ahead for another bounce.
	p.VX = 0.82*p.VX + float64(dir)*acceleration
	p.X += p.VX
	right := r.CameraX() + float64(r.viewWidth) - PlayerRadius
	if p.X < PlayerRadius || p.X > right {
		p.X = max(PlayerRadius, min(right, p.X))
		p.VX = -0.45 * p.VX
	}
	if in.Jump && p.Y >= GroundY-PlayerRadius-0.001 {
		p.VY = -10
	}
	p.VY += 0.36
	if in.Drop {
		p.VY += 0.65
	}
	p.Y += p.VY
	if p.Y >= GroundY-PlayerRadius {
		p.Y = GroundY - PlayerRadius
		switch {
		case in.Jump:
			p.VY = -10
		case p.VY > 2 && !in.Drop:
			p.VY *= -0.46
		default:
			p.VY = 0
		}
	}
}
