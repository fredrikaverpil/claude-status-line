# Changelog

## [0.27.1](https://github.com/fredrikaverpil/claudeline/compare/v0.27.0...v0.27.1) (2026-12-12)


### Bug Fixes

* **rumdl:** disable MD076 list item spacing ([#151](https://github.com/fredrikaverpil/claudeline/issues/151)) ([4bab1a6](https://github.com/fredrikaverpil/claudeline/commit/4bab1a6959a512fa2cf1848ff1a514141092ff5f))
* show context usage as a share of the full window ([#145](https://github.com/fredrikaverpil/claudeline/issues/145)) ([3d5f2a6](https://github.com/fredrikaverpil/claudeline/commit/3d5f2a6fe8c6293b88cae8f6fd857fe66042ca55))

## [0.27.0](https://github.com/fredrikaverpil/claudeline/compare/v0.26.0...v0.27.0) (2026-10-08)


### Features

* warn before the prompt cache goes cold ([#137](https://github.com/fredrikaverpil/claudeline/issues/137)) ([56cf66f](https://github.com/fredrikaverpil/claudeline/commit/56cf66f53223ca126a4423377604ec2bf3c02505))

## [0.26.0](https://github.com/fredrikaverpil/claudeline/compare/v0.25.0...v0.26.0) (2026-10-03)


### Features

* detect prompt cache misses from prompt_cache ([#132](https://github.com/fredrikaverpil/claudeline/issues/132)) ([77795bd](https://github.com/fredrikaverpil/claudeline/commit/77795bdfd4074e8688cd17b4a1d533574fd170eb))

## [0.25.0](https://github.com/fredrikaverpil/claudeline/compare/v0.24.2...v0.25.0) (2026-10-01)


### Features

* add -effort flag to show model effort level ([#128](https://github.com/fredrikaverpil/claudeline/issues/128)) ([02b14ab](https://github.com/fredrikaverpil/claudeline/commit/02b14ab48400ee689947f82eac0bd446d16eda5e))


### Bug Fixes

* bump Go to 1.27.1 and bump Pocket too ([#129](https://github.com/fredrikaverpil/claudeline/issues/129)) ([50452ab](https://github.com/fredrikaverpil/claudeline/commit/50452abc4ca93999bc05f43ee293134ec3f5ce54))

## [0.24.2](https://github.com/fredrikaverpil/claudeline/compare/v0.24.1...v0.24.2) (2026-05-23)


### Bug Fixes

* **ci:** update goreleaser archive config ([#123](https://github.com/fredrikaverpil/claudeline/issues/123)) ([cfa7fce](https://github.com/fredrikaverpil/claudeline/commit/cfa7fcee019c63eb2e515c1b2e33fe1ceb5abdd9))
* sync plugin version with release-please ([#121](https://github.com/fredrikaverpil/claudeline/issues/121)) ([b62d680](https://github.com/fredrikaverpil/claudeline/commit/b62d680232a961d32ae0bc3d40f831b36632643b))

## [0.24.1](https://github.com/fredrikaverpil/claudeline/compare/v0.24.0...v0.24.1) (2026-05-23)


### Bug Fixes

* **git:** resolve branch from subdirectories and worktrees ([#118](https://github.com/fredrikaverpil/claudeline/issues/118)) ([86bd764](https://github.com/fredrikaverpil/claudeline/commit/86bd76449ad49aafa43f6004df841823c6a0f050)), closes [#117](https://github.com/fredrikaverpil/claudeline/issues/117)
* sync plugin version with release-please ([#121](https://github.com/fredrikaverpil/claudeline/issues/121)) ([b62d680](https://github.com/fredrikaverpil/claudeline/commit/b62d680232a961d32ae0bc3d40f831b36632643b))

## [0.24.1](https://github.com/fredrikaverpil/claudeline/compare/v0.24.0...v0.24.1) (2026-05-23)


### Bug Fixes

* **git:** resolve branch from subdirectories and worktrees ([#118](https://github.com/fredrikaverpil/claudeline/issues/118)) ([86bd764](https://github.com/fredrikaverpil/claudeline/commit/86bd76449ad49aafa43f6004df841823c6a0f050)), closes [#117](https://github.com/fredrikaverpil/claudeline/issues/117)

## [0.24.0](https://github.com/fredrikaverpil/claudeline/compare/v0.23.1...v0.24.0) (2026-05-07)


### Features

* **policy:** disable peak-hours indicator ([#114](https://github.com/fredrikaverpil/claudeline/issues/114)) ([4030688](https://github.com/fredrikaverpil/claudeline/commit/403068804d4a7a8730c9e457e4a03be28459477c))

## [0.23.1](https://github.com/fredrikaverpil/claudeline/compare/v0.23.0...v0.23.1) (2026-04-25)


### Bug Fixes

* **render:** respect Claude Code compaction settings ([#109](https://github.com/fredrikaverpil/claudeline/issues/109)) ([4a33e9c](https://github.com/fredrikaverpil/claudeline/commit/4a33e9c36f799914d19013b75f5882106a950c7f))

## [0.23.0](https://github.com/fredrikaverpil/claudeline/compare/v0.22.1...v0.23.0) (2026-04-15)


### Features

* **status:** link status indicator to Claude status page ([#104](https://github.com/fredrikaverpil/claudeline/issues/104)) ([bd73475](https://github.com/fredrikaverpil/claudeline/commit/bd73475e6fbfe36dcdedc21f80a5292c7a42550c))

## [0.22.1](https://github.com/fredrikaverpil/claudeline/compare/v0.22.0...v0.22.1) (2026-04-13)


### Bug Fixes

* drop remaining free plan references ([#103](https://github.com/fredrikaverpil/claudeline/issues/103)) ([a505b6f](https://github.com/fredrikaverpil/claudeline/commit/a505b6f3eec03332f8692e4685e98b99a4f959e0))
* remove "free" plan (there is no such claude code plan) ([#100](https://github.com/fredrikaverpil/claudeline/issues/100)) ([02c0dd1](https://github.com/fredrikaverpil/claudeline/commit/02c0dd19a267a99ce9df89652e449894f8fc1dbe))

## [0.22.0](https://github.com/fredrikaverpil/claudeline/compare/v0.21.0...v0.22.0) (2026-04-13)


### Features

* **creds:** detect Mantle provider ([#99](https://github.com/fredrikaverpil/claudeline/issues/99)) ([f745a1d](https://github.com/fredrikaverpil/claudeline/commit/f745a1d6e7794f1a85abb5827414c79e809b744a))
* **creds:** detect OAuth token and omit unknown types ([#97](https://github.com/fredrikaverpil/claudeline/issues/97)) ([5cb79a7](https://github.com/fredrikaverpil/claudeline/commit/5cb79a75a40c018c53e4373e4f86ae6c5b4eb59c))

## [0.21.0](https://github.com/fredrikaverpil/claudeline/compare/v0.20.0...v0.21.0) (2026-04-13)


### Features

* **render:** add prompt cache miss indicator ([#95](https://github.com/fredrikaverpil/claudeline/issues/95)) ([035dfb3](https://github.com/fredrikaverpil/claudeline/commit/035dfb3111fdfdd5548dd5af0d4fd1acbd0c5c6b))

## [0.20.0](https://github.com/fredrikaverpil/claudeline/compare/v0.19.0...v0.20.0) (2026-04-05)


### Features

* **render:** make update indicator a clickable link ([#89](https://github.com/fredrikaverpil/claudeline/issues/89)) ([c937c9a](https://github.com/fredrikaverpil/claudeline/commit/c937c9a158adc3cc9fa245e62b1772d28a752a4b))

## [0.19.0](https://github.com/fredrikaverpil/claudeline/compare/v0.18.0...v0.19.0) (2026-04-05)


### Features

* add cost (from stdin) ([#69](https://github.com/fredrikaverpil/claudeline/issues/69)) ([a658235](https://github.com/fredrikaverpil/claudeline/commit/a658235e56df472bfa79e4a0186146687d73927d))
* require `-cost` flag to show session cost for non-API key users ([#91](https://github.com/fredrikaverpil/claudeline/issues/91)) ([4f21cbe](https://github.com/fredrikaverpil/claudeline/commit/4f21cbe955f38e8af461a4b5458711215b083f8d))

## [0.18.0](https://github.com/fredrikaverpil/claudeline/compare/v0.17.0...v0.18.0) (2026-03-30)


### Features

* **usage:** use stdin for aggregate bars, API for sub-bars ([#87](https://github.com/fredrikaverpil/claudeline/issues/87)) ([e2d0272](https://github.com/fredrikaverpil/claudeline/commit/e2d0272d4fa7b96a1ec56cd82faab95a5fc4d754))

## [0.17.0](https://github.com/fredrikaverpil/claudeline/compare/v0.16.0...v0.17.0) (2026-03-30)


### Features

* capture testdata from vertex/bedrock/foundry/anthropic api ([#82](https://github.com/fredrikaverpil/claudeline/issues/82)) ([3724903](https://github.com/fredrikaverpil/claudeline/commit/3724903f554467051adc57cdc8a6d579b35c8620))


### Bug Fixes

* credentials error when no credentials exist locally ([#84](https://github.com/fredrikaverpil/claudeline/issues/84)) ([529ff74](https://github.com/fredrikaverpil/claudeline/commit/529ff7427637a515b973dad33bec9d23d30578d8))
* skip API calls in situations when providers are used ([#85](https://github.com/fredrikaverpil/claudeline/issues/85)) ([b390b2c](https://github.com/fredrikaverpil/claudeline/commit/b390b2c7d5a3f6378e59fa2c5b9c242c458eab23))

## [0.16.0](https://github.com/fredrikaverpil/claudeline/compare/v0.15.0...v0.16.0) (2026-03-28)


### Features

* **creds:** detect API provider from environment variables ([#78](https://github.com/fredrikaverpil/claudeline/issues/78)) ([e5f3452](https://github.com/fredrikaverpil/claudeline/commit/e5f34527221c718a77dd205122d6a5feedc6187f))

## [0.15.0](https://github.com/fredrikaverpil/claudeline/compare/v0.14.0...v0.15.0) (2026-03-28)


### Features

* **debug:** logs api calls and responses when -debug flag is active ([#75](https://github.com/fredrikaverpil/claudeline/issues/75)) ([ed50d72](https://github.com/fredrikaverpil/claudeline/commit/ed50d723a3701ceaf4bf8c4b6cf076e14f8807cf))


### Bug Fixes

* detect free plan ([#77](https://github.com/fredrikaverpil/claudeline/issues/77)) ([16ccbb4](https://github.com/fredrikaverpil/claudeline/commit/16ccbb437115321cb5dd1ba93436990b9ab2dc93))

## [0.14.0](https://github.com/fredrikaverpil/claudeline/compare/v0.13.0...v0.14.0) (2026-03-28)


### Features

* show peak hours indicator for 5h limit (free/pro/max) ([#70](https://github.com/fredrikaverpil/claudeline/issues/70)) ([a1acd0e](https://github.com/fredrikaverpil/claudeline/commit/a1acd0e622f79dc5c7634aa6e81bb4213131603d))
* show update indicator when newer version is available ([#72](https://github.com/fredrikaverpil/claudeline/issues/72)) ([7775ee3](https://github.com/fredrikaverpil/claudeline/commit/7775ee37e5d994d3dfaa2e0d132847099a2e0919))

## [0.13.0](https://github.com/fredrikaverpil/claudeline/compare/v0.12.0...v0.13.0) (2026-03-22)


### Features

* split main.go into internal packages ([#66](https://github.com/fredrikaverpil/claudeline/issues/66)) ([5077a3e](https://github.com/fredrikaverpil/claudeline/commit/5077a3e878e8878a5746f21e15f7f2e32d9d10ab))

## [0.12.0](https://github.com/fredrikaverpil/claudeline/compare/v0.11.0...v0.12.0) (2026-03-21)


### Features

* move logs to /tmp/claudeline and cap debug log at 1MB ([#62](https://github.com/fredrikaverpil/claudeline/issues/62)) ([56d0440](https://github.com/fredrikaverpil/claudeline/commit/56d0440cd0b3334edfa54537155f72b229aaded0))

## [0.11.0](https://github.com/fredrikaverpil/claudeline/compare/v0.10.0...v0.11.0) (2026-03-19)


### Features

* add service status indicator from status.claude.com ([#54](https://github.com/fredrikaverpil/claudeline/issues/54)) ([4cae18d](https://github.com/fredrikaverpil/claudeline/commit/4cae18daa6fdb3e1a2ded9a35ff1414456cb36e7))

## [0.10.0](https://github.com/fredrikaverpil/claudeline/compare/v0.9.0...v0.10.0) (2026-03-17)


### Features

* add enterprise plan support ([#51](https://github.com/fredrikaverpil/claudeline/issues/51)) ([dd7f763](https://github.com/fredrikaverpil/claudeline/commit/dd7f7637fc3e24ed547e9ffcac89f0f4f7405d9a))

## [0.9.0](https://github.com/fredrikaverpil/claudeline/compare/v0.8.1...v0.9.0) (2026-03-10)


### Features

* per-model quota sub-bars and extra usage display ([#41](https://github.com/fredrikaverpil/claudeline/issues/41)) ([906fe23](https://github.com/fredrikaverpil/claudeline/commit/906fe2323c38a29e9d2decaae44f788c48eda2fc))


### Bug Fixes

* **debug:** isolate debug log file path per CLAUDE_CONFIG_DIR profile ([#45](https://github.com/fredrikaverpil/claudeline/issues/45)) ([2a3bc85](https://github.com/fredrikaverpil/claudeline/commit/2a3bc85727ad341cb9b5426f434a82d185aec3b9))

## [0.8.1](https://github.com/fredrikaverpil/claudeline/compare/v0.8.0...v0.8.1) (2026-03-09)


### Bug Fixes

* **cache:** use Retry-After header for rate limit cache TTL ([#43](https://github.com/fredrikaverpil/claudeline/issues/43)) ([a97345a](https://github.com/fredrikaverpil/claudeline/commit/a97345ad6c267dd372e2ee9bdab9a2f1463b2bcc))

## [0.8.0](https://github.com/fredrikaverpil/claudeline/compare/v0.7.0...v0.8.0) (2026-03-09)


### Features

* cache rate-limited usage API responses with dedicated TTL ([#39](https://github.com/fredrikaverpil/claudeline/issues/39)) ([d4e4259](https://github.com/fredrikaverpil/claudeline/commit/d4e4259e7b99423a0efa74822a69bbff068865bc))


### Bug Fixes

* **cache:** prevent rate limit cache TTL from resetting on each call ([#42](https://github.com/fredrikaverpil/claudeline/issues/42)) ([0177f32](https://github.com/fredrikaverpil/claudeline/commit/0177f3263e8f2956ef2013b581493647e2c8039f))

## [0.7.0](https://github.com/fredrikaverpil/claudeline/compare/v0.6.0...v0.7.0) (2026-03-08)


### Features

* **go:** bump to go 1.26.1 ([#35](https://github.com/fredrikaverpil/claudeline/issues/35)) ([5c92ef4](https://github.com/fredrikaverpil/claudeline/commit/5c92ef4e452f78419c85151a2376d0c8588d3428))

## [0.6.0](https://github.com/fredrikaverpil/claudeline/compare/v0.5.0...v0.6.0) (2026-03-05)


### Features

* add -cwd flag for working directory display ([#31](https://github.com/fredrikaverpil/claudeline/issues/31)) ([8e5c5fd](https://github.com/fredrikaverpil/claudeline/commit/8e5c5fdf9c54cb4c16e59713f9a310542bd9ab91))
* add context window zone colors (smart/dumb/danger/compaction) ([#34](https://github.com/fredrikaverpil/claudeline/issues/34)) ([b0f4ca9](https://github.com/fredrikaverpil/claudeline/commit/b0f4ca9a3a16af32711860866cd3c1126bf5f9ff))


### Bug Fixes

* use stable /tmp path on Unix instead of os.TempDir() ([#30](https://github.com/fredrikaverpil/claudeline/issues/30)) ([e2c6106](https://github.com/fredrikaverpil/claudeline/commit/e2c6106f3acee19f4ff4e5a183c4253afc938117))

## [0.5.0](https://github.com/fredrikaverpil/claudeline/compare/v0.4.0...v0.5.0) (2026-02-24)


### Features

* rename -git-tag to -git-branch and add -git-branch-max-len flag ([#28](https://github.com/fredrikaverpil/claudeline/issues/28)) ([1886349](https://github.com/fredrikaverpil/claudeline/commit/188634941cc35dae8eda1a95f37410064536f70f))

## [0.4.0](https://github.com/fredrikaverpil/claudeline/compare/v0.3.0...v0.4.0) (2026-02-24)

> **Note:** The v0.4.0 release was revoked due to incorrect flag naming. Use
> v0.5.0 instead.


### Features

* display git branch and tag in status line ([#27](https://github.com/fredrikaverpil/claudeline/issues/27)) ([e60501a](https://github.com/fredrikaverpil/claudeline/commit/e60501a55d0fb1af8abc38294f88d716cc1ab785)), based on [#21](https://github.com/fredrikaverpil/claudeline/pull/21) by [@bpg-dev](https://github.com/bpg-dev)
* use pre-built binaries as primary install method ([#26](https://github.com/fredrikaverpil/claudeline/issues/26)) ([c9f1a7d](https://github.com/fredrikaverpil/claudeline/commit/c9f1a7d3a797a86b239e1441026598051f9b3205))


### Bug Fixes

* disable goreleaser changelog ([#24](https://github.com/fredrikaverpil/claudeline/issues/24)) ([ca65697](https://github.com/fredrikaverpil/claudeline/commit/ca65697c0dbe358cbebbd74aa1e2edd6483a1331))

## [0.3.0](https://github.com/fredrikaverpil/claudeline/compare/v0.2.4...v0.3.0) (2026-02-24)


### Features

* add goreleaser to release workflow ([#22](https://github.com/fredrikaverpil/claudeline/issues/22)) ([13928f8](https://github.com/fredrikaverpil/claudeline/commit/13928f8eea054d6be072c9e1b59c52828109fe1e))

## [0.2.4](https://github.com/fredrikaverpil/claudeline/compare/v0.2.3...v0.2.4) (2026-02-23)


### Bug Fixes

* prevent ANSI color artifacts in status line ([#19](https://github.com/fredrikaverpil/claudeline/issues/19)) ([96ac652](https://github.com/fredrikaverpil/claudeline/commit/96ac65230ae217b1896b473fc1ba1fc44f377769))

## [0.2.3](https://github.com/fredrikaverpil/claudeline/compare/v0.2.2...v0.2.3) (2026-02-22)


### Bug Fixes

* use math.Round for context and quota percentage conversions ([#17](https://github.com/fredrikaverpil/claudeline/issues/17)) ([c375091](https://github.com/fredrikaverpil/claudeline/commit/c3750912ccbfc5139b13211062aef2c37de1b96a))

## [0.2.2](https://github.com/fredrikaverpil/claudeline/compare/v0.2.1...v0.2.2) (2026-02-22)


### Bug Fixes

* guard macOS keychain lookup with runtime.GOOS check ([#14](https://github.com/fredrikaverpil/claudeline/issues/14)) ([288533e](https://github.com/fredrikaverpil/claudeline/commit/288533eb01912065de39627cdc695a4f803bb07b))

## [0.2.1](https://github.com/fredrikaverpil/claudeline/compare/v0.2.0...v0.2.1) (2026-02-22)


### Bug Fixes

* use os.TempDir() instead of hardcoded /tmp for cross-platform support ([#12](https://github.com/fredrikaverpil/claudeline/issues/12)) ([4f22f7c](https://github.com/fredrikaverpil/claudeline/commit/4f22f7c47224059d2fa84f2d72ad1eaaa5d1a5d5))
* use profile-specific cache file path when CLAUDE_CONFIG_DIR is set ([#10](https://github.com/fredrikaverpil/claudeline/issues/10)) ([476eade](https://github.com/fredrikaverpil/claudeline/commit/476eadecc2466179823604f8d7e4423ba07b3b0d))

## [0.2.0](https://github.com/fredrikaverpil/claudeline/compare/v0.1.1...v0.2.0) (2026-02-22)


### Features

* add -version flag ([#8](https://github.com/fredrikaverpil/claudeline/issues/8)) ([53a2b80](https://github.com/fredrikaverpil/claudeline/commit/53a2b802f0d5ce0ab14f4c9fcea3e5d1726f0451))

## [0.1.1](https://github.com/fredrikaverpil/claudeline/compare/v0.1.0...v0.1.1) (2026-02-22)


### Bug Fixes

* avoid os.Exit bypassing deferred log file close ([#3](https://github.com/fredrikaverpil/claudeline/issues/3)) ([2608886](https://github.com/fredrikaverpil/claudeline/commit/2608886d9b5b7a52f8650a735460803f0f853ae7))
* replace fmt.Println with fmt.Fprintln to satisfy forbidigo ([#6](https://github.com/fredrikaverpil/claudeline/issues/6)) ([2ca5b3b](https://github.com/fredrikaverpil/claudeline/commit/2ca5b3b25c9e4e57735a23f39f99c7b5e7df9727))
* use canonical HTTP header for Anthropic-Beta ([#2](https://github.com/fredrikaverpil/claudeline/issues/2)) ([28ecd45](https://github.com/fredrikaverpil/claudeline/commit/28ecd455c6f1c985935b5b15fc55496c72b79a5c))
* use errors.New for static error strings ([#4](https://github.com/fredrikaverpil/claudeline/issues/4)) ([c2d1e32](https://github.com/fredrikaverpil/claudeline/commit/c2d1e32d8505431fb76253c7fca700d2a6193870))
* use http.NewRequestWithContext for proper context propagation ([#5](https://github.com/fredrikaverpil/claudeline/issues/5)) ([c26887f](https://github.com/fredrikaverpil/claudeline/commit/c26887fe825a50849f3a954d23e37005b7d7f25f))

## 0.1.0 (2026-02-22)

### Features

- Initial release
