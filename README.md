# Trogon Physics

Collision queries and character motion for Trogon.

Use `physics.New()` to add the plugin to a core app. The public interfaces live in [core/contracts/physics](https://github.com/TrogonEngine/core/tree/main/contracts/physics).

## Development

Use Go 1.27.1. To test the pinned dependencies in a standalone checkout, run

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Extracted from [Trogon](https://github.com/TrogonEngine/trogon/commit/397f5c803608bfee4ca7b4846186c48aba93b707). See the [SDK](https://github.com/TrogonEngine/trogon) for the module map and integration checks. No project-wide licence has been selected.
