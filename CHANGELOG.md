# Changelog

## [6.2.2](https://github.com/roadrunner-server/fileserver/compare/v6.2.1...v6.2.2) (2026-12-29)


### Miscellaneous Chores

* **release:** prepare v6.2.2 release ([889a1f2](https://github.com/roadrunner-server/fileserver/commit/889a1f2626d81e006351da2cdb9fcf99a880f56e))

## 6.2.1 (2026-12-23)

### 🎯 Core

- 📦 **Dependencies**: Update `github.com/gofiber/fiber/v3` to `v3.8.0`, `github.com/valyala/fasthttp` to `v1.84.0`, `github.com/klauspost/compress` to `v1.21.0`, `github.com/go-viper/mapstructure/v2` to `v2.6.0`, `github.com/spf13/cast` to `v1.11.0`, `golang.org/x/net` to `v0.65.0`, `golang.org/x/crypto` to `v0.62.0`, and the Go toolchain to `go1.27.5`. Update the static `Cache-Control` test expectation for Fiber `v3.8.0`.

## 6.2.0 (2026-12-06)

### 🎯 Core

- ✨ **Multi-address binding**: Accept either a single listen address string or a list of addresses in `fileserver.address`, serve all listeners concurrently, and close sibling listeners on startup or accept errors. See [PR #111](https://github.com/roadrunner-server/fileserver/pull/111) and [roadrunner#2448](https://github.com/roadrunner-server/roadrunner/issues/2448).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/tcplisten` to `v1.7.0`.

## [6.1.0](https://github.com/roadrunner-server/fileserver/compare/v6.0.0...v6.1.0) (2026-10-27)

### Changed

* Use Fiber v3.6.1 for file serving. Match URL prefixes at path-segment boundaries. ([#107](https://github.com/roadrunner-server/fileserver/pull/107))
* Update the Go toolchain to 1.27.2.
* Update RoadRunner config to v6.0.0, errors to v1.6.0, and tcplisten to v1.6.1.
* Update indirect Go dependencies, including fasthttp to v1.77.0 and klauspost/compress to v1.20.3.

### CI

* Add Release Please automation. ([#101](https://github.com/roadrunner-server/fileserver/pull/101))
* Update the GitHub App token action to v3.3.0. ([#104](https://github.com/roadrunner-server/fileserver/pull/104))
* Use the CodeQL v4 actions.
