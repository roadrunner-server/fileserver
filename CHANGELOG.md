# Changelog

## [6.2.1](https://github.com/roadrunner-server/fileserver/compare/v6.2.0...v6.2.1) (2026-12-23)


### Miscellaneous Chores

* **release:** prepare v6.2.1 release ([fe60f26](https://github.com/roadrunner-server/fileserver/commit/fe60f263a46b6212b712347f89a163ed6f47d295))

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
