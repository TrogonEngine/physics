//god3:sim

package physics

import (
	"slices"
	"uuid"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/trogonengine/core/contracts/physics"
)

// CapsuleCast implements [physics.Space].
func (sp *space) CapsuleCast(a, b mgl32.Vec3, radius float32, dir mgl32.Vec3, maxDist float32, mask uint32) (physics.Hit, bool) {
	d, l := normalize(dir)
	if l == 0 || !(maxDist > 0) || !(radius >= 0) || !finite(radius) || !finite3(a) || !finite3(b) || !finite3(d) {
		return physics.Hit{}, false
	}
	h := sp.sweep(a, b, radius, d, maxDist, mask, uuid.UUID{})
	if !h.hit {
		return physics.Hit{}, false
	}
	return physics.Hit{Entity: h.id, Point: h.point, Normal: h.normal, Distance: h.dist}, true
}

// RayCastAll implements [physics.Space].
func (sp *space) RayCastAll(origin, dir mgl32.Vec3, maxDist float32, f physics.Filter, dst []physics.Hit) []physics.Hit {
	d, l := normalize(dir)
	if l == 0 || !(maxDist > 0) || !finite3(origin) || !finite3(d) {
		return dst
	}
	start := len(dst)
	end := madd(origin, d, maxDist)
	lo, hi := vmin(origin, end), vmax(origin, end)
	sp.candidates(lo, hi, f.Mask, uuid.UUID{})
	for _, i := range sp.cand {
		s := sp.at(i)
		if t, n, ok := s.rayCast(origin, d, maxDist); ok {
			dst = append(dst, physics.Hit{Entity: s.id, Point: madd(origin, d, t), Normal: n, Distance: t})
		}
	}
	if f.Triggers {
		for i := range sp.trig {
			s := &sp.trig[i]
			if s.layer&f.Mask == 0 || !overlaps(lo, hi, s.lo, s.hi) {
				continue
			}
			if t, n, ok := s.rayCast(origin, d, maxDist); ok {
				dst = append(dst, physics.Hit{Entity: s.id, Point: madd(origin, d, t), Normal: n, Distance: t})
			}
		}
	}
	// A mesh is many shapes with one ID: keep each entity's nearest hit.
	hits := dst[start:]
	slices.SortFunc(hits, func(a, b physics.Hit) int {
		if c := compareUUID(a.Entity, b.Entity); c != 0 {
			return c
		}
		return compareDistance(a.Distance, b.Distance)
	})
	hits = slices.CompactFunc(hits, func(a, b physics.Hit) bool { return a.Entity == b.Entity })
	slices.SortFunc(hits, func(a, b physics.Hit) int {
		if c := compareDistance(a.Distance, b.Distance); c != 0 {
			return c
		}
		return compareUUID(a.Entity, b.Entity)
	})
	return dst[:start+len(hits)]
}

func compareDistance(a, b float32) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// OverlapSphere implements [physics.Space].
func (sp *space) OverlapSphere(center mgl32.Vec3, radius float32, f physics.Filter, dst []uuid.UUID) []uuid.UUID {
	return sp.OverlapCapsule(center, center, radius, f, dst)
}

// OverlapCapsule implements [physics.Space].
func (sp *space) OverlapCapsule(a, b mgl32.Vec3, radius float32, f physics.Filter, dst []uuid.UUID) []uuid.UUID {
	if !(radius > 0) || !finite(radius) || !finite3(a) || !finite3(b) {
		return dst
	}
	q := shape{a: a, b: b, radius: radius}
	q.bounds()
	return sp.overlap(&q, f, dst)
}

// OverlapBox implements [physics.Space].
func (sp *space) OverlapBox(center mgl32.Vec3, rot mgl32.Quat, halfExtents mgl32.Vec3, f physics.Filter, dst []uuid.UUID) []uuid.UUID {
	half := vec3{abs(halfExtents[0]), abs(halfExtents[1]), abs(halfExtents[2])}
	if !finite3(center) || !finite3(half) || !finite3(rot.V) || !finite(rot.W) {
		return dst
	}
	q := shape{box: true, center: center, rot: normQuat(rot), half: half}
	q.bounds()
	return sp.overlap(&q, f, dst)
}

// overlap appends the IDs of the shapes the box or rounded segment q
// overlaps, sorted and without repeats.
func (sp *space) overlap(q *shape, f physics.Filter, dst []uuid.UUID) []uuid.UUID {
	start := len(dst)
	sp.candidates(q.lo, q.hi, f.Mask, uuid.UUID{})
	for _, i := range sp.cand {
		if s := sp.at(i); triggerOverlap(q, s) {
			dst = append(dst, s.id)
		}
	}
	if f.Triggers {
		for i := range sp.trig {
			s := &sp.trig[i]
			if s.layer&f.Mask != 0 && overlaps(q.lo, q.hi, s.lo, s.hi) && triggerOverlap(q, s) {
				dst = append(dst, s.id)
			}
		}
	}
	ids := dst[start:]
	slices.SortFunc(ids, compareUUID)
	return dst[:start+len(slices.Compact(ids))]
}

// triangleOverlap reports whether two triangles cross, tangency and
// coplanar pairs excluded: the separating axes are the two face normals
// and the nine pairwise edge cross products.
func triangleOverlap(s, t *shape) bool {
	a, b := [3]vec3{s.a, s.b, s.c}, [3]vec3{t.a, t.b, t.c}
	separated := func(n vec3) bool {
		if dot(n, n) == 0 {
			return false
		}
		a0, a1, a2 := dot(n, a[0]), dot(n, a[1]), dot(n, a[2])
		b0, b1, b2 := dot(n, b[0]), dot(n, b[1]), dot(n, b[2])
		return max(a0, a1, a2) <= min(b0, b1, b2) || max(b0, b1, b2) <= min(a0, a1, a2)
	}
	ea := [3]vec3{sub(a[1], a[0]), sub(a[2], a[1]), sub(a[0], a[2])}
	eb := [3]vec3{sub(b[1], b[0]), sub(b[2], b[1]), sub(b[0], b[2])}
	if separated(cross(ea[0], ea[1])) || separated(cross(eb[0], eb[1])) {
		return false
	}
	for i := range 3 {
		for j := range 3 {
			if separated(cross(ea[i], eb[j])) {
				return false
			}
		}
	}
	return true
}
