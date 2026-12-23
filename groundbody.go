//god3:sim

package physics

// The contacts of rigid bodies with the grounds, for narrow and meet.

// tread adds the manifolds of body i with the grounds near it, one set for
// each ground in stable-ID order.
func (d *dynamics) tread(sp *space, b *body, i int, old []manifold, with partner) {
	base := b.com
	pad := vec3{b.margin + pace, b.margin + pace, b.margin + pace}
	if !sp.around(base, sub(sub(b.sh.lo, base), pad), add(sub(b.sh.hi, base), pad), b.sh.mask, -1) {
		return
	}
	sp.gather()
	s := &sp.soil
	if parts := sp.parts(&b.sh); len(parts) > 0 {
		sp.groundParts(&b.sh, parts, b.margin)
	} else if b.sh.box {
		h := frame(&b.sh)
		h.c = sub(h.c, base)
		sp.boxy(&h, b.margin)
	} else {
		sp.round(sub(b.sh.a, base), sub(b.sh.b, base), b.sh.radius, b.margin)
	}
	if len(s.marks) == 0 {
		return
	}
	with.slot = int32(len(d.slots) - 1)
	for _, at := range s.near {
		with.id = sp.grounds[at].id
		if d.apart(b, with.id) {
			continue
		}
		d.found.count = 0
		for k := range s.marks {
			if m := &s.marks[k]; m.at == at {
				d.found.add(m.normal, add(base, madd(m.point, m.normal, float32(m.dist*0.5))), m.dist)
			}
		}
		d.keep(b, i, old, with)
	}
}

// boxy is round for a box, which lies on faces with its corners, on peaks
// with its faces, and on edges with its edges.
func (sp *space) boxy(h *hull, reach float32) {
	s := &sp.soil
	s.marks = s.marks[:0]
	var corners [8]vec3
	var sunk [8]bool
	for k := range corners {
		corners[k] = h.corner(k)
		var m mark
		if m, sunk[k] = sp.under(corners[k]); sunk[k] && h.faces(k, m.normal) {
			s.marks = append(s.marks, m)
		}
	}
	for i := range s.facets {
		f := &s.facets[i]
		if dot(sub(h.c, f.a), f.n)-h.reach(f.n) > reach {
			continue
		}
		for k, x := range corners {
			if sunk[k] || !h.faces(k, f.n) {
				continue
			}
			if d := dot(sub(x, f.a), f.n); d >= -1e-4 && d <= reach {
				if y := madd(x, f.n, -d); f.holds(y, rim) {
					s.mark(d, f.n, y, f.at)
				}
			}
		}
	}
	for i := range s.peaks {
		k := &s.peaks[i]
		w := sub(k.p, h.c)
		var in vec3
		outside := 0
		for axis := range 3 {
			in[axis] = dot(w, h.ax[axis])
			if abs(in[axis]) > h.h[axis] {
				outside++
			}
		}
		if outside > 1 {
			continue
		}
		best, n, found := float32(0), vec3{}, false
		for axis := range 3 {
			if outside == 1 && abs(in[axis]) <= h.h[axis] {
				continue
			}
			for _, side := range [2]float32{1, -1} {
				d := float32(in[axis]*side) - h.h[axis]
				if d > reach || (found && d <= best) {
					continue
				}
				if u := scale(h.ax[axis], -side); k.allows(u) {
					best, n, found = d, u, true
				}
			}
		}
		if found {
			s.mark(best, n, k.p, k.at)
		}
	}
	// What an edge says of a box deep in the ground is seldom the way out:
	// it only counts if nothing else does.
	deep := -0.5 * min(h.h[0], h.h[1], h.h[2])
	sure := len(s.marks)
	for i := range s.creases {
		c := &s.creases[i]
		edge := sub(c.b, c.a)
		var best mark
		found := false
		for axis := range 3 {
			x := cross(h.ax[axis], edge)
			if dot(x, x) < float32(1e-3*dot(edge, edge)) {
				continue // side by side: the corners and faces say it
			}
			n, _ := normalize(x)
			if !c.allows(n) {
				if n = neg(n); !c.allows(n) {
					continue
				}
			}
			p, q := h.edge(axis, neg(n))
			d := dot(sub(p, c.a), n)
			if d > reach || (found && d <= best.dist) {
				continue
			}
			if _, _, u, v, ok := c.across(p, sub(q, p), edge, 0.03); ok && (d >= 0 || sp.buried(madd(p, sub(q, p), u))) {
				best = mark{contact: contact{dist: d, normal: n, point: madd(c.a, edge, v)}, at: c.at}
				found = true
			}
		}
		if found && (best.dist >= deep || sure == 0) {
			s.marks = append(s.marks, best)
		}
	}
}

// faces reports whether the k-th corner is on the side of the box that most
// faces a surface with normal n.
func (h *hull) faces(k int, n vec3) bool {
	at, most := 0, float32(0)
	for i := range 3 {
		if d := dot(h.ax[i], n); abs(d) > abs(most) {
			at, most = i, d
		}
	}
	return k>>at&1 == 1 == (most < 0)
}

// meetGrounds is the part of meet for the grounds: h is how far the body
// gets without them.
func (sp *space) meetGrounds(b *body, p, q vec3, r float32, dir vec3, h sweepHit) sweepHit {
	if c, _, ok := sp.groundDistance(p, q, r, 1.5*skin, b.sh.mask); !ok || c.dist > 1.5*skin {
		return sp.sweepGrounds(p, q, r, dir, b.sh.mask, h)
	}
	if c, _, ok := sp.groundDistance(b.com, b.com, 0, 0, b.sh.mask); ok && c.dist <= 0 {
		return h // the solver has it
	}
	return sp.sweepGrounds(b.com, b.com, 0, dir, b.sh.mask, h)
}
