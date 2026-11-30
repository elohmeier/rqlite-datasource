## [2.1.0](https://github.com/elohmeier/rqlite-datasource/compare/v2.0.2...v2.1.0) (2026-11-30)

### Features

* **config:** separate queryTimeout from HTTP timeout and add freshness settings ([596001e](https://github.com/elohmeier/rqlite-datasource/commit/596001efb5be95d5ae2c4ce3222065ce1e73fc8b))
* **macros:** support qualified columns, ISO/ms filters, and sub-second intervals ([6b578f1](https://github.com/elohmeier/rqlite-datasource/commit/6b578f1ab545bf024ad04e439f0b5987af22b641))

### Bug Fixes

* **backend:** handle rqlite queryTimeout, errors, 64-bit ints, and time series frames ([301e8af](https://github.com/elohmeier/rqlite-datasource/commit/301e8af251fb8bc4d23600bbd1e0b3e889734182))
* **query:** fix time columns input, editor sync, builder SQL, and variable escaping ([bc0ec13](https://github.com/elohmeier/rqlite-datasource/commit/bc0ec139904a33b441ad5f65c177fcbf3fa6ec32))

## [2.0.2](https://github.com/elohmeier/rqlite-datasource/compare/v2.0.1...v2.0.2) (2026-11-30)

### Bug Fixes

* **deps:** update Grafana runtime to v13.3.2 and resolve lockfile vulnerabilities ([1cf3eef](https://github.com/elohmeier/rqlite-datasource/commit/1cf3eefa9a5cb9ecdbed6faf174dec3d05016c3f))

## [2.0.1](https://github.com/elohmeier/rqlite-datasource/compare/v2.0.0...v2.0.1) (2026-11-30)

### Bug Fixes

* **ci:** use Node.js 24 for @grafana/sign-plugin@4 compatibility ([7a4bd1e](https://github.com/elohmeier/rqlite-datasource/commit/7a4bd1e22f25d6bcf76c293563970dfc95d01242))

## [2.0.0](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.6...v2.0.0) (2026-11-30)

### ⚠ BREAKING CHANGES

* require Grafana >=13.0.0 and limit E2E CI to latest releases

### Features

* require Grafana >=13.0.0 and limit E2E CI to latest releases ([8d6bccf](https://github.com/elohmeier/rqlite-datasource/commit/8d6bccf148d06f74286ecf5cbfa23d08ade1a936))

## [1.1.6](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.5...v1.1.6) (2026-05-29)


### Bug Fixes

* harden visual SQL generation ([281c97d](https://github.com/elohmeier/rqlite-datasource/commit/281c97d9d4fda1ac3d07ae967576aece12b92d1e))

## [1.1.5](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.4...v1.1.5) (2026-05-06)


### Bug Fixes

* sign release artifacts with Grafana token ([5f56f67](https://github.com/elohmeier/rqlite-datasource/commit/5f56f6762ba107a00bc2f4c5176f9bb1126ac91e))

## [1.1.4](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.3...v1.1.4) (2026-05-06)


### Bug Fixes

* hide rqlite health check error details ([9de1ba9](https://github.com/elohmeier/rqlite-datasource/commit/9de1ba98aaf97d7ddcd09429c1067b34217644ab))

## [1.1.3](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.2...v1.1.3) (2026-04-23)


### Bug Fixes

* update release dependencies and validator overrides ([a17bb06](https://github.com/elohmeier/rqlite-datasource/commit/a17bb060fb91d6eaa30f3434e56f1a5f9ea6729d))

## [1.1.2](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.1...v1.1.2) (2026-04-23)


### Bug Fixes

* harden rqlite error handling and theme query editor UI ([1f3df25](https://github.com/elohmeier/rqlite-datasource/commit/1f3df25d72621c3002468ac6ecb74c7322e24512))

## [1.1.1](https://github.com/elohmeier/rqlite-datasource/compare/v1.1.0...v1.1.1) (2026-02-25)


### Bug Fixes

* override minimatch to >=10.2.1 to resolve CVE-2026-26996 ([4d0979b](https://github.com/elohmeier/rqlite-datasource/commit/4d0979b133ad8bb920ac54b4cb7ab9e09b06b23b))

# [1.1.0](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.6...v1.1.0) (2026-02-25)


### Bug Fixes

* pin eslint to v9 and react to v18 for grafana compatibility ([13623ae](https://github.com/elohmeier/rqlite-datasource/commit/13623ae2fb79d11dc7e3cd1cf010cf2a98267c6f))


### Features

* add datasource query variable support ([26e129a](https://github.com/elohmeier/rqlite-datasource/commit/26e129a83076d08a970933192553cd3da2330190))

## [1.0.6](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.5...v1.0.6) (2026-02-25)


### Bug Fixes

* update dependencies to resolve minimatch CVE-2026-26996 ([96e1526](https://github.com/elohmeier/rqlite-datasource/commit/96e1526b2fbdfc4afd41ef34f37e5296e91838d8))

## [1.0.5](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.4...v1.0.5) (2026-02-25)


### Bug Fixes

* add provenance attestation, screenshots, and license copyright ([562983d](https://github.com/elohmeier/rqlite-datasource/commit/562983db01444e71dbc684100e80d9a11af1bca1))

## [1.0.4](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.3...v1.0.4) (2026-02-21)


### Bug Fixes

* use package-plugin directly instead of build-plugin ([9370c13](https://github.com/elohmeier/rqlite-datasource/commit/9370c13c4eecd26b8d232f80dd4e9cb73a0c555c))

## [1.0.3](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.2...v1.0.3) (2026-02-21)


### Bug Fixes

* override GITHUB_REF for build-plugin tag validation ([40e9918](https://github.com/elohmeier/rqlite-datasource/commit/40e99181d9b4152fb8194d45aea84c512922b932))

## [1.0.2](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.1...v1.0.2) (2026-02-21)


### Bug Fixes

* pass go-version to build-plugin action ([a583de2](https://github.com/elohmeier/rqlite-datasource/commit/a583de28a622a50abc9627449a553e92c93a19ed))

## [1.0.1](https://github.com/elohmeier/rqlite-datasource/compare/v1.0.0...v1.0.1) (2026-02-21)


### Bug Fixes

* add setup-go step to release workflow ([e38de45](https://github.com/elohmeier/rqlite-datasource/commit/e38de45d92c1edd46c2b28e7de437a958b40fa82))

# 1.0.0 (2026-02-21)


### Bug Fixes

* remove plugin signing until Grafana catalog approval ([3ec3c99](https://github.com/elohmeier/rqlite-datasource/commit/3ec3c994c837353cae3ff7e6a556b218aec7c6ae))

# Changelog

## 1.0.0 (Unreleased)

Initial release.
