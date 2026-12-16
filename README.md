# Trogon Physics

Add `physics.New()` to a core app for collision queries, character movement and rigid bodies. See the [physics interfaces](https://github.com/TrogonEngine/core/tree/main/contracts/physics).

An entity with a `physics.collider` (box, sphere or capsule) and a `physics.body` is dynamic: it falls, slides, bounces, stacks and sleeps. Static, kinematic and mesh colliders and characters block it. A world's `physics.Space` has its gravity, impulses, contact events and `Refused`, the bodies it could not simulate and why. Nothing resists rolling, so raise `angular_damping` on balls that should come to rest and sleep soon. Joints are not supported yet.

## 2D

Package [flat](flat) is 2D physics on the XY plane for side-view and top-down games: collision, characters and rigid bodies. It is a library, without a plugin or components: the game owns a `flat.Space` and a slice of `flat.Character`, and calls `Step` once a tick.

```go
var space flat.Space
err := space.Add(tile)                           // circles, capsules, boxes, convex polygons
err = space.Move(lift.ID, position, rotation)    // carries and pushes during the next step
hero.Velocity[1] -= gravity * dt                 // gravity stays with the game
err = space.Step(dt, characters)                 // OnFloor, OnWall, OnCeiling, Velocity
hit, ok := space.RayCast(origin, dir, 50, mask)  // also Cast, RayCastAll, CastAll, Overlap
events := space.Events()                         // trigger enter, stay, exit; also Crushed
```

Characters slide, climb slopes and steps, snap to the floor, ride and get pushed by moving colliders, and pass one-way platforms from below or on `DropThrough`. Movement is swept, moving colliders included, so speed does not cause tunnelling. Results depend on IDs, not on the order of calls, and a step allocates nothing once its buffers have grown. See the [example](flat/example_test.go).

```go
err := space.SetGravity(mgl32.Vec2{0, -9.81})     // for bodies only; zero until set
err = space.AddBody(crate)                        // from DefaultBody: 1 m, 100 kg
err = space.ApplyImpulseAt(crate.ID, push, point) // also forces, torques, SetVelocity
err = space.AddJoint(hinge)                       // Pin, Distance (rope, spring), Slider
crate, ok := space.Body(crate.ID)                 // position, velocities, Sleeping
hits := space.Contacts()                          // enter, stay, exit, with the impulse
```

Bodies have mass, friction, restitution and damping, stack, fall asleep and wake. They collide with everything above: moving colliders and one-way platforms, triggers report them, and fast ones do not pass thin walls. Characters stop bodies, push them with at most `Push` newtons, and ride on them. A space without bodies costs and does what it did before. See the [example with bodies](flat/body_example_test.go).

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
