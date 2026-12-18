# Trogon Physics

Simulate rigid bodies and characters, and query collisions in 2D and 3D.

[Go packages](https://trogonengine.github.io/docs/guides/modules/#physics) · [All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/physics/)

## Walk up a slope

Run this [example](example_ground_test.go) from the repository root with Go 1.27 or later.

```sh
go test -v -run '^Example_terrain$' .
```

The character crosses two terrain chunks in 180 ticks. A downward ray finds the ground at a height of 1.75 metres on a 14-degree slope.

[Install](GETTING_STARTED.md#install) · [Terrain](GETTING_STARTED.md#terrain) · [Ragdolls](GETTING_STARTED.md#ragdolls)
