# Trogon Physics

Collision queries, characters and rigid bodies in 3D, plus a separate 2D library. Other modules use it through the [physics contract](https://github.com/TrogonEngine/core/tree/main/contracts/physics) in Core.

[Documentation](https://trogonengine.github.io/docs/physics/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/physics@latest
```

Needs Go 1.27 or later.

## 3D

Add `physics.New()` to a Core app. An entity with a `physics.collider` (box, sphere or capsule) and a `physics.body` is dynamic: it falls, slides, bounces, stacks and sleeps. Static, kinematic and mesh colliders and characters block it. A world's `physics.Space` has its gravity, impulses, contact events and `Refused`, the bodies it could not simulate and why. Nothing resists rolling, so raise `angular_damping` on balls that should come to rest and sleep soon.

### Terrain

Terrain is a set of grounds: grids of heights that gameplay adds and removes around the players, apart from the entities. Grounds that share their edge samples have no seam.

```go
err := space.SetGround(chunk, physics.Ground{ // also replaces it; RemoveGround takes it away
	Origin: mgl32.Vec3{64, 0, 0}, Spacing: 1, Width: 33, Depth: 33,
	Heights: heights, // row by row along X, kept: do not change them afterwards
	Layer:   1,
})
```

Characters, bodies and every query see a change at once, and bodies over it wake. A ground is solid from its surface down without end, so whatever gets below comes up again, and a cave needs a place with no ground over it. Where no other ground joins on, its sides are walls. What a query costs depends on the cells near it, not on the size of the ground. Grounds are in checkpoints and in the state hash, not in world files. See the [example](example_ground_test.go).

## Joints

A `physics.joint` connects its entity to another one, or to the world when `other` is zero. One of the two is a rigid body; the rest, static, kinematic, a character or an empty entity, holds it and may carry it along. An entity has one joint, so a body that needs more has them on the entities at their other ends, or on child entities of its own.

| Kind | Leaves free | Limits | Motor or spring |
|---|---|---|---|
| `fixed` | nothing | | |
| `ball` | turning | `swing` cone, `min`–`max` twist about `axis` | |
| `hinge` | turning about `axis` | `min`–`max` angle | speed or position |
| `slider` | moving along `axis` | `min`–`max` way | speed or position |
| `distance` | all but the distance | `min`–`max`: a rod when equal, else a rope | spring to `length` |

```go
hinge := physics.DefaultJoint()
hinge.Kind, hinge.Anchor, hinge.Axis = physics.JointHinge, mgl32.Vec3{-0.5, 0, 0}, mgl32.Vec3{0, 1, 0}
hinge.Limited, hinge.Min, hinge.Max = true, 0, math.Pi/2
hinge.Motor, hinge.Target, hinge.MaxForce = physics.MotorSpeed, 1.5, 40 // rad/s, N·m
err := hinge.Attach(door, world.IdentityGlobal())                       // at rest as they are now
```

Springs and position motors take a `frequency` and a `damping` ratio, whatever the masses. Over `break_force` or `break_torque` a joint sets `broken` and is in `Space.Breaks` for that tick; clear `broken` to mend it. The two ends pass through each other unless `collide` is set. Joined bodies sleep and wake together. `Space.RefusedJoints` has the joints that could not be solved and why.

Joints are a little soft: a chain stays within 1% of its length with a weight of ten links at its end, and stretches more beyond that. Ball joints have no friction, so give the parts of a ragdoll some `angular_damping`. See the [example](example_joint_test.go).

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

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
