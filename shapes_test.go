package physics

import (
	"math/rand/v2"
	"slices"
	"testing"
	"uuid"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/trogonengine/core/contracts/physics"
)

func randomShapes(r *rand.Rand, n int) []shape {
	f := func(lo, hi float32) float32 { return lo + (hi-lo)*r.Float32() }
	out := make([]shape, n)
	for i := range out {
		s := &out[i]
		s.id = uuid.UUID{byte(i >> 8), byte(i)}
		s.layer = 1
		c := vec3{f(-10, 10), f(-2, 4), f(-10, 10)}
		switch i % 4 {
		case 0:
			s.a, s.b, s.radius = c, add(c, vec3{f(-1, 1), f(-1, 1), f(-1, 1)}), f(0.1, 0.8)
		case 1:
			s.tri = true
			s.a, s.b, s.c = c, add(c, vec3{f(-2, 2), f(-2, 2), f(-2, 2)}), add(c, vec3{f(-2, 2), f(-2, 2), f(-2, 2)})
		default:
			s.box, s.center, s.half = true, c, vec3{f(0.1, 2), f(0.1, 2), f(0.1, 2)}
			s.rot = mgl32.QuatRotate(f(0, 6.28), mgl32.Vec3{f(-1, 1), f(0.1, 1), f(-1, 1)}.Normalize())
		}
		s.bounds()
	}
	return out
}

// The BVH returns exactly the shapes whose bounds overlap a box.
func TestBVHMatchesBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	shapes := randomShapes(r, 300)
	var tree bvh
	tree.build(shapes)
	for range 200 {
		c := vec3{r.Float32()*24 - 12, r.Float32()*6 - 2, r.Float32()*24 - 12}
		e := vec3{r.Float32() * 3, r.Float32() * 3, r.Float32() * 3}
		lo, hi := sub(c, e), add(c, e)
		got := tree.overlap(shapes, lo, hi, nil)
		slices.Sort(got)
		var want []int32
		for i := range shapes {
			if overlaps(lo, hi, shapes[i].lo, shapes[i].hi) {
				want = append(want, int32(i))
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("box %v-%v: BVH found %v, brute force %v", lo, hi, got, want)
		}
	}
}

// A sweep never ends inside a shape it moved into.
func TestSweepNeverEndsInside(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	sp := &space{statics: randomShapes(r, 120)}
	sp.tree.build(sp.statics)
	checked := 0
	for range 1000 {
		p := vec3{r.Float32()*24 - 12, r.Float32()*6 - 2, r.Float32()*24 - 12}
		q := add(p, vec3{0, r.Float32() * 1.2, 0})
		rad := 0.1 + r.Float32()*0.4
		start := false
		for i := range sp.statics {
			if sp.statics[i].distance(p, q, rad).dist < 0 {
				start = true
			}
		}
		if start {
			continue // starting inside is the depenetration pass's job
		}
		dir, _ := normalize(vec3{r.Float32()*2 - 1, r.Float32()*2 - 1, r.Float32()*2 - 1})
		h := sp.sweep(p, q, rad, dir, 8, 1, uuid.UUID{})
		ep, eq := madd(p, dir, h.dist), madd(q, dir, h.dist)
		for i := range sp.statics {
			if d := sp.statics[i].distance(ep, eq, rad).dist; d < -1e-4 {
				t.Fatalf("sweep from %v along %v ended %v inside shape %d (%+v)", p, dir, -d, i, sp.statics[i])
			}
		}
		checked++
	}
	if checked < 300 {
		t.Fatalf("only %d sweeps started outside every shape", checked)
	}
}

