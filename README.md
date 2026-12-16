# Trogon Physics

Add `physics.New()` to a core app for collision queries, character movement and rigid bodies. See the [physics interfaces](https://github.com/TrogonEngine/core/tree/main/contracts/physics).

An entity with a `physics.collider` (box, sphere or capsule) and a `physics.body` is dynamic: it falls, slides, bounces, stacks and sleeps. Static, kinematic and mesh colliders and characters block it. A world's `physics.Space` has its gravity, impulses, contact events and `Refused`, the bodies it could not simulate and why. Nothing resists rolling, so raise `angular_damping` on balls that should come to rest and sleep soon. Joints are not supported yet.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
