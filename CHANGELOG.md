# Changelog

## [0.4.3](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.4.2...v0.4.3) (2026-12-23)


### Bug Fixes

* **deps:** bump the go-minor-patch group with 2 updates ([6b837e5](https://github.com/DarkCityLab/uptimerobot-operator/commit/6b837e548e1a8d1137f2f5f5ae08934931e28165))

## [0.4.2](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.4.1...v0.4.2) (2026-12-15)


### Bug Fixes

* **deps:** bump the go-minor-patch group with 6 updates ([c136a61](https://github.com/DarkCityLab/uptimerobot-operator/commit/c136a612c1ff4d9d99f82eb3ba2a61cb610a1108))

## [0.4.1](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.4.0...v0.4.1) (2026-12-07)


### Bug Fixes

* **deps:** bump github.com/onsi/ginkgo/v2 ([9c9a29d](https://github.com/DarkCityLab/uptimerobot-operator/commit/9c9a29dc462a182ecd8c17ca09b91bca997d00b9))
* **deps:** bump golang from `5f1b98f` to `6c84d96` ([874f4d1](https://github.com/DarkCityLab/uptimerobot-operator/commit/874f4d1e2a0160e734e5f60693c1449e4db018a9))

## [0.4.0](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.3.2...v0.4.0) (2026-12-03)


### Features

* add monitor-name annotation to set the UptimeRobot friendly name ([fae5b31](https://github.com/DarkCityLab/uptimerobot-operator/commit/fae5b31c66bdf1c2ef7609774dddfd160ee78322))
* skip non-publicly-routable hostnames when generating monitors ([e741292](https://github.com/DarkCityLab/uptimerobot-operator/commit/e741292427d8820f384a08ea0cd3577831882047))


### Bug Fixes

* reject IANA special-purpose IPv4 ranges as non-routable ([dc7a61f](https://github.com/DarkCityLab/uptimerobot-operator/commit/dc7a61f2d8a7cab7e4c527be1aec43912d7173d1))

## [0.3.2](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.3.1...v0.3.2) (2026-11-30)


### Bug Fixes

* **deps:** bump golang from `205c763` to `5f1b98f` ([773f9d6](https://github.com/DarkCityLab/uptimerobot-operator/commit/773f9d6753846fc4f17d26b266b037e13734a4bc))
* **deps:** bump the go-minor-patch group with 4 updates ([4738fb9](https://github.com/DarkCityLab/uptimerobot-operator/commit/4738fb95030b39a836f6c72d57e6a94d936840fc))

## [0.3.1](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.3.0...v0.3.1) (2026-11-23)


### Bug Fixes

* **deps:** bump distroless/static-debian13 from `aafe993` to `8ce6dd8` ([20af6a3](https://github.com/DarkCityLab/uptimerobot-operator/commit/20af6a382c568e3329341e9c47d472204d4734df))
* **deps:** bump golang from `ec47ea3` to `205c763` ([ce473bd](https://github.com/DarkCityLab/uptimerobot-operator/commit/ce473bdf72c5f7c6106de7950f8fb0eb4c0b36c0))

## [0.3.0](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.2.0...v0.3.0) (2026-11-18)


### Features

* **release:** automate releases with a GitHub App ([2d24329](https://github.com/DarkCityLab/uptimerobot-operator/commit/2d24329da811671e1d96f99d77085a81206faa6f))

## [0.2.0](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.1.6...v0.2.0) (2026-11-16)


### Features

* validate monitor annotations and surface errors as events ([8b7a065](https://github.com/DarkCityLab/uptimerobot-operator/commit/8b7a065be6305702c20edbcf86149b2f39d5e69c))

## [0.1.6](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.1.5...v0.1.6) (2026-11-16)


### Bug Fixes

* **deps:** bump distroless/static-debian13 from `25ac8f0` to `aafe993` ([4d25680](https://github.com/DarkCityLab/uptimerobot-operator/commit/4d256808b59fc8d82f4706cf4e3ba9d028968894))
* **deps:** bump golang from `e519d3b` to `ec47ea3` ([107ff32](https://github.com/DarkCityLab/uptimerobot-operator/commit/107ff32b5e224486bdbb109e4d9f37a9ad228f16))

## [0.1.5](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.1.4...v0.1.5) (2026-11-09)


### Bug Fixes

* **deps:** bump golang from 1.26 to 1.27 ([63122e8](https://github.com/DarkCityLab/uptimerobot-operator/commit/63122e86b6e54c7fe31107016ec919cecb6278e2))

## [0.1.4](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.1.3...v0.1.4) (2026-11-07)


### Bug Fixes

* bump Chart.yaml appVersion via release-please jsonpath ([4cad98b](https://github.com/DarkCityLab/uptimerobot-operator/commit/4cad98b1278fb44ccbad79334e2e8e75b25f62cb))
* delete-path finalizer conflict; add opt-in functional helm test (0.1.3) ([769af60](https://github.com/DarkCityLab/uptimerobot-operator/commit/769af601f71e666f08856439d5e06503ca2f9a96))

## [0.1.3](https://github.com/DarkCityLab/uptimerobot-operator/compare/v0.1.2...v0.1.3) (2026-11-07)


### Bug Fixes

* drive image tag from chart version (single source for release bumps) ([74e687c](https://github.com/DarkCityLab/uptimerobot-operator/commit/74e687cd3de52a0de1bc78f649732db497843e94))


### Miscellaneous Chores

* release 0.1.3 ([8589c46](https://github.com/DarkCityLab/uptimerobot-operator/commit/8589c4677aae5f31a4ed6de1056d8ebb81821c30))