func TestRayBoxAndCapsule(t *testing.T) {
	rot := mgl32.QuatRotate(0.7, mgl32.Vec3{0, 1, 0})
	tt, n, ok := rayBox(vec3{0, 5, 0}, vec3{0, -1, 0}, 10, vec3{}, rot, vec3{1, 1, 1})
	if !ok || !near(tt, 4) || !near(n[1], 1) {
		t.Errorf("ray onto a rotated box top: %v %v %v", tt, n, ok)
	}
	tt, n, ok = rayCapsule(vec3{-5, 1, 0}, vec3{1, 0, 0}, 10, vec3{0, 0, 0}, vec3{0, 2, 0}, 0.5)
	if !ok || !near(tt, 4.5) || !near(n[0], -1) {
		t.Errorf("ray into a capsule's side: %v %v %v", tt, n, ok)
	}
	tt, n, ok = rayCapsule(vec3{0, 5, 0}, vec3{0, -1, 0}, 10, vec3{0, 0, 0}, vec3{0, 2, 0}, 0.5)
	if !ok || !near(tt, 2.5) || !near(n[1], 1) {
		t.Errorf("ray onto a capsule's top: %v %v %v", tt, n, ok)
	}
	if _, _, ok = rayCapsule(vec3{-5, 1, 2}, vec3{1, 0, 0}, 10, vec3{0, 0, 0}, vec3{0, 2, 0}, 0.5); ok {
		t.Error("a ray past the capsule hit it")
	}
}

func near(a, b float32) bool { return abs(a-b) < 1e-4 }

// segmentTriangle agrees with a brute-force search: the distance between
// the segment and the triangle, sampled densely, is never below what it
// returns, and comes within the sampling step of it; an overlap is
// reported exactly when the segment pierces the triangle.
func TestSegmentTriangle(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	f := func() float32 { return r.Float32()*4 - 2 }
	pierced := 0
	for range 2000 {
		a, b, c := vec3{f(), f(), f()}, vec3{f(), f(), f()}, vec3{f(), f(), f()}
		if _, l := normalize(cross(sub(b, a), sub(c, a))); l < 0.05 {
			continue
		}
		p, q := vec3{f(), f(), f()}, vec3{f(), f(), f()}
		got := segmentTriangle(p, q, 0, a, b, c)
		brute := float32(1e9)
		const steps = 400
		for i := range steps + 1 {
			x := madd(p, sub(q, p), float32(i)/steps)
			w := sub(x, closestOnTriangle(x, a, b, c))
			brute = min(brute, sqrt(dot(w, w)))
		}
		step := length(sub(q, p)) / steps
		if got.dist < 0 {
			pierced++
			if brute > step {
				t.Fatalf("segment %v-%v reported piercing triangle %v %v %v, but stays %v from it", p, q, a, b, c, brute)
			}
			continue
		}
		if got.dist > brute+1e-4 || got.dist < brute-step-1e-4 {
			t.Fatalf("segment %v-%v, triangle %v %v %v: distance %v, brute force %v", p, q, a, b, c, got.dist, brute)
		}
		// The contact point is on the triangle, and the normal points from
		// it towards the segment.
		if w := sub(got.point, closestOnTriangle(got.point, a, b, c)); dot(w, w) > 1e-8 {
			t.Fatalf("contact point %v is off the triangle", got.point)
		}
	}
	if pierced < 50 {
		t.Fatalf("only %d of the segments pierced their triangle", pierced)
	}
}

func TestRayTriangle(t *testing.T) {
	a, b, c := vec3{0, 0, 0}, vec3{2, 0, 0}, vec3{0, 0, 2}
	tt, n, ok := rayTriangle(vec3{0.5, 3, 0.5}, vec3{0, -1, 0}, 10, a, b, c)
	if !ok || !near(tt, 3) || n != (vec3{0, 1, 0}) {
		t.Errorf("ray down onto the triangle: %v %v %v", tt, n, ok)
	}
	tt, n, ok = rayTriangle(vec3{0.5, -3, 0.5}, vec3{0, 1, 0}, 10, a, b, c)
	if !ok || !near(tt, 3) || n != (vec3{0, -1, 0}) {
		t.Errorf("ray up onto its back: %v %v %v", tt, n, ok)
	}
	if _, _, ok = rayTriangle(vec3{1.5, 3, 1.5}, vec3{0, -1, 0}, 10, a, b, c); ok {
		t.Error("a ray past the hypotenuse hit")
	}
	if _, _, ok = rayTriangle(vec3{0.5, 3, 0.5}, vec3{0, -1, 0}, 2, a, b, c); ok {
		t.Error("a ray too short hit")
	}
}

