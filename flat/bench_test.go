package flat

import "testing"

// tileMap is 10,000 tiles: a 1,000 m level of hills and ceilings, ten
// tiles deep, with the top row rising and falling by 0.25 m steps.
func tileMap(b *testing.B) *Space {
	s := &Space{}
	n := 0
	for x := range 1000 {
		h := float32([8]int{0, 0, 1, 2, 2, 2, 1, 0}[x%8]) * .25
		for y := range 8 {
			n++
			if err := s.Add(rect(n, float32(x), h-float32(y+1), float32(x+1), h-float32(y))); err != nil {
				b.Fatal(err)
			}
		}
		for y := range 2 {
			n++
			if err := s.Add(rect(n, float32(x), float32(y+6), float32(x+1), float32(y+7))); err != nil {
				b.Fatal(err)
			}
		}
	}
	if s.Len() != 10000 {
		b.Fatalf("%d tiles", s.Len())
	}
	return s
}

// BenchmarkCharacter is one step of a character that runs and jumps over a
// map of 10,000 tiles.
func BenchmarkCharacter(b *testing.B) {
	for name, at := range map[string]func(v2) Character{"box": hero, "capsule": tall} {
		b.Run(name, func(b *testing.B) {
			s := tileMap(b)
			cs := []Character{at(v2{500, .6})}
			c, dir := &cs[0], float32(5)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if c.Position[0] < 10 || c.Position[0] > 990 {
					dir = -dir
				}
				c.Velocity[0] = dir
				if c.OnFloor && i%100 == 0 {
					c.Velocity[1] = 7
				}
				fall(c)
				if err := s.Step(dt, cs); err != nil {
					b.Fatal(err)
				}
			}
			if c.Position[1] < -.01 || c.Position[1] > 6 {
				b.Fatalf("left the map: %v", c.Position)
			}
		})
	}
}

func BenchmarkRayCast(b *testing.B) {
	s := tileMap(b)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s.RayCast(v2{float32(i%900) + 50, 5}, v2{1, -.2}, 50, 1)
	}
}

// BenchmarkMoveTile takes one tile out of the map and puts it back.
func BenchmarkMoveTile(b *testing.B) {
	s := tileMap(b)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		c, _ := s.Collider(id(i%10000 + 1))
		s.Remove(c.ID)
		if err := s.Add(c); err != nil {
			b.Fatal(err)
		}
	}
}
