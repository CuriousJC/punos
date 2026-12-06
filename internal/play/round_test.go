package play

import "testing"

func TestPreviewMatchesReleasedShot(t *testing.T) {
	lastX := 0.0
	for hold := 1; hold <= FullCharge+1; hold++ {
		r := New()
		r.Player.X = PlayerRadius // Keep the player clear of the whole arc.
		for range hold {
			r.Step(Input{Space: true})
		}
		path := r.Trajectory(nil)
		want := path[len(path)-1]
		if want.X < lastX || want.X > Width-ShotRadius || (hold <= FullCharge && want.X == lastX) {
			t.Fatalf("hold %d: unexpected range %v after %v", hold, want.X, lastX)
		}
		r.Step(Input{})
		if !r.Flying {
			t.Fatalf("hold %d: release did not fire", hold)
		}
		for tick := 0; tick < 160 && r.Flying; tick++ {
			r.Step(Input{})
		}
		if r.Impact != want || r.Score != int((want.X-MuzzleX())/PixelsPerMeter) || r.Best != r.Score {
			t.Fatalf("hold %d: impact %v, preview %v, score %d", hold, r.Impact, want, r.Score)
		}
		lastX = want.X
	}
}

func TestBounceExtendsDistanceAndAllowsRetry(t *testing.T) {
	r := New()
	for range 34 {
		r.Step(Input{Space: true})
	}
	path := r.Trajectory(nil)
	originalLanding := path[len(path)-1]
	r.Step(Input{})
	bounced := false
	for tick := 0; tick < 200 && r.Flying; tick++ {
		r.Step(Input{})
		bounced = bounced || r.BounceTicks > 0
	}
	if !bounced || !r.Landed || r.Impact.X <= originalLanding.X || r.CameraX() <= 0 {
		t.Fatalf("expected a longer, scrolling shot: bounced=%v, landed=%v, impact=%v, initial landing=%v", bounced, r.Landed, r.Impact, originalLanding)
	}
	best := r.Best
	r.Step(Input{Space: true})
	if r.CameraX() != 0 || r.Player.Point != New().Player.Point {
		t.Fatal("retry did not return to the cannon")
	}
	r.Step(Input{})
	if r.FiredCharge != 1 || !r.Flying || r.Score != 0 || r.Best != best {
		t.Fatal("expected a fresh shot with the best distance preserved")
	}
}

func TestJumpAndBounce(t *testing.T) {
	r := New()
	start := r.Player.Point
	r.Step(Input{Left: true, Jump: true})
	if r.Player.Y >= start.Y || r.Player.X >= start.X {
		t.Fatal("expected movement and takeoff")
	}
	for range 90 {
		r.Step(Input{})
		if r.Player.Y == start.Y && r.Player.VY < 0 {
			return
		}
	}
	t.Fatal("player did not rebound on landing")
}