func TestTriggerNarrowPhase(t *testing.T) {
	a := shape{box: true, rot: mgl32.QuatRotate(.7853982, vec3{0, 1, 0}), half: vec3{2, .2, .1}}
	b := a
	b.center = vec3{.3, 0, .3}
	a.bounds()
	b.bounds()
	if !overlaps(a.lo, a.hi, b.lo, b.hi) || triggerOverlap(&a, &b) {
		t.Fatal("parallel separated boxes")
	}
	b.center = vec3{.02, 0, .02}
	if !triggerOverlap(&a, &b) {
		t.Fatal("overlapping rotated boxes")
	}
	sphere := shape{radius: .3}
	if !triggerOverlap(&sphere, &a) || !triggerOverlap(&a, &sphere) {
		t.Fatal("box and sphere")
	}
	sphere.a = vec3{0, 1, 0}
	sphere.b = sphere.a
	if triggerOverlap(&sphere, &a) || triggerOverlap(&a, &sphere) {
		t.Fatal("separated sphere")
	}
}

func TestPlaceSphere(t *testing.T) {
	sp := space{}
	box := func(id byte, center, half vec3) shape {
		s := shape{box: true, id: uuid.UUID{id}, layer: 1, center: center, half: half, rot: mgl32.QuatIdent()}
		s.bounds()
		return s
	}
	sp.statics = []shape{box(1, vec3{0, -.5, 0}, vec3{5, .5, 5}), box(2, vec3{0, 1, 0}, vec3{.05, 1, 2})}
	sp.tree.build(sp.statics)
	hand := vec3{-1, 1, 0}
	if hit, ok := sp.PlaceSphere(hand, vec3{-2, 0, 0}, .21, 1); !ok || !near(hit.Point[1], 0) || hit.Entity != (uuid.UUID{1}) {
		t.Fatal(hit, ok)
	}
	for _, spot := range []vec3{{1, 0, 0}, {-.2, 0, 0}, {-6, 0, 0}, {-2, 1, 0}} {
		if hit, ok := sp.PlaceSphere(hand, spot, .21, 1); ok {
			t.Fatalf("invalid placement %v -> %v", spot, hit)
		}
	}
	if _, ok := sp.PlaceSphere(vec3{0, 1, 0}, vec3{-2, 0, 0}, .21, 1); ok {
		t.Fatal("escaped initial overlap")
	}
}

func querySpace() *space {
	sp := &space{}
	box := func(id byte, center, half vec3) shape {
		s := shape{box: true, id: uuid.UUID{id}, layer: 1, center: center, half: half, rot: mgl32.QuatIdent()}
		s.bounds()
		return s
	}
	tri := func(id byte, a, b, c vec3) shape {
		s := shape{tri: true, id: uuid.UUID{id}, layer: 2, a: a, b: b, c: c}
		s.bounds()
		return s
	}
	// A floor, a wall at x=4, and a two-triangle mesh wall at x=2.
	sp.statics = []shape{
		box(1, vec3{0, -.5, 0}, vec3{10, .5, 10}),
		box(3, vec3{4, 1, 0}, vec3{.1, 1, 2}),
		tri(5, vec3{2, 0, -2}, vec3{2, 0, 2}, vec3{2, 2, 2}),
		tri(5, vec3{2, 0, -2}, vec3{2, 2, 2}, vec3{2, 2, -2}),
	}
	sp.tree.build(sp.statics)
	capsule := shape{id: uuid.UUID{2}, layer: 1, a: vec3{6, .5, 0}, b: vec3{6, 1.5, 0}, radius: .3}
	capsule.bounds()
	sp.dyn = []shape{capsule}
	zone := box(4, vec3{8, 1, 0}, vec3{.5, 1, 2})
	zone.trigger, zone.mask = true, 1
	sp.trig = []shape{zone}
	return sp
}

func ids(b ...byte) []uuid.UUID {
	out := make([]uuid.UUID, len(b))
	for i := range b {
		out[i] = uuid.UUID{b[i]}
	}
	return out
}

func TestRayCastAll(t *testing.T) {
	sp := querySpace()
	origin, dir := vec3{0, 1, 0}, vec3{2, 0, 0}
	entities := func(f physics.Filter) (out []uuid.UUID) {
		hits := sp.RayCastAll(origin, dir, 20, f, nil)
		for i, h := range hits {
			if i > 0 && h.Distance < hits[i-1].Distance {
				t.Fatalf("unsorted hits %v", hits)
			}
			out = append(out, h.Entity)
		}
		return out
	}
	if got := entities(physics.Filter{Mask: physics.AllLayers}); !slices.Equal(got, ids(5, 3, 2)) {
		t.Fatal("blocking hits", got)
	}
	if got := entities(physics.Filter{Mask: physics.AllLayers, Triggers: true}); !slices.Equal(got, ids(5, 3, 2, 4)) {
		t.Fatal("hits with triggers", got)
	}
	if got := entities(physics.Filter{Mask: 1}); !slices.Equal(got, ids(3, 2)) {
		t.Fatal("masked hits", got)
	}
	hits := sp.RayCastAll(origin, dir, 20, physics.Filter{Mask: 2}, nil)
	if len(hits) != 1 || !near(hits[0].Distance, 2) || !near(hits[0].Normal[0], -1) || !near(hits[0].Point[0], 2) {
		t.Fatal("mesh hit", hits)
	}
	first, _ := sp.RayCast(origin, dir, 20, physics.AllLayers)
	if all := sp.RayCastAll(origin, dir, 20, physics.Filter{Mask: physics.AllLayers}, nil); all[0] != first {
		t.Fatal("first of all hits differs from RayCast", all[0], first)
	}
	kept := sp.RayCastAll(origin, dir, 20, physics.Filter{Mask: 1}, []physics.Hit{{Distance: 99}})
	if len(kept) != 3 || kept[0].Distance != 99 {
		t.Fatal("dst prefix", kept)
	}
	if got := sp.RayCastAll(origin, vec3{}, 20, physics.Filter{Mask: 1}, nil); got != nil {
		t.Fatal("zero direction", got)
	}
	buf := make([]physics.Hit, 0, 16)
	if n := testing.AllocsPerRun(20, func() {
		buf = sp.RayCastAll(origin, dir, 20, physics.Filter{Mask: physics.AllLayers, Triggers: true}, buf[:0])
	}); n != 0 {
		t.Fatal("allocations", n)
	}
}

func TestOverlapQueries(t *testing.T) {
	sp := querySpace()
	all := physics.Filter{Mask: physics.AllLayers}
	if got := sp.OverlapSphere(vec3{2.2, 1, 0}, .5, all, nil); !slices.Equal(got, ids(5)) {
		t.Fatal("sphere across both mesh triangles", got)
	}
	if got := sp.OverlapSphere(vec3{2.2, 1, 0}, .5, physics.Filter{Mask: 1}, nil); len(got) != 0 {
		t.Fatal("masked mesh", got)
	}
	if got := sp.OverlapSphere(vec3{3, 1, 0}, .5, all, nil); len(got) != 0 {
		t.Fatal("free space", got)
	}
	if got := sp.OverlapSphere(vec3{0, .5, 0}, .5, all, nil); len(got) != 0 {
		t.Fatal("tangent to the floor", got)
	}
	if got := sp.OverlapCapsule(vec3{3, 1, 0}, vec3{7.5, 1, 0}, .2, all, nil); !slices.Equal(got, ids(2, 3)) {
		t.Fatal("capsule", got)
	}
	withTriggers := physics.Filter{Mask: physics.AllLayers, Triggers: true}
	if got := sp.OverlapCapsule(vec3{3, 1, 0}, vec3{7.7, 1, 0}, .2, withTriggers, nil); !slices.Equal(got, ids(2, 3, 4)) {
		t.Fatal("capsule with triggers", got)
	}
	long := vec3{1.2, .5, .1}
	if got := sp.OverlapBox(vec3{5, .2, 0}, mgl32.QuatIdent(), long, all, nil); !slices.Equal(got, ids(1, 2, 3)) {
		t.Fatal("box from the wall to the capsule", got)
	}
	turned := mgl32.QuatRotate(1.5707964, vec3{0, 1, 0})
	if got := sp.OverlapBox(vec3{5, .2, 0}, turned, long, all, nil); !slices.Equal(got, ids(1)) {
		t.Fatal("the same box turned between them", got)
	}
	if got := sp.OverlapBox(vec3{2, 1, 0}, mgl32.Quat{}, vec3{-.2, .2, .2}, all, ids(9)); !slices.Equal(got, ids(9, 5)) {
		t.Fatal("box on the mesh after a dst prefix", got)
	}
	if got := sp.OverlapSphere(vec3{0, 0, 0}, 0, all, nil); got != nil {
		t.Fatal("empty sphere", got)
	}
	buf := make([]uuid.UUID, 0, 16)
	if n := testing.AllocsPerRun(20, func() {
		buf = sp.OverlapCapsule(vec3{3, 1, 0}, vec3{7.7, 1, 0}, .2, withTriggers, buf[:0])
		buf = sp.OverlapBox(vec3{5, .2, 0}, turned, long, all, buf[:0])
	}); n != 0 {
		t.Fatal("allocations", n)
	}
}

func TestCapsuleCast(t *testing.T) {
	sp := querySpace()
	hit, ok := sp.CapsuleCast(vec3{0, .5, 0}, vec3{0, 1.5, 0}, .25, vec3{1, 0, 0}, 20, 1)
	if !ok || hit.Entity != (uuid.UUID{3}) || abs(hit.Distance-3.65) > .02 || !near(hit.Normal[0], -1) {
		t.Fatal("wall behind the masked mesh", hit, ok)
	}
	if hit, ok := sp.CapsuleCast(vec3{0, .5, 0}, vec3{0, 1.5, 0}, .25, vec3{1, 0, 0}, 20, physics.AllLayers); !ok || hit.Entity != (uuid.UUID{5}) {
		t.Fatal("mesh", hit, ok)
	}
	if _, ok := sp.CapsuleCast(vec3{0, .5, 0}, vec3{0, 1.5, 0}, .25, vec3{-1, 0, 0}, 5, physics.AllLayers); ok {
		t.Fatal("hit in free space")
	}
	sphere, _ := sp.SphereCast(vec3{0, 1, 0}, .25, vec3{1, 0, 0}, 20, 1)
	same, _ := sp.CapsuleCast(vec3{0, 1, 0}, vec3{0, 1, 0}, .25, vec3{1, 0, 0}, 20, 1)
	if sphere != same {
		t.Fatal("a point capsule differs from SphereCast", sphere, same)
	}
}

func TestTriangleOverlap(t *testing.T) {
	flat := shape{tri: true, a: vec3{-1, 0, -1}, b: vec3{1, 0, -1}, c: vec3{0, 0, 1}}
	through := shape{tri: true, a: vec3{0, -1, 0}, b: vec3{0, 1, 0}, c: vec3{0, 1, .5}}
	above := shape{tri: true, a: vec3{0, .1, 0}, b: vec3{0, 1, 0}, c: vec3{0, 1, .5}}
	touching := shape{tri: true, a: vec3{0, 0, 0}, b: vec3{0, 1, 0}, c: vec3{0, 1, .5}}
	beside := shape{tri: true, a: vec3{3, -1, 0}, b: vec3{3, 1, 0}, c: vec3{3, 1, .5}}
	for _, c := range []struct {
		name string
		s    *shape
		want bool
	}{{"through", &through, true}, {"above", &above, false}, {"touching", &touching, false}, {"beside", &beside, false}, {"coplanar", &flat, false}} {
		if triggerOverlap(&flat, c.s) != c.want || triggerOverlap(c.s, &flat) != c.want {
			t.Fatal(c.name)
		}
	}
	ball := shape{a: vec3{0, .2, 0}, b: vec3{0, .2, 0}, radius: .3}
	box := shape{box: true, center: vec3{0, .4, 0}, half: vec3{.5, .5, .5}, rot: mgl32.QuatIdent()}
	if !triggerOverlap(&flat, &ball) || !triggerOverlap(&flat, &box) {
		t.Fatal("mesh trigger against a sphere and a box")
	}
	ball.a[1], ball.b[1], box.center[1] = .4, .4, .6
	if triggerOverlap(&flat, &ball) || triggerOverlap(&flat, &box) {
		t.Fatal("separated from the mesh trigger")
	}
}

func TestMeshTriggerEvents(t *testing.T) {
	var sp space
	tri := func(a, b, c vec3) shape {
		s := shape{tri: true, trigger: true, id: uuid.UUID{9}, layer: 1, mask: 1, a: a, b: b, c: c}
		s.bounds()
		return s
	}
	zone := shape{box: true, trigger: true, id: uuid.UUID{8}, layer: 1, mask: 1, center: vec3{0, 1, 0}, half: vec3{3, 1, 3}, rot: mgl32.QuatIdent()}
	zone.bounds()
	// A box trigger, then a sheet of two triangles in the plane y = 1.
	sp.trig = []shape{zone, tri(vec3{-2, 1, -2}, vec3{2, 1, -2}, vec3{2, 1, 2}), tri(vec3{-2, 1, -2}, vec3{2, 1, 2}, vec3{-2, 1, 2})}
	body := func(id byte, x, y float32) shape {
		s := shape{id: uuid.UUID{id}, layer: 1, a: vec3{x, y, x}, b: vec3{x, y + 1, x}, radius: .3}
		s.bounds()
		return s
	}
	step := func(dyn ...shape) []physics.TriggerEvent {
		sp.dyn = dyn
		sp.triggers()
		return sp.events
	}
	event := func(trigger, other byte, phase physics.TriggerPhase) physics.TriggerEvent {
		return physics.TriggerEvent{Trigger: uuid.UUID{trigger}, Other: uuid.UUID{other}, Phase: phase}
	}
	// Body 1 stands on the diagonal shared by both triangles; body 2 on one.
	got := step(body(1, 0, .5), body(2, 1, .5))
	want := []physics.TriggerEvent{
		event(8, 1, physics.TriggerEnter), event(8, 2, physics.TriggerEnter),
		event(9, 1, physics.TriggerEnter), event(9, 2, physics.TriggerEnter),
	}
	if !slices.Equal(got, want) {
		t.Fatal("enter", got)
	}
	// Body 2 rises off the sheet but stays in the box.
	got = step(body(1, 0, .5), body(2, 1, 1.4))
	want = []physics.TriggerEvent{
		event(8, 1, physics.TriggerStay), event(8, 2, physics.TriggerStay),
		event(9, 1, physics.TriggerStay), event(9, 2, physics.TriggerExit),
	}
	if !slices.Equal(got, want) {
		t.Fatal("stay and exit", got)
	}
	if got = step(); len(got) != 3 || got[2] != event(9, 1, physics.TriggerExit) {
		t.Fatal("exit", got)
	}
}
