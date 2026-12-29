# Changelog

## [2.4.13](https://github.com/jabrown93/AURA/compare/v2.4.12...v2.4.13) (2026-12-29)

### Bug Fixes

* **plex:** retry missing Kometa title cards during automatic downloads ([#243](https://github.com/jabrown93/AURA/issues/243)) ([fe4130b](https://github.com/jabrown93/AURA/commit/fe4130bfa3148090643a86e275f51da05bd1a00b))

## [2.4.12](https://github.com/jabrown93/AURA/compare/v2.4.11...v2.4.12) (2026-12-29)

### Bug Fixes

* **plex:** preserve preferred TCM titlecards when saving Kometa assets ([#242](https://github.com/jabrown93/AURA/issues/242)) ([cf0f26b](https://github.com/jabrown93/AURA/commit/cf0f26b3463f550a52033d99193e9855d8a0e765))

## [2.4.11](https://github.com/jabrown93/AURA/compare/v2.4.10...v2.4.11) (2026-12-28)

## [2.4.10](https://github.com/jabrown93/AURA/compare/v2.4.9...v2.4.10) (2026-12-21)

## [2.4.9](https://github.com/jabrown93/AURA/compare/v2.4.8...v2.4.9) (2026-12-19)

### Bug Fixes

* **validation:** report failed MediUX connection checks ([#241](https://github.com/jabrown93/AURA/issues/241)) ([571e782](https://github.com/jabrown93/AURA/commit/571e782d1418ef84b760294c908b7f1abe68aea6))

## [2.4.8](https://github.com/jabrown93/AURA/compare/v2.4.7...v2.4.8) (2026-12-19)

### Bug Fixes

* **mediux:** resolve legacy creator names without rewriting saved data ([#240](https://github.com/jabrown93/AURA/issues/240)) ([3b81183](https://github.com/jabrown93/AURA/commit/3b81183465998f3d2e9a4f3ded04f2ba681f0df0))

## [2.4.7](https://github.com/jabrown93/AURA/compare/v2.4.6...v2.4.7) (2026-12-19)

### Bug Fixes

* **queue:** isolate unreadable downloads on SQLite and PostgreSQL ([#239](https://github.com/jabrown93/AURA/issues/239)) ([e02b6bb](https://github.com/jabrown93/AURA/commit/e02b6bb07c573f4e97550afb0938b245ddaed8f9))

## [2.4.6](https://github.com/jabrown93/AURA/compare/v2.4.5...v2.4.6) (2026-12-19)

### Bug Fixes

* **mediux:** restore public sets and artwork after legacy API shutdown ([#238](https://github.com/jabrown93/AURA/issues/238)) ([7b43202](https://github.com/jabrown93/AURA/commit/7b43202be019a3540e938b3c87385b3a82530304))

## [2.4.5](https://github.com/jabrown93/AURA/compare/v2.4.4...v2.4.5) (2026-12-15)

## [2.4.4](https://github.com/jabrown93/AURA/compare/v2.4.3...v2.4.4) (2026-12-07)

## [2.4.3](https://github.com/jabrown93/AURA/compare/v2.4.2...v2.4.3) (2026-11-30)

## [2.4.2](https://github.com/jabrown93/AURA/compare/v2.4.1...v2.4.2) (2026-11-23)

## [2.4.1](https://github.com/jabrown93/AURA/compare/v2.4.0...v2.4.1) (2026-11-16)

# [2.4.0](https://github.com/jabrown93/AURA/compare/v2.3.0...v2.4.0) (2026-11-14)


### Features

* **database:** add PostgreSQL support and offline SQLite import ([#227](https://github.com/jabrown93/AURA/issues/227)) ([4abdfe0](https://github.com/jabrown93/AURA/commit/4abdfe0c6eddbbc54296c038496fb5fccd84acfa))

# [2.3.0](https://github.com/jabrown93/AURA/compare/v2.2.3...v2.3.0) (2026-11-12)


### Features

* automatically ignore movies and series without sets ([#225](https://github.com/jabrown93/AURA/issues/225)) ([7ad2500](https://github.com/jabrown93/AURA/commit/7ad25009515b2ef865e37483d35f82e63e1d9bdf))

## [2.2.3](https://github.com/jabrown93/AURA/compare/v2.2.2...v2.2.3) (2026-11-09)

## [2.2.2](https://github.com/jabrown93/AURA/compare/v2.2.1...v2.2.2) (2026-11-02)


### Bug Fixes

* **sync:** harden sync-upstream.sh (marker source, aborted/unstarted merges, parent, staging) ([#218](https://github.com/jabrown93/AURA/issues/218)) ([910ff9e](https://github.com/jabrown93/AURA/commit/910ff9e9bd94c8b908ee726e05b22702d9901de6))

## [2.2.1](https://github.com/jabrown93/AURA/compare/v2.2.0...v2.2.1) (2026-10-31)


### Bug Fixes

* **auth:** refresh a stale OIDC discovery snapshot from the login page ([#215](https://github.com/jabrown93/AURA/issues/215)) ([1892921](https://github.com/jabrown93/AURA/commit/18929210d6d08409aa7f2afc1fdd1b645f02e795)), closes [#213](https://github.com/jabrown93/AURA/issues/213)

# [2.2.0](https://github.com/jabrown93/AURA/compare/v2.1.30...v2.2.0) (2026-10-31)


### Features

* **auth:** send SSO-only logins straight to the identity provider ([#214](https://github.com/jabrown93/AURA/issues/214)) ([3b3d82e](https://github.com/jabrown93/AURA/commit/3b3d82e5685ab5469fa3bf49a90367d6623db0d7))

## [2.1.30](https://github.com/jabrown93/AURA/compare/v2.1.29...v2.1.30) (2026-10-31)


### Bug Fixes

* **auth:** retry OIDC discovery lazily when the IdP was unreachable at startup ([#213](https://github.com/jabrown93/AURA/issues/213)) ([187c702](https://github.com/jabrown93/AURA/commit/187c702f6cff9e5e4d5d22c12b27a8bd9f8e5a2a)), closes [#211](https://github.com/jabrown93/AURA/issues/211)

## [2.1.29](https://github.com/jabrown93/AURA/compare/v2.1.28...v2.1.29) (2026-10-26)

## [2.1.28](https://github.com/jabrown93/AURA/compare/v2.1.27...v2.1.28) (2026-10-22)

## [2.1.27](https://github.com/jabrown93/AURA/compare/v2.1.26...v2.1.27) (2026-10-19)

## [2.1.26](https://github.com/jabrown93/AURA/compare/v2.1.25...v2.1.26) (2026-10-12)

## [2.1.25](https://github.com/jabrown93/AURA/compare/v2.1.24...v2.1.25) (2026-10-06)


### Bug Fixes

* **frontend:** resolve eslint 10 recommended-rule violations ([#190](https://github.com/jabrown93/AURA/issues/190)) ([a39883e](https://github.com/jabrown93/AURA/commit/a39883e86a21b2995c6b25cdba09b03265327a54)), closes [#188](https://github.com/jabrown93/AURA/issues/188)

## [2.1.24](https://github.com/jabrown93/AURA/compare/v2.1.23...v2.1.24) (2026-10-05)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.50.0 ([975c03e](https://github.com/jabrown93/AURA/commit/975c03eb6fdecaadcc3e84588d959370d6ae02c1))
* **deps:** update dependency motion to v13.5.1 ([642191c](https://github.com/jabrown93/AURA/commit/642191c73b69f77f3a4a715583516a75b65079bb))
* **deps:** update dependency motion to v14 ([#181](https://github.com/jabrown93/AURA/issues/181)) ([872757a](https://github.com/jabrown93/AURA/commit/872757a2dc90ca77110ae84bbe652ebdf6e735aa))

## [2.1.23](https://github.com/jabrown93/AURA/compare/v2.1.22...v2.1.23) (2026-10-04)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.49.0 ([0813031](https://github.com/jabrown93/AURA/commit/0813031839b6b8c36435a72e070446adf7a83196))
* **deps:** update dependency motion to v13.4.4 ([a354481](https://github.com/jabrown93/AURA/commit/a35448112b189464a6ccc4885012d04ae3db0253))
* **deps:** update dependency motion to v13.4.5 ([83f9d4d](https://github.com/jabrown93/AURA/commit/83f9d4d240e52775efdbb12bcbbc41f3ef99af9d))
* **deps:** update dependency motion to v13.4.6 ([38fd85c](https://github.com/jabrown93/AURA/commit/38fd85c6aee3237185c7f01f3f75b3d1b7075d5b))
* **deps:** update dependency motion to v13.5.0 ([6b3adb7](https://github.com/jabrown93/AURA/commit/6b3adb77a685da3d937d4002013b63ac336c9554))
* **deps:** update dependency next to v16.3.7 ([bf49662](https://github.com/jabrown93/AURA/commit/bf496623029a1fc2cc931e8afd61704fe0a33e0d))
* **deps:** update dependency next to v16.3.8 ([4d9b745](https://github.com/jabrown93/AURA/commit/4d9b745dd9f1560604139cdb4cc0b6a27f7e3901))
* **deps:** update dependency react-hook-form to v7.89.0 ([5a231ba](https://github.com/jabrown93/AURA/commit/5a231baaa20433f8b59476ba26be3b1b0a2af540))
* **mediux:** don't block outage recovery on the removed content_ids endpoint ([#180](https://github.com/jabrown93/AURA/issues/180)) ([f7a4d45](https://github.com/jabrown93/AURA/commit/f7a4d45e4fdd3f8540bcad9352d872021b165d02)), closes [mediux-team/AURA#143](https://github.com/mediux-team/AURA/issues/143)

## [2.1.22](https://github.com/jabrown93/AURA/compare/v2.1.21...v2.1.22) (2026-09-28)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.48.0 ([a2f1264](https://github.com/jabrown93/AURA/commit/a2f1264df47e014fe5972e32fce8d347651aa11a))
* **deps:** update dependency motion to v13.4.1 ([4bb4988](https://github.com/jabrown93/AURA/commit/4bb49889f0f0a7853e7ec880eaf70248ac4ec9ae))
* **deps:** update dependency motion to v13.4.2 ([f628b27](https://github.com/jabrown93/AURA/commit/f628b27637711edd7cc84828bd11aca7a90b2128))
* **deps:** update dependency motion to v13.4.3 ([74cc796](https://github.com/jabrown93/AURA/commit/74cc79622eacca6ff6cecc1a26edb631ab0a395e))
* **deps:** update dependency next to v16.3.6 ([2df2a62](https://github.com/jabrown93/AURA/commit/2df2a6251c0f58e800dcde2d841c152ec2b7709d))

## [2.1.21](https://github.com/jabrown93/AURA/compare/v2.1.20...v2.1.21) (2026-09-21)


### Bug Fixes

* **deps:** update dependency cronstrue to v3.27.0 ([0f2c104](https://github.com/jabrown93/AURA/commit/0f2c104963351039847235d5fe7faf678c37198a))
* **deps:** update dependency js-yaml to v5.4.2 ([fe707e9](https://github.com/jabrown93/AURA/commit/fe707e9b034794bf9b77d7c52384e4a4733a4c89))
* **deps:** update dependency lucide-react to v1.45.0 ([7dc9a6e](https://github.com/jabrown93/AURA/commit/7dc9a6e593950915f63b10a793f3950d710a0a35))
* **deps:** update dependency lucide-react to v1.46.0 ([497a4ca](https://github.com/jabrown93/AURA/commit/497a4ca6f8ead8f1c2f1dd809b5c232dd889d06a))
* **deps:** update dependency lucide-react to v1.47.0 ([5849324](https://github.com/jabrown93/AURA/commit/58493243714cf2e23cabed6f93e5ff26121a594e))
* **deps:** update dependency motion to v13.3.0 ([236532c](https://github.com/jabrown93/AURA/commit/236532c6dcac0f4647e2623deb376346e31ecf44))
* **deps:** update dependency motion to v13.4.0 ([86483fc](https://github.com/jabrown93/AURA/commit/86483fc7cb5a5c2b54730754ee2663da350d85d4))
* **deps:** update dependency next to v16.3.5 ([#175](https://github.com/jabrown93/AURA/issues/175)) ([cc4c3fe](https://github.com/jabrown93/AURA/commit/cc4c3fecbb66305194ba89354cbdb59a8f8aaabb))
* **deps:** update dependency react-hook-form to v7.88.0 ([8345e70](https://github.com/jabrown93/AURA/commit/8345e70fe93017ffe740033dfcd6f9ecf907efd3))
* **deps:** update dependency tailwind-merge to v3.7.0 ([bfad7cf](https://github.com/jabrown93/AURA/commit/bfad7cf21280a8e90223424341a5936d5371b67d))
* **deps:** update dependency zod to v4.6.3 ([c562237](https://github.com/jabrown93/AURA/commit/c56223745114e8c6b350dececd13d2c570dc04d6))
* **deps:** update dependency zod to v4.6.4 ([51f5867](https://github.com/jabrown93/AURA/commit/51f58670109f1f27cc4490849ee26a6df0104879))
* **deps:** update dependency zod to v4.6.5 ([dfd8f06](https://github.com/jabrown93/AURA/commit/dfd8f0688cd692a5600acf68c5879f17c2056559))

## [2.1.20](https://github.com/jabrown93/AURA/compare/v2.1.19...v2.1.20) (2026-09-14)


### Bug Fixes

* **deps:** update dependency cronstrue to v3.25.0 ([d9e36e7](https://github.com/jabrown93/AURA/commit/d9e36e775aa2a9ba54ecad274a082d5bea5b1da9))
* **deps:** update dependency cronstrue to v3.26.0 ([a63cad2](https://github.com/jabrown93/AURA/commit/a63cad2a90365f16e214e360e0513f668ef87857))
* **deps:** update dependency lucide-react to v1.41.0 ([90e5f1d](https://github.com/jabrown93/AURA/commit/90e5f1d810a4b875975fff5fe7c89ed44ab34383))
* **deps:** update dependency lucide-react to v1.43.0 ([a7a801c](https://github.com/jabrown93/AURA/commit/a7a801c8a666f5729be7f2ded65993717542d74f))
* **deps:** update dependency lucide-react to v1.44.0 ([3e18d71](https://github.com/jabrown93/AURA/commit/3e18d7119420ebc7f09255c502911ae196ea94b9))
* **deps:** update dependency zod to v4.6.0 ([fc9b1ba](https://github.com/jabrown93/AURA/commit/fc9b1ba2e725106a1e321499c89200cd15cd61e0))
* **deps:** update dependency zod to v4.6.1 ([bbbe86d](https://github.com/jabrown93/AURA/commit/bbbe86d538549c13f6c4e5969177cda2f2042863))
* **deps:** update dependency zod to v4.6.2 ([caf627a](https://github.com/jabrown93/AURA/commit/caf627ad4a280c2d2e6d5178782491443bd7705c))
* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.52 ([575de90](https://github.com/jabrown93/AURA/commit/575de901fbda88ecdc877fcd19f1eb83f9ee2816))
* **deps:** update module golang.org/x/crypto to v0.57.0 ([537947e](https://github.com/jabrown93/AURA/commit/537947e1d671d7e946a9597bf8e9abaf06c2d1f9))
* **deps:** update module golang.org/x/oauth2 to v0.37.0 ([39d3309](https://github.com/jabrown93/AURA/commit/39d33096f03758a955bdb66577db00f5a5e71aa1))
* **deps:** update react monorepo to v19.3.0 ([4cb85c9](https://github.com/jabrown93/AURA/commit/4cb85c9c65aa34719df81f42cd1c4a9223773a08))

## [2.1.19](https://github.com/jabrown93/AURA/compare/v2.1.18...v2.1.19) (2026-09-07)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.38.0 ([6115f64](https://github.com/jabrown93/AURA/commit/6115f64150c05be6a233c21092226a0c1b38e0eb))
* **deps:** update dependency lucide-react to v1.39.0 ([4c15ef9](https://github.com/jabrown93/AURA/commit/4c15ef91e26c420562ca85ad2f034c0624b928f9))
* **deps:** update dependency lucide-react to v1.40.0 ([7df0f43](https://github.com/jabrown93/AURA/commit/7df0f431f85a828c842629f9d61d5f18b358b7ea))
* **deps:** update dependency motion to v13.2.0 ([bde83a5](https://github.com/jabrown93/AURA/commit/bde83a5ecaa27f9c1f81b39938a2976570b19f6f))
* **deps:** update dependency next to v16.3.4 ([51d7087](https://github.com/jabrown93/AURA/commit/51d70870b67c814930530542c076e56af4faf490))
* **deps:** update dependency react-hook-form to v7.87.0 ([549b857](https://github.com/jabrown93/AURA/commit/549b85789b1f2bc3d84ff31a38607535ae523965))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.21.0 ([09090c7](https://github.com/jabrown93/AURA/commit/09090c708f9148c343066a5842a5a6c4fd10dc8f))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.5 ([7262f9f](https://github.com/jabrown93/AURA/commit/7262f9f748f46733738b4d87dac0b88eb18e10fa))
* **deps:** update module golang.org/x/crypto to v0.56.0 [security] ([a0a6590](https://github.com/jabrown93/AURA/commit/a0a659012ba9c2f1a2ac79b74efa6ba08da2ad95))

## [2.1.18](https://github.com/jabrown93/AURA/compare/v2.1.17...v2.1.18) (2026-09-01)


### Bug Fixes

* **deps:** update dependency zod to v4.5.4 ([7462af2](https://github.com/jabrown93/AURA/commit/7462af2c718fcc20ef266806e7a55d63f65fdc8b))
* **images:** split artwork version from media timestamps ([#174](https://github.com/jabrown93/AURA/issues/174)) ([1dab8b9](https://github.com/jabrown93/AURA/commit/1dab8b908eec003ee4e74573a0defac88512a131)), closes [#162](https://github.com/jabrown93/AURA/issues/162)

## [2.1.17](https://github.com/jabrown93/AURA/compare/v2.1.16...v2.1.17) (2026-09-01)


### Bug Fixes

* **renovate:** avoid Bundler pin update failures ([#170](https://github.com/jabrown93/AURA/issues/170)) ([ec40655](https://github.com/jabrown93/AURA/commit/ec40655201e7b681f3948efad5c2f376a86593a4)), closes [#6](https://github.com/jabrown93/AURA/issues/6)

## [2.1.16](https://github.com/jabrown93/AURA/compare/v2.1.15...v2.1.16) (2026-09-01)


### Bug Fixes

* **library:** make cache refreshes atomic ([#166](https://github.com/jabrown93/AURA/issues/166)) ([082d151](https://github.com/jabrown93/AURA/commit/082d151220076b4b40d5fcaadde84a76c3e1230c))

## [2.1.15](https://github.com/jabrown93/AURA/compare/v2.1.14...v2.1.15) (2026-09-01)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.37.0 ([a573b16](https://github.com/jabrown93/AURA/commit/a573b161096eea215c9768050772db6639eac24b))
* **deps:** update dependency zod to v4.5.2 ([#167](https://github.com/jabrown93/AURA/issues/167)) ([4c8242c](https://github.com/jabrown93/AURA/commit/4c8242c97af3cc10d4d9f820c860e5f1854e16c3))
* **mediux:** restore runtime state after outage ([#164](https://github.com/jabrown93/AURA/issues/164)) ([4894516](https://github.com/jabrown93/AURA/commit/4894516d9ae0ea4a5fc19b487e9b4d60c31289b7))

## [2.1.14](https://github.com/jabrown93/AURA/compare/v2.1.13...v2.1.14) (2026-09-01)


### Bug Fixes

* return applied artwork versions ([#165](https://github.com/jabrown93/AURA/issues/165)) ([d0faf0d](https://github.com/jabrown93/AURA/commit/d0faf0d6017300fe995e3f46e653231ce397498e))

## [2.1.13](https://github.com/jabrown93/AURA/compare/v2.1.12...v2.1.13) (2026-09-01)


### Bug Fixes

* **images:** cache protected images safely ([#152](https://github.com/jabrown93/AURA/issues/152)) ([907a0fa](https://github.com/jabrown93/AURA/commit/907a0fa0b8258f809fad538df93a97a6d6c7288d))
* **startup:** allow startup during MediUX outage ([#150](https://github.com/jabrown93/AURA/issues/150)) ([32d36b1](https://github.com/jabrown93/AURA/commit/32d36b1a03eabd2820fe5f896ae1344157fc79d6))

## [2.1.12](https://github.com/jabrown93/AURA/compare/v2.1.11...v2.1.12) (2026-08-31)


### Performance Improvements

* **library:** page home media requests ([#154](https://github.com/jabrown93/AURA/issues/154)) ([5f46cba](https://github.com/jabrown93/AURA/commit/5f46cbad09a6d239fa13209897ad80409115b986))

## [2.1.11](https://github.com/jabrown93/AURA/compare/v2.1.10...v2.1.11) (2026-08-31)


### Bug Fixes

* **deps:** update dependency zod to v4.5.1 ([dbb5cd1](https://github.com/jabrown93/AURA/commit/dbb5cd1eff8ca9ae2e5b87526e546ac44774273a))
* **jobs:** prevent a job from overlapping with itself ([#148](https://github.com/jabrown93/AURA/issues/148)) ([6f924a9](https://github.com/jabrown93/AURA/commit/6f924a93e53f3498d6f53a794a4f2d2f6b974078)), closes [#122](https://github.com/jabrown93/AURA/issues/122)

## [2.1.10](https://github.com/jabrown93/AURA/compare/v2.1.9...v2.1.10) (2026-08-31)


### Bug Fixes

* **database:** fail startup on migration error and on a newer schema ([#146](https://github.com/jabrown93/AURA/issues/146)) ([fa98d0d](https://github.com/jabrown93/AURA/commit/fa98d0d6bf576400f48f072d43b54caaf78e4cc4)), closes [#130](https://github.com/jabrown93/AURA/issues/130) [#131](https://github.com/jabrown93/AURA/issues/131)
* **download-queue:** guard LatestInfo with a mutex ([#147](https://github.com/jabrown93/AURA/issues/147)) ([014941c](https://github.com/jabrown93/AURA/commit/014941c6b12f5956de5646bfa934ccbab28bfbf3)), closes [#123](https://github.com/jabrown93/AURA/issues/123)

## [2.1.9](https://github.com/jabrown93/AURA/compare/v2.1.8...v2.1.9) (2026-08-31)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.35.0 ([8aab846](https://github.com/jabrown93/AURA/commit/8aab846ba4bd02aabc41c2745d2850f507f74b1d))

## [2.1.8](https://github.com/jabrown93/AURA/compare/v2.1.7...v2.1.8) (2026-08-31)


### Bug Fixes

* **database:** detach cache refresh goroutine from the request context ([#143](https://github.com/jabrown93/AURA/issues/143)) ([8535f64](https://github.com/jabrown93/AURA/commit/8535f64416f64d50739a8f65e8d6d2a44d9f631b))

## [2.1.7](https://github.com/jabrown93/AURA/compare/v2.1.6...v2.1.7) (2026-08-31)


### Bug Fixes

* **auto-download:** gate season posters on season number ([#142](https://github.com/jabrown93/AURA/issues/142)) ([04c1c69](https://github.com/jabrown93/AURA/commit/04c1c69ea679db6374ba582cc6938160881c7844)), closes [#118](https://github.com/jabrown93/AURA/issues/118)
* **frontend:** normalize poster sets in saved-sets table and fix overlap check ([#141](https://github.com/jabrown93/AURA/issues/141)) ([0e53ed4](https://github.com/jabrown93/AURA/commit/0e53ed452fd80759b1198003335d2bf42727c32f))
* **jobs:** guard manualPrevRun write with the scheduler mutex ([#140](https://github.com/jabrown93/AURA/issues/140)) ([d9126fc](https://github.com/jabrown93/AURA/commit/d9126fc83dc36182c2accc8e6a3ffe45c232def2)), closes [#120](https://github.com/jabrown93/AURA/issues/120)
* wave 2 trivials — queue panic, dropped re-apply log, uncancellable HTTP requests ([#144](https://github.com/jabrown93/AURA/issues/144)) ([c536ec9](https://github.com/jabrown93/AURA/commit/c536ec98e15e6055eb7867d1bf8f88cd4c07e57f))

## [2.1.6](https://github.com/jabrown93/AURA/compare/v2.1.5...v2.1.6) (2026-08-30)


### Bug Fixes

* **deps:** update dependency axios to v1.20.0 ([#135](https://github.com/jabrown93/AURA/issues/135)) ([b4d1949](https://github.com/jabrown93/AURA/commit/b4d194909c3a3cc7d9bd8a5eb2e17a8367159348))
* **deps:** update dependency js-yaml to v5.4.0 ([2664d47](https://github.com/jabrown93/AURA/commit/2664d47454fc6a8aaf1baa8b5510ca5740526345))
* **deps:** update dependency js-yaml to v5.4.1 ([bda82bb](https://github.com/jabrown93/AURA/commit/bda82bb8da30dddc0f7cbb377481a097a89f7d1b))
* **deps:** update dependency lucide-react to v1.34.0 ([a86409a](https://github.com/jabrown93/AURA/commit/a86409a2a989ca2b6143277a7bd13a3a91bca5b6))
* **deps:** update dependency next to v16.3.2 ([0516dba](https://github.com/jabrown93/AURA/commit/0516dbab4e23f23a0408bb221768aae4feaf7c10))
* **deps:** update dependency next to v16.3.3 ([7072576](https://github.com/jabrown93/AURA/commit/70725767dd06cd112fd5b69965118c6e9ea4d7b4))
* **deps:** update dependency react-hook-form to v7.86.0 ([c268be3](https://github.com/jabrown93/AURA/commit/c268be3de25454f0f85f15ee86288225bdf50550))
* **security:** stop leaking third-party credentials through logs and config responses ([#136](https://github.com/jabrown93/AURA/issues/136)) ([d7593dd](https://github.com/jabrown93/AURA/commit/d7593dd6fcf572fc9e02a731a0cef6eba1c319c9))

## [2.1.5](https://github.com/jabrown93/AURA/compare/v2.1.4...v2.1.5) (2026-08-24)


### Bug Fixes

* **deps:** update dependency motion to v13.1.1 ([6e4263f](https://github.com/jabrown93/AURA/commit/6e4263f582d88f6c333f6e1605b64432e6563f5c))
* **deps:** update module github.com/go-chi/chi/v5 to v5.3.2 ([b87379a](https://github.com/jabrown93/AURA/commit/b87379aef87788e68ecade85ac95c0990f28082f))

## [2.1.4](https://github.com/jabrown93/AURA/compare/v2.1.3...v2.1.4) (2026-08-23)


### Bug Fixes

* **docker:** use unversioned alpine DHI tags, move node to 26.7 ([#115](https://github.com/jabrown93/AURA/issues/115)) ([a553879](https://github.com/jabrown93/AURA/commit/a553879f87304074e1327f8cd5773c42f194ae2b))

## [2.1.3](https://github.com/jabrown93/AURA/compare/v2.1.2...v2.1.3) (2026-08-23)


### Bug Fixes

* close x/mod CVEs and unblock the errored pin-dependencies branch ([#114](https://github.com/jabrown93/AURA/issues/114)) ([82edc13](https://github.com/jabrown93/AURA/commit/82edc13718c18d6050b92f2a3977d45acc64ae76))
* **deps:** update dependency @hookform/resolvers to v5.9.0 ([bd84e82](https://github.com/jabrown93/AURA/commit/bd84e8296543277f7bf6f0953626d9a7022bb2a4))
* **deps:** update dependency @hookform/resolvers to v5.9.1 ([b478380](https://github.com/jabrown93/AURA/commit/b478380c1bc563fa10b2c28a4c02f70373011020))
* **deps:** update dependency js-yaml to v5.3.0 ([639a5d3](https://github.com/jabrown93/AURA/commit/639a5d302f42b8f29458dc1773b3e3cb52c37bea))
* **deps:** update dependency lucide-react to v1.32.0 ([d3be390](https://github.com/jabrown93/AURA/commit/d3be390bd1818884fe5d7fcfdbe27b6673d27124))
* **deps:** update dependency lucide-react to v1.33.0 ([dfda445](https://github.com/jabrown93/AURA/commit/dfda44500b0421770b61c2f5389745386fb34b06))
* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.50 ([db96d3e](https://github.com/jabrown93/AURA/commit/db96d3e681887fa15533b076a6e67b5cb2798896))

## [2.1.2](https://github.com/jabrown93/AURA/compare/v2.1.1...v2.1.2) (2026-08-17)


### Bug Fixes

* **deps:** update dependency @hookform/resolvers to v5.8.0 ([d6aac5d](https://github.com/jabrown93/AURA/commit/d6aac5dfb02f6325b75cd6a56af7800be5684328))
* **deps:** update dependency lucide-react to v1.30.0 ([7620103](https://github.com/jabrown93/AURA/commit/76201032db8d4eac8c6fb7733729ad58691788e6))
* **deps:** update dependency lucide-react to v1.31.0 ([16a509b](https://github.com/jabrown93/AURA/commit/16a509bfba0ca35cfb6af9206390adbf96aab134))
* **deps:** update dependency motion to v13.1.0 ([4834c5d](https://github.com/jabrown93/AURA/commit/4834c5db9ffcc81a4a044c2fa7565c9642f647dc))
* **deps:** update dependency next to v16.3.1 ([398dee9](https://github.com/jabrown93/AURA/commit/398dee92f588b5f8c30a30e317c45c50a216668a))
* **deps:** update dependency react-hook-form to v7.85.0 ([0de5fa4](https://github.com/jabrown93/AURA/commit/0de5fa432435e418b501cd8dcd6464d69caf24bd))
* **deps:** update dependency sonner to v2.0.8 ([6e0c6ee](https://github.com/jabrown93/AURA/commit/6e0c6eea9dfd5d8e9965d4b863472b68a674fd69))
* **deps:** update dependency zustand to v5.0.15 ([5afdd64](https://github.com/jabrown93/AURA/commit/5afdd649d4b12e40b6b130a00b4b8f5136c4b064))
* **deps:** update module golang.org/x/crypto to v0.55.0 ([a08ab54](https://github.com/jabrown93/AURA/commit/a08ab54755b513014f8785728b69184fef9dfb11))
* **deps:** update module golang.org/x/text to v0.41.0 ([1eda66d](https://github.com/jabrown93/AURA/commit/1eda66d182eff48beb76873b25f78a22da8ccc83))

## [2.1.1](https://github.com/jabrown93/AURA/compare/v2.1.0...v2.1.1) (2026-08-10)


### Bug Fixes

* **deps:** update dependency @hookform/resolvers to v5.7.1 ([f6be267](https://github.com/jabrown93/AURA/commit/f6be267a44b2bcfae655c42709045fa29b8ea585))
* **deps:** update dependency lucide-react to v1.29.0 ([d9dfcf2](https://github.com/jabrown93/AURA/commit/d9dfcf2c963547054110563934ce36363be504d6))
* **deps:** update dependency motion to v13 ([#111](https://github.com/jabrown93/AURA/issues/111)) ([1f61c83](https://github.com/jabrown93/AURA/commit/1f61c83baf2dbd256350b158987ead5e8859a1bb))
* **deps:** update dependency next to v16.3.0 ([c80543a](https://github.com/jabrown93/AURA/commit/c80543a098ccbd0a9c7c2d8101949c772072e85f))

# [2.1.0](https://github.com/jabrown93/AURA/compare/v2.0.1...v2.1.0) (2026-08-05)


### Bug Fixes

* **deps:** update dependency @hookform/resolvers to v5.6.0 ([d0b4718](https://github.com/jabrown93/AURA/commit/d0b4718247d589b79af119cc2f894daec5e90596))
* **deps:** update dependency js-yaml to v5.2.3 ([c1fb486](https://github.com/jabrown93/AURA/commit/c1fb48633c213713239c83976fb7699a6199725e))
* **deps:** update dependency react-hook-form to v7.84.0 ([06934a3](https://github.com/jabrown93/AURA/commit/06934a3bfb4d6c226be99ae496c19835227ac9d9))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([1213a4f](https://github.com/jabrown93/AURA/commit/1213a4f1e0a6e1daebd2497c6bb5f3efaa63f4ca))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([0227ac2](https://github.com/jabrown93/AURA/commit/0227ac2840df8f9ece681e53ed0b0b6871748241))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#103](https://github.com/jabrown93/AURA/issues/103)) ([63804c1](https://github.com/jabrown93/AURA/commit/63804c14f7990964a6083e76fc228c104c41af51))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#104](https://github.com/jabrown93/AURA/issues/104)) ([d3a3f3e](https://github.com/jabrown93/AURA/commit/d3a3f3ed7121f57587ae892f46b2dc60a8b871d5))


### Features

* serve HTTPS with user-provided TLS cert and key ([#109](https://github.com/jabrown93/AURA/issues/109)) ([e3cf1c5](https://github.com/jabrown93/AURA/commit/e3cf1c5e88ec46a85eddfda22afc1e7c4f718cad))

## [2.0.1](https://github.com/jabrown93/AURA/compare/v2.0.0...v2.0.1) (2026-08-03)


### Bug Fixes

* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#82](https://github.com/jabrown93/AURA/issues/82)) ([caebb9e](https://github.com/jabrown93/AURA/commit/caebb9e7a5812af6506f311b9164d2e3210c373b))
* **frontend:** enable import-x baseline rules ([#102](https://github.com/jabrown93/AURA/issues/102)) ([008eea3](https://github.com/jabrown93/AURA/commit/008eea3ad388be6d4f104c096d3ea0dedddd1f78))

# [2.0.0](https://github.com/jabrown93/AURA/compare/v1.9.1...v2.0.0) (2026-08-03)


### Bug Fixes

* **deps:** update module go.yaml.in/yaml/v3 to v3.0.5 ([f23403c](https://github.com/jabrown93/AURA/commit/f23403ce164105f203eac4afab308745620cebea))


### chore

* **deps:** migrate job scheduler from robfig/cron to gocron/v2 ([#101](https://github.com/jabrown93/AURA/issues/101)) ([4e86b1e](https://github.com/jabrown93/AURA/commit/4e86b1ecb08ca3267b239198d8a155a77b6c1e76)), closes [backend/config/validate.go#ValidateCron](https://github.com/backend/config/validate.go/issues/ValidateCron)


### BREAKING CHANGES

* **deps:** JobInfo.ID moves from int (robfig's sequential entry ID) to
a string-serialized UUID (gocron's job ID type), changing the shape of
GET /api/jobs and the job_id param expected on POST /api/jobs. Swagger docs
regenerated to reflect it. Frontend types updated to match
(frontend/src/services/jobs/{get,run}.ts); frontend/src/app/jobs/page.tsx
needed no changes since it only passes job.id through opaquely.

All 9 job registrations use gocron.CronJob(spec, false) to match the existing
5-field cron specs. Added backend/jobs/cron_spec_test.go asserting each
spec's computed next-run matches robfig/cron's own ParseStandard semantics --
note the test doc comment explains why this specific check can't actually
distinguish withSeconds=false from true for these 5-field literals (gocron's
SecondOptional-based parser auto-detects field count either way); false is
still used for clarity and consistency with validate.go.

The pre-existing unused job_id query param on TriggerJob (routing/jobs/run.go)
was left as-is; not touched by this migration.

This diff was authored by an AI agent (Claude Code) on behalf of @jabrown93.

Claude-Session: https://claude.ai/code/session_011YS4q3pPBvYB5pFJcNv2Ju

## [1.9.1](https://github.com/jabrown93/AURA/compare/v1.9.0...v1.9.1) (2026-08-03)


### Bug Fixes

* **deps:** pin dependencies ([daa7152](https://github.com/jabrown93/AURA/commit/daa71525b286a0a98b658d8a7798d03f3ee57e76))
* **deps:** update dependency axios to v1.19.0 ([c832a4a](https://github.com/jabrown93/AURA/commit/c832a4a1a4ee1f25147276a1119374cbcfe004a4))
* **deps:** update dependency lucide-react to v1.28.0 ([c733700](https://github.com/jabrown93/AURA/commit/c7337004ce3054f5d827548bf9e0aec1f4abdb0b))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([c521f4d](https://github.com/jabrown93/AURA/commit/c521f4d0a6b5aed807fd2007ba171346562b07b0))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([26f1b89](https://github.com/jabrown93/AURA/commit/26f1b897c744a482f60dc1c92b7e589d00143632))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([756064c](https://github.com/jabrown93/AURA/commit/756064c8cdff1f6e73f1013d57f8e77f21eb55fc))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([a4b2bec](https://github.com/jabrown93/AURA/commit/a4b2becfc7d5da63939185d3a698717da40cd2a5))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([6040d9d](https://github.com/jabrown93/AURA/commit/6040d9de6f0fc5d4203ea058fbe8e3cafde51b1f))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([fe75f55](https://github.com/jabrown93/AURA/commit/fe75f554b1c5448aaf6ab5de4630ff8dc770ac74))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([b2f8152](https://github.com/jabrown93/AURA/commit/b2f8152b4f7e74805684d1c96932b1dbdf281f50))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.2.0 ([e10dab5](https://github.com/jabrown93/AURA/commit/e10dab53fb7f7f991b87e1b8939d4fe0b0baae38))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#74](https://github.com/jabrown93/AURA/issues/74)) ([9b36b52](https://github.com/jabrown93/AURA/commit/9b36b520d5bcda9a85bfb5367675068d289c63d9))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#75](https://github.com/jabrown93/AURA/issues/75)) ([1c28fcc](https://github.com/jabrown93/AURA/commit/1c28fcc2424c2386616ea91403a6270df36bbc32))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#76](https://github.com/jabrown93/AURA/issues/76)) ([332ebaa](https://github.com/jabrown93/AURA/commit/332ebaa9653da9c328a10a0939df2eceb1d0f3e4))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#77](https://github.com/jabrown93/AURA/issues/77)) ([d97b53d](https://github.com/jabrown93/AURA/commit/d97b53dade1c98d4d2d43cc7d41548da8f46d828))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#78](https://github.com/jabrown93/AURA/issues/78)) ([75e3bc2](https://github.com/jabrown93/AURA/commit/75e3bc258355209f5a82ed5b8db25a9353302bcf))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#79](https://github.com/jabrown93/AURA/issues/79)) ([e172b33](https://github.com/jabrown93/AURA/commit/e172b33808d4729092a596e523e7f4edea54a56d))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#80](https://github.com/jabrown93/AURA/issues/80)) ([02b0c81](https://github.com/jabrown93/AURA/commit/02b0c81f55768b57eaa8330977ac8e68a7412c3d))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v4 ([#81](https://github.com/jabrown93/AURA/issues/81)) ([15f7b05](https://github.com/jabrown93/AURA/commit/15f7b0568c58b1450cdf15432cf293367b3f0b50))
* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.49 ([51d93f6](https://github.com/jabrown93/AURA/commit/51d93f63f963bf4dd9cb855bff0d06112e4fd90c))

# [1.9.0](https://github.com/jabrown93/AURA/compare/v1.8.0...v1.9.0) (2026-08-01)


### Features

* **auth:** add OIDC sign-in to the UI and docs ([#73](https://github.com/jabrown93/AURA/issues/73)) ([dee1931](https://github.com/jabrown93/AURA/commit/dee19314395d43bed6ec77439eba2e0079079cb8))

# [1.8.0](https://github.com/jabrown93/AURA/compare/v1.7.6...v1.8.0) (2026-08-01)


### Features

* **auth:** carry sessions in an HttpOnly cookie ([#71](https://github.com/jabrown93/AURA/issues/71)) ([057eb38](https://github.com/jabrown93/AURA/commit/057eb38fae2240b242e7244aa83c448593a7349c)), closes [#72](https://github.com/jabrown93/AURA/issues/72)

## [1.7.6](https://github.com/jabrown93/AURA/compare/v1.7.5...v1.7.6) (2026-07-31)


### Bug Fixes

* **deps:** update dependency @hookform/resolvers to v5.4.1 ([#69](https://github.com/jabrown93/AURA/issues/69)) ([07b9e3a](https://github.com/jabrown93/AURA/commit/07b9e3a9f860d6546e89509b7988439e36b084e0))
* **deps:** update dependency lucide-react to v1.27.0 ([d52225a](https://github.com/jabrown93/AURA/commit/d52225adb4051f374ca4ac4b10e5b93f2fed96c1))
* **deps:** update dependency motion to v12.43.0 ([24a1914](https://github.com/jabrown93/AURA/commit/24a1914ad1655f2c1f5f61565f35a670adaa0e74))
* **deps:** update dependency next to v16.2.12 ([4189e51](https://github.com/jabrown93/AURA/commit/4189e518fabcf517b8f8905ad2404996a8595968))
* **deps:** update dependency react-hook-form to v7.83.0 ([18284cc](https://github.com/jabrown93/AURA/commit/18284cc3211953deab66ad3c36d91e0af3651261))
* **deps:** update radix-ui-primitives monorepo ([618ed22](https://github.com/jabrown93/AURA/commit/618ed222eedb2a36b784ba8939849cb76fd58cbe))
* **deps:** update radix-ui-primitives monorepo ([d324be5](https://github.com/jabrown93/AURA/commit/d324be5b25734654ccb572ec7cf874bf62dc9616))
* **license:** ship the MIT notice in the published image ([#70](https://github.com/jabrown93/AURA/issues/70)) ([a04f0a1](https://github.com/jabrown93/AURA/commit/a04f0a1f4e4bc7f3b096a3ac40e5b4ec549d56b1))

## [1.7.5](https://github.com/jabrown93/AURA/compare/v1.7.4...v1.7.5) (2026-07-27)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.26.0 ([d0b2c40](https://github.com/jabrown93/AURA/commit/d0b2c402beb2662b21444b0a2faeddf77548b286))
* **deps:** update radix-ui-primitives monorepo ([02a77c0](https://github.com/jabrown93/AURA/commit/02a77c08141d0f0798279f38edd3302c05531729))

## [1.7.4](https://github.com/jabrown93/AURA/compare/v1.7.3...v1.7.4) (2026-07-25)


### Bug Fixes

* **deps:** update dependency next to v16.2.11 [security] ([366fc4b](https://github.com/jabrown93/AURA/commit/366fc4b3bc0c442989434aa66f9e24cec26520c3))
* **deps:** update dependency react to v19.2.8 ([1e872ce](https://github.com/jabrown93/AURA/commit/1e872ce458da271dca8fc0e0db1c872d66362c37))
* **deps:** update dependency react-dom to v19.2.8 ([#66](https://github.com/jabrown93/AURA/issues/66)) ([f8a3a09](https://github.com/jabrown93/AURA/commit/f8a3a098794abb59aaf541e2bdca0f24f274e592))
* **deps:** update dependency react-hook-form to v7.82.0 ([7610477](https://github.com/jabrown93/AURA/commit/76104779c9e679547b0075c495b0dd6941c3a017))
* **deps:** update radix-ui-primitives monorepo ([ee4314e](https://github.com/jabrown93/AURA/commit/ee4314e4594d033f395921d7e9c568d7209405c3))
* **security:** update dependency js-yaml to v5.2.2 [security] ([#67](https://github.com/jabrown93/AURA/issues/67)) ([bedd29e](https://github.com/jabrown93/AURA/commit/bedd29e17b1f7709cc1e9ce4bddc95fa1e70f536))

## [1.7.3](https://github.com/jabrown93/AURA/compare/v1.7.2...v1.7.3) (2026-07-20)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.25.0 ([462ca5f](https://github.com/jabrown93/AURA/commit/462ca5f2771fda29cf25dbb8757c2e8d5f839c48))

## [1.7.2](https://github.com/jabrown93/AURA/compare/v1.7.1...v1.7.2) (2026-07-17)


### Bug Fixes

* **workflows:** use client-id instead of deprecated app-id ([#59](https://github.com/jabrown93/AURA/issues/59)) ([31e2438](https://github.com/jabrown93/AURA/commit/31e2438d29b53a84697135907449c7a892bccf65))

## [1.7.1](https://github.com/jabrown93/AURA/compare/v1.7.0...v1.7.1) (2026-07-17)


### Bug Fixes

* **security:** bind masked-token restoration to destination URL ([#58](https://github.com/jabrown93/AURA/issues/58)) ([1cca33d](https://github.com/jabrown93/AURA/commit/1cca33dde97f6aeead33bc57eb7376365ad2f79a))

# [1.7.0](https://github.com/jabrown93/AURA/compare/v1.6.4...v1.7.0) (2026-07-15)


### Features

* **download:** force-preload missing episodes as Kometa assets ([#55](https://github.com/jabrown93/AURA/issues/55)) ([a5f4a8e](https://github.com/jabrown93/AURA/commit/a5f4a8e6ee96bd755493f18609db4e150eea0bb1))

## [1.6.4](https://github.com/jabrown93/AURA/compare/v1.6.3...v1.6.4) (2026-07-14)


### Bug Fixes

* **plex:** resolve HAMA/anime items via legacy GUIDs + AniDB mapping ([#53](https://github.com/jabrown93/AURA/issues/53)) ([009ad85](https://github.com/jabrown93/AURA/commit/009ad85f231d8d22b49ce799053dd148645422ba))

## [1.6.3](https://github.com/jabrown93/AURA/compare/v1.6.2...v1.6.3) (2026-07-13)

## [1.6.2](https://github.com/jabrown93/AURA/compare/v1.6.1...v1.6.2) (2026-07-13)


### Bug Fixes

* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.48 ([070041b](https://github.com/jabrown93/AURA/commit/070041b47b8d9446acc5f4c3970c4d674fd11b0d))

## [1.6.1](https://github.com/jabrown93/AURA/compare/v1.6.0...v1.6.1) (2026-07-12)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.24.0 ([6551bf4](https://github.com/jabrown93/AURA/commit/6551bf415b82f1f8c8498dd5a83c677e428c9139))

# [1.6.0](https://github.com/jabrown93/AURA/compare/v1.5.0...v1.6.0) (2026-07-12)


### Bug Fixes

* **download:** skip specials poster when season 0 is missing from the media server ([#49](https://github.com/jabrown93/AURA/issues/49)) ([404ce61](https://github.com/jabrown93/AURA/commit/404ce61aec80180eadd9a260ff1eb621cc9ee0ac))


### Features

* **autodownload:** apply collection set posters immediately when a movie is added ([#50](https://github.com/jabrown93/AURA/issues/50)) ([e8ef3bf](https://github.com/jabrown93/AURA/commit/e8ef3bf9ca51fdab57bc7a8c0e182b98f58b2edb))

# [1.5.0](https://github.com/jabrown93/AURA/compare/v1.4.9...v1.5.0) (2026-07-11)


### Bug Fixes

* **download-queue:** re-resolve stale rating keys by TMDB before processing ([#47](https://github.com/jabrown93/AURA/issues/47)) ([6f708c1](https://github.com/jabrown93/AURA/commit/6f708c1292a909f06996491edbe126786390eaab))


### Features

* **download:** default popups to queue + add collection queue support ([#45](https://github.com/jabrown93/AURA/issues/45)) ([b1f89f4](https://github.com/jabrown93/AURA/commit/b1f89f46fe5460ef7d92da8388348d8c928c755d))

## [1.4.9](https://github.com/jabrown93/AURA/compare/v1.4.8...v1.4.9) (2026-07-08)


### Bug Fixes

* **deps:** update module golang.org/x/text to v0.40.0 ([9ed721a](https://github.com/jabrown93/AURA/commit/9ed721ab09737fabbc8978da8bcd9bd44bb64ff7))

## [1.4.8](https://github.com/jabrown93/AURA/compare/v1.4.7...v1.4.8) (2026-07-08)


### Bug Fixes

* **deps:** update dependency react-hook-form to v7.81.0 ([e2319d8](https://github.com/jabrown93/AURA/commit/e2319d8ec86b0ba55a561831a830c4f68fbedf7e))

## [1.4.7](https://github.com/jabrown93/AURA/compare/v1.4.6...v1.4.7) (2026-07-07)


### Bug Fixes

* **deps:** update dependency react-icons to v5.7.0 ([a57bf4f](https://github.com/jabrown93/AURA/commit/a57bf4f7ce442bb635d33cace6fbdbdf016c1755))
* **deps:** update dependency tailwind-merge to v3.6.0 ([5ef2b2d](https://github.com/jabrown93/AURA/commit/5ef2b2d81db09ae9def8d827b650bafce3e8b9db))
* **deps:** update dependency zod to v4.4.3 ([b589a84](https://github.com/jabrown93/AURA/commit/b589a84a80984f2f1d16952c3298e09489922fc4))

## [1.4.6](https://github.com/jabrown93/AURA/compare/v1.4.5...v1.4.6) (2026-07-07)


### Bug Fixes

* **deps:** update dependency react-hook-form to v7.80.0 ([a3daa21](https://github.com/jabrown93/AURA/commit/a3daa21229a5446e0c0a03ff312636891e8d4d48))

## [1.4.5](https://github.com/jabrown93/AURA/compare/v1.4.4...v1.4.5) (2026-07-07)


### Bug Fixes

* **deps:** update dependency motion to v12.42.2 ([ac754bb](https://github.com/jabrown93/AURA/commit/ac754bb4ef4ff67faacdc7129ec716256f701891))

## [1.4.4](https://github.com/jabrown93/AURA/compare/v1.4.3...v1.4.4) (2026-07-07)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.23.0 ([13c6db7](https://github.com/jabrown93/AURA/commit/13c6db74099b6144b79253d98fe8aa61d3593fe6))

## [1.4.3](https://github.com/jabrown93/AURA/compare/v1.4.2...v1.4.3) (2026-07-07)


### Bug Fixes

* **deps:** update dependency cronstrue to v3.24.0 ([b68ffb1](https://github.com/jabrown93/AURA/commit/b68ffb1c302eff00edad7cf5c6182f8d817237a6))

## [1.4.2](https://github.com/jabrown93/AURA/compare/v1.4.1...v1.4.2) (2026-07-07)


### Bug Fixes

* **deps:** update dependency axios to v1.18.1 ([c66ca22](https://github.com/jabrown93/AURA/commit/c66ca22a5366c5e2a2ea71acbf5748ad0524f781))

## [1.4.1](https://github.com/jabrown93/AURA/compare/v1.4.0...v1.4.1) (2026-07-07)


### Bug Fixes

* **startup:** retry preflight so a boot-time media-server outage self-heals ([#41](https://github.com/jabrown93/AURA/issues/41)) ([f0e0599](https://github.com/jabrown93/AURA/commit/f0e0599cbfb2f7d6b586a0fcae372cded7861ba1))

# [1.4.0](https://github.com/jabrown93/AURA/compare/v1.3.0...v1.4.0) (2026-07-07)


### Features

* **kometa:** per-library asset subfolders ([#43](https://github.com/jabrown93/AURA/issues/43)) ([aece13d](https://github.com/jabrown93/AURA/commit/aece13d730518f7589fcf21956c38a44eb2dc885))

# [1.3.0](https://github.com/jabrown93/AURA/compare/v1.2.1...v1.3.0) (2026-07-07)


### Features

* **scripts:** add in-place Kometa asset directory normalizer ([#42](https://github.com/jabrown93/AURA/issues/42)) ([5c9dea3](https://github.com/jabrown93/AURA/commit/5c9dea32564e742724d1d618d769215cc0a71970))

## [1.2.1](https://github.com/jabrown93/AURA/compare/v1.2.0...v1.2.1) (2026-07-07)


### Bug Fixes

* **deps:** update dependency @hookform/resolvers to v5.4.0 ([694a541](https://github.com/jabrown93/AURA/commit/694a5418e0a443a8e7c37e5392b7e588216545f0))
* **deps:** update radix-ui-primitives monorepo ([#40](https://github.com/jabrown93/AURA/issues/40)) ([25098ef](https://github.com/jabrown93/AURA/commit/25098eff47c4b3c0609511ee6d393b8b3cb17929))

# [1.2.0](https://github.com/jabrown93/AURA/compare/v1.1.6...v1.2.0) (2026-07-07)


### Features

* **kometa:** save assets via Sonarr/Radarr when media-server lookup fails ([#39](https://github.com/jabrown93/AURA/issues/39)) ([3648e91](https://github.com/jabrown93/AURA/commit/3648e91bf4a3e96efb7a60375c6183e7415f0bcc))

## [1.1.6](https://github.com/jabrown93/AURA/compare/v1.1.5...v1.1.6) (2026-07-07)


### Bug Fixes

* **deps:** update react monorepo to v19.2.7 ([27e889b](https://github.com/jabrown93/AURA/commit/27e889bc5c45f20bfeb86f903c8ddbfc2777d016))

## [1.1.5](https://github.com/jabrown93/AURA/compare/v1.1.4...v1.1.5) (2026-07-06)


### Bug Fixes

* **deps:** update radix-ui-primitives monorepo ([9435191](https://github.com/jabrown93/AURA/commit/9435191e43aaff63b3af123d8dbec4b35e4841a7))

## [1.1.4](https://github.com/jabrown93/AURA/compare/v1.1.3...v1.1.4) (2026-07-06)


### Bug Fixes

* **deps:** update dependency zustand to v5.0.14 ([bd940f1](https://github.com/jabrown93/AURA/commit/bd940f1816fde614f2d12e88e66cc05cbba471ab))

## [1.1.3](https://github.com/jabrown93/AURA/compare/v1.1.2...v1.1.3) (2026-07-06)


### Bug Fixes

* **deps:** update dependency axios to v1.16.0 [security] ([#38](https://github.com/jabrown93/AURA/issues/38)) ([5442efe](https://github.com/jabrown93/AURA/commit/5442efe258951c9af3bf7604039c2e58d4a8b946))

## [1.1.2](https://github.com/jabrown93/AURA/compare/v1.1.1...v1.1.2) (2026-07-06)


### Bug Fixes

* **deps:** migrate to js-yaml v5 ([#37](https://github.com/jabrown93/AURA/issues/37)) ([02a0a2f](https://github.com/jabrown93/AURA/commit/02a0a2f47c17ee643c85fe482443425e2e73e384))

## [1.1.1](https://github.com/jabrown93/AURA/compare/v1.1.0...v1.1.1) (2026-07-06)


### Bug Fixes

* **deps:** drop dead go-chi/chi v1 and http-swagger v1 ([#36](https://github.com/jabrown93/AURA/issues/36)) ([5f41ad9](https://github.com/jabrown93/AURA/commit/5f41ad96843ef0f795df2b0bf6ac7f79c1d3822f)), closes [#25](https://github.com/jabrown93/AURA/issues/25) [#29](https://github.com/jabrown93/AURA/issues/29) [#25](https://github.com/jabrown93/AURA/issues/25)

# [1.1.0](https://github.com/jabrown93/AURA/compare/v1.0.5...v1.1.0) (2026-07-06)


### Bug Fixes

* **deps:** update module github.com/go-chi/chi/v5 to v5.3.1 ([22eba42](https://github.com/jabrown93/AURA/commit/22eba424debaf9b2dafe9e311c918de96dd7cac5))
* **deps:** update module github.com/rs/zerolog to v1.35.1 ([bdf5fc1](https://github.com/jabrown93/AURA/commit/bdf5fc11133db7b855728ab7db273ae74ea3721f))
* **deps:** update module github.com/swaggo/http-swagger to v2 ([#26](https://github.com/jabrown93/AURA/issues/26)) ([c0e10f9](https://github.com/jabrown93/AURA/commit/c0e10f9e32730ea7eb1e3c3140e6ef59cc7bb663))
* **deps:** update module golang.org/x/text to v0.38.0 ([e5a0697](https://github.com/jabrown93/AURA/commit/e5a069700c8ff6c05dcee9a44d8f744ca4ab62f3))
* **deps:** update module golang.org/x/text to v0.39.0 ([a91aecc](https://github.com/jabrown93/AURA/commit/a91aecc5bee40c6d06e2138438ee058debc07e48))
* **plex:** remove Overlay label on WebSocket auto-reapply ([#30](https://github.com/jabrown93/AURA/issues/30)) ([1498f02](https://github.com/jabrown93/AURA/commit/1498f02356999a251cc266a0b31e90844e844503))
* **scripts:** exclude Plex auto-generated -thumb.jpg from kometa migration ([#31](https://github.com/jabrown93/AURA/issues/31)) ([e443e11](https://github.com/jabrown93/AURA/commit/e443e11d5091fbfafaf38ed797b88ad908161342))


### Features

* **download-queue:** bulk select/retry/delete for error entries ([#32](https://github.com/jabrown93/AURA/issues/32)) ([d3721cb](https://github.com/jabrown93/AURA/commit/d3721cb7e0cdb3870b0c3ee3ebc57a704eb65f9a)), closes [#35](https://github.com/jabrown93/AURA/issues/35)

## [1.0.5](https://github.com/jabrown93/AURA/compare/v1.0.4...v1.0.5) (2026-07-04)


### Bug Fixes

* **deps:** update module github.com/swaggo/http-swagger to v2 ([#23](https://github.com/jabrown93/AURA/issues/23)) ([090f641](https://github.com/jabrown93/AURA/commit/090f6413e018fbef1088f9083eb2c996c2c57d74))

## [1.0.4](https://github.com/jabrown93/AURA/compare/v1.0.3...v1.0.4) (2026-07-04)


### Bug Fixes

* **deps:** update module github.com/go-chi/chi to v5 ([#24](https://github.com/jabrown93/AURA/issues/24)) ([e224ec4](https://github.com/jabrown93/AURA/commit/e224ec44b301a6d1d7238acc4a6a2e3713c7ed96))

## [1.0.3](https://github.com/jabrown93/AURA/compare/v1.0.2...v1.0.3) (2026-07-04)


### Bug Fixes

* **deps:** update module github.com/go-chi/chi to v5 ([#22](https://github.com/jabrown93/AURA/issues/22)) ([5117390](https://github.com/jabrown93/AURA/commit/5117390ea6a5c06167991a2053a2455b09952d5e))

## [1.0.2](https://github.com/jabrown93/AURA/compare/v1.0.1...v1.0.2) (2026-07-04)


### Bug Fixes

* **deps:** update dependency lucide-react to v1 ([#21](https://github.com/jabrown93/AURA/issues/21)) ([d797bed](https://github.com/jabrown93/AURA/commit/d797bed6fa06648a54a7666a27bb72470042fb28))

## [1.0.1](https://github.com/jabrown93/AURA/compare/v1.0.0...v1.0.1) (2026-07-04)


### Bug Fixes

* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.47 ([63f2fda](https://github.com/jabrown93/AURA/commit/63f2fda18c4a7a319e895da1a20cfde6026a96b6))

# 1.0.0 (2026-07-04)


### Bug Fixes

* add .secrets to .dockerignore to prevent sensitive files from being copied ([eb13f6b](https://github.com/jabrown93/AURA/commit/eb13f6bc3f1116dca651ce4d1a844f17e8e7a3dd))
* add .secrets to .gitignore to prevent sensitive files from being tracked ([31500cd](https://github.com/jabrown93/AURA/commit/31500cdd64c3a4f2c9bd62090ef3ff8c939451c4))
* add @radix-ui/react-separator dependency to package.json and package-lock.json ([b906570](https://github.com/jabrown93/AURA/commit/b9065701e620ac74874d0f166b922273d337b5d4))
* add backend/tmp to .gitignore to prevent tracking of temporary files ([6a99472](https://github.com/jabrown93/AURA/commit/6a9947234faed9107ba8ef7950c0bddd19f4fdcd))
* add cache-busting query parameter to poster image URL in MediaItemDetails ([8ec26ef](https://github.com/jabrown93/AURA/commit/8ec26efdddd949a638d47c882850e62d6c3ba6f0))
* add caching mechanism for media item retrieval in AutoDownload_GetLatestMediaItemAndCheckForRatingKeyChanges ([32f4869](https://github.com/jabrown93/AURA/commit/32f4869989e53d9d7fc8296d74d2b3544808b5a5))
* add call to GetAllLibrarySectionsAndItems in CheckAllItems function ([bffa1b5](https://github.com/jabrown93/AURA/commit/bffa1b5b88455d44cbffab4828252b9d3cb1104a))
* add clear search button to search bar input ([e5bbe38](https://github.com/jabrown93/AURA/commit/e5bbe38b80c5bca77ca889c639450239422ee4e6))
* add collectionItem filter to DynamicSearch component ([397339f](https://github.com/jabrown93/AURA/commit/397339f1a225848dd127c7515dc8c9177bf5b760))
* add cursor pointer to various components for improved user interaction ([ebf7061](https://github.com/jabrown93/AURA/commit/ebf70616e3635f7a699c1991c03e58831c45ad56))
* add debug log for skipped poster updates in CheckForUpdatesToPosters function ([aa08efe](https://github.com/jabrown93/AURA/commit/aa08efe3d53432323acfa6ef5ab029b1dff45150))
* add debug logging for UserID initialization in media server ([2d58835](https://github.com/jabrown93/AURA/commit/2d588350475e86f50906cecede6168ca38d20c43))
* add docker_local_build.sh to .dockerignore and .gitignore to prevent copying ([eb74a3d](https://github.com/jabrown93/AURA/commit/eb74a3d33265e818e413ea8125fc7ff7db3465e4))
* add docker-compose.beta.yml to .gitignore ([7061d01](https://github.com/jabrown93/AURA/commit/7061d01a715dd752b915aa7b858e3c8653b9b04e))
* add download functionality and image info display for mediux images on double click ([34d2858](https://github.com/jabrown93/AURA/commit/34d28585e4143cecfa7a09856edfef74899d8a0b))
* add error handling for non-200 status codes in MediUX image retrieval ([1fd5df9](https://github.com/jabrown93/AURA/commit/1fd5df943e265d6b560212cb09140cc5494ffb25))
* add error message when no posters are found ([ff973de](https://github.com/jabrown93/AURA/commit/ff973de62e15be52a2671ea00618d922a7835ee3))
* add example annotations to LogErrorInfo fields for improved documentation ([5c88605](https://github.com/jabrown93/AURA/commit/5c88605e3ff725ede024249cf404d0c540cf4bfc))
* add frontend/run_frontend to .gitignore ([099f522](https://github.com/jabrown93/AURA/commit/099f522ecdd32b2e8633e33300f06eeb882b38b9))
* add hasEpisodeAddedAt prop and logic for filtering by new episodes ([da564df](https://github.com/jabrown93/AURA/commit/da564df9879b10e694ca33857c9318ffb8705f7d))
* add idb dependency for improved IndexedDB support ([9c73a9b](https://github.com/jabrown93/AURA/commit/9c73a9b38198fc84bb5f53b9d517fc8b12c23689))
* add includedItems and matchedToItem props to carousel and display components ([79035ec](https://github.com/jabrown93/AURA/commit/79035ec5f1b4eedb771bf421aab610dd69a642b7))
* add includedItems and matchedToItem props to UserSetPage image components ([100f8ac](https://github.com/jabrown93/AURA/commit/100f8acce6215e01567badaa67b194ae14170dd9))
* add key prop for iterator ([6af19e7](https://github.com/jabrown93/AURA/commit/6af19e701ed598ef214dc71cc52f9550550e32ee))
* add key prop to Card component in HomeMediaItemCard for list rendering ([f247f4b](https://github.com/jabrown93/AURA/commit/f247f4b9168ffeeccc424f07909e17c88e51360b))
* add LibraryTitle to MediaItem and make optional fields omitempty for better JSON handling ([a7052cb](https://github.com/jabrown93/AURA/commit/a7052cbcaf4bab7bfd957c842b6276a7e7d12006))
* add LibraryTitle to MediaItem for better context in library sections, remove everything not needed for home page ([3361b98](https://github.com/jabrown93/AURA/commit/3361b983bd4018421957f5ae3e891c580d08725f))
* add logging and notification for MediaItems not found in cache during RatingKey checks ([252c914](https://github.com/jabrown93/AURA/commit/252c9149432018dfc7b8ecb3fb2e670ddf389487))
* add logging for successful section fetch in Home component ([58eec9a](https://github.com/jabrown93/AURA/commit/58eec9a04efeb1aa9fe2bf959239e4b0ef113ed8))
* add missing closing brace ([2486b97](https://github.com/jabrown93/AURA/commit/2486b97b1c9023b3196225c02dddf076938eb9da))
* add missing ignores configuration in ESLint setup ([cae3095](https://github.com/jabrown93/AURA/commit/cae3095be861031fdd4ef6977ae9faa9ea91ff17))
* add missing import statements for strings and text packages in load.go ([3b8faea](https://github.com/jabrown93/AURA/commit/3b8faea0173518731d9449b77cc6257dd6c3646a))
* add missing onClick handler to Saved Sets dropdown menu item ([b2e2b7a](https://github.com/jabrown93/AURA/commit/b2e2b7a352b593d45b0a95b1286fd5ea022ea8cf))
* add missing string validation for selectedOptionsByItem in formSchema ([dc7f532](https://github.com/jabrown93/AURA/commit/dc7f53205148b694eb62ffb580610e633da3ab23))
* add modified date handling for image fetching ([e6b19f9](https://github.com/jabrown93/AURA/commit/e6b19f90124ba9e87e51eb1fce66adfd9f9e5e2a))
* add modified date to file properties in LazyCarouselProps ([1ceda98](https://github.com/jabrown93/AURA/commit/1ceda985a2b47248bd9066beebba8a0935c2dcb9))
* add Modified field to File interface in PosterSets ([9ecbe24](https://github.com/jabrown93/AURA/commit/9ecbe245d51fdc24a1f7eb85cce3a39e5c0ba3bd))
* add navigation to author profile on click of set author ([97a3709](https://github.com/jabrown93/AURA/commit/97a3709c27dfe56ad14cb8b7fc4d4f6615899f39))
* add new image type options and enhance type definitions in sets and ui-options ([7e52621](https://github.com/jabrown93/AURA/commit/7e526215c7445d890e54a0e848c54ba2225ed437))
* add nil check for cachedItem.Series in processShowResponse function ([dfd0dac](https://github.com/jabrown93/AURA/commit/dfd0dace81d3a73dcf2c70b6929a620d3c53a9d4))
* add nil checks for Series in media item comparison functions ([ea8fda9](https://github.com/jabrown93/AURA/commit/ea8fda9feba00ee67cf35cebe8f4e7ba20f29d5a))
* add omitempty to TotalSize field in PlexResponse for better JSON handling ([91758e8](https://github.com/jabrown93/AURA/commit/91758e8e009f9754a115b0f437e7d0317bc700f3))
* add optional limit parameter to GetLibrarySectionItems for pagination control ([7d40a1e](https://github.com/jabrown93/AURA/commit/7d40a1ecb4c5fc11a1b13d9146f1ba94ab151ab9))
* add priority attribute to logo image for improved loading performance ([88e7877](https://github.com/jabrown93/AURA/commit/88e78770bc1ead7d9586052db4e0d7324948dab0))
* add priority attribute to MediUX logo image for improved loading performance ([c3129f2](https://github.com/jabrown93/AURA/commit/c3129f23afb74e3d8a1bb6bca78e1521b53b29fb))
* add recovery handling and debug logging to auto download functions ([c12b750](https://github.com/jabrown93/AURA/commit/c12b75049f17377123bcbf711e665f2bb99f2e1e))
* add searchCollectionItems prop to HandleSearch_QueryProps and update API parameters ([d84c9be](https://github.com/jabrown93/AURA/commit/d84c9be5b993b5492b70b1ffa05f0424bfce13da))
* add SetErrorFromInfo method to LogAction for improved error handling ([33fb548](https://github.com/jabrown93/AURA/commit/33fb548509a7bf46cb2c3801f3985a41b2a997a1))
* add setShowOnlyTitlecardSets to dependency array in useEffect for accurate updates ([3115dc1](https://github.com/jabrown93/AURA/commit/3115dc1567f66386be30862c158fa4b72b972472))
* add skeleton loader for image loading state in AssetImage component ([da99b8e](https://github.com/jabrown93/AURA/commit/da99b8e7f521929380e355beff1b90af7da43fd4))
* add Swagger documentation endpoints and improve pagination handling in GetLogContents ([0de99ba](https://github.com/jabrown93/AURA/commit/0de99bacaaf7fb3f0966c588799610028c021841))
* add trace logging for skipped poster sets in auto-download process ([06d56fd](https://github.com/jabrown93/AURA/commit/06d56fd697539998df95acc80980ddc08eebb7db))
* adjust badge text size for better readability in library sections ([e18cd2d](https://github.com/jabrown93/AURA/commit/e18cd2d6a7c1190a046327c56548a2876eb0bddf))
* adjust button positioning for better visibility in JumpToTop component ([d97dbf3](https://github.com/jabrown93/AURA/commit/d97dbf3e7d3bf34de5919ebe16c5343bf510a3ad))
* adjust dimensions and border radius in PlexPosterImage component to avoid cropping ([d25b5a0](https://github.com/jabrown93/AURA/commit/d25b5a0a00f3d6e9a1a481ac07621ae71ffff530))
* adjust layout and spacing in media item details and ratings components ([ea0552a](https://github.com/jabrown93/AURA/commit/ea0552a0bdf51df77ba69513129d245604fcb583))
* Adjust position and styling of database existence indicator in media item card ([b25ab85](https://github.com/jabrown93/AURA/commit/b25ab85c1570577db9171ac7e483800f0767c90d))
* adjust positioning of RefreshButton and remove margin from icon ([03b535b](https://github.com/jabrown93/AURA/commit/03b535b853db160a8505509b9fffa3a98cbf130b))
* adjust poster type handling and HTTP method in setPoster function when SaveImageNextToContent is set to false ([1a5a0f2](https://github.com/jabrown93/AURA/commit/1a5a0f275e0eef0512c9cd4aadc10a35148754a1))
* adjust spacing and dimensions for community rating display and logo ([cb43f10](https://github.com/jabrown93/AURA/commit/cb43f10fafece711c510a92b749e388a1437e983))
* adjust styling for filter auto-download badge to improve readability ([f9feb3b](https://github.com/jabrown93/AURA/commit/f9feb3bf189a9572db119fb395b9289d91766ddb))
* adjust text size and margin for media item titles in CollectionMediaItemsCarousel ([cc6e495](https://github.com/jabrown93/AURA/commit/cc6e4955923ceafac3a4857541e217ed41d9fa6d))
* adjust ViewDensitySlider layout and styling for better alignment ([881673a](https://github.com/jabrown93/AURA/commit/881673a22e36f5dcb5b034c107526b457d6fc8d5))
* Adjust z-index values for Bulk Edit Mode options in Saved Sets page ([a05587c](https://github.com/jabrown93/AURA/commit/a05587c80f989b0ebdfc96a4ee90730098851a69))
* Align badges properly in media item cards and enhance layout ([7b91e92](https://github.com/jabrown93/AURA/commit/7b91e9270400a46ccb7d2522476b1200dd000956))
* append warning for skipped items with invalid collection types and improve string comparison for library title ([5132048](https://github.com/jabrown93/AURA/commit/5132048b544e0f59967d836860433afa82e5a348))
* change button variant to ghost and update class for better styling in SettingsPage ([14b936f](https://github.com/jabrown93/AURA/commit/14b936fb8908459e9104f109ec1edb79f20ff203))
* change cursor style to pointer for database icon in download modal ([bc7bf59](https://github.com/jabrown93/AURA/commit/bc7bf593e83718201a4e61c9318c28785183de81))
* change debug logs to trace level for Mediux API responses ([3c456a2](https://github.com/jabrown93/AURA/commit/3c456a2e643f8bcf8cbc29ff8695c98a4ac34c21))
* change HTTP method from POST to PUT in setPoster function for correct poster setting ([66a0994](https://github.com/jabrown93/AURA/commit/66a0994c664c5184cb0d99a3cae2eb826b6cdc27))
* change log level from ERROR to WARN for unselected library section ([8598b16](https://github.com/jabrown93/AURA/commit/8598b16eb41c2cc6a77ee8ddf263adb2adac8505))
* change to 120 seconds for frontend timeout ([e418326](https://github.com/jabrown93/AURA/commit/e418326ddb75feae38d206a77c9cb3f9606b9505))
* change to new route from rewrite ([747b4a3](https://github.com/jabrown93/AURA/commit/747b4a3d9f3a30d7c6ad29f137c5a85064e9096d))
* change type of extra parameter in Write method to any for flexibility ([ed04ab7](https://github.com/jabrown93/AURA/commit/ed04ab7db411f2b350d400d7304f65932dbd14f8))
* change variable declaration from var to const for clientMessage in PosterSetCarousel ([9d73403](https://github.com/jabrown93/AURA/commit/9d73403001514e36b08c42ca7b900b24e19d37ce))
* change version to 'dev' in main.go ([a59361f](https://github.com/jabrown93/AURA/commit/a59361fec8cdc0b092a4693c01787fa5ccf3ef48))
* changes order of query params for fetching MediUX image ([9f90d63](https://github.com/jabrown93/AURA/commit/9f90d6399af6bfa6fb3001b62b27f269dff80693))
* check status code instead of body length ([9fa222d](https://github.com/jabrown93/AURA/commit/9fa222d45914236aa0b0a0b90148c8689ba16a7a))
* **ci:** drop release notes from the release commit message ([#10](https://github.com/jabrown93/AURA/issues/10)) ([47765ea](https://github.com/jabrown93/AURA/commit/47765ead610efb23a2a7a7719ae26ddd7c9a052e))
* Clarify comment in docker-compose.yml regarding media server container path matching ([7bf4f00](https://github.com/jabrown93/AURA/commit/7bf4f00851a01eb09eebac518cefd4bd7e9a95cd))
* clarify SaveImageNextToContent behavior for Emby, Jellyfin, and Plex ([f6656ac](https://github.com/jabrown93/AURA/commit/f6656ac00cad2e97ef3f92b1e0d8be85211e21e6))
* comment out bulk-fetch logic for latest episode addedAt in show sections (temp) ([be45ef9](https://github.com/jabrown93/AURA/commit/be45ef92f7d9cc892ca72e941abc92b9d9e3691b))
* comment out error handling for non-OK HTTP responses in MakeHTTPRequest function ([2e89d4d](https://github.com/jabrown93/AURA/commit/2e89d4dfa2306eedeea15f2c955a95ebf144ef6f))
* comment out MediUX WebSocket client initialization and auto-download jobs in startup process ([a33ccce](https://github.com/jabrown93/AURA/commit/a33cccea1164f08a44baeeb78cf07a5ac96ee4d8))
* comment out RefreshItemMetadata call in applyImageToMediaItemViaMediuxURL function ([45e4d36](https://github.com/jabrown93/AURA/commit/45e4d3634f713ebb945d899ca2f6b78b5b3379ab))
* consolidate plex response structs ([c126fd3](https://github.com/jabrown93/AURA/commit/c126fd38e0cd4070c84c84441d6d0ff6e4f37d11))
* copy frontend public directory in Dockerfile ([9151cd8](https://github.com/jabrown93/AURA/commit/9151cd89309d1c26fd0d359c77276d7e6086c54f))
* correct .buildx-cache entry in .gitignore ([879b2a7](https://github.com/jabrown93/AURA/commit/879b2a7f05f2a5955a036242b18a0167d5f108a5))
* correct architecture for backend build to amd64 ([831465a](https://github.com/jabrown93/AURA/commit/831465ac71c5098d51d9b47d2dcd37728eee9371))
* Correct casing for MediUX ([3d22b3a](https://github.com/jabrown93/AURA/commit/3d22b3ae5484ff7130922b517ac89e7c7c405d07))
* Correct casing for MediUX ([2bf1f65](https://github.com/jabrown93/AURA/commit/2bf1f653efd517b1cdb85aeb92a06c4cb4597e6c))
* Correct casing of "MediUX" in various locations ([5a5f514](https://github.com/jabrown93/AURA/commit/5a5f514ea058740cae34aa54b96cb4c5fc250698))
* correct config file naming to use config.yaml instead of config.yml ([e718ce5](https://github.com/jabrown93/AURA/commit/e718ce522af00908532d2cc369b99bd27b8b81ca))
* Correct error message property name in recheck status handling ([702474a](https://github.com/jabrown93/AURA/commit/702474a35548409c1d78618e894b179a5016af57))
* correct eslint directive comment formatting in DownloadModal component ([cc95c98](https://github.com/jabrown93/AURA/commit/cc95c983c82eac74f7c09f0f455265914ebbf651))
* correct field name from release_date to first_air_date in GraphQL query ([420f22b](https://github.com/jabrown93/AURA/commit/420f22b53e7f3c60eae61f7c7fda4e46f59f81b4))
* correct fileName formatting for special season poster and title card ([0007a00](https://github.com/jabrown93/AURA/commit/0007a002de39dd79d9a75bbe7f075b1c99aaf70c))
* correct image paths in demo section of documentation ([c7cf4df](https://github.com/jabrown93/AURA/commit/c7cf4df45bfaf978ba31917685f64c3a6299c7a4))
* correct item set type checks in CheckForUpdatesToPosters function ([0067cb5](https://github.com/jabrown93/AURA/commit/0067cb501aeb6fd9c44384ceaddb2bdcc4edf0af))
* correct message formatting in notification body for clarity ([8b969e2](https://github.com/jabrown93/AURA/commit/8b969e26040a86b17f808b434696cf698c73e5c8))
* Correct onboarding routing logic to prevent unnecessary redirects ([1605ea7](https://github.com/jabrown93/AURA/commit/1605ea7ccffea56ab3ab22a35c8bc56d8f26ab62))
* correct path formatting in GitHub Actions workflow ([07f19a3](https://github.com/jabrown93/AURA/commit/07f19a3347b9ede84c15f3fe25c6ea6c21d647bc))
* correct poster type naming in setPoster function ([0a23842](https://github.com/jabrown93/AURA/commit/0a238424f41ffd50eebc44b412ca42b716b8a2be))
* correct property name in GetLibrarySectionOptions_Response interface ([669eb4f](https://github.com/jabrown93/AURA/commit/669eb4f6474fda0ddd171e68dcaed38c4bc382a2))
* correct regex for year filter extraction in searchMediaItems ([8c231de](https://github.com/jabrown93/AURA/commit/8c231dedfb6fe94428e9df15ddc4e58c977214ea))
* Correct season and episode count assignment in FetchItemContent function ([84dbbd0](https://github.com/jabrown93/AURA/commit/84dbbd091bd322fe11230560503432288bc6218a))
* correct season number assignment in episode changes and image asset conversion ([d79904b](https://github.com/jabrown93/AURA/commit/d79904bbd6b4caf4b6f2e32d4edd6f3b6feb00f1))
* correct spelling of "Examples" in Gotify server URL instructions ([85a8058](https://github.com/jabrown93/AURA/commit/85a805870951cc704eda4521ecf77bc88c67ced0))
* Correct syntax for file patterns in .dockerignore ([a4a7943](https://github.com/jabrown93/AURA/commit/a4a794363ca4549efea918faa985e0e532d66581))
* correct TMDB API key check in PrintConfig function ([40dc925](https://github.com/jabrown93/AURA/commit/40dc925d78beee72464211a987de81558bba26d5))
* correct typo in media item notification message template ([ae9913f](https://github.com/jabrown93/AURA/commit/ae9913f5f4014619dea35b001389fce37d587dad))
* correct typo in ModifiedOn field assignment in processFiles function ([7e33af4](https://github.com/jabrown93/AURA/commit/7e33af433b75d3b6c4ff2e9f17d382c917b75f03))
* count only valid episodes in GetMediaItemDetails and skip empty seasons ([994a915](https://github.com/jabrown93/AURA/commit/994a9156e3d4e3651e5db3ee18db1248704f3870))
* decrement total size for items without TMDB ID in GetLibrarySectionItems ([ef67704](https://github.com/jabrown93/AURA/commit/ef677042a1f3b76e281ca48de2b4fcb63d0fc8b7))
* enhance ClearFilesFromFolder function to improve error handling and file removal logic ([1b7128e](https://github.com/jabrown93/AURA/commit/1b7128ec4ae3e68c0b37a2cc116f7c06109bce51))
* enhance download modal label to display asset count for clarity ([29ae8ce](https://github.com/jabrown93/AURA/commit/29ae8cee57d905e74c5f39b72d242f1107125ec3))
* enhance error details in GetAllSets for better debugging ([fabc69b](https://github.com/jabrown93/AURA/commit/fabc69baa399219736823f544727dbb7309e5a4d))
* enhance error handling for Plex server responses in getPosters and setPoster functions ([cb4bc8c](https://github.com/jabrown93/AURA/commit/cb4bc8cce0b9f707d53ad6ccf29455a2fe07751c))
* enhance error handling in fetchAllItemsFromDB function ([5cb1e70](https://github.com/jabrown93/AURA/commit/5cb1e706b0e6fc30a5407116ca2f5b8d33add579))
* Enhance error handling in Mediux API response processing ([992aac3](https://github.com/jabrown93/AURA/commit/992aac3611a3b270a8f22d0a25c8d8543b30331e))
* enhance error logging for missing parameters and parsing issues ([0a79b15](https://github.com/jabrown93/AURA/commit/0a79b15875267c2becd79efda478b8a0d5eb9aed))
* enhance error reporting for JSON decoding in DecodeRequestBodyJSON function ([99f8451](https://github.com/jabrown93/AURA/commit/99f8451a5288022d6f0f7fc1e74ce89fe2a96d72))
* enhance error reporting in DecodeResponseToJSON for JSON decoding issues ([0adc46a](https://github.com/jabrown93/AURA/commit/0adc46a2bf670e2f37982f27fa47b74e1f9f9cad))
* enhance filterIgnored logic to support additional ignored states ([1edbad4](https://github.com/jabrown93/AURA/commit/1edbad49b9d2a62e08f767064526d246f99c27ad))
* enhance image filtering logic in DownloadModal for asset type counts ([c390bfe](https://github.com/jabrown93/AURA/commit/c390bfeb7cb4975465bbd37593052744ad02f423))
* enhance library section handling by adding path retrieval and ensuring unique items in BoxSet responses ([b2ff5fe](https://github.com/jabrown93/AURA/commit/b2ff5fedbe0ca31d373aa2e36222fc00c2b41679))
* enhance LoadYamlConfig for better error handling and logging ([98b21dd](https://github.com/jabrown93/AURA/commit/98b21dd02016dc43f0942ba4e437f5cf9f3ac293))
* enhance log clearing functionality to handle today's log files and improve error responses ([0349a24](https://github.com/jabrown93/AURA/commit/0349a24f36a9c35319a836011eae61e0b7b0cad6))
* enhance logging for database operations to improve error tracking ([ffee9b2](https://github.com/jabrown93/AURA/commit/ffee9b2ef5c80ac842843c5c59cb6f8228ddbd2f))
* enhance logging for image updates by specifying poster image type ([e2128e8](https://github.com/jabrown93/AURA/commit/e2128e85ee08c2a36912263d8e9c362fc1c7a0d9))
* enhance logic for checking updated_at and latest_episode_added_at to ensure valid timestamps ([1ce7089](https://github.com/jabrown93/AURA/commit/1ce708963aa6a603ff041ea358423aa302bb6f63))
* enhance media item change detection and image redownload logic in handleShow function ([c6c46f4](https://github.com/jabrown93/AURA/commit/c6c46f448796e91acdcba3a523f70c8f8a80960c))
* enhance media item fetching and update logic in boxset display components ([9418c19](https://github.com/jabrown93/AURA/commit/9418c19d48c84649aae624bd3f92b9fd9e790e25))
* enhance media item retrieval with retry logic and improved error handling ([3920026](https://github.com/jabrown93/AURA/commit/39200263aff62a36179c17ad81e45681b5ddb6c4))
* enhance MediaServer configuration validation and set default values ([1651e12](https://github.com/jabrown93/AURA/commit/1651e12fdbb31cd5e3be83fa4fa60780fbacc81b))
* enhance section badge interactivity based on selected library section ([ba80178](https://github.com/jabrown93/AURA/commit/ba80178e030087284f82c3a657a124bda08bf5fb))
* enhance styling for bulk edit mode in saved sets components ([23c13db](https://github.com/jabrown93/AURA/commit/23c13db9623a45fb06b1e4eb2a47dc23c4c1916a))
* enhance test notification functionality with default template values ([6405da5](https://github.com/jabrown93/AURA/commit/6405da5c3490925a33e546dac851291f01d124f9))
* enhance update check for saved sets by comparing date_updated with previousDateUpdated ([f407139](https://github.com/jabrown93/AURA/commit/f407139df93358ae2735a5ce8a14570eb7fbfc41))
* enhance URL validation to support docker names and improve error messages ([ca8caf9](https://github.com/jabrown93/AURA/commit/ca8caf9bc64f3e82d9ad16a4521550505507a368))
* ensure auto download function is called only if enabled ([425e516](https://github.com/jabrown93/AURA/commit/425e5162914a4afc652c3216388b00b479713699))
* ensure correct YAML file path handling in SaveToFile function ([773e227](https://github.com/jabrown93/AURA/commit/773e227c83e11c0dbf53b35ba09124b13a83eb59))
* ensure cron tasks start only if auto-download is enabled ([1af4e0b](https://github.com/jabrown93/AURA/commit/1af4e0be305f9de7846a77335bb6bbfdba772471))
* ensure Guids exist before searching for matching TMDB ID ([67c2f2e](https://github.com/jabrown93/AURA/commit/67c2f2ec3f5f3a004c0398223a9f2128f1592187))
* ensure HTML formatting is enabled for Pushover message attachments ([898fa75](https://github.com/jabrown93/AURA/commit/898fa750aff28ca76a139dea7c1b4704be0af695))
* ensure HTML formatting is set for Pushover messages ([3c4290b](https://github.com/jabrown93/AURA/commit/3c4290b3d144637d471e30c303dbbc0c0b64e670))
* Ensure hydration check before routing based on onboarding status ([779e22a](https://github.com/jabrown93/AURA/commit/779e22ab19cbcf107817a9159f817ff613f2151c))
* ensure notifications are sent only when enabled in configuration ([77d02f5](https://github.com/jabrown93/AURA/commit/77d02f525ef47dd0f412384e4c55e04dca83440d))
* ensure qualityParam is reset for manual imports in Mediux_GetImageURL function ([ef0c2cf](https://github.com/jabrown93/AURA/commit/ef0c2cf8b4253c23a30026f67ae639396d7109c2))
* Ensure safe access to possibleActionsPaths when determining mainLabel in LogList ([2bead8b](https://github.com/jabrown93/AURA/commit/2bead8b10bb4fdbbf3e15c84067da1277ad46e69))
* Ensure selectedTypes is an array before checking for inclusion in SavedSetEditModal ([2e3059b](https://github.com/jabrown93/AURA/commit/2e3059b0acf97587d7e3ef59f0ecf6d1efa64e84))
* ensure validation errors for mediaItem and posterFile are handled correctly ([3f87b5f](https://github.com/jabrown93/AURA/commit/3f87b5fdf55d528fdf7de5628f0520d14bc4ee0b))
* exclude selected local posters when retrieving Plex item posters ([5b1f03b](https://github.com/jabrown93/AURA/commit/5b1f03b34caa97542307b31ec62ac6052d9c5cce))
* filter out items not in selected library titles in GetMovieCollectionChildrenItems ([adada34](https://github.com/jabrown93/AURA/commit/adada34333fed576c55750d3a6c5e24aae28a7f0))
* filtering on user page ([f0505bd](https://github.com/jabrown93/AURA/commit/f0505bd2e30481b024c4b1521352b440f4f6aefe))
* fix formatting with prettier ([f43a437](https://github.com/jabrown93/AURA/commit/f43a437ce52f6d87a55a3f047852fe1740d37dd3))
* format code blocks in README for consistency ([dcc9e54](https://github.com/jabrown93/AURA/commit/dcc9e540aec5350d0cc8a11d12bd24ac8f75ec72))
* format tsconfig.json for improved readability ([6803727](https://github.com/jabrown93/AURA/commit/6803727f00d9f03307921a373445a834efd8eb78))
* get plex library section from just the name ([0262ba7](https://github.com/jabrown93/AURA/commit/0262ba769334ce7d972ced93896355bb55f6e863))
* handle case where userHides is empty in hiddenCount calculation ([8fa87fb](https://github.com/jabrown93/AURA/commit/8fa87fb01dec914687c8bf48b8cf69f3429139a4))
* handle empty CollectionType in GetLibrarySections and include mixed type ([d868937](https://github.com/jabrown93/AURA/commit/d8689375a7121baebcf0e15b0a2c7a2359d41bb1))
* hydration issue where <p> contained a nested <div> ([2e28b6e](https://github.com/jabrown93/AURA/commit/2e28b6e877e7e2be77177ab63b798b6656276366))
* hydration issue where <p> contained a nested <div> ([c0a93a8](https://github.com/jabrown93/AURA/commit/c0a93a8ae1aa99797232dfee2889526b5ffb7d20))
* implement CheckPlexConnection function to verify connection to Plex Media Server on boot ([c4e5b4c](https://github.com/jabrown93/AURA/commit/c4e5b4cb87d854c3a75cbbdad41908087c1e4186))
* implement database vacuuming logic in DB_Init and add DB_Vacuum function ([9031220](https://github.com/jabrown93/AURA/commit/90312201655eb3c3fba8c96c51cca40fa11fe28b))
* implement IndexedDB for caching library sections and improve cache handling ([03bf93b](https://github.com/jabrown93/AURA/commit/03bf93b59ec48d77b8f9b9140df3dfe448bdb9f4))
* implement NoTime method for logging without timestamps ([9c61e25](https://github.com/jabrown93/AURA/commit/9c61e25489c7bda4f28a0c33e49b8ab9081391d2))
* implement retry logic for connecting to Sonarr/Radarr during validation ([616663f](https://github.com/jabrown93/AURA/commit/616663fca8a25f0cea3aa21ddf111c9e8e80596c))
* improve build error handling in Dockerfile for frontend application ([54a0cde](https://github.com/jabrown93/AURA/commit/54a0cde70d6ba542b7b761e91bb7f521dcb7da7f))
* Improve date formatting to show hours and minutes for recent updates ([b74c8fb](https://github.com/jabrown93/AURA/commit/b74c8fb8fd89a8fb6f77e66dc27e388adb2bc29f))
* improve episode filename parsing for static naming convention ([311db67](https://github.com/jabrown93/AURA/commit/311db678f7df47750b59244795ed205557545ee6))
* improve error handling and logging for library section fetching ([b2ca776](https://github.com/jabrown93/AURA/commit/b2ca776c73a95caa9a897c900be88e8d515e5871))
* improve error handling and logging for media item retrieval and image download checks ([0089e87](https://github.com/jabrown93/AURA/commit/0089e87650f9a9d7ed5159d3089da2b5a543cdd7))
* improve error handling and logging in getMediaItemContent function ([03bd0d4](https://github.com/jabrown93/AURA/commit/03bd0d498a59d3438b37a4e657ba56b5c38b5ed6))
* improve error handling and retry logic for fetching posters from Plex server ([abc18db](https://github.com/jabrown93/AURA/commit/abc18dbb3dacbb0fd216fb5355dd4f504152e98b))
* improve error handling for media item response and provide detailed error information ([d21653b](https://github.com/jabrown93/AURA/commit/d21653b3e6dbbc042b7089014f0bccd8e8a585ed))
* improve error handling messages for missing poster sets in MediaItemPage ([0d8855f](https://github.com/jabrown93/AURA/commit/0d8855fc9ba0e0c8fe58e9e3d9e7ec0821353c0a))
* Improve error logging message for JSON decoding in DecodeRequestBodyJSON function ([866a2e2](https://github.com/jabrown93/AURA/commit/866a2e2bd16258188447a7165b7e40354755c40f))
* improve error message display for empty search results ([a086adc](https://github.com/jabrown93/AURA/commit/a086adc5150c51257b039160e84e454338f8add7))
* improve error message for no items found by specifying library context ([b313239](https://github.com/jabrown93/AURA/commit/b313239b28399b78a4b550bb786c579de4bc9893))
* improve error message for non-success status codes in makeRequest function ([e0ee9fb](https://github.com/jabrown93/AURA/commit/e0ee9fb512ecd937aa836caf7c06c1a672f2b048))
* improve error message formatting in SendErrorJSONResponse function ([935c3c7](https://github.com/jabrown93/AURA/commit/935c3c7ed7a35eaa0b22611ace82039e329c8198))
* improve error message handling in DownloadModal for better clarity ([8fe54e4](https://github.com/jabrown93/AURA/commit/8fe54e443c1cb84465eef269d1186971a29d6343))
* improve error messages and toast durations for media server and MediUX connection checks ([00901b2](https://github.com/jabrown93/AURA/commit/00901b2c0de320e3af50afccf560f910b9e07630))
* improve error messages for missing movie and show data in fetchAllSets ([7815150](https://github.com/jabrown93/AURA/commit/781515061b17109cbcd1303f1ecc9a9d86ca3c9e))
* improve formatting and clarity in configuration documentation ([6b2d5f3](https://github.com/jabrown93/AURA/commit/6b2d5f31d5b2ce8f791372ac79fd39e8443ce374))
* improve logging message for downloading new posters ([f954ab6](https://github.com/jabrown93/AURA/commit/f954ab60b2ef5307ed6f05e0c2ff8d6e22c11932))
* improve logging message for items without TMDB ID in library sections ([4558434](https://github.com/jabrown93/AURA/commit/45584341b5281373784cd94992dbf80d8425b521))
* improve logging messages for image upload and index change functions ([68ce8f8](https://github.com/jabrown93/AURA/commit/68ce8f88adfb4c37e8e8628feb3644bf74a94a2a))
* improve null/zero checks and variable usage in MediaItemInfo and CollectionItemInfo functions ([1955a2b](https://github.com/jabrown93/AURA/commit/1955a2b51ccfbd18837943e1beef4b468cb10cae))
* improve styling and loading animation in DownloadModal ([bf9a7a4](https://github.com/jabrown93/AURA/commit/bf9a7a474c6c3105d72109250f2ae982cfffd648))
* improve titlecard naming logic to handle missing season and episode numbers ([f265af0](https://github.com/jabrown93/AURA/commit/f265af0c945e83525446caa0b1ab0cd6fe873fc2))
* improve version extraction logic in GitHub Actions workflow ([670882b](https://github.com/jabrown93/AURA/commit/670882b55a8d66f851e4c669c7bc8b745b13b4db))
* improve visibility of hidden poster sets and enhance user feedback ([9fcacff](https://github.com/jabrown93/AURA/commit/9fcacff35e44135ae491cadac46a62592330cff5))
* include additional fields in MediaItems query and scanning ([d631c90](https://github.com/jabrown93/AURA/commit/d631c90ee000d4f9e1a4e185d5bc99b993fc5a2a))
* include media server URL in loading toast message during connection check ([288d242](https://github.com/jabrown93/AURA/commit/288d2427874b4ba1d5806be1c6cfcad7b274be1d))
* include MediaSources in episode query fields and update file size assignment ([76a0a3a](https://github.com/jabrown93/AURA/commit/76a0a3a2c0da573c8ebf9cb6c6388edf60929091))
* include modified date in fetchMediuxImageData function ([05b44be](https://github.com/jabrown93/AURA/commit/05b44bec1659822eadd252718f28297952603b70))
* include modified date in image fetching from Mediux ([123a7fd](https://github.com/jabrown93/AURA/commit/123a7fd7d1ccab4eb52352129e3fbaf8fdd4ebe7))
* include starting index in log message for FetchLibrarySectionItems function ([a91e14a](https://github.com/jabrown93/AURA/commit/a91e14a9ed4be67ddf0390de2c608b363a3c0de4))
* increase maximum items per section and total in search results ([23e8d4b](https://github.com/jabrown93/AURA/commit/23e8d4bd1b61b5fc3b3e39ca6ccaa53551c8acd1))
* increase maximum log file size to 25MB ([49a51cc](https://github.com/jabrown93/AURA/commit/49a51ccd92e253ef94c1e9c280013d6cf5d36edd))
* increase timeout for HTTP requests in Plex and Mediux modules ([e510fd9](https://github.com/jabrown93/AURA/commit/e510fd95ce4a3f206ca17fed54a6ef0631dc0d8b))
* initialize user ID and set VITE environment variables in main function ([d65416b](https://github.com/jabrown93/AURA/commit/d65416bf93981e3cf8ecb72de5c34cdafa27e15a))
* issue where Download Modal item would not show green border when all tasks were successful ([789b818](https://github.com/jabrown93/AURA/commit/789b8180a4c622234936e47be4f23ebd9c50cf7e))
* issue where Download Modal popover for existing database items would be cut off on smaller screens ([b14e6ca](https://github.com/jabrown93/AURA/commit/b14e6ca83ce1c31794237793bf52753685734e4f))
* issue where error message is not shown properly ([4b0ee50](https://github.com/jabrown93/AURA/commit/4b0ee50ecc7e8b5e12f272da003e55b8f7b48fef))
* issue where Gotify token would be masked after changing it in the Settings Page ([874d2d8](https://github.com/jabrown93/AURA/commit/874d2d81b50e03b10252b4be80a9c4b610fb4345))
* issue where images for download queue were not showing centered correctly on larger screens ([4cea9de](https://github.com/jabrown93/AURA/commit/4cea9de188cc039d1f46086535f68a651cd298e5))
* Issue with backdrops not working in Emby ([354d850](https://github.com/jabrown93/AURA/commit/354d850c8a26320ec666ccb8b97f03311fb487d5))
* issue with collections not showing properly in counts ([9a705a9](https://github.com/jabrown93/AURA/commit/9a705a99c7dbf28ccd15740dd233020a07cbde55))
* issue with rating modal being cut off on mobile ([f87a913](https://github.com/jabrown93/AURA/commit/f87a91390fe951d19704b74a3937f85db60f2d49))
* issue with user page not switching to other tabs when Boxsets are empty ([d36d9c8](https://github.com/jabrown93/AURA/commit/d36d9c8d4960819cac7f53e7d0f887b8614c4970))
* log elapsed time for HTTP requests in MakeHTTPRequest function ([252ea9c](https://github.com/jabrown93/AURA/commit/252ea9c77999f70b8bb0a71375fa84771c2db8fe))
* log warning for skipped items with invalid collection types in GetLibrarySections function ([5878d5d](https://github.com/jabrown93/AURA/commit/5878d5d61d9cb6f1f82b65b690d792d85e34e796))
* make LogAction.Complete method idempotent and add mutex for thread safety ([cfa8e04](https://github.com/jabrown93/AURA/commit/cfa8e0472db3f3077b86038a24b8c6eb3794a2c2))
* make optional properties in MediaItem interface to improve flexibility ([cd31f50](https://github.com/jabrown93/AURA/commit/cd31f504792edd9415be1a4514c6e027f4a57f51))
* make Set ID clickable with a link to the set details ([76e9174](https://github.com/jabrown93/AURA/commit/76e91749e6854bcc1f9dd19e37ae9ab7184a0eab))
* mask API token in ValidateMediaServerInfo response ([5301440](https://github.com/jabrown93/AURA/commit/5301440079eaf93863e441491d71f48ada2ab3f7))
* move MaskWebhookURL function to be reusable ([9ef6b86](https://github.com/jabrown93/AURA/commit/9ef6b860694ab756defc1d93b8f93b6b57cc1854))
* naming ([2158b05](https://github.com/jabrown93/AURA/commit/2158b05cb158f4ececd9c4a6466ebcf6370b05e0))
* normalize permissions for static assets and set cache environment variables ([a9f2a5c](https://github.com/jabrown93/AURA/commit/a9f2a5cfb5ad6444917efedd76ad4effa3809a20))
* optimize data caching and improve error handling in Home component ([53c027f](https://github.com/jabrown93/AURA/commit/53c027fe6d5d1ead2d40745f019ab81f9bba90c5))
* optimize database update logic in SonarrProcessDownload function ([5f8adba](https://github.com/jabrown93/AURA/commit/5f8adbabd9cdbae58767bc6cc51bb0a3a76a8428))
* optimize log file writing using Fprintf for better performance ([8dea02e](https://github.com/jabrown93/AURA/commit/8dea02e3536f6ee4d3209989d660c260b25a95db))
* preserve exact library title values in query filtering ([935976c](https://github.com/jabrown93/AURA/commit/935976ce94c475861ceb2b9d4e21124405a63d61))
* prevent downloading season posters if already present in the database ([9c9a97c](https://github.com/jabrown93/AURA/commit/9c9a97cc3b793cbba8aef9ba290a68f823db4070))
* prevent unnecessary redirects during app loading when setup is not needed ([0e542b3](https://github.com/jabrown93/AURA/commit/0e542b3bb08128e30ee9bd90ba18794733743067))
* pull lower quality image to speed up load time and save bandwidth ([b43cbd9](https://github.com/jabrown93/AURA/commit/b43cbd98d574b5edc280a6c5736a86d3ae4c3b20))
* redo rating key change job to check for bad media items ([cdff3ab](https://github.com/jabrown93/AURA/commit/cdff3abdf2a40c0d1f4d07600381ce12733ade4e))
* refactor database update logic in AutoDownload_CheckItem and related functions ([0bb848e](https://github.com/jabrown93/AURA/commit/0bb848e84613b148efb43bb5fd1f2ad31cf085c0))
* refactor HomeMediaItemCard to use mediaItem prop and streamline click handling ([9ec739d](https://github.com/jabrown93/AURA/commit/9ec739d72357fe79d3126d2c29a54a0629d0c4be))
* refactor HTTP client usage in MakeHTTPRequest function for improved performance ([2ab4aaf](https://github.com/jabrown93/AURA/commit/2ab4aaf561d1ed2202ce279a2011fb2186041245))
* refactor links in MediaCarousel for improved navigation and user interaction ([b83902f](https://github.com/jabrown93/AURA/commit/b83902fe41628787786818171e61a6d592a7a66e))
* refactor main function for improved readability and structure ([6fea15d](https://github.com/jabrown93/AURA/commit/6fea15d7c750abe79d78cce6d536cfea1055583e))
* refactor media item retrieval to improve state management ([bcc9cff](https://github.com/jabrown93/AURA/commit/bcc9cff6d3db53bfb95c22ad8068e20498ace8cb))
* refactor media server configuration to unify settings and remove Plex references ([36492fe](https://github.com/jabrown93/AURA/commit/36492fec0f45e16cc80fd1b09c0915c7487fde97))
* refactor PlexDetails component to handle null item state more gracefully ([9710801](https://github.com/jabrown93/AURA/commit/9710801988a3e3eab966b95f03a2b42342bbd406))
* refactor PosterSet struct to use SetUser type for better clarity ([77587b0](https://github.com/jabrown93/AURA/commit/77587b02664025fb22a0e526c1ae62e0dd9aaf90))
* refactor PrintBanner to use logging package for consistent output ([c06d322](https://github.com/jabrown93/AURA/commit/c06d32250bd47a59f6ff6e8710a96aae1785b827))
* refine titlecard image filtering to ensure season and episode numbers are present ([bc9d819](https://github.com/jabrown93/AURA/commit/bc9d819a0f3500c1409badb782dd7cce73dd7c9c))
* refine token extraction logic in login page for better type safety ([19893b6](https://github.com/jabrown93/AURA/commit/19893b6e480fea8c1a6adf21c436c043f75efc6e))
* remove 'future-updated-only' option and update help text in DownloadModalPopover ([1db522a](https://github.com/jabrown93/AURA/commit/1db522a987a6fa43372b154e29cb3e98321e99d2))
* remove commented-out useParams code from MediaItemPage ([4afdcc2](https://github.com/jabrown93/AURA/commit/4afdcc25f1165e321b84a90376f035b36fd8c184))
* remove console log for fetched item in PlexDetails component ([c67f704](https://github.com/jabrown93/AURA/commit/c67f7043e8c1697f87ba3884353f09c39f1f0a65))
* remove console logs and improve error handling in edit and delete functions ([9a462f1](https://github.com/jabrown93/AURA/commit/9a462f1e92fe671d084b6b8fe9c434a34a198c0f))
* remove console logs and update Link component styling in PosterSetCarousel ([ca9b91c](https://github.com/jabrown93/AURA/commit/ca9b91cc4d4774de12753e42e256a62a5dfff028))
* remove deprecated no-unused-vars rule from ESLint configuration ([02f6f55](https://github.com/jabrown93/AURA/commit/02f6f55fd9a59b897ea0d1d2e6fe9894a9f4b363))
* remove immediate call to CheckForUpdatesToPosters in main function ([7d6d409](https://github.com/jabrown93/AURA/commit/7d6d4098aa60c9a2db5da6745dc81966c2e1e96e))
* remove IP and port for media server to make logs easier to share ([db9ac20](https://github.com/jabrown93/AURA/commit/db9ac2065b9ae465c7b046b1eb2b8769aa09a836))
* remove re-staging of frontend formatter changes in pre-commit hook ([c1e33a1](https://github.com/jabrown93/AURA/commit/c1e33a1769620aca6bfd73a544a45c48d786738d))
* remove redundant console log in SavedSetsPage component ([81ac350](https://github.com/jabrown93/AURA/commit/81ac350b181dc907d2670cb6343eef8f5d50aca7))
* remove redundant error logging in GetAllItemsFromDatabase function ([09eb0a7](https://github.com/jabrown93/AURA/commit/09eb0a767c5390b43aad4799d0e2a216fcd2c29e))
* remove SectionID and Type from Plex library configuration ([7925fc1](https://github.com/jabrown93/AURA/commit/7925fc1094042fe157a0d78a77084fa310b98fbc))
* remove SetDefaults method from Config struct to streamline configuration handling ([9419e2e](https://github.com/jabrown93/AURA/commit/9419e2e19ea8f7cf598f2ea398ba78be14173387))
* remove simulated API call delay in import task ([806e35c](https://github.com/jabrown93/AURA/commit/806e35cc61ced246bef076f86ffdac292df312ab))
* remove unnecessary blank lines in .dockerignore for cleaner formatting ([f08b5d5](https://github.com/jabrown93/AURA/commit/f08b5d51c88e7fbbf72e203d7974aad863c23aaf))
* remove unnecessary comment about hooks in PlexDetails component ([ce0223c](https://github.com/jabrown93/AURA/commit/ce0223c620588b07f5ee0f2f67ae3c7db116129e))
* remove unnecessary console logs after fetching configuration ([f9ded93](https://github.com/jabrown93/AURA/commit/f9ded9380a5296c1ac1687b4375b279d4fc41ff0))
* remove unnecessary Git setup and Docker push steps from CI workflow ([8a54e0f](https://github.com/jabrown93/AURA/commit/8a54e0f898403a6fd7286703607b052e59d17038))
* remove unnecessary margin from loader and update icon logic in download modal ([74b21b8](https://github.com/jabrown93/AURA/commit/74b21b8d003caee859c4bab96ef13f9833e377af))
* remove unnecessary margin from loader and update icon logic in download modal ([b155725](https://github.com/jabrown93/AURA/commit/b15572510f81ccbdcba1383371e673613d13791e))
* remove unnecessary return statement in NotFound handler ([3e99ba1](https://github.com/jabrown93/AURA/commit/3e99ba1fec629a287de7927ee32a216a53f1ee7d))
* remove unnecessary string trimming for ItemLibraryTitle in buildSavedItemsWhere function ([f9d3cd9](https://github.com/jabrown93/AURA/commit/f9d3cd9cdfc9a0dbfa4a649e01a749b411bec482))
* Remove unused dependency on github.com/fatih/color ([a5fa34f](https://github.com/jabrown93/AURA/commit/a5fa34f96b494ebc1a5d7e9d19beca0ea0fa5192))
* remove unused goToUserPage function from MediaCarousel component ([4bcbb25](https://github.com/jabrown93/AURA/commit/4bcbb25f2d23fdec5516e3356f3619b8df236832))
* remove unused import ([411895d](https://github.com/jabrown93/AURA/commit/411895d383cacc1896fd1c69471b3fc4641619ee))
* remove unused imports from App component ([5ab4274](https://github.com/jabrown93/AURA/commit/5ab427440c52b85d790a13da3d912f1d9c9cba50))
* remove unused MediaItemCardPoster component ([8e8bcb7](https://github.com/jabrown93/AURA/commit/8e8bcb780816115feea340a7039dd5085b268fcf))
* remove unused Port configuration from config.yml.sample ([9c6de20](https://github.com/jabrown93/AURA/commit/9c6de20415577abac70eb5f6780787b581527f28))
* remove unused router import and enhance link click handling in SavedSetsCard ([6840ebc](https://github.com/jabrown93/AURA/commit/6840ebc48ae1a8d9f0974f8ca45d0978c15cf440))
* remove unused variable warning in DownloadModal component ([683dd66](https://github.com/jabrown93/AURA/commit/683dd66550f02a40ea600f8dd3462f60574600ec))
* rename frontend change detection function for clarity and improve linting conditions ([faaed23](https://github.com/jabrown93/AURA/commit/faaed23ede87760b8ce67e18fbfe278df3aaa1db))
* rename getTodayLogFile to GetTodayLogFile for consistency in naming convention ([9beace8](https://github.com/jabrown93/AURA/commit/9beace845e53800515daa38a8dcb983cef8138f2))
* reorder database initialization to ensure proper user ID setup ([74ee541](https://github.com/jabrown93/AURA/commit/74ee541d50b7acb83978cc0c20a48e28f4ab2249))
* reorder dependencies in useMemo for error handling in Plex configuration ([7cd925a](https://github.com/jabrown93/AURA/commit/7cd925aaa1a7f878f297d08b069b9022941299b4))
* reorder section and user preloading in startRuntimeServices for improved initialization flow ([f475d65](https://github.com/jabrown93/AURA/commit/f475d652803e8ce3659411d82efc0ade967d0501))
* reorder steps in getting started section for clarity ([eaa22ae](https://github.com/jabrown93/AURA/commit/eaa22ae4b82cec26784d94186bd3efa276a40419))
* reorganize config variables and add comments for clarity ([d3891da](https://github.com/jabrown93/AURA/commit/d3891da31768b08e70acb44c809cf3323a2279b6))
* resolve panic errors when HTTP request fails to media servers ([28dd122](https://github.com/jabrown93/AURA/commit/28dd122ddce8ecdd28612afc2f519ac1406a1b20))
* restore logging for media item change checks in CheckForMediaItemChanges function ([94d89f2](https://github.com/jabrown93/AURA/commit/94d89f247088c7c934d990c392899f0767b00503))
* retrieve TMDB ID from Plex.Guids before fetching updated poster set ([cd7e4e5](https://github.com/jabrown93/AURA/commit/cd7e4e5771feba23c461894d032e77d802b219f5))
* return "0 B" for zero download size in formatDownloadSize function ([33d62fa](https://github.com/jabrown93/AURA/commit/33d62fa784a4e35266d03dbaf1dfe37d0193923c))
* return correct error information in GetShowItemSets when no show sets are found ([b5c9b23](https://github.com/jabrown93/AURA/commit/b5c9b234934de49a22afa2ef5e65d7f05ade5953))
* return detailed error from HTTP request in GetMediaItemDetails function so PANIC doesn't occur ([ec5e4ce](https://github.com/jabrown93/AURA/commit/ec5e4ce866d5ad678eb389df4280aef604b6fe61))
* return error from applyImageToMediaItem function instead of log action error ([1bce3d0](https://github.com/jabrown93/AURA/commit/1bce3d0e60b4ea518451cadb298b8221687f2f54))
* return error from UpdateSetOnly in DownloadAndUpdateSet function ([6d7ff7f](https://github.com/jabrown93/AURA/commit/6d7ff7f72e11c2bb29794c7ce796a16750a733b1))
* return proper error from uploadImage in applyImageToMediaItem function ([f17857f](https://github.com/jabrown93/AURA/commit/f17857f7fca05d5be21455d28206ac707da4b243))
* set default cron schedule if not defined in config ([b533d47](https://github.com/jabrown93/AURA/commit/b533d47d8cb2d8c07e745b79f156888267a1ec04))
* set default log level to INFO if not specified ([ef20ec6](https://github.com/jabrown93/AURA/commit/ef20ec648ac17265e9d6cffd69bada20092961be))
* set error information in log action for HTTP request failures in library section details and image update functions ([4f6fca8](https://github.com/jabrown93/AURA/commit/4f6fca844077b8ed92cd8883f1561c85983d6932))
* simplify error handling in PosterSetCarousel component ([11a4d65](https://github.com/jabrown93/AURA/commit/11a4d6522bd90a63e0fa67eac85e66f4a83ff305))
* simplify file existence check in processPosterSets and processCollectionSets ([a58ad50](https://github.com/jabrown93/AURA/commit/a58ad502cf4b77be05c1bdf90595b53536f4c1c7))
* simplify search handling by removing unnecessary useCallback and using debounce directly ([6462013](https://github.com/jabrown93/AURA/commit/6462013ead8f33006f3dc56e3358061804109c3b))
* Skip poster sets marked for deletion during insertion ([e06ae91](https://github.com/jabrown93/AURA/commit/e06ae91d28434af9882514d5ae94ff4f5a8b8ad0))
* standardize configuration file naming to use 'config.yaml' throughout the codebase and documentation ([8504419](https://github.com/jabrown93/AURA/commit/8504419302b5d983fe88886a44a5867cf9227cb7))
* standardize dropdown menu item text for recheck action ([bf0d3c0](https://github.com/jabrown93/AURA/commit/bf0d3c0bfda1b8c8b7a3163f537dfe7063dd6213))
* standardize error message and simplify condition checks in fetchSectionsContent function ([04de243](https://github.com/jabrown93/AURA/commit/04de2430d9853e35738a65214ea34a605076c180))
* Standardize error message property names across API responses ([568c203](https://github.com/jabrown93/AURA/commit/568c20305439fc6a7cd5e20c3273a7dcd8aa9141))
* standardize image type naming from hyphen to underscore for collection images ([f095f23](https://github.com/jabrown93/AURA/commit/f095f233cd6c42d42c2cfcb13d5d508ecef728a9))
* standardize indentation and formatting in config documentation ([38f5f56](https://github.com/jabrown93/AURA/commit/38f5f56261e1e1a0ace61d511c27ccb6d7474563))
* standardize panic log messages across auto download and webhook handlers ([6f62869](https://github.com/jabrown93/AURA/commit/6f62869c959288ee54ec9a2a0463ed5d040f2c81))
* streamline posterType assignment in uploadImage function and improve error handling ([2cd9b0e](https://github.com/jabrown93/AURA/commit/2cd9b0e5c31770cbabb10fb8640c58b456cb75a8))
* support mixed collection type in library section handling for jellyfin/emby ([9a59820](https://github.com/jabrown93/AURA/commit/9a598208c57c667de545802b9f526bd4f42631b6))
* synchronize search input state with global search query in Navbar ([1cf41e3](https://github.com/jabrown93/AURA/commit/1cf41e3b6279eab1e6831ad434be4a2e44c11944))
* truncate long item titles in Home component to improve layout ([ea3a2b4](https://github.com/jabrown93/AURA/commit/ea3a2b4290bd21199868e733ef19f1323406531e))
* unify error handling in fetchMediuxSets and fetchConfig functions ([f369a16](https://github.com/jabrown93/AURA/commit/f369a169b3428713474d8e9798d3770b546f9bd9))
* update .gitignore to include generate_go_docs.sh and remove run_backend ([6de1ea4](https://github.com/jabrown93/AURA/commit/6de1ea48752625ccc782cd6d082e09853060957e))
* update 'monitored' field to be non-optional in SR_ItemInfoBase and remove from SR_SonarrItem ([6dd7f75](https://github.com/jabrown93/AURA/commit/6dd7f75e89a916b6291a3177ba11511498a53d19))
* update Accordion defaultValue to include season-posters and title-cards ([5745af1](https://github.com/jabrown93/AURA/commit/5745af19fe3c7238a9735ec90c5353c44674206c))
* update AccordionTrigger class for improved styling and layout ([906c95a](https://github.com/jabrown93/AURA/commit/906c95ab7f10cfba1137810273515eeff7d4ff39))
* Update API URL in GetMediaServerStatus function to correct endpoint ([26d1ed1](https://github.com/jabrown93/AURA/commit/26d1ed1c80b2273facb9386b81965423b6ca263e))
* update auto-download logic and improve UI consistency in download modal and saved sets components ([180bd90](https://github.com/jabrown93/AURA/commit/180bd90fdfbe2daeb797cf327fbdb9958c58d99f))
* update backdrop URL logic and improve error handling for missing media items ([4a9cf38](https://github.com/jabrown93/AURA/commit/4a9cf38b66e9da8a8380c036c976c54f703333df))
* update background image to use gradient.svg and add sizes attribute to IMDb logo ([7092743](https://github.com/jabrown93/AURA/commit/7092743de5aca3e9e47eb5aa8fed33a45e8ed01c))
* Update badge display for overall result and change hover color for refresh button ([ccb3574](https://github.com/jabrown93/AURA/commit/ccb35745a2746163ff9d0a83d743e95faa0bfb11))
* update baseurl to use consistent casing for improved URL handling ([d11e5ff](https://github.com/jabrown93/AURA/commit/d11e5ff3b04cbede7d4e931f8083d588049f4544))
* update boxset DateUpdated logic to ensure accurate timestamp handling ([ab6fd3d](https://github.com/jabrown93/AURA/commit/ab6fd3db9adc5badde8eee75e2409bdf5f02277e))
* update button text logic to handle "Add to Database Only" option ([fb9d44c](https://github.com/jabrown93/AURA/commit/fb9d44c7c00cca6c170a1bf7c879055ba507aa5c))
* update cache images configuration access for clarity ([bf191f7](https://github.com/jabrown93/AURA/commit/bf191f7efd455860c1e8867e50a47d2422555f7a))
* update changelog to include new features and standardization of filter types ([bf8ebb9](https://github.com/jabrown93/AURA/commit/bf8ebb91a2cfa087896f4109555ab1677bc2fe6d))
* update comment formatting for DownloadQuality in config.yml.sample ([81bed09](https://github.com/jabrown93/AURA/commit/81bed09eddbed192cc7f86a86c51b3951adf8bd5))
* update config file extension from .yaml to .yml for consistency ([e8f6746](https://github.com/jabrown93/AURA/commit/e8f674690de0987aa14f7ccd04bc826a2fbfb751))
* update DateUpdated to use current ISO date in yamlToPosterSet function ([db53b1d](https://github.com/jabrown93/AURA/commit/db53b1d9dcfa5c414afed199f374e85d577643e6))
* update demo image paths in documentation to reflect new directory structure ([2f787ee](https://github.com/jabrown93/AURA/commit/2f787ee30948f63d02d71d58f8ff54e915947eff))
* update dependencies in useEffect for accurate media item fetching ([4fd6056](https://github.com/jabrown93/AURA/commit/4fd60565d4b25a55858a2353bc136797894604f0))
* update dimensions for Plex image fetching to improve quality ([7a10c39](https://github.com/jabrown93/AURA/commit/7a10c39f20e37379adbcdece078e5fe0531ee18e))
* update Discord invite link across documentation and footer ([7d42b02](https://github.com/jabrown93/AURA/commit/7d42b0288dd9c21f6ae4ecde5358ded26b8744b7))
* update Discord invite link in footer ([d884ce7](https://github.com/jabrown93/AURA/commit/d884ce7f49b8f6824ed62a519f2735576750caa3))
* update Docker build process to use Buildx for multi-platform support ([f1dfcab](https://github.com/jabrown93/AURA/commit/f1dfcabd6ef572a8847c9a39d9d005145e221c90))
* update Docker image and port configuration in docker-compose.yml ([364aa6d](https://github.com/jabrown93/AURA/commit/364aa6df61893c59e01901f489f987120eeb93de))
* update Docker image tags in poster-setter.yml to use mediux-team namespace ([2a43fd1](https://github.com/jabrown93/AURA/commit/2a43fd1a06b4aefa6664757c896199e7e845addf))
* update Dockerfile to install cgo dependencies and enable CGO for backend build ([e8d5f73](https://github.com/jabrown93/AURA/commit/e8d5f73d55de73cb03a8d1e554bd16a49c2ca0bd))
* update Dockerfile to install production dependencies and improve build error handling ([3f43413](https://github.com/jabrown93/AURA/commit/3f43413694493b3df1f2857638901aea5fc02c9b))
* update document title assignment for better clarity ([483b4ea](https://github.com/jabrown93/AURA/commit/483b4ea7cd2f3c52f16f6bacf48d44e46b3f1b02))
* update documentation and error messages to use config.yml for consistency ([ad625ee](https://github.com/jabrown93/AURA/commit/ad625eef687b0d90399e500c58ebdcc26ec5946f))
* update duration change logic ([bbcb4d3](https://github.com/jabrown93/AURA/commit/bbcb4d3913a6c03821a4f6b987a792f74845874c))
* Update error handling to ensure line number is displayed correctly and improve API error response structure ([5a004a0](https://github.com/jabrown93/AURA/commit/5a004a00c3f4c47feca5fef8b7534cd5d8f8edfd))
* Update error message property names to lowercase for consistency ([50b8a36](https://github.com/jabrown93/AURA/commit/50b8a36120d8acf8d3c858452b6aa6e88c388277))
* update error message to display media item title in PosterSetCarousel ([4e5eac1](https://github.com/jabrown93/AURA/commit/4e5eac142da763e6697457fe327b84f45dda7cbe))
* update error response handling in GetImage function ([8ae9864](https://github.com/jabrown93/AURA/commit/8ae9864f5a0f4d15294e360bc66c17087d55fab9))
* update ESLint rules ([4c2b4b6](https://github.com/jabrown93/AURA/commit/4c2b4b6e4cd4a76b40bdc561374fa8e8df335c88))
* update fetchAllSets and FetchSetByID functions to handle new GraphQL response structure ([19a0235](https://github.com/jabrown93/AURA/commit/19a0235e1e9f1dc5286e6c2881932a6c21529dc0))
* update FetchItemContent to include sectionTitle parameter for better context ([10fedd9](https://github.com/jabrown93/AURA/commit/10fedd94f8e4724bcf1022399d6645461d1b8c65))
* update FetchLibrarySectionItems to accept sectionTitle for improved functionality ([422daae](https://github.com/jabrown93/AURA/commit/422daaec7be34e33c1d5243f0423c16255a428ee))
* update FetchLibrarySectionItems to include sectionTitle for better context ([ba8a26f](https://github.com/jabrown93/AURA/commit/ba8a26f0e4c25bd2299117ef895289831b16239e))
* update FetchLibrarySectionItems to use AddedAt instead of UpdatedAt for item timestamps ([4e4eec9](https://github.com/jabrown93/AURA/commit/4e4eec983419b91adac9fa14fd3e85379ad6dfa1))
* update fetchMediaServerItemContent to include sectionTitle in API request ([c66ded1](https://github.com/jabrown93/AURA/commit/c66ded15117c88e16315de4cde00d32294569a6e))
* update filter description in LogsPage to clarify functionality ([2529e0c](https://github.com/jabrown93/AURA/commit/2529e0cfc0d8c6b90bcf9ffef43b1f6be8d93aaa))
* update filterAutoDownload reset logic for improved clarity ([64db897](https://github.com/jabrown93/AURA/commit/64db897bddc1b5d6904861438d7ce63df20ed5bd))
* update filterAutodownload type to use TYPE_FILTER_AUTO_DOWNLOAD_OPTIONS for improved type safety ([6b8db5f](https://github.com/jabrown93/AURA/commit/6b8db5f56808e2eabdc4455e319b784e93807236))
* update generateCollectionSetByIDRequestBody to include tmdbID and modify GraphQL query ([ebd0dc4](https://github.com/jabrown93/AURA/commit/ebd0dc46bc8626141533d5a5ee7fd0bc36eb1c24))
* update generateMovieSetByIDRequestBody to modify GraphQL query and include tmdbID ([1af9d6e](https://github.com/jabrown93/AURA/commit/1af9d6ec86293f0f4a8f7b378503fe9c209bc642))
* update generateShowSetByIDRequestBody to modify GraphQL query for show sets ([34f1c7d](https://github.com/jabrown93/AURA/commit/34f1c7d9def0d1d87314ac2dbe8f586d3b536e33))
* update GetItemContent to retrieve section title from query parameters ([cc410d0](https://github.com/jabrown93/AURA/commit/cc410d04b81df093de9ae9bdd642ff64295fc935))
* update getting started instructions for clarity and onboarding setup ([7f17a34](https://github.com/jabrown93/AURA/commit/7f17a34b5c6138354eeb7073dd3f4df5b5aca14e))
* update go.mod and go.sum to include goccy/go-json and golang.org/x/text dependencies ([dcbf0b5](https://github.com/jabrown93/AURA/commit/dcbf0b54836a864519feb70af3c182d6c7c318ca))
* update go.sum to remove outdated dependencies and ensure compatibility ([51f0fc7](https://github.com/jabrown93/AURA/commit/51f0fc77e2cf86c9dff27bd65c2983f93ca78d5f))
* update GraphQL query in generateShowRequestBody to use tmdbIDString for filtering ([7ef8332](https://github.com/jabrown93/AURA/commit/7ef833292cd691cc88ae581ae72065124f143373))
* update health check response status to OK ([f48df18](https://github.com/jabrown93/AURA/commit/f48df182aad2386e4f917ade7dccd29daac0f23a))
* Update help text for "Add to Queue Only" option in download modal ([037c8d4](https://github.com/jabrown93/AURA/commit/037c8d425efcbab7363aef98580ebfb1f46afbcf))
* update image path handling in DownloadAndUpdateSet function for improved clarity ([9061d86](https://github.com/jabrown93/AURA/commit/9061d8624d93cbafaf4a8a41d0c6ce4aa4765c8c))
* update image type handling in CollectionsDownloadModal for improved clarity and error reporting ([9dda585](https://github.com/jabrown93/AURA/commit/9dda58560fc423a9f314ad42377e7bd642ef11ed))
* update image URL formatting for TMDB poster and backdrop links ([55263ad](https://github.com/jabrown93/AURA/commit/55263adf53bba803682a4b87b27f246365b16ff6))
* update import and response handling for library section options in ConfigSectionMediaServer ([2aa2e4d](https://github.com/jabrown93/AURA/commit/2aa2e4d08d1e48b3df76191f17b0bdff82137dab))
* update import path for log services in LogsPage component ([240ccd7](https://github.com/jabrown93/AURA/commit/240ccd7c93e44e3a2b5ce00ea8f1ba14f68d92d4))
* update installation links to include AURA prefix ([f859e0e](https://github.com/jabrown93/AURA/commit/f859e0ee0a7e6d1bc304829019dcb4bd1b0ef803))
* update installation links to use consistent casing for improved URL handling ([04eeeea](https://github.com/jabrown93/AURA/commit/04eeeead22164033551675a8792ee915e54540ed))
* update json and yaml tags for ApiToken in Config_TMDB struct ([b47392f](https://github.com/jabrown93/AURA/commit/b47392fb15b38e2c04063f81a346061ef8842756))
* update library type handling and filter options for improved type safety and clarity ([b8bbe55](https://github.com/jabrown93/AURA/commit/b8bbe559f24f4404bbdd29588f245f50597cca8a))
* update librarySections type to use LibrarySection for better type safety ([2c97dc1](https://github.com/jabrown93/AURA/commit/2c97dc1ba2b2892e112cd143aa236eb55e4f3f56))
* update links in Getting Started section for Installation and Usage ([1a3de07](https://github.com/jabrown93/AURA/commit/1a3de07a3aba1cea08d631917c5af435208393fc))
* update lint script to use ESLint directly ([a1b82ac](https://github.com/jabrown93/AURA/commit/a1b82acbbd8080ef11f4826ed7da8ffae2e65531))
* update log message for clarity when fetching items with filters ([04ace71](https://github.com/jabrown93/AURA/commit/04ace712775c7dbc8ebde722873af648f664729e))
* update log messages to use consistent terminology for downloaded files ([2b80419](https://github.com/jabrown93/AURA/commit/2b80419cc3c5d6f5733bc4e799fc8f0e6878bc7e))
* update LogActionAccordion type to use LogAction ([2dc58b1](https://github.com/jabrown93/AURA/commit/2dc58b1fbabc283254abde12d57baca178fbb14d))
* update logging level comment and add file path for logging output in Config_Logging struct ([5ed2526](https://github.com/jabrown93/AURA/commit/5ed2526d42ed06f1420feee075732404a1e27f11))
* update logging level setting in ValidateLoggingConfig function ([84a9d5f](https://github.com/jabrown93/AURA/commit/84a9d5f4f404d0d23ec78fd67649535bc54d5783))
* update logging levels in ValidateMediUXToken for improved clarity ([7108a0b](https://github.com/jabrown93/AURA/commit/7108a0bba71318de72f323b3f99b20863f80cf2a))
* update logging messages in InitDB for better clarity during database initialization ([041cdd0](https://github.com/jabrown93/AURA/commit/041cdd0ea2aacf08ff5f9194bcbb8c806e04cc96))
* update logging source from "Plex" to "MediaServer" in getPosters function ([36cdc3d](https://github.com/jabrown93/AURA/commit/36cdc3d0eb78823c514dfedba834275fbc037e48))
* update logging to include constructed Mediux URL for better traceability ([3803eba](https://github.com/jabrown93/AURA/commit/3803eba6c0c125098fcbfdb0585975d65ec87be3))
* update MakeHTTPRequest to support multiple MediaServer types and their tokens ([1918931](https://github.com/jabrown93/AURA/commit/191893181aef83214dab52aef0ebf93f0c41becf))
* update media server fetch to include all library sections and items ([acc5103](https://github.com/jabrown93/AURA/commit/acc5103d063090c9aa3c6fcaa6c5d605f361ba69))
* update media server route references to use consistent naming ([fa757ec](https://github.com/jabrown93/AURA/commit/fa757ecbc959a91e484668ede409fc88c7fa368c))
* update mediaItemByTMDB type to use MediaItem or boolean ([d5bd04c](https://github.com/jabrown93/AURA/commit/d5bd04ccc6231703c9065311ec94b426902f6157))
* update MediaItemPage to use Zustand for media item state and improve error handling ([973a232](https://github.com/jabrown93/AURA/commit/973a232dc4297ae54ffd85105c28f537157fe9d5))
* update Mediux API key link for accuracy ([8b351d2](https://github.com/jabrown93/AURA/commit/8b351d29c440d4dd668d8c69cd1836c8d9b5b1db))
* update MediUX configuration to use API token instead of API key ([74ded96](https://github.com/jabrown93/AURA/commit/74ded968080c1ffeb4db001eabb507909ca434e8))
* update Mediux links to point to the new Janeway domain temp ([7ee7c19](https://github.com/jabrown93/AURA/commit/7ee7c1993b32e972514c1fa002aa7601ed5b801f))
* update Mediux URLs to the new domain ([b2e89e7](https://github.com/jabrown93/AURA/commit/b2e89e7e07873f48d27750763f268227bec38c23))
* update Mediux URLs to the new domain ([1f55166](https://github.com/jabrown93/AURA/commit/1f55166da11aff251ea7f8cd28a3454ce489c615))
* update MediuxResponse and MediuxSetResponse structures to align with new GraphQL response format ([3f0c8f6](https://github.com/jabrown93/AURA/commit/3f0c8f6e46fc2c5bddc803702efd49d679fac469))
* update movie GraphQL query to use tmdbIDString for filtering ([de0de46](https://github.com/jabrown93/AURA/commit/de0de4624d711998f7e59897adcfe79428123ea9))
* update naming ([f0c668b](https://github.com/jabrown93/AURA/commit/f0c668be2412f3de04d37887d2b9c1c92764aec2))
* update nav_order for installation documentation to ensure correct ordering ([f6c2331](https://github.com/jabrown93/AURA/commit/f6c233146ec41667b095211e8ec489b9bdc2540c))
* update overall result message from "Warning" to "Warn" for consistency ([e9f073c](https://github.com/jabrown93/AURA/commit/e9f073caa37d4bd61d9c7fa9940ee5b78f0e514f))
* update package dependencies and remove unused packages ([794490e](https://github.com/jabrown93/AURA/commit/794490e9120765d76c4493e58fdfe51f3a53ab65))
* Update package installation command in Dockerfile ([b02ae0a](https://github.com/jabrown93/AURA/commit/b02ae0a37cbb812a00dd7256ca98d6e4c4811ee2))
* update pagination logic to handle negative item counts for unlimited results ([5730e34](https://github.com/jabrown93/AURA/commit/5730e347b0b2b1d720022e59270e71b46d19d204))
* update pagination logic to handle negative item counts for unlimited results ([38377a3](https://github.com/jabrown93/AURA/commit/38377a321ad8874e5ecea06bd36f068d72fc85d1))
* update poster filename extension to include '-thumb' for titlecards ([5a7ec34](https://github.com/jabrown93/AURA/commit/5a7ec34c6854dfb3b22fcf6e2f1bb4ab1238d3a4))
* Update poster sets correctly during media item processing ([1d648dc](https://github.com/jabrown93/AURA/commit/1d648dc472412f8a5dabd98c3304db6adc55d8d9))
* update primary color in theme to a deeper orange shade ([3301eca](https://github.com/jabrown93/AURA/commit/3301ecac70263b8d0a9075d1f858f13bd6b861fa))
* Update rating key usage in EJ_DownloadAndUpdatePosters for image handling ([e79e7c0](https://github.com/jabrown93/AURA/commit/e79e7c0a840f312709a853d1e2fd1c1ef4c1ac1c))
* update README and configuration files for Media Server terminology consistency ([b4cb809](https://github.com/jabrown93/AURA/commit/b4cb809f76020cda02e7ef19b49ea1b90f98581e))
* update README header to include AURA logo ([0157a0c](https://github.com/jabrown93/AURA/commit/0157a0c3a4a5ff4484ca2249196e36a1c6483db6))
* update reference to configuration guide for clarity ([3968fd7](https://github.com/jabrown93/AURA/commit/3968fd7dff3c78440751d87662541c6c20d1882a))
* update regex pattern for episode matching to support three-digit season and episode numbers ([8caf73c](https://github.com/jabrown93/AURA/commit/8caf73c404c92bc462bd0972284993defc32c461))
* update removeExtraSlashes function to use strings.ReplaceAll for clarity ([6431231](https://github.com/jabrown93/AURA/commit/6431231d489da10d611237139565425c74848ca4))
* update request handling in queue and media server routes ([5f6406b](https://github.com/jabrown93/AURA/commit/5f6406b96a3b0bc8d9faacaf0a0b952b6722f26f))
* update retry logic in getPosters to refresh Plex item and improve error logging ([a5bda92](https://github.com/jabrown93/AURA/commit/a5bda92bce95838a0a27061653434c310ed5b48f))
* update secondary color in dark theme to match design specifications ([54733ec](https://github.com/jabrown93/AURA/commit/54733ec7dace859ac3174a3c59a9a7e594aa134c))
* update SendTestNotification interfaces and parameters for improved notification handling ([2541ed7](https://github.com/jabrown93/AURA/commit/2541ed7fcc4a5be40d9b94e679bf922136e1ebd4))
* update sorting label from "Date Updated" to "Date Added" in SortControl ([333c590](https://github.com/jabrown93/AURA/commit/333c5903cf554f59277879e420a3f08e92185fa5))
* update sortOrder to descending in useHomePageStore ([02bb827](https://github.com/jabrown93/AURA/commit/02bb8275aefde20f5b1c59716d2af069c5a67645))
* update sortType to use TYPE_MEDIA_ITEM_TYPE_OPTIONS for improved type safety ([c873df0](https://github.com/jabrown93/AURA/commit/c873df0bf8355fd65369ec70dd44a87ff7860508))
* update success log message to include database path ([c2a2333](https://github.com/jabrown93/AURA/commit/c2a2333765f2260741848b6ef9f3f97de984666a))
* update titlecard visibility logic and improve filtered poster sets messaging ([bec2d16](https://github.com/jabrown93/AURA/commit/bec2d1627a05040679ec9ef97b99cef0013a7656))
* update type handling and definitions for image options across components ([89e6a60](https://github.com/jabrown93/AURA/commit/89e6a6051f7d4eb4a777cd5af7844d166b47bf50))
* update type import and state definitions for collection item sets ([46c8a3b](https://github.com/jabrown93/AURA/commit/46c8a3ba979905e3011cfb1f03981d3b8aec84b3))
* update user preferences and page store types for improved consistency and type safety ([e6a61fe](https://github.com/jabrown93/AURA/commit/e6a61fefa4d628a361d15e1fe2d2e29b99120df7))
* Update user visibility flags in Mediux_SearchUsers function ([264b577](https://github.com/jabrown93/AURA/commit/264b577fef013cf539c3efbbb88651fefee32677))
* update version to v0.5.21 and enhance progress handling in PosterSetCarousel ([0bc4b4f](https://github.com/jabrown93/AURA/commit/0bc4b4fbc951d3bcb9085d595a5f8f9fbe21f0b7))
* update version to v0.5.23 and improve retry logic in getPosters function ([ce850ce](https://github.com/jabrown93/AURA/commit/ce850ce969f514be8fe256ce3de07630762e525f))
* update version to v0.9.100 and document changes in changelog ([a2b9889](https://github.com/jabrown93/AURA/commit/a2b988905edf6821edff10fdfec05060f069e79a))
* update version to v0.9.77 and enhance changelog with recent fixes ([125ab43](https://github.com/jabrown93/AURA/commit/125ab43f7fc0389b0d4b89ae139c027d8ddd3da4))
* update WebSocket URL to use 'localhost' for consistency ([4ed2a68](https://github.com/jabrown93/AURA/commit/4ed2a68ade31886603db292f51f5357e417c880f))
* Use background context for database insertion in Sonarr webhook handler ([8dcc75a](https://github.com/jabrown93/AURA/commit/8dcc75af0a7960545d8c09d54fd261883099dd57))
* VITE env variables for build process ([a0e3b08](https://github.com/jabrown93/AURA/commit/a0e3b08476611e8870f4e8053f63d50efa66d506))


### Features

* add 'addToDBOnly' flag to manage item addition without labels or tags ([aac0b93](https://github.com/jabrown93/AURA/commit/aac0b936a97594bd52fb7f66174abda79483865b))
* add 'itemOnly' parameter to GetMovieCollectionSetByID for conditional item retrieval ([ae7ea4e](https://github.com/jabrown93/AURA/commit/ae7ea4e458f05f75386547807a89c1f91d267def))
* add "Add to Database Only" option to download modal for movies and boxsets ([79927a1](https://github.com/jabrown93/AURA/commit/79927a1e0d783c54e7494ca33932d607dcd9d99f))
* Add "Add to Queue Only" option in download modal and implement API for adding items to the download queue ([168255a](https://github.com/jabrown93/AURA/commit/168255aba6d643d5bcf6a6a25c9c37d243763349))
* add "No Results" message in CustomPagination when no items are found ([fbb7a3e](https://github.com/jabrown93/AURA/commit/fbb7a3e140ede7e22ae192523c9765cb93162b3f))
* Add @radix-ui/react-avatar and motion dependencies to enhance UI components ([b2a418b](https://github.com/jabrown93/AURA/commit/b2a418b2f671733672e08935b95936e458e2dde1))
* add @radix-ui/react-switch dependency to package.json and package-lock.json ([a9bdbce](https://github.com/jabrown93/AURA/commit/a9bdbcee2afb1331ae3390aec5eed2632f443f2b))
* add AddedAt and ReleasedAt fields to MediaItem and Plex responses for enhanced media metadata ([3974643](https://github.com/jabrown93/AURA/commit/3974643b964ef8d12764733d02f568cc8ce23c9e))
* add addedAt attribute to PlexVideoItem and PlexDirectoryItem for tracking item addition timestamps ([4cdd8c0](https://github.com/jabrown93/AURA/commit/4cdd8c0ac4aae6a8b527b4d66c0107088c4b10de))
* add AddLabelTagForSelectedTypes option to Settings/Onboarding UI ([c6859e4](https://github.com/jabrown93/AURA/commit/c6859e403dc4785f4827d3e2164818d39b4ab735))
* add Alert component with title and description variants ([47f89b9](https://github.com/jabrown93/AURA/commit/47f89b9a4d99f6a51f05d86c131db3df39210bfa))
* add API functions for rating and refreshing media items ([0fd5bce](https://github.com/jabrown93/AURA/commit/0fd5bce63dea52f569824f1bd52f25cc03484225))
* add app loading step tracking and enhance app status response ([05190ee](https://github.com/jabrown93/AURA/commit/05190ee53f97a952d9a0719caf27b8f589f6baa4))
* add AppConfig interfaces for application configuration settings ([5c559db](https://github.com/jabrown93/AURA/commit/5c559dbe4924c12b42b04004e741add61cc110bd))
* add AppStatusPage component for displaying onboarding status ([b9e8a54](https://github.com/jabrown93/AURA/commit/b9e8a5415453f1d80cc196c77b15f9a091ac03e8))
* Add asynchronous notification for file downloads and update database item after media processing ([6f9d4bb](https://github.com/jabrown93/AURA/commit/6f9d4bbe9552bcc03d2d1e315cad7bd1b77311c8))
* add authentication configuration validation and logging ([7efcbbc](https://github.com/jabrown93/AURA/commit/7efcbbcb935b31eefef4707fedb42ef856dec079))
* add authentication status tracking and logout functionality in Navbar ([f798d75](https://github.com/jabrown93/AURA/commit/f798d7518ea9dce44b50e62485e4ed84086ee645))
* add build and Docker badge to documentation ([b6859e9](https://github.com/jabrown93/AURA/commit/b6859e999d7d452eb818a8acfa26e4c37e109f66))
* add changelog page and update footer link ([039b4d7](https://github.com/jabrown93/AURA/commit/039b4d75f26d84c08cbe79b8d740547c60646bec))
* add CI workflow for Docker image release on beta branch ([62a59fd](https://github.com/jabrown93/AURA/commit/62a59fdf56c61cc4d273cf891d0ff5011c7db2b5))
* Add close button to search results for improved user experience ([db2fc15](https://github.com/jabrown93/AURA/commit/db2fc157021cab0056cc6286baa0c96d7181b4b3))
* add column existence check before altering MediaItems and SavedItems tables in migrations ([13eabcd](https://github.com/jabrown93/AURA/commit/13eabcdd3f7a46252d710038531969d275575f9d))
* add comment for MediUX Images Preferences section in UserPreferencesCard ([fadc982](https://github.com/jabrown93/AURA/commit/fadc982979d841318f4e6daceb410e734c79f3d4))
* add commit-msg hook for enforcing Conventional Commits ([7b768f7](https://github.com/jabrown93/AURA/commit/7b768f75b9328688664aa2b036adf03b96b7a0a8))
* add comparison for RemoveOverlayLabelOnlyOnPosterDownload in LabelsAndTags configuration ([f56edd9](https://github.com/jabrown93/AURA/commit/f56edd9c6a8f7d8cd7180fdf050fa7becbd59cff))
* add comprehensive usage guide with screenshots for MediUX features ([63b5d4f](https://github.com/jabrown93/AURA/commit/63b5d4f5a83379b8f55f2c332d654dcff7511688))
* add configuration documentation for AURA setup and options ([42b1e14](https://github.com/jabrown93/AURA/commit/42b1e14753a85082ee313e17aa3f72e8552fd2d7))
* add configuration option to remove "Overlay" label only on poster download for Plex ([e1f1f13](https://github.com/jabrown93/AURA/commit/e1f1f1336f3c0872e2732e07ea907df5d2390ddd))
* Add cron job for Download Queue Processing and update changelog ([e204c09](https://github.com/jabrown93/AURA/commit/e204c095f67640ba5c235994e6449792e7699774))
* add cronjob for handling temporary ignored items ([d2b47d3](https://github.com/jabrown93/AURA/commit/d2b47d367dbff3a55ad3d0268a204042340efbee))
* add custom 404 page ([eec4b24](https://github.com/jabrown93/AURA/commit/eec4b2478c7d9005f1d2252abdc1241ba9ba502b))
* add custom error page ([24b6530](https://github.com/jabrown93/AURA/commit/24b6530a4be73b6406df2110a7d8542df767d3dc))
* add database route to retrieve all items from the database ([affed4b](https://github.com/jabrown93/AURA/commit/affed4b5b00614451d461a34822daeb56a029d1c))
* add date formatting for last update in MediaCarousel component ([bacb366](https://github.com/jabrown93/AURA/commit/bacb3663af287a6b25a403123fcb147c1ae3c2f8))
* Add date-based sorting for media items with equal titlecard counts ([12766b1](https://github.com/jabrown93/AURA/commit/12766b1081c6ffe6de102049bc11a27725881c48))
* add debounce functionality to search input in Home component for improved performance ([fb0a642](https://github.com/jabrown93/AURA/commit/fb0a6423f7e45aee801f62db41db0425880adbea))
* add deduplication of media items by TMDB ID in library sections ([7894157](https://github.com/jabrown93/AURA/commit/78941572051d6f6a87342b06eeabd4553c220ed4))
* add default notification templates and configuration ([a88b767](https://github.com/jabrown93/AURA/commit/a88b767a87d78323debdb1f601c1313dae3f603d))
* add demo section with images for enhanced visual representation in README ([9ac8be6](https://github.com/jabrown93/AURA/commit/9ac8be66b74b01d3ea3cf133755bc0b8f40e19bc))
* add demo_movie.gif and demo_show.gif for enhanced visual representation in README ([714a2c4](https://github.com/jabrown93/AURA/commit/714a2c404039baf66117cba6e6d6fccc89b08de3))
* add display for other media item availability with link navigation ([3d1d5d2](https://github.com/jabrown93/AURA/commit/3d1d5d2e28122bc8b972eb17a77dabd63ad71a72))
* Add documentation for Sonarr webhook integration ([c2d8928](https://github.com/jabrown93/AURA/commit/c2d8928ca2b2e75bb57bd26616da88af6427f4da))
* add Download Queue link to the navbar ([f3ff870](https://github.com/jabrown93/AURA/commit/f3ff8703d29153602da0ff50c254498f5543ee84))
* add DownloadModal component for managing media item downloads with progress tracking and form validation ([1e76854](https://github.com/jabrown93/AURA/commit/1e76854ef1e3a22699c2a4203d0bd8e3d6f66ddb))
* add Drawer component ([5e20d04](https://github.com/jabrown93/AURA/commit/5e20d0405e09f260beee7db240df109f6ff087d0))
* add driver property to localforage instances for consistency ([6db7c9e](https://github.com/jabrown93/AURA/commit/6db7c9e0f59cfcfe63bfdf3560ae581132815b78))
* add Emby response structs for library sections, user ID, items, and content ([6f4e273](https://github.com/jabrown93/AURA/commit/6f4e273e1d9b139aa95097155b50c67d5ac3c096))
* add endpoint to retrieve notification template variables ([c151350](https://github.com/jabrown93/AURA/commit/c1513504e73a293b18b4743781c8741d0b2bfa21))
* Add error logging for failed poster retrieval attempts in getPosters function ([5119835](https://github.com/jabrown93/AURA/commit/5119835f51edb422a3d699a0d326dbf1c649d20c))
* add ErrorMessage component for displaying error messages ([0a20195](https://github.com/jabrown93/AURA/commit/0a201957a0a4205be7ec2f34d1dadec558c48266))
* add fetchConfig and fetchLogContents functions for API data retrieval ([59711bf](https://github.com/jabrown93/AURA/commit/59711bfeae23a21bf2b0453b53409514cc84403d))
* add fetchMediaServerItemContent to update media item in backend store during edit ([7ee4711](https://github.com/jabrown93/AURA/commit/7ee4711f005cf4baa76696065e64665bfbca14ba))
* add fetchMediaServerItemContent to update media item in backend store during edit ([4fab907](https://github.com/jabrown93/AURA/commit/4fab907754b8fd99743387e89bfe9fa5999a9916))
* add FileSize property to PosterFile interface ([c0ed0fc](https://github.com/jabrown93/AURA/commit/c0ed0fc77a67c40c68f6f136ee157c18cebc01d0))
* add filesize to files from mediux ([3c8d969](https://github.com/jabrown93/AURA/commit/3c8d9690de8a373c6ca7dc8bea3d8c77f2684580))
* add filter out in DB functionality to user set page ([fd85ab6](https://github.com/jabrown93/AURA/commit/fd85ab68a45e6882e18a07c5d4c33e11b8a67b07))
* add filterItemsLength prop to CustomPagination for improved item display ([4fc5378](https://github.com/jabrown93/AURA/commit/4fc5378c1edffe6342cb189f29922ebfc2f25e3d))
* add functionality to clear logs from today with user feedback ([4b52069](https://github.com/jabrown93/AURA/commit/4b520699744cef8347add93dafc91a1c15263533))
* add functionality to clear temporary images folder with user feedback ([513c250](https://github.com/jabrown93/AURA/commit/513c250466b4ca8bf73531b903b367ed6440b214))
* add functions to convert boxset data to poster sets for shows, movies, and collections ([c14f512](https://github.com/jabrown93/AURA/commit/c14f512b96dc25a8f314f858e9fa7fa6cfc5fe28))
* add functions to validate and update media server and Mediux configurations ([7bcb059](https://github.com/jabrown93/AURA/commit/7bcb059c01f414adcc98fe439be14d535d809d1e))
* add generate_go_docs.sh script for API documentation generation ([89e3c85](https://github.com/jabrown93/AURA/commit/89e3c85567176e085ba3013d284261acbb7ab854))
* add GetConfig function to handle configuration retrieval and response ([3a67439](https://github.com/jabrown93/AURA/commit/3a6743901a23d8985c53d0ea7a638552a538f48a))
* add GetCountMediuxItems method to retrieve the count of items in the cache ([06fe775](https://github.com/jabrown93/AURA/commit/06fe775f2a41ce12276001591bab0b3a048a0c14))
* add GetDownloadQueueResults endpoint and logging for download queue processing ([34ee9a8](https://github.com/jabrown93/AURA/commit/34ee9a823f4bbe9e180b31af6a367cd4308551e4))
* add GetOnboardingStatus function to handle onboarding status requests ([4033feb](https://github.com/jabrown93/AURA/commit/4033feb38bcefd7c8c2c94ce4765dca97a0a42de))
* add godocs for swagger ([d6658d7](https://github.com/jabrown93/AURA/commit/d6658d7cb3bd850b8b02437a713a45871a88534f))
* add godocs for swagger ([839415d](https://github.com/jabrown93/AURA/commit/839415dddd7cc3dd0d3b72645dfa466e6ea4d148))
* add handling for ApiToken in GetLibrarySectionOptions to use default if masked ([9461f4f](https://github.com/jabrown93/AURA/commit/9461f4fe88e7926c15cea6465fe5205f2a7ee6cf))
* add has sets available filter functionality to home page ([7d623a4](https://github.com/jabrown93/AURA/commit/7d623a47090daddba9bf7035eeab71dff643ef58))
* Add help icons to various configuration sections for improved user guidance ([4437003](https://github.com/jabrown93/AURA/commit/4437003be4c5a86711fb7781fe8895bcfc12896f))
* Add hideChevron prop to AccordionTrigger for optional chevron display ([f040a48](https://github.com/jabrown93/AURA/commit/f040a4843d010a133c2cd32ccb55a351c377aed1))
* add HomeMediaItemCard component and update import in Home page ([c2e1875](https://github.com/jabrown93/AURA/commit/c2e18751a7d16216505fda022aa23f92595441c3))
* add homePageStorage for managing filtered and sorted media items ([6be8627](https://github.com/jabrown93/AURA/commit/6be8627fa003fe94273ee91ddeab7e6e364863ce))
* Add image display to saved sets table and adjust column widths ([9104b27](https://github.com/jabrown93/AURA/commit/9104b2727f3eb5eaf377c8ec9dd1c8d8ce81e88f))
* Add image display to saved sets table and adjust column widths ([a90cb88](https://github.com/jabrown93/AURA/commit/a90cb8813ae414e0d38ddf76c719673a2feeef14))
* add initial configuration setup with global instance and validation flags ([63a7afc](https://github.com/jabrown93/AURA/commit/63a7afc3188af627a70b6c5f50b4b6e20a407add))
* add initial documentation files including 404 page, Gemfile, and installation instructions ([af59874](https://github.com/jabrown93/AURA/commit/af59874626909e2800a1723e1035a83d1b202b7b))
* add JobsPage component for displaying scheduled jobs with data fetching and error handling ([aac2065](https://github.com/jabrown93/AURA/commit/aac20658002275f592c10c5a23dedfdad87fbf57))
* add knip configuration file for improved project structure and linting ([f18244c](https://github.com/jabrown93/AURA/commit/f18244c6a609a03df42ba1dc190a342a8387ebe8))
* add Kometa mode for asset directory integration ([#4](https://github.com/jabrown93/AURA/issues/4)) ([14cf728](https://github.com/jabrown93/AURA/commit/14cf7284adffffba1ae2e6676db5d9b825f8613d))
* add language field to ImageFile interface for enhanced media item support ([a2bf6f9](https://github.com/jabrown93/AURA/commit/a2bf6f9fade5bef39157cfb7e95c085afc3911f6))
* add language field to ImageFile struct for improved media item support ([aa1cf36](https://github.com/jabrown93/AURA/commit/aa1cf3669def8557a7748984c625e7cc519c4160))
* add language field to yamlToPosterSet function for improved media item support ([79e889f](https://github.com/jabrown93/AURA/commit/79e889f002bfbebf907fef7d1af4dffee29d610c))
* add language filtering functionality to media item page and filter component ([a71c8a3](https://github.com/jabrown93/AURA/commit/a71c8a30f6264aafd94fd752758aad8b908975f0))
* add language support to media queries and data structures ([3da2fe9](https://github.com/jabrown93/AURA/commit/3da2fe954af13141df6d87548489d0fe5b0709cf))
* add large data size handling in force recheck API for auto-download ([de4ba7a](https://github.com/jabrown93/AURA/commit/de4ba7a7848c2c456aff257b1c42c0ad684c3166))
* add latest episode tracking and sorting functionality for shows ([7b3240f](https://github.com/jabrown93/AURA/commit/7b3240f5ce4a9f2c8c401f7090a4e8c24803aadb))
* add limit to user_sets queries for improved performance ([ae00546](https://github.com/jabrown93/AURA/commit/ae005461421d44656d11d9a1d2f607086c0adff5))
* add link to Mediux for media item with logo display ([431ef3d](https://github.com/jabrown93/AURA/commit/431ef3d9e9bd28339d61a9e349b4f2d773baf134))
* Add logging for fetched movie, series location, and episode path in Plex poster update ([8b9884e](https://github.com/jabrown93/AURA/commit/8b9884e74aa2f98d5791c03bd5e567615877d8d5))
* add logging for job completion and error handling in various job functions ([3ef0acb](https://github.com/jabrown93/AURA/commit/3ef0acb530c5a747abfb1be50ba87864afc25e74))
* add logging for unimplemented EJ_FetchMovieCollectionItems function ([d1a282f](https://github.com/jabrown93/AURA/commit/d1a282f8ee038a79a472820b50eb4da1998067af))
* add logging on title click and enhance movie information display ([5e4d48a](https://github.com/jabrown93/AURA/commit/5e4d48adc4c495d3bf5c3188d46ddb83bc985fac))
* add logging utility for non-production environments ([905ee41](https://github.com/jabrown93/AURA/commit/905ee41b3770a63ed2eb85c0ad7ed0ca6f20f661))
* add LoginResponseData interface for handling login response structure ([a4ed29c](https://github.com/jabrown93/AURA/commit/a4ed29c936bc4600e204d567f8e0c7aa27b3dc2c))
* Add Logs menu item to Navbar for navigation to logs page ([5f09ce8](https://github.com/jabrown93/AURA/commit/5f09ce854127d301992be603649cd36424175b72))
* add Logs page with log fetching and download functionality ([ae9bf8e](https://github.com/jabrown93/AURA/commit/ae9bf8e7ccc4d78405a5d0e206544d9119e32daa))
* add manual YAML import functionality and refactor action modals ([d61f119](https://github.com/jabrown93/AURA/commit/d61f119dc35490336be71d9ea85272c0b9e5410c))
* add media item change handling to update state and trigger re-renders ([8d375de](https://github.com/jabrown93/AURA/commit/8d375dec13288c5e5f63cbdcdc334df9d55755bc))
* Add media server and MediUX validation services ([ee417b5](https://github.com/jabrown93/AURA/commit/ee417b5e044667d532d800ae4292a440173a5acd))
* add MediaItemRatingModal component for rating media items ([7cd4bd4](https://github.com/jabrown93/AURA/commit/7cd4bd4acc19c920835218fd994e7e3df7aaf8e3))
* add MediUX token validation to ensure service accessibility ([d3e0626](https://github.com/jabrown93/AURA/commit/d3e0626095328cb20d3632aa59c1655501997423))
* Add MediUX WebSocket client and update go.mod dependencies ([29b5964](https://github.com/jabrown93/AURA/commit/29b59645a8600252498228403a85fde9d29854b5))
* add Mediux, Notifications, and TMDB settings components ([3b016b8](https://github.com/jabrown93/AURA/commit/3b016b832ebd952f3952e9833f32b2c2eb236e69))
* add modified date to file items and update related logic for poster downloads ([0d8101f](https://github.com/jabrown93/AURA/commit/0d8101f0ca08066cfff3920923f65ff0c00b04b8))
* add multiple GraphQL queries for movie and show data retrieval ([9347b1c](https://github.com/jabrown93/AURA/commit/9347b1ca7a75e6b00a92bda66baf56f79d69098f))
* Add new Bulk Actions to the Saved Sets page ([d6076f9](https://github.com/jabrown93/AURA/commit/d6076f9cc10250381001f0e3f4c1013777439d49))
* add new demo screenshots for how to use docs ([aa8d4b9](https://github.com/jabrown93/AURA/commit/aa8d4b9e603d5c2e390453b1340a46203e36c037))
* add new dropdown menu option for new app updates ([95329ee](https://github.com/jabrown93/AURA/commit/95329ee83be9b3471237a568c31ced51d0e9c362))
* add new media collection routes and implement mutex for thread safety ([475fa78](https://github.com/jabrown93/AURA/commit/475fa78dd7965bfdcc9d27861cc93925e1183339))
* add new service functions for app configuration, media server, and notifications ([c3d0db1](https://github.com/jabrown93/AURA/commit/c3d0db142d58c1ec38c3d72ef9c70b7fb91d01ed))
* add notification template variables and catalog functions ([8c5810c](https://github.com/jabrown93/AURA/commit/8c5810cfff6af1b8fa48bc9aff2b8d364773d3ab))
* add onboarding store with state management and persistence ([d03d659](https://github.com/jabrown93/AURA/commit/d03d659db5a777a920d7746adad92ed3e0df116b))
* add onUpdate callback to SavedSetsCard for better state management after edits and deletes ([6d1b864](https://github.com/jabrown93/AURA/commit/6d1b8649fc31f9e2a4c3a33424087f08c4b2f0f7))
* add option to enable sorting by episode added date for Plex media server ([657bc8f](https://github.com/jabrown93/AURA/commit/657bc8fc0fbf5136d0d644929ef2fa2b7e23f745))
* add pagination display for current items shown and total count ([f3a7e93](https://github.com/jabrown93/AURA/commit/f3a7e933db78038892028fdd452b9d42905ab53a))
* add parameter to postClearOldLogs to conditionally clear today's logs ([453adb7](https://github.com/jabrown93/AURA/commit/453adb7b0ac96aa0e2929a76ca41fa50e56985ac))
* add permalink to installation documentation for Docker Compose, Dockerfile, and Unraid ([0584623](https://github.com/jabrown93/AURA/commit/0584623269978c091dc87a08343424ef69dd5fbd))
* add Plex icon for user interface ([ade02ff](https://github.com/jabrown93/AURA/commit/ade02ff63125e21ac97d179fe08f713363c7aa67))
* add Plex WebSocket listener support for automatic image reapplication on library refresh ([cc9991b](https://github.com/jabrown93/AURA/commit/cc9991b5463d7e99d9c0b46d215f418a92a6c225))
* Add PopoverHelp component for enhanced user assistance and reuseability ([8f91341](https://github.com/jabrown93/AURA/commit/8f91341feadfd3214ef3500057a04ff0639016df))
* add poster image display and refactor media item details layout ([057cc08](https://github.com/jabrown93/AURA/commit/057cc08c20853b2c411c8380aba90481978226c9))
* Add posterSetID parameter to db item retrieval functions ([8b33942](https://github.com/jabrown93/AURA/commit/8b33942d167d451d952e94f63bee929f210de824))
* add pre-commit hook for frontend and backend checks ([fb4cae0](https://github.com/jabrown93/AURA/commit/fb4cae0b0dd1df22135f95d15fb381bbc1d875c9))
* add Pushover notification support and enhance notification configuration ([fe47197](https://github.com/jabrown93/AURA/commit/fe471976551bc8b4ee87606551feab74def6756b))
* add refresh button to Download Queue page and update JumpToTop visibility logic ([28a1865](https://github.com/jabrown93/AURA/commit/28a18651991bd50dc81d5b6168a5226b76fe838a))
* add refresh button to fetch media items and improve data fetching logic ([5297940](https://github.com/jabrown93/AURA/commit/52979409372f2217aa15061bcae2cd9f70f08ca0))
* add refresh metadata and rating modals to media item details ([13baf01](https://github.com/jabrown93/AURA/commit/13baf0187e96943eb23422ececd5c14ae735abdf))
* add refresh metadata and rating modals to media item details ([5566382](https://github.com/jabrown93/AURA/commit/5566382ed099a8af72eef262a500a7f872bc2079))
* add RefreshMediaItem functionality for Plex and Emby/Jellyfin servers ([1d7da3f](https://github.com/jabrown93/AURA/commit/1d7da3f18a2d3cf50aa9d9eabff11458de3eda22))
* add RefreshMetadataModal component for refreshing media item metadata ([8478bb8](https://github.com/jabrown93/AURA/commit/8478bb80edfa332fa95a3feb7c29b6611338c610))
* add route for retrieving notification template variables in config ([ff52422](https://github.com/jabrown93/AURA/commit/ff52422520cc5bb710042495ad8bfe87186df499))
* add routes for rating and refreshing media items ([85eda39](https://github.com/jabrown93/AURA/commit/85eda39837374d98a0cfc03805e5477897d32a56))
* add SanitizedCopy function to handle sensitive config data securely ([88701b9](https://github.com/jabrown93/AURA/commit/88701b9287b58b1f474d9b902cd7d24907225f7a))
* add Separator component using @radix-ui/react-separator for UI consistency ([ae0da02](https://github.com/jabrown93/AURA/commit/ae0da023d6497b02ea2aa46506d9bfc99b14bd29))
* add settings and logs routes with corresponding menu items ([e9f7009](https://github.com/jabrown93/AURA/commit/e9f7009a30bfefe8fbf0a6f1dc314189ce4ae3aa))
* add skip logging pattern for /api/mediux/check-link endpoint ([83253ac](https://github.com/jabrown93/AURA/commit/83253acb852251ff009eeba914841300822570f7))
* Add Sonarr webhook integration for episode upgrades and update changelog ([49a421d](https://github.com/jabrown93/AURA/commit/49a421dd41645f87ec0812505fa876349deea00f))
* add sorting functionality for media items by title and date in the home page ([8813bec](https://github.com/jabrown93/AURA/commit/8813bec79e24e08c43f10ca1b5ffdb2b2c394c40))
* add SparklesIcon for UI tweaks in ChangelogMarkdown component ([2ecf593](https://github.com/jabrown93/AURA/commit/2ecf59393f7f9433dad0af094b38b93524dc62d0))
* add special handling for assets with prefix '---' for manual imports ([f0cca62](https://github.com/jabrown93/AURA/commit/f0cca62656b32211c4528e2271eae9b21563702b))
* add src and blurhash fields to various poster and media structures for enhanced image handling ([3ff3e07](https://github.com/jabrown93/AURA/commit/3ff3e07aac4fa72ffb845ae7cba01fc45203bc69))
* add support for authorization tokens in MakeHTTPRequest for Plex, Emby, and Jellyfin ([4893672](https://github.com/jabrown93/AURA/commit/48936726056d604a2523a79a9eb53f018e75b466))
* add support for Emby/Jellyfin Collections ([ab4c134](https://github.com/jabrown93/AURA/commit/ab4c134826767cf6bcd0378522d2696e8e842c09))
* add support for notification template variables in onboarding and settings ([416823c](https://github.com/jabrown93/AURA/commit/416823c6158da09decf451f18614b156c07b15e1))
* add support for original titles in media items and handle missing titles ([a6e5116](https://github.com/jabrown93/AURA/commit/a6e5116fb0b4b349e999e1d5a33fefa835a110d2))
* add support for possible future asset types in download modal ([01a1c8c](https://github.com/jabrown93/AURA/commit/01a1c8cd01e812824173df028e0ad77238e8e582))
* Add support for ultra-wide and high-resolution monitors with additional breakpoint classes ([db1f628](https://github.com/jabrown93/AURA/commit/db1f6282d8f1f59c8e443f7fc9a40301e6f5ab3d)), closes [hi#resolution](https://github.com/hi/issues/resolution)
* add Switch component for toggle functionality ([dd5b4c1](https://github.com/jabrown93/AURA/commit/dd5b4c1bc2d5f5587b9d76e16d60cdbc72cada87))
* add TMDB poster and backdrop paths to poster sets ([caa5804](https://github.com/jabrown93/AURA/commit/caa58041a38c93b83bef0b23cc2223b6470ca36d))
* Add TotalSets field to MediuxUserInfo and display in search results ([4d4958a](https://github.com/jabrown93/AURA/commit/4d4958a17b09f3cf9b299d008dbb833059d8fe82))
* add TotalSize property to section after fetching media items ([c4ede1e](https://github.com/jabrown93/AURA/commit/c4ede1ee51410977c90798a5253749c655eb877d))
* add tsconfig.eslint.json for ESLint configuration ([e9bf558](https://github.com/jabrown93/AURA/commit/e9bf5586b4ad4df1b6147c27e185471bdafb341d))
* add typecheck script to package.json for TypeScript validation ([66b74d4](https://github.com/jabrown93/AURA/commit/66b74d420c2b21b358a78eeae4105b466ce578d8))
* add URL validation functions for domain, IPv4, and docker hostnames ([f1501ca](https://github.com/jabrown93/AURA/commit/f1501ca8960b12a7ddc65a8436aca571f551b44a))
* add useEffect to reset current page on filterItemsLength change ([82b9e08](https://github.com/jabrown93/AURA/commit/82b9e0899181f097292f59bf67bacfc1c119d5ca))
* add User Preferences section and state management for default image types ([198e651](https://github.com/jabrown93/AURA/commit/198e6514f8efafc2e9b4b4e759c58a92ef5be96f))
* add user rating to item metadata ([03b5328](https://github.com/jabrown93/AURA/commit/03b5328f416fdf4ab452535114053873efb156e0))
* add version comparison logic to AppFooter for improved version display ([e2eb92a](https://github.com/jabrown93/AURA/commit/e2eb92a420cdc5d7aa42d0370e26eb8c928466b7))
* add version extraction and environment variable setup for Docker builds ([373401a](https://github.com/jabrown93/AURA/commit/373401a6f34ca48d790e34d5abbee7ab1c2c8f69))
* Add warning log for failed poster retrieval attempts in getPosters function ([7411775](https://github.com/jabrown93/AURA/commit/741177510f811597480d5bf71282efec7cfae82b))
* added check for latest version from github ([cf6bdad](https://github.com/jabrown93/AURA/commit/cf6bdadbcb395df17d8d2e1c694debd154ad670f))
* added list of image types present in the database to the Database icon popover in the MediUX Carousel for better context ([f6f8ab3](https://github.com/jabrown93/AURA/commit/f6f8ab3934cea13de3e2a381991ccd0a95cf72c6))
* added new collections processing for plex ([b22bb9e](https://github.com/jabrown93/AURA/commit/b22bb9ed349c8280cf6fb0aebd00b5efaf7bdd3f))
* Added support for custom Webhook notification provider ([cf3e4ca](https://github.com/jabrown93/AURA/commit/cf3e4ca8af8cde9d5f164f5b7d4c3c6a6c7b6efc))
* adjust padding in settings page and add margin to accordion items in notifications section ([17d2b9c](https://github.com/jabrown93/AURA/commit/17d2b9cc6235af8c21bf3b7cb1a33325e6eb728b))
* Align avatar display in download modal for improved layout ([0fdf746](https://github.com/jabrown93/AURA/commit/0fdf7466c1fe697877e7ad46d7010ea0e47f37d1))
* allow access to /api/mediux/image/ route in Authenticator ([c8f930d](https://github.com/jabrown93/AURA/commit/c8f930d3dd40ffccca9b08cdbbdd6347bcb71410))
* Allow custom trigger for PopoverHelp component ([42dcdab](https://github.com/jabrown93/AURA/commit/42dcdabccbfe9567b502b300e4bb535511fbbc18))
* automate versioning and releases with semantic-release ([#8](https://github.com/jabrown93/AURA/issues/8)) ([7bad07d](https://github.com/jabrown93/AURA/commit/7bad07da142c4ebb41c749233a6acff715baea6d))
* Bump version to v0.9.41 and update changelog with download queue support ([4994d3a](https://github.com/jabrown93/AURA/commit/4994d3a54b0cb7b72d9d3004910fd9faf37b3906))
* bump version to v0.9.42 and update changelog with fixed padding issue on download modal ([94168a9](https://github.com/jabrown93/AURA/commit/94168a9b349806cc41d69529c7125eb20e90dfdc))
* Change default tab on User Page to "Show Sets" and "Movie Sets" when no Box Sets are available ([3cb14ac](https://github.com/jabrown93/AURA/commit/3cb14ac437d47d9dd48d2d56e9924b2ad8a6305b))
* change logging location ([675fc2e](https://github.com/jabrown93/AURA/commit/675fc2eb2373f03045ec48c824d9b68c391db3f6))
* change notification templates ([73f4b64](https://github.com/jabrown93/AURA/commit/73f4b64c09cc76d56fa42830d9f0daae5540cefa))
* Changed library filter option on User Page to not require unselecting of previous library selection ([f6026ab](https://github.com/jabrown93/AURA/commit/f6026ab8c01bf0312d1d89128682c50ca6c470f0))
* conditionally render library title and media item title in HomeMediaItemCard ([8530503](https://github.com/jabrown93/AURA/commit/85305038d9a1411a06f05e5b5d2f27cc4df99eb6))
* display application version at the bottom of the settings page ([2b8b8ea](https://github.com/jabrown93/AURA/commit/2b8b8ea20c985a1c671b785d96b8488be6764dd0))
* display author of the poster set in DownloadQueueEntry component ([e143840](https://github.com/jabrown93/AURA/commit/e1438403fce2f3100e328dd981a8b278b3bd35f9))
* enable production source maps and disable powered by header ([13c131e](https://github.com/jabrown93/AURA/commit/13c131ef36128415e0b29f8a685751e604b7a3e6))
* enhance AddItem API to handle large data sizes and update request structure ([cbf9803](https://github.com/jabrown93/AURA/commit/cbf98034b7a151b225d592a7440ab92732c8db24))
* enhance API routes with JWT authentication and login handler ([f9dbb98](https://github.com/jabrown93/AURA/commit/f9dbb982c78ddd98ef5e191553ddb6ef21d3051b))
* enhance AssetImage component with error handling and loading states ([7aca6a9](https://github.com/jabrown93/AURA/commit/7aca6a98e513e30a2cd06d77e73e37fa8f695cb0))
* enhance auto-download functionality with improved error handling and image sorting ([ceb6be8](https://github.com/jabrown93/AURA/commit/ceb6be86192a4e6edb54f186090851fb510cfd26))
* Enhance changelog functionality with version parameters and local fetch fallback ([5953d08](https://github.com/jabrown93/AURA/commit/5953d0807b54cf76a6ac954bde1dc2bbb7f74d70))
* enhance CollectionsPage to display error message when no items are found ([b42b7f2](https://github.com/jabrown93/AURA/commit/b42b7f200cadcc201b9f3bb671a6e99feaad8193))
* enhance default app config with season and episode naming conventions for local image saving ([49cb20f](https://github.com/jabrown93/AURA/commit/49cb20fb567ec27c750dcdab4212054b86cf7088))
* enhance Docker CI workflow to include version bumping and release creation ([2333b35](https://github.com/jabrown93/AURA/commit/2333b356e4e56f3627542d8648f56dc9bcde1f0c))
* enhance download progress tracking with planned total and task counting ([003dbd4](https://github.com/jabrown93/AURA/commit/003dbd43be4646c9c658ef1590f32b7656528c9e))
* enhance download to run smaller batches and split backdrop/poster downloads ([8653148](https://github.com/jabrown93/AURA/commit/8653148fd3f3121d98741503ad467fabe9ac1649))
* Enhance DownloadModal with improved progress tracking and UI updates ([432f3ed](https://github.com/jabrown93/AURA/commit/432f3ed4b3a469deedefeb092c8c50529caea936))
* Enhance DynamicSearch to include Saved Sets in keyboard navigation and selection ([2ca2833](https://github.com/jabrown93/AURA/commit/2ca28336bf13a67dc1c0013bdbff51f31421d1d0))
* enhance Emby/Jellyfin image upload functionality for collection images ([8ed360b](https://github.com/jabrown93/AURA/commit/8ed360b24d426319271946fbc6820c9c0e81613c))
* enhance error handling and notifications in ProcessDownloadQueue ([c177474](https://github.com/jabrown93/AURA/commit/c177474db671559c38da83bdbec5d437d2e72dd7))
* enhance error handling by setting error information in logAction across multiple functions ([3a345bb](https://github.com/jabrown93/AURA/commit/3a345bb4d05366af80d8839474cc95a727d383df))
* enhance error handling in handleShow for missing season and episode images ([ddfaad6](https://github.com/jabrown93/AURA/commit/ddfaad6b86c886d8eac1bd62242fab38ab31bf67))
* enhance error handling in Home component by integrating ReturnErrorMessage for improved user feedback and updating cache duration ([d5e64ae](https://github.com/jabrown93/AURA/commit/d5e64ae4a3d594af4a24771f5ac76d510b56e0bc))
* enhance error handling in SavedSetsPage by utilizing APIResponse and ReturnErrorMessage for improved clarity and user feedback ([0e0d10f](https://github.com/jabrown93/AURA/commit/0e0d10f48d54bf1556c18e16cc917ab920568a8d))
* enhance ErrorMessage component with detailed error display and expandable details section ([cf8eb01](https://github.com/jabrown93/AURA/commit/cf8eb0111b229781048b2a313f0054ffb4088fb6))
* enhance ErrorMessage component with warning support and improved styling ([84c88c8](https://github.com/jabrown93/AURA/commit/84c88c8b51a95ade8525cea7861979552672df8d))
* enhance global stores with new media item management and user preferences ([860f022](https://github.com/jabrown93/AURA/commit/860f022863a45f86654dc3b8b38851ffa6ee0c9f))
* enhance image reapplication logic with type-based filtering for posters and backdrops ([9e6bec8](https://github.com/jabrown93/AURA/commit/9e6bec804610d666281b3415e1c3cd45673a80ff))
* Enhance image saving configurations for Plex ([2980a2f](https://github.com/jabrown93/AURA/commit/2980a2f41b8161eecb6222dbd5e0467dc9793ca8))
* enhance job triggering with manual previous run tracking ([29ba2e4](https://github.com/jabrown93/AURA/commit/29ba2e4e7244bfcb66385743b1a7be924046d848))
* enhance JSONResponse and add UnauthorizedResponse with example annotations ([01dd9f2](https://github.com/jabrown93/AURA/commit/01dd9f233b69c23bd18237c14705a927213e06e5))
* enhance Loader component with optional loading text display ([9f31ce5](https://github.com/jabrown93/AURA/commit/9f31ce588079e56abfcdefa5a02cac36bc3cc410))
* enhance loading progress indicator with dynamic styling and spinner ([c41021f](https://github.com/jabrown93/AURA/commit/c41021f33473059d118ccb356d8e9f74f29ca5dd))
* enhance logging for auto-download checks and file download decisions ([6a72972](https://github.com/jabrown93/AURA/commit/6a729727e2f3260555e553d7b484b9484dc7227f))
* enhance logging for file download process and remove redundant debug statement ([6df6e28](https://github.com/jabrown93/AURA/commit/6df6e289f4685c998338ed2166b2c067379202db))
* enhance logging for user sets retrieval by appending found sets count ([5a8c443](https://github.com/jabrown93/AURA/commit/5a8c44317fbfa9b3d171ded55aa108de2acbb36f))
* enhance logging to include debug mode for development environment ([56dbf1d](https://github.com/jabrown93/AURA/commit/56dbf1ddb994d77b78afa3043ddc94ee0429c1d9))
* Enhance logs page with filtering, improved layout, and error handling ([bbbe7c2](https://github.com/jabrown93/AURA/commit/bbbe7c2bb758b726a5c0fa4b17fc794aea80e04f))
* enhance MakeHTTPRequest to mask sensitive headers ([321fa89](https://github.com/jabrown93/AURA/commit/321fa895855b51bbd794410f2a8019f9e53788b3))
* enhance media item data with AddedAt and ReleasedAt fields; update sorting options in UI ([728d99a](https://github.com/jabrown93/AURA/commit/728d99a8587c9b1e914687f17d919b520d095a39))
* enhance media item migration by improving JSON unmarshalling and conditional fetching from media server ([4103ec5](https://github.com/jabrown93/AURA/commit/4103ec51e8454b359a57a728f4b064959d223965))
* enhance media item rating modal with improved rating handling and UI updates ([1778973](https://github.com/jabrown93/AURA/commit/1778973390a5d4b1aeb3df964e8ae3b117a11894))
* enhance media server status notification with server type ([7bd3c95](https://github.com/jabrown93/AURA/commit/7bd3c95b8ccdad03e12665462cfc908d775b7244))
* enhance MediaItemPage to check for existence in other library sections and improve error messaging ([4db4b69](https://github.com/jabrown93/AURA/commit/4db4b69c1a6d1058f9f530b2b2f15b1763916df3))
* enhance MediaItemRatings to include title slug conversion for provider URLs ([098ed16](https://github.com/jabrown93/AURA/commit/098ed16e07226ac1c923d222b866fd96c76402ed))
* Enhance Mediux user handling and avatar retrieval ([e068558](https://github.com/jabrown93/AURA/commit/e068558eb9cbbacd460e292206e11c267254cedd))
* enhance notification configuration to support multiple providers and enable/disable functionality ([97238ce](https://github.com/jabrown93/AURA/commit/97238ce7ac39298f9e3fc7a1e4bfbe53662cc4ba))
* Enhance notification system with new templates and conditions ([81e4af2](https://github.com/jabrown93/AURA/commit/81e4af2d799b8780ad502f94c5cf03bfa7fc8032))
* enhance notification validation by using default templates ([361d6cb](https://github.com/jabrown93/AURA/commit/361d6cb6ada429d54f94cb63efebf70c46c8039b))
* enhance Plex_HandleLabels to support selected types for labels ([c3e2518](https://github.com/jabrown93/AURA/commit/c3e2518de1583c4520935414e2ed4c09b24124be))
* enhance poster setting logic to handle failed poster retrieval ([067e194](https://github.com/jabrown93/AURA/commit/067e1944de6733ac35eaebcf31d223627b77ac1a))
* enhance poster setting logic to handle failed poster retrieval ([25a2e46](https://github.com/jabrown93/AURA/commit/25a2e4648f300731e437998a534f3290363980ef))
* enhance poster update process by adding image retrieval and comparison logic ([912a729](https://github.com/jabrown93/AURA/commit/912a729d63065a9e9c246d3dd4372992b0c8ca2c))
* enhance processShowResponse to handle empty show structs and return empty slice ([3ad2536](https://github.com/jabrown93/AURA/commit/3ad25360585b24e5ce0ca443ff4521c53ed1c647))
* enhance recheck status display with item count and clear all option ([914ab70](https://github.com/jabrown93/AURA/commit/914ab70c26e857a75ae377381f510dda1da9d492))
* Enhance responsive grid with additional breakpoint classes and density options ([76a4256](https://github.com/jabrown93/AURA/commit/76a42560da7876c88bd8ee6f835e6aa5c12178e2))
* enhance saved sets filtering functionality ([fc71e5e](https://github.com/jabrown93/AURA/commit/fc71e5eade76891ed7153bca32f044635f63c79e))
* enhance saved sets filtering functionality ([f66b628](https://github.com/jabrown93/AURA/commit/f66b6287a86c8f494b85425884ce5a3509459cb2))
* enhance SavedSetsPage to include search query display and clear functionality ([ec780b4](https://github.com/jabrown93/AURA/commit/ec780b446904654777b38e1e00e8c2f84a657401))
* Enhance search functionality to include saved sets and update API integration ([fee6ada](https://github.com/jabrown93/AURA/commit/fee6ada52be31380736d5e82827da043c56f942c))
* Enhance search functionality to match all words in query ([c42dbc5](https://github.com/jabrown93/AURA/commit/c42dbc5589303ea6c5d6446b1b1540133254e4a9))
* Enhance search functionality with section limits and user search refinement ([1f40487](https://github.com/jabrown93/AURA/commit/1f404873fa1d8c294c372a53bd7034e331207fae))
* enhance SendTestNotification to support multiple template types and improve validation ([d67a50e](https://github.com/jabrown93/AURA/commit/d67a50e4dd3e70030da6c847026d47d75193f0ac))
* enhance settings page with new edit and save button UI ([a07f3db](https://github.com/jabrown93/AURA/commit/a07f3dbc7c7eac16825d791f84abd93d4d79079b))
* Enhance sorting logic by adding date comparison for equal values ([5714743](https://github.com/jabrown93/AURA/commit/5714743f291bb68de8f16cba724677fcfda954fc))
* enhance template variable handling for autodownload functionality ([3b5aec2](https://github.com/jabrown93/AURA/commit/3b5aec2cdd23a56cefd245e48f5506bb903456cb))
* Ensure development configuration is preserved when updating ([770c151](https://github.com/jabrown93/AURA/commit/770c1516297605bf3e604ae73aed805ea0eacf8f))
* extend AssetImageProps to include CollectionItem type for image prop ([af5b97e](https://github.com/jabrown93/AURA/commit/af5b97ed21629d58b43fc88fab79790c912be138))
* extend MediaItem struct to include ExistInDatabase and DBSavedSets fields ([64f769a](https://github.com/jabrown93/AURA/commit/64f769af310aa9080c9646841ab4c9096541c676))
* fetch all sections and items from the media server on application boot ([eded223](https://github.com/jabrown93/AURA/commit/eded22309d87e2d6ae9cfd6b38ab4f6b0f6bb841))
* Fixed issue where using the back button would revert page number to 1 instead of the last visited page. ([6882379](https://github.com/jabrown93/AURA/commit/68823799683a2d04d5380bbee6986c957584e32e))
* handle no results case for TMDB ID lookup in SR_GetItemInfoFromTMDBID ([da1e8b8](https://github.com/jabrown93/AURA/commit/da1e8b8cdde4816f9345798df3a940ebc43bb679))
* Hide scrollbars in search results for improved aesthetics ([0880b1b](https://github.com/jabrown93/AURA/commit/0880b1b3f48bf0a6fc2f5131cee7a6a37da0c7dc))
* Implement AddToDownloadQueue function for processing download requests ([a112f28](https://github.com/jabrown93/AURA/commit/a112f28493a4ca8ec62360072b592572f78e673c))
* Implement AddToDownloadQueue function for processing download requests ([7fa5ed8](https://github.com/jabrown93/AURA/commit/7fa5ed86ffe4adbf6f02b56d5035115ed3b1772f))
* implement authentication API client with request/response interceptors ([d44a588](https://github.com/jabrown93/AURA/commit/d44a5884ab8d15a7a22e42c1b530eb6533eae78e))
* Implement avatar ID retrieval from cache based on username ([4308cd5](https://github.com/jabrown93/AURA/commit/4308cd59be4dbfcc40b593d3207fcf4d12d3e71c))
* implement batch downloading for images in DownloadModal ([f70a99c](https://github.com/jabrown93/AURA/commit/f70a99cf7de40c67c647dd958211cc51b21e1cea))
* implement configuration update functionality with file saving and logging ([1f589fa](https://github.com/jabrown93/AURA/commit/1f589fade339d6523b816588044862249c391926))
* implement dark mode support based on user's device settings ([fe35a2f](https://github.com/jabrown93/AURA/commit/fe35a2f606a39c9dbd43679570a8dc435862cbb8))
* implement database migration from v2 to v3 and add on_server flag for media items ([d57a6f7](https://github.com/jabrown93/AURA/commit/d57a6f78b51a731bb0fd20b8f8898959df4ce915))
* implement database migration from v3 to v4 and add new column for auto-add new collection items ([b05cf13](https://github.com/jabrown93/AURA/commit/b05cf136a4a732f106b85846da1bae8beb3374fa))
* implement delete and update functionality for saved sets in the database ([e3309cf](https://github.com/jabrown93/AURA/commit/e3309cfa2458d40238ca42aeccece56b53a85b3d))
* implement delete functionality for download queue items ([3c727f3](https://github.com/jabrown93/AURA/commit/3c727f36360283568fe7209953cbcc04dc084eb5))
* implement download queue status tracking with WebSocket support and HTTP endpoint ([7c8f8a0](https://github.com/jabrown93/AURA/commit/7c8f8a057a3532728ae75d7948d586069761938e))
* Implement dynamic search functionality with media items and Mediux user filtering ([e9c1972](https://github.com/jabrown93/AURA/commit/e9c19728bbdae5bc85d0230e188ebe7a3a49708c))
* implement Emby/Jellyfin image upload and management functions ([38973e7](https://github.com/jabrown93/AURA/commit/38973e7b90cf0994dab3d5305524ecdcddb5bdc8))
* implement fetchAllItemsFromDB function to retrieve all items from the database ([91b73f4](https://github.com/jabrown93/AURA/commit/91b73f43d53b4426075742ef8c946d645fd12bb4))
* implement fetchOnboardingStatus function and AppOnboardingStatus interface ([f184a55](https://github.com/jabrown93/AURA/commit/f184a55e0791b7ca463343f9508004c7ad7ab102))
* implement filtering functionality in GetAllItems and update related components for enhanced data retrieval ([6b8824d](https://github.com/jabrown93/AURA/commit/6b8824d24a83501e68b681d40d582a57abbda819))
* implement function to return all items in db and display them in frontend ([7fe1cd3](https://github.com/jabrown93/AURA/commit/7fe1cd32c3eb41d0b1d941f78d4c773a348d875b))
* implement GetAllSectionsAndItems function to fetch all sections and their items from the media server ([b8d8a1d](https://github.com/jabrown93/AURA/commit/b8d8a1d7359c104f6e458619a468caa63489188e))
* implement handling of temporary ignored items with scheduled job and notifications ([18a0f4f](https://github.com/jabrown93/AURA/commit/18a0f4fff5f92a91b2fe27af757ae441bb864197))
* implement intersection observer for lazy loading media items and enhance boxset display logic ([dc0cebe](https://github.com/jabrown93/AURA/commit/dc0cebe6c6889653096b526d69ee9f1609481204))
* implement JWT authentication middleware ([cbd8413](https://github.com/jabrown93/AURA/commit/cbd841371efae63be73b3c8f7ff4e0b172fa04ae))
* Implement Labels and Tags management for Plex integration ([35781e7](https://github.com/jabrown93/AURA/commit/35781e72a152407bec90b0a56e101b73c5048ebf))
* implement local storage for filtered and sorted items on home page ([18df844](https://github.com/jabrown93/AURA/commit/18df844739e64f12a26666c129cde3cf8088d4f9))
* implement login handler with JWT token generation ([68fb505](https://github.com/jabrown93/AURA/commit/68fb5058fb5cabe7c6ec05b4a1db1aae86202cd2))
* implement login page with password visibility toggle and error handling ([5b5b8f4](https://github.com/jabrown93/AURA/commit/5b5b8f4946abe97d7802b2fe5824f3218c84e4d7))
* Implement LogsFilter component with multi-level filtering options ([7f5f677](https://github.com/jabrown93/AURA/commit/7f5f677e60221a5ac40bcef0aecae5cccda705d6))
* implement MakeMediaServerAPIURL function to construct API URLs ([e930c85](https://github.com/jabrown93/AURA/commit/e930c85eb29a83042d31f6740c9b5d021f3be4ab))
* implement makePlural utility for consistent pluralization across components ([a83ed94](https://github.com/jabrown93/AURA/commit/a83ed94eac8d9b2436e3cae5b8d0b265d3f1a3f8))
* implement manual YAML import modal for media items ([d41b392](https://github.com/jabrown93/AURA/commit/d41b392695662c781852505d2811b7d104d62934))
* implement Mediux image URL generation and update download quality settings ([99c537f](https://github.com/jabrown93/AURA/commit/99c537f256759ecbe8187f9ea538b46c4ffdc4d2))
* implement Mediux WebSocket client for real-time updates and auto-download functionality ([3a907bc](https://github.com/jabrown93/AURA/commit/3a907bc774750e98cfeba67b4a96c123e3953da9))
* Implement MediuxUserCache for efficient user data storage and retrieval ([e39a23d](https://github.com/jabrown93/AURA/commit/e39a23d0e6b29d20aa38a9c6cf69f0e65dc1721c))
* Implement notification system for Sonarr episode upgrades ([9b95412](https://github.com/jabrown93/AURA/commit/9b954124c2e53809a7d9746984ab1303aa187e47))
* implement onboarding checks and conditional rendering in Navbar component ([9bfc5fc](https://github.com/jabrown93/AURA/commit/9bfc5fcb5ccc8a10e93a260141db2761dc58f36a))
* implement onboarding page with configuration steps and validation ([a02cb9f](https://github.com/jabrown93/AURA/commit/a02cb9f2cd52fe14062190eb1fc0e43f461177e4))
* implement pagination and library filtering in Home component for enhanced user experience ([d30f0ca](https://github.com/jabrown93/AURA/commit/d30f0ca632ec1ab2b8c122abced97acf1307a81b))
* implement Plex OAuth flow with PIN and server connection handling ([2df6e7a](https://github.com/jabrown93/AURA/commit/2df6e7a2354e07a5e8494d8afd1bcfb74594a1e8))
* Implement ProcessDownloadQueue function for handling download queue processing ([aa0b8f2](https://github.com/jabrown93/AURA/commit/aa0b8f271b7dfd802cbcebe2f927a4d812a19807))
* implement ResponsiveGrid component for dynamic column layout ([69e2f18](https://github.com/jabrown93/AURA/commit/69e2f18b6426b32f351052772f3028352fd60d91))
* implement reusable SortControl component and integrate it into media item and saved sets pages ([9d562b6](https://github.com/jabrown93/AURA/commit/9d562b655570a970b54ceb28c227844370551a15))
* implement safe start and restart for Plex WebSocket client with mutex control ([266638d](https://github.com/jabrown93/AURA/commit/266638df3062b773b355231dacc258929e5fcb06))
* implement SanitizedCopy function to mask sensitive config data for exposure ([87b7c30](https://github.com/jabrown93/AURA/commit/87b7c3044ee9f83a7c7fdcf29ff7a904545d74bf))
* implement SavedSetsPage and SavedSetsCard components with error handling and loading states ([d64848e](https://github.com/jabrown93/AURA/commit/d64848ea474d3e287eb3ae602bc39386f9c0304b))
* implement search filtering for user sets and update navbar for user page context ([b0e1aa5](https://github.com/jabrown93/AURA/commit/b0e1aa54d653b5dbe0771169d44dbb8b63b735f3))
* implement Settings page with configuration fetching and logging features ([4900da6](https://github.com/jabrown93/AURA/commit/4900da6e2348eef1dff40ff987c3208c901e9155))
* implement size comparison logic to improve file size change detection ([deb8552](https://github.com/jabrown93/AURA/commit/deb85529e867dcbefddd808c05fd94629be28e11))
* implement status fetching and refresh functionality in AppStatusPage ([c68946a](https://github.com/jabrown93/AURA/commit/c68946ab5a5a10b3d6e3a7cbb90ff73e18fa94f1))
* implement ThemeWrapper component for dark mode support ([0b52a7c](https://github.com/jabrown93/AURA/commit/0b52a7ce3331aa37349d6a1cdaa395a89f41dae2))
* Implement Windows path conversion for Docker in poster saving functionality ([8df44d5](https://github.com/jabrown93/AURA/commit/8df44d5e3d35c9910598ef75a96299d1f6301738))
* improve download queue item deletion by ensuring safe entry handling and enhancing logging ([8e89612](https://github.com/jabrown93/AURA/commit/8e896129f2960ec034fd87fbce2b655ed999259f))
* improve episode handling by using season number for episode keys in handleShow function ([a197a79](https://github.com/jabrown93/AURA/commit/a197a7951f3c57ae08f672fd7aa6d1a1a77212b7))
* Improve error handling and logging in getPosters function ([12248d2](https://github.com/jabrown93/AURA/commit/12248d2e7c9b49e0bfba07c01fd8ef480ff03516))
* improve error handling in SettingsPage by utilizing ReturnErrorMessage for clearer feedback and adding debug mode toggle functionality ([e8c5167](https://github.com/jabrown93/AURA/commit/e8c5167d9b7c59b9c999e1b257483a0f713b86e0))
* improve label addition logic with dynamic indexing for selected types ([c8c5e5f](https://github.com/jabrown93/AURA/commit/c8c5e5f95d39990a9b4cb28bba7a7c27631d9671))
* improve rating display format in success toast message ([c0fab78](https://github.com/jabrown93/AURA/commit/c0fab78974c2b733e0fed4b1651f994618b8f0e3))
* initialize JWT Token Auth in NewRouter and remove from AddRoutes ([1713106](https://github.com/jabrown93/AURA/commit/1713106de21d26961a81f700be8a2fedf225bfd5))
* integrate onboarding status checks in login page ([ef7a2ea](https://github.com/jabrown93/AURA/commit/ef7a2ea65bd281fcaab6dabe5978293198a4455a))
* integrate search query handling in MediaItemDetails for saved sets navigation ([e297f4b](https://github.com/jabrown93/AURA/commit/e297f4bf227771c4790f9f333e91bb65c37a4f80))
* integrate SortOptionsStore into page stores and create UserPageStore ([481654e](https://github.com/jabrown93/AURA/commit/481654e1034428fe58425fb607cd973086828fc7))
* integrate Zustand middleware for persistent state management ([100701a](https://github.com/jabrown93/AURA/commit/100701a42a574cb61a722abca7cb1483d3a010ff))
* introduce ClientMessage type and update API interactions for media server ([7bc7707](https://github.com/jabrown93/AURA/commit/7bc770720df9c7ad0eebd0ad71ceef8dc4cde085))
* Log final error details when all attempts to get posters fail in getPosters function ([2bf61cb](https://github.com/jabrown93/AURA/commit/2bf61cb1efa8d0a01dfa3a4d3d4e7887d8af9efa))
* log number of sets found and returned in item collection functions ([88a8d70](https://github.com/jabrown93/AURA/commit/88a8d70c505f4ac18e2bb247e20894e5adfffd2f))
* move refresh, rate, ignore item and view saved set to new dropdown menu option ([3718c2d](https://github.com/jabrown93/AURA/commit/3718c2dbe7a2047271588797169c692249652525))
* move ValidateMediuxToken function to a new file for better organization ([a21f06e](https://github.com/jabrown93/AURA/commit/a21f06e65264abbb1a5070459f447b14234cebf9))
* new cache to hold collection items from the media server ([0ec81dd](https://github.com/jabrown93/AURA/commit/0ec81dd57f16e99112193b36a79645ae9ab63090))
* new cache to hold items from mediux that have sets ([3b21ffa](https://github.com/jabrown93/AURA/commit/3b21ffaf704bfe34c29d87f1f05a364b1ec6e5c6))
* optimize image filtering in handleMovie to focus on relevant images for redownload ([913f33a](https://github.com/jabrown93/AURA/commit/913f33a8c8c14e2cc521d6afd88493d8ae2ca69a))
* Optimize library sections fetching by adding hydration check ([5edfbec](https://github.com/jabrown93/AURA/commit/5edfbec431cc8e1756945108ba3926771d93db61))
* pass app version to Navbar and AppFooter components ([1863c7f](https://github.com/jabrown93/AURA/commit/1863c7fdd0f0a9ec4636e93df6822d0dee5f8c9a))
* pass title prop to MediaItemRatings for enhanced display ([7c4c78b](https://github.com/jabrown93/AURA/commit/7c4c78b25c15c986b714fda000760065410fc642))
* Preload MediUX users in cache during runtime services initialization ([302e593](https://github.com/jabrown93/AURA/commit/302e59346b28bb3579c94512942e0165840fe33c))
* Print configuration details at startup if valid ([d1cdd2a](https://github.com/jabrown93/AURA/commit/d1cdd2aaeef3cb65fb465d6b2b5dc0b770c37068))
* refactor AppFooter to use custom hook for version management and release notes ([6b95ade](https://github.com/jabrown93/AURA/commit/6b95ade56b4f8f2030f5ea6266d646ee0cedceab))
* refactor boxset display to use new carousel and download modal components, improving rendering logic and structure ([f248eaf](https://github.com/jabrown93/AURA/commit/f248eaf211e1009b23bb34ba1e0f77b594835fcb))
* Refactor ChangelogMarkdown component to include versioning props and enhance rendering logic ([527875d](https://github.com/jabrown93/AURA/commit/527875d9c36dce68a259bd73059a472fd7ff5487))
* refactor CollectionsDownloadModal to use new download service and update props ([8bd95e6](https://github.com/jabrown93/AURA/commit/8bd95e6d1660115dcfb147a465c1bf7740731a7f))
* refactor CollectionsPage to use updated data fetching and improve item properties ([7acb3cf](https://github.com/jabrown93/AURA/commit/7acb3cfa39feb865f0ae82446d8a28afd10c4c3e))
* refactor DownloadQueuePage to use new data fetching methods and update entry key references ([d083076](https://github.com/jabrown93/AURA/commit/d08307654fa1fdbe2919d3b9f1b83647064c46a6))
* refactor handleMovie function to improve media item change detection and auto-add new collection items ([68149ed](https://github.com/jabrown93/AURA/commit/68149ed10b185bee453dbb0a0a228f7776ed62b8))
* refactor hydration logic in store interfaces for consistency ([958da70](https://github.com/jabrown93/AURA/commit/958da70a5b0d07ae368535f31c8c8c5f5ce0c5fc))
* refactor library section to support multiple paths instead of a single path ([b82078c](https://github.com/jabrown93/AURA/commit/b82078cac1a88ab1cd53387e31ad2fe95e957ac9))
* refactor loading step badge logic to use centralized styling function ([6cfb7b7](https://github.com/jabrown93/AURA/commit/6cfb7b7e95af0127b18738893449db449318f5b0))
* refactor LogsPage to improve log clearing functionality and enhance action label handling ([9318da7](https://github.com/jabrown93/AURA/commit/9318da7c663b54b171a31c827d1cd42619b01065))
* refactor main image selection logic in HandleTempIgnoredItems and add getMainImage function ([2e88693](https://github.com/jabrown93/AURA/commit/2e8869340483d61422d751edb61789479ac0c3e9))
* refactor media item interfaces and add new sets management structure ([f3015de](https://github.com/jabrown93/AURA/commit/f3015de3880a97c0895c74b911d24c611f5545ef))
* refactor MediaItem usage in processShowResponse and processMovieCollection functions ([9597e71](https://github.com/jabrown93/AURA/commit/9597e71de3c95d78f80768531665d621d3eca05a))
* refactor MediaItemPage to improve data handling and update state management ([6c46779](https://github.com/jabrown93/AURA/commit/6c46779749b88adfd4e5657af5f6c659b682a07b))
* refactor Mediux_GetImage and Mediux_GetImageURL to use MediuxImageQuality type for quality parameter ([1dec8d4](https://github.com/jabrown93/AURA/commit/1dec8d4d9379bd9af1daf361aaeaa6242248d2f0))
* refactor poster set type options and add filter ignored options ([8322e16](https://github.com/jabrown93/AURA/commit/8322e160ac5ec91d788409b9a66d7b41a6d40b11))
* Refactor search input handling in Navbar for improved state synchronization ([85b1fdc](https://github.com/jabrown93/AURA/commit/85b1fdcc598a647ca7f2a787787bf0ce4718cc37))
* Refactor search results display for improved responsiveness and layout ([3583e8f](https://github.com/jabrown93/AURA/commit/3583e8f8f69689d6ce9da75ef284dbd1bf3c9087))
* refactor SelectItemsPerPage component to allow custom values ([aa335ba](https://github.com/jabrown93/AURA/commit/aa335ba781b8113b2d382f04ec2c7e431ef126b9))
* refactor SelectItemsPerPage component to allow custom values ([a63e22a](https://github.com/jabrown93/AURA/commit/a63e22a40074896616dd198ad5db97f2928d4079))
* refactor sendFileDownloadNotification to use structured media item and set details ([f890dbd](https://github.com/jabrown93/AURA/commit/f890dbdfcbef7d8ed62e40bd21ca057232bb3d30))
* refactor settings page to use modular components for improved organization and maintainability ([7c15530](https://github.com/jabrown93/AURA/commit/7c155304f84afb20e821912082d898a6f352425d))
* refactor VACUUM logic to include database size checks and update freelist_count threshold ([f408bdf](https://github.com/jabrown93/AURA/commit/f408bdf487194d4362b16883aff616e10e553a16))
* refine tsconfig.json by removing unused options and streamlining include paths ([220887f](https://github.com/jabrown93/AURA/commit/220887f4a18637afe6d37341d76aa4f3081c816d))
* remove .graphql files from .gitignore to allow tracking of GraphQL schema files ([fea9bed](https://github.com/jabrown93/AURA/commit/fea9bedc4d41cd982659e5da1e21fb6198ffe75f))
* remove deprecated boxset conversion functions and add new set reference handling ([e7bf4ff](https://github.com/jabrown93/AURA/commit/e7bf4ff096dc97e5c5f1ac72d3ed884d96d457a8))
* remove error logging for missing show sets in GetShowItemSets function ([46bc332](https://github.com/jabrown93/AURA/commit/46bc3324cbf23abd65e73f39bc180da6f44dbdd9))
* remove redundant file existence check in AddToQueue function ([a9a3e5f](https://github.com/jabrown93/AURA/commit/a9a3e5fc277d9d09d0e065153e1f25b797d397f1))
* Remove unused season naming convention options from ConfigSectionImages ([57f2e86](https://github.com/jabrown93/AURA/commit/57f2e86812df91ab9466a745f1ba8da7dd0d8476))
* replace Carousel with ResponsiveGrid for improved layout in CollectionItemPage ([152d0e7](https://github.com/jabrown93/AURA/commit/152d0e77a1f21dc834c9f8df9da033e1c82ab16f))
* replace Checkmark icon with Database icon for media item existence indication ([52081a3](https://github.com/jabrown93/AURA/commit/52081a3e6a536b4fb252a0355d9106d15d29c26c))
* replace Input with Textarea for notification message editing ([f762700](https://github.com/jabrown93/AURA/commit/f762700396a092b6abb47d7e8811b4d78733bc19))
* replace mediux.svg with mediux_logo.svg in AppFooter component ([234ffc1](https://github.com/jabrown93/AURA/commit/234ffc1a619feea290b19e1a7b6be26614a39ae2))
* replace Minimize2 and Maximize2 icons with GalleryHorizontalEnd in ViewDensitySlider ([fbe4755](https://github.com/jabrown93/AURA/commit/fbe47552cae898bfa70e5c2a6c1c4b69c6165bf8))
* reset media item filter on clearing user and type filters in SavedSetsPage ([7a35f42](https://github.com/jabrown93/AURA/commit/7a35f4267a2e44e0f81661afa9b4e1baeddb42d0))
* restructure app configuration types and remove deprecated onboarding interface ([a5e35ff](https://github.com/jabrown93/AURA/commit/a5e35ff3478fc057ec15c08e41ddb183f6732d58))
* revamp Sonarr webhook integration to handle season poster downloads ([9718e30](https://github.com/jabrown93/AURA/commit/9718e3057784bb698a0a79367354fe7f4c9c12ab))
* Revamped Download Modal logic to allow for better handling for failed downloads ([e2c32c1](https://github.com/jabrown93/AURA/commit/e2c32c1bdaecc93cf55c61c67dfdaa1ebe0a8e2f))
* Simplify Navbar placeholder logic and improve search functionality ([8585422](https://github.com/jabrown93/AURA/commit/8585422bb42de66f65b9e7f701e4b34de14303ff))
* simplify notification template diff by removing unused notification types ([000ed95](https://github.com/jabrown93/AURA/commit/000ed95b3b88eab0c6289c7f0c172ac7fe3f0ceb))
* simplify query in v1_2_ConvertOldData by removing specific conditions from SavedItemsBackup1 ([6185a11](https://github.com/jabrown93/AURA/commit/6185a11a3bdee8406443dfaf2589aff1df6feae2))
* simplify SetPage component by replacing complex rendering logic with ShowFullSetsDisplay component ([477e348](https://github.com/jabrown93/AURA/commit/477e348ebd789290d11d943fca99bf0ba34cb3fb))
* skip non-movie items in BoxSet collections during item processing ([fed6b40](https://github.com/jabrown93/AURA/commit/fed6b4096c5cdca58b3347e066f7072196795f81))
* sort actions in LogsFilterContent for improved usability ([8b9aa22](https://github.com/jabrown93/AURA/commit/8b9aa2268e96ea3ef63514e1f6c4f5da6798669a))
* standardize MediuxUserInfo property names to camelCase ([0968ba1](https://github.com/jabrown93/AURA/commit/0968ba1cbbc5b711212f22fd5ad79277b4833c4a))
* Standardize naming convention for all image types. Remove SeasonNamingConvention from config and functions ([655bbac](https://github.com/jabrown93/AURA/commit/655bbacc2842d62e31717fcee38ca30653ca1832))
* standardize response and request for each api route ([ef63e92](https://github.com/jabrown93/AURA/commit/ef63e92624aef33ba4d6b307bad8ece78d13df15))
* Update .dockerignore to include frontend/.next and run_frontend ([e996259](https://github.com/jabrown93/AURA/commit/e996259ed3dcedbb1f336df4a406f49b04123f46))
* update .prettierignore to include coverage directory ([bbb0db0](https://github.com/jabrown93/AURA/commit/bbb0db01c4f655131b0b5e34074f9d7844b6658a))
* update .prettierrc.json to standardize formatting options ([e71245d](https://github.com/jabrown93/AURA/commit/e71245d37aa7972e36bdce64c5682b5a030fce7d))
* update authorization header condition to include additional Mediux API URL ([9b2086e](https://github.com/jabrown93/AURA/commit/9b2086e317fb2729257b170176e84bd58010d9c1))
* update cache on media item fetch for Emby and Plex ([bade2ea](https://github.com/jabrown93/AURA/commit/bade2ea65b53bf259717aa952a3ab161266b2cbc))
* update cancel button text in PosterSetCarousel for better UX ([a8bee85](https://github.com/jabrown93/AURA/commit/a8bee8562fb50405fe98508c0312ffc52e3bd80a))
* update changelog with new label/tag option and dropdown menu for media actions ([8f5254b](https://github.com/jabrown93/AURA/commit/8f5254b41a568791e2f68a458d3951cbe1160534))
* update CHANGELOG.md to reflect new config structure and added features ([64becb7](https://github.com/jabrown93/AURA/commit/64becb70468a4806bf6c3ae403902cce52994dba))
* update CollectionItemPage to use new data structure and enhance sorting options ([5e0d13a](https://github.com/jabrown93/AURA/commit/5e0d13a60a880cd5460487b1282610402c9dcf41))
* update configuration documentation with authentication options and Argon2 password example ([4cc182a](https://github.com/jabrown93/AURA/commit/4cc182ab9ed5195c3fda5e3ca6b4470bd61c3525))
* update configuration documentation with placeholders for sensitive values and add Sonarr/Radarr integration section ([6b5526d](https://github.com/jabrown93/AURA/commit/6b5526dc44d52633a26c4e1e1628b1d972556f0a))
* update configuration files and dependencies for improved functionality and compatibility ([89082b9](https://github.com/jabrown93/AURA/commit/89082b94f27a67ed2d195eba531f1533e42d669b))
* update database ignore functionality to support new ignore mode for when user wants to ignore until new sets are available ([029fa2b](https://github.com/jabrown93/AURA/commit/029fa2b8a6efab551063c85a3b74b4170ce1c29c))
* update DBPosterSetDetail interface and introduce DBSavedItem for improved database record structure ([784d782](https://github.com/jabrown93/AURA/commit/784d7821b2156488f20355584431552534e6a6cc))
* update dependencies in package.json and package-lock.json ([3b2d761](https://github.com/jabrown93/AURA/commit/3b2d761754f1ebebe92603df9932da348e6cefe8))
* update download size and file count on skipping media items in DownloadModal ([56fbef7](https://github.com/jabrown93/AURA/commit/56fbef74e70498a1033ddf49a48c91727f8dc1a7))
* update eslint configuration to enhance TypeScript and React support ([d729d1b](https://github.com/jabrown93/AURA/commit/d729d1b79ed1b2020ed5d742e3fcbd3619460f27))
* update go.mod and go.sum with new dependencies and version upgrades ([2187536](https://github.com/jabrown93/AURA/commit/2187536b59a82f65bf795e49f83512f83378b7f3))
* update JumpToTop component to include additional paths and adjust button positioning ([dd71bb0](https://github.com/jabrown93/AURA/commit/dd71bb07e0e103cbbe7f568f38fdaef2733eca37))
* Update label and tag handling to support selected types in Plex and Sonarr/Radarr ([97c982b](https://github.com/jabrown93/AURA/commit/97c982b217fc2c8306e40fb6007fe245af4f0651))
* Update local search input state when external search query changes ([c6402d9](https://github.com/jabrown93/AURA/commit/c6402d924ae1e33d06ba9851404efa6fdd71e456))
* update LoginPage to use attemptLogin for authentication and fix casing in onboarding status check ([3174607](https://github.com/jabrown93/AURA/commit/317460772816337765fb06736054b91cd1ca874b))
* update media item and section in Global_Cache_LibraryStore after fetching collection items ([6748ee5](https://github.com/jabrown93/AURA/commit/6748ee5f7fd2d9903354e1693e5bd88e1538d61d))
* Update media item routing and API endpoints for improved asset handling ([5c87066](https://github.com/jabrown93/AURA/commit/5c870664051b4837fcc047aa07624277df38897f))
* Update media section title based on filtered media item types ([edbf7e1](https://github.com/jabrown93/AURA/commit/edbf7e16aea9c3308431defe21cc18008e292955))
* Update naming convention for special season posters in Plex_DownloadAndUpdatePosters function ([b9805ee](https://github.com/jabrown93/AURA/commit/b9805eeca15692e0fa634169a1dd2f96f59f7c81))
* update notification messages and integrate app start notification ([fa99f18](https://github.com/jabrown93/AURA/commit/fa99f18211f6cc6d80b0dfbe21e75cf77d5f3165))
* update notification settings structure to support multiple providers and enable/disable functionality ([ff1d590](https://github.com/jabrown93/AURA/commit/ff1d590b3eae97188e1cb585d4a84b488ae78f28))
* update Plex_GetAllImages to return all images and filter non-local images in Plex_GetNewImage ([7b10a92](https://github.com/jabrown93/AURA/commit/7b10a92d9169b3953568b56867bc5d7b1aa56014))
* update poster set type from 'movie' to 'collection' in processMovieCollection ([f51d4e0](https://github.com/jabrown93/AURA/commit/f51d4e0d8a931f91aeeefdc825a8043fffa009a0))
* update PrintAppStartUpDetails to set application configuration values ([319ffa8](https://github.com/jabrown93/AURA/commit/319ffa8f554891b01a7ed24019fdd3f3d58e2a32))
* update progress handling in PosterSetCarousel to display warnings and improve error messages ([7947a07](https://github.com/jabrown93/AURA/commit/7947a0778e246ec433d8ddb87a0d522daa63da33))
* update routing and add MediaItemPage component for detailed media display ([caf6302](https://github.com/jabrown93/AURA/commit/caf630278de92f8494e91944540f587477c6de3a))
* update SavedSetsCard to use new typography components and add external link to view set ([a9ad05b](https://github.com/jabrown93/AURA/commit/a9ad05b50dcee7851bea483ae6a839ceaedbea4e))
* update SettingsIcon styling to indicate newer app version ([d81d077](https://github.com/jabrown93/AURA/commit/d81d0774acd71be74798c5a5dfc24ff44206a954))
* Update SR_CallHandleTags to include selected types for media item ([56b3480](https://github.com/jabrown93/AURA/commit/56b3480a5976ef32ee412ab38961feb93c4866e9))
* update StoreMediuxItems to handle separate movie and show slices, enhance logging for item counts ([bf057e1](https://github.com/jabrown93/AURA/commit/bf057e1e1027c8e6199998e1c777e3ea572e345c))
* update StoreMediuxItems to handle separate movie and show slices, enhance logging for item counts ([50d7838](https://github.com/jabrown93/AURA/commit/50d7838a2e2c7b1a64c4e8d0e44b3431e2155fa5))
* update styling for update available link in AppFooter ([4c969ba](https://github.com/jabrown93/AURA/commit/4c969ba3b4fed06845ab516b7609a1f945db9048))
* update swagger docs ([f25cae1](https://github.com/jabrown93/AURA/commit/f25cae169edce9848d89898c4854d3a09b1d1049))
* Update title search to match individual words in query ([71c31ac](https://github.com/jabrown93/AURA/commit/71c31ac35ecd8582a616fca39d8a0070a56de261))
* update to new mediux endpoint for content with sets ([b853254](https://github.com/jabrown93/AURA/commit/b8532545f3aef799c89cd14c78326506bd59a2d1))
* Update version to v0.9.17 and enhance user preferences with default image filtering options ([fbf9ad5](https://github.com/jabrown93/AURA/commit/fbf9ad509d2ee70d81f0d72b3b4a07faf32a421f))
* update version to v0.9.71 and add changelog entries ([6581640](https://github.com/jabrown93/AURA/commit/6581640972c1c779ea2f1c871b94233442cc3122))
* update version to v0.9.72 and add changelog entries ([bccf524](https://github.com/jabrown93/AURA/commit/bccf5249f933e033d0737bd5814ed76098a0aa6a))
* update version to v0.9.80 in VERSION.txt and version.json ([1c7da7c](https://github.com/jabrown93/AURA/commit/1c7da7c4f12605ad90e2e70b4b36e6deda5e9cf5))
* update version to v0.9.92 and enhance changelog with new features and fixes ([2046481](https://github.com/jabrown93/AURA/commit/20464819b4eeff710d2f09cff2e6d02c4dd2388f))
* update/add functions and move package for organization ([033ace9](https://github.com/jabrown93/AURA/commit/033ace9cb334dcdddfc161b1d79638923025078c))
* update/add functions and move package for organization ([b831a22](https://github.com/jabrown93/AURA/commit/b831a227ed5550ab25a5d0ca50472b688306b837))
* update/add functions and move package for organization ([bec33e0](https://github.com/jabrown93/AURA/commit/bec33e07c28ded54ab5b0105599d66053269bcd6))
* update/add functions and move package for organization ([8a0ebb7](https://github.com/jabrown93/AURA/commit/8a0ebb75391036604ef3e7c4e3fc8de78bd74d79))
* update/add functions and move package for organization ([d0106f8](https://github.com/jabrown93/AURA/commit/d0106f86cb83faf2a9843f321a6109303976ea09))
* update/add functions and move package for organization ([8d9ddc8](https://github.com/jabrown93/AURA/commit/8d9ddc8c862da6ff8e57f8908224972e93a1f21b))
* update/add functions and move package for organization ([8ad7ed9](https://github.com/jabrown93/AURA/commit/8ad7ed9550659e2bcffa0138c424e4279b6d08ee))
* update/add functions and move package for organization ([8f29a0d](https://github.com/jabrown93/AURA/commit/8f29a0dd836e8f7ef452931c37ccc91f1d07bcfa))
* use responsive grid on collections page ([52df770](https://github.com/jabrown93/AURA/commit/52df770c94a0bbb02632d30699632caaa358e376))
* use responsive grid on download queue page ([14a127e](https://github.com/jabrown93/AURA/commit/14a127e9542e00fe9a4a38a102ec8db6c58c08d4))
* use responsive grid on media item card and page ([51dae2c](https://github.com/jabrown93/AURA/commit/51dae2cc201493441bbb7adaf9aa1184b4e8024e))
* use responsive grid on saved sets page ([3261bb1](https://github.com/jabrown93/AURA/commit/3261bb16879525876ebeca3875700e24f43a68c8))
* Wrap ChangelogContent in Suspense for improved loading state handling ([933061d](https://github.com/jabrown93/AURA/commit/933061d31a26bcea371207e2e7771959091e8289))


### BREAKING CHANGES

* images now publish per release (and :edge per main push)
rather than on every code push, and version tags are no longer overwritten.

Claude-Session: https://claude.ai/code/session_01UkPKZFz9vn7L4WD2zXgSVR

* ci: label :edge-<sha> from the built commit; fix changelog path in docs

Address PR review:
- release.yml: derive the short sha for :edge-<sha> (and the edge APP_VERSION)
  from the checked-out HEAD instead of GITHUB_SHA, so on a release run the tag
  describes the semantic-release bump commit that is actually built, not the
  triggering commit.
- docs/ci.md: the changelog file is frontend/public/CHANGELOG.md, not CHANGELOG.md.

Claude-Session: https://claude.ai/code/session_01UkPKZFz9vn7L4WD2zXgSVR

* Potential fix for pull request finding

Co-authored-by: Copilot Autofix powered by AI <175728472+Copilot@users.noreply.github.com>

## [0.9.100] - 2026-04-01

### Fixed

- Fixed issue where Save Image Locally option was not getting correct Season/Episode number when episode number was greater than 99.

---

## [0.9.99] - 2026-03-31

### Added

- Added option for users to ignore a Media Item until new sets are available for it. This is to help with items that have sets that you are not interested in downloading, but you still want to keep track of when new sets become available for it.
- Added more logging for the Autodownload process to help diagnose issues with it not working properly for some sets.
- Added support for multiple paths for library sections.

### Fixed

- Fixed issue where Shows with 0 sets would cause a panic error on the Media Item page.
- Fixed issue where items with more than 1 set would not get correct information from MediUX, causing them to not show up in the UI properly.
- Fixed issue where getting Library Section Options for the Settings page would fail after the onbaording process was completed.

---

## [0.9.98] - 2026-03-28

### Added

- Added new MediUX endpoint to fetch items with sets for more accurate results.
- Added set creator to Download Queue entries for better tracking of where sets are coming from.

### Fixed

- Fixed issue where multiple sets being sent to Download Queue at the same time would cause some sets to be missed.
- Fixed issue where User page would not properly update when selecting different library sections that don't have any sets available for them.
- Fixed issue where Show Sets that were empty would throw an error (different than handling of movie sets).

---

## [0.9.97] - 2026-03-24

### Fixed

- Fixed issue where Plex WebSocket client would not properly stop when changed from the Settings Page.
- Fixed issue where migration v1 to v2 was taking too long.
- Fixed panic error if Plex Server returned a non-200 response.
- Fixed issue where user could not delete items from the download queue.

---

## [0.9.96] - 2026-03-22

### Fixed

- Fixed issue where duplicate Media Items were showing on the Home Page.
- Fixed issue where Rate Media Item modal would not show the current user rating for the media item properly.
- Fixed issue where "Clear All Filters" button on Saved Sets page would not clear the "On Server" filter.

---

## [0.9.95] - 2026-03-20

### Added

- Added support for Auto Download for movies.
- [#131](https://github.com/mediux-team/AURA/issues/131) Added support for downloading future movies that are added to a collection.
- Added fallback to "Original Title" for Plex items when Title is empty.
- [#130](https://github.com/mediux-team/AURA/issues/130) Added support for future image types per set. This allows you to select any image type to be automatically downloaded if they are ever added to a set.

### Fixed

- [#136](https://github.com/mediux-team/AURA/issues/136) Fixed issue where "Future Updates Only" was still applying Labels/Tags for items that were added to the database.
- [#135](https://github.com/mediux-team/AURA/issues/135) Fixed issue where if Title is blank, it would cause issues with displaying the media item in the UI.
- Fixed issue where Sonarr/Radarr items would switch to monitored when they were updated from the Sonarr/Radarr Apply Tags feature.
- Fixed issue where image count was showing up as multiple even though there was only one image in the set for that item.

### UI Tweaks

- Made the Saved Sets page bulk edit mode more visually distinct by adding a border to selected items and changing the cursor to default when hovering over non-selected items.

---

## [0.9.94] - 2026-03-18

### Added

- Added new "On Server" filter option on the Saved Sets page to allow filtering of sets based on whether the media item exists on the media server. This required a new database field to track whether the media item exists on the media server, which is updated during the fetching of media items from the media server and during the check for media item changes job.

---

## [0.9.93] - 2026-03-17

### Added

- New floating "Edit" and "Save" buttons for the Settings Page to replace the previous Edit button that was hard to notice.
- Changed input for Notification message to Textarea to allow for better formatting of messages.
- Added support for HTML in Pushover notifications to allow for better formatting of messages.

### Fixed

- Fixed issue where Jellyfin/Emby Mixed library type would not show up on list of options during onboarding/settings.
- Fixed issue where enabling "Remove Overlay Label" for Plex would not be detected properly during saving.
- Fixed issue on Download Queue page where error would showup if no Sets were available.
- Fixed issue where Current Images for Shows were not showing up in order.
- Fixed issue where default notification template had a bad variable.

### UI Tweaks

- Fixed issue where "Jump to Top" button was spread out too far.
- Fixed alignment of "Refresh" button.

---

## [0.9.92] - 2026-03-15

### Added

- [#133](https://github.com/mediux-team/AURA/issues/133) Added option to remove "Overlay" label from Plex media items only when a poster image is downloaded. This allows Kometa to reprocess the image and apply the overlays. This is a Plex exclusive feature and can only be used if you have "Overlay" in your "Remove" list for the Plex application under "LabelsAndTags".

### Fixed

- Fixed issue where Plex labels were not being applied for each selected image type during downloads.

---

## [0.9.91] - 2026-03-14

### Added

- Added option to test notification templates in the Settings/Notifications section. This will send a test notification with the current template to the configured notification providers to allow you to see how the notification will look.
- Added option to customize the "Auto-Download" Notification title and message.
- Added option to customize the "Download Queue" Notification title and message.
- Added option to customize the "New Sets Available for Ignored Items" Notification title and message.
- Added option to customize the "Check For Media Item Changes Job" Notification title and message.
- Added option to customize the "Sonarr" Notification title and message.

### Fixed

- Fixed issue where Clear Temp Images button was pointing to an old route that was removed in the backend rewrite, now it points to the correct route for clearing temp images.

---

## [0.9.90] - 2026-03-13

### Added

- Added support for Mixed library type for Jellyfin/Emby media servers.

### Fixed

- Fixed issue where Library Titles with leading/trailing whitespace would not be filtered correctly on the Saved Sets page.

---

## [0.9.89] - 2026-03-12

### Added

- Added option to reapply images to Plex Items when they are refreshed in Plex. Plex exclusive feature. Shoutout to Geralt for the suggestion and most of the implementation!
- Added option to change "Items Per Page" on all pages. Shoutout to Geralt for the implementation!

### Fixed

- Reduced database file size by improving automatic SQLite vacuuming.
- Fixed issue where Media Items that no longer exist on the Media Server and had no sets available for them would still show up in Rating Key Change Job (now named: Media Item Change Job).
- Fixed issue where Duration/Size changes were not being detected properly for Autodownload checks. This causes images to be redownloaded when there are minor system-level changes that occur to the media files (e.g. metadata changes, container changes, etc.) that do not actually indicate a real change to the media item that would require new images. This is fixed by adding a threshold for size and duration changes to be considered a real change that requires new images.

---

## [0.9.88] - 2026-03-11

### Fixed

- Fixed issue where episode size changes were not being detected properly for Plex media servers.
- Fixed issue where titlecards for Special Seasons had blank season numbers, causing issues with autodownload and viewing titlecards on the media item page.

---

## [0.9.87] - 2026-03-10

### Fixed

- Fixed issue where backdrop and poster images were not being downloaded because of the batch processing changes. This was due to the download happening too quickly and the media server not having enough time to update the images before the next download was attempted. This has been fixed by splitting the batch processing into 3 steps: first it will download the posters, then the backdrops, and finally the season posters and titlecards. This allows the media server to update the images properly before the next download is attempted.
- Fixed issue where Jellyfin/Emby Boxsets/Collections that contained shows were being duplicated on the Home Page. This was due to the way the media server was returning the items in the set. This has been fixed by removing any shows/seasons/episodes from the Boxset/Collection item.

---

## [0.9.86] - 2026-03-09

### Added

- New batch processing for downloads to improve performance when downloading large sets of images.
- Added new Filter option for Home page that allows you to filter out Media Items that have no sets available for them. This is to help users who have large libraries and want to focus on items that have sets available.

---

## [0.9.85] - 2026-03-09

### Added

- Added auto-refresh to the App Loading page every 3 seconds to check if the backend API is ready, improving user experience during startup.

### Fixed

- Fixed issue where App Loading page was not working properly when the backend was still booting up.

---

## [0.9.84] - 2026-03-09

### Added

- Added new optional limit parameter to the API route for fetching media server items to allow limiting the number of items returned for better performance on large libraries.
- New shared http client for faster requests to external services.

### Fixed

- Fixed issue where Autodownload was not respecting the "Autodownload Off" for Saved Sets.
- Fixed issue where Autodownload would not properly display reason for redownload for episode changes.
- Readded Fetch Episode Last Updated Date logic as an optional part of the startup and home page fetching. This was because it slows down significantly when fetching large libraries, but it is needed for the recently added sorting by recently added episodes on the Home Page. This is now an optional part of the startup and home page fetching that can be enabled with the `EnableSortByEpisodeAddedDate` config option under the MediaServer section.
- Fixed Panic error for Jellyfin/Emby users when Media Item is not found.
- Fixed issue where size of episode for Jellyfin/Emby media servers was not being set. Since this is now fixed, it may cause autodownload to redownload episodes for these media servers since the size will now be different than what is currently in the database.
- Removed redundant code for refreshing metadata for Plex, increasing performance when applying images to Plex media items.

---

## [0.9.83] - 2026-03-07

### Added

- Added number of images in each download type to the download modal for better context when downloading images.

### Fixed

- Standardized the way filters use types for safety.

---

## [0.9.82] - 2026-03-07

### Fixed

- Fixed issue where logging was not occurring for scheduled jobs. This was due to a missing call to log the logger after the job function was executed. This has been fixed by adding a call to `ld.Log()` at the end of each job function.
- Fixed issue where User Page "In DB" filter would not work correctly.
- Fixed issue where some downloads were not reaching 100% in the Download Modal due to a mismatch in the way progress was being calculated.

---

## [0.9.81] - 2026-03-06

### Added

- Added sorting and tracking of episode last added date for better user experience when sorting by recently added episodes on the Home Page.

### Fixed

- Fixed issue where sorting was not working on the User Page.
- Fixed issue where Sonarr webhook would not find Media Item in Media Server after 10 second wait, increased retries and added more logging for better debugging of this process.
- Fixed issue where Boxsets would query Media Server for each item in the set, causing performance issues for large sets. Now it will query for the by set when accordion is opened and cache the results for future use.
- Fixed issue where Showsets would query Media Server for each item in the sets, causing performance issues for large sets. Now it will query for the by set when scrolled into view and cache the results for future use.

---

## [0.9.80] - 2026-02-16

### Breaking

- This is a massive rewrite of the backend to organize the codebase better and prepare for future features. Because of this, there are likely to be some bugs that slipped through testing. Please report any issues that you find to the Github issue page.
- There is a new config structure that is used internally. Please make a backup of your DB file and your config.yaml file just in case.

### Added

- New database schema. This is a breaking change, but all existing data should be migrated automatically. The new schema is more organized and will allow for better performance and future features.
- New App Loading page so that you can see the current status of the backend API.
- New ignore feature will allow you to mark an item as ignored until a set is available for it. This option is only available for items with no sets.
- New User Preference option to allow viewing of the MediUX image date last modified.
- New Custom Notifications feature to allow users to create their own custom notifications for different events in the app.

---

## [0.9.77] - 2026-01-15

### Fixed

- Fixed issue where Series didn't have any Seasons/Episodes, causing panic error during AutoDownload.
- Fixed issue where Manual Import from MediUX would not properly handle missing information.
- Reordered startup process to ensure database is initialized before attempting to connect to external services.
- Fixed issue where database had inflated size due to migration. Added automatic vacuuming after migration to reduce database size.

---

## [0.9.76] - 2026-01-09

### Added

- Added new Login With Plex button for easier authentication with Plex Media Servers.
- Added multiple retry logic for connecting with Sonarr/Radarr during startup for better reliability.

### Fixed

- Fixed default logging level to INFO when onboarding.
- Fixed issue where if no Season Posters are found during AutoDownload, it would cause panic error.
- Fixed issue where Sonarr Webhook integration would update database even if no images were downloaded.

---

## [0.9.75] - 2026-01-05

### Added

- Added new clear search button to Search Bar in Navbar for better user experience.

---

## [0.9.74] - 2025-12-31

### Added

- Added new "Manual YAML Import" action. This will allow you to use the YAML from MediUX to manually import poster sets to your media server. Keep in mind that downloads through this method will not be tracked in the aura database, so auto-downloads and rechecks will not apply to these sets.

### Fixed

- Fixed issue where rating modal was being cut off on smaller screens.

---

## [0.9.73] - 2025-12-30

### Added

- Revamp Sonarr Webhook integration so that it is more robust and better at handling errors. Will now handle Season Poster downloads too.

---

## [0.9.72] - 2025-12-30

### Added

- Added better colors to "New Version Available" footer for better visibility.
- Added "New Version Available" to Settings Icon for better visibility.
- Added option to add labels/tags for each selected type in the Settings/Onboarding UI.
- Moved "Refresh Metadata", "Rate", "Ignore Set" and "View Saved Sets" option to new dropdown menu on Media Item page.

---

## [0.9.71] - 2025-12-29

### Added

- Added new option to refresh metadata for Media Items from Media Item Page. For Shows, this will allow you to refresh metadata for specific seasons as well.
- Added option to rate items in your Plex library from the Media Item Page.

---

## [0.9.70] - 2025-12-27

### Added

- Added better logic for checking Plex images when saving locally.

---

## [0.9.69] - 2025-12-26

### Added

- Added better UI for Recheck Status output on the Saved Sets Page.
- Added 'Clear All' button to the Recheck Status output on the Saved Sets Page for better user experience.

### Fixed

- Fixed issue where aura would select already selected image when downloading new images.
- Fixed issue where "-thumb" suffix was not being added to titlecard images. This is to standardize naming conventions between Plex/Emby/Jellyfin.
- Fixed issue where notifications would be sent even when the Notifications section was disabled in the config.

---

## [0.9.68] - 2025-12-19

### Added

- Added list of image types present in the database to the Database icon popover in the MediUX Carousel for better context.

### Fixed

- Fixed issue where using "static" episode naming convention would cause errors when downloading Titlecards with non-standard episode numbers (e.g. 1x03).
- Fixed typo in Download Modal error message for Titlecards and Special Season Posters.
- Fixed issue where Download Modal popover for existing database items would be cut off on smaller screens.
- Fixed issue where Download Modal item would not show green border when all tasks were successful.
- Fixed issue where Gotify token would be masked after changing it in the Settings Page.

---

## [0.9.67] - 2025-12-17

### Added

- Revamped Download Modal logic to allow for better handling for failed downloads.
- Added more icons to Download Modal buttons for better visual context.

### Fixed

- Fixed issue where Download Modal would not properly update button text when toggling between "Add to Database Only" and normal download options.
- Fixed hydration issue in Download Modal and Saved Sets Page.
- Fixed issue where Download Modal would not show cursor pointer on Database icon hover.
- Fixed issue where Download Modal button icon would not update properly when toggling between options.

---

## [0.9.66] - 2025-12-16

### Added

- Changed Download Modal to show progress inline with image type for each item.
- Changed Download Modal progress bar to show current step in download process.
- Changed Download Modal to show currently applied sets for better context when downloading images.

### Fixed

- Fixed issue where Download Modal would not show proper error message when download failed.

---

## [0.9.65] - 2025-12-12

### Fixed

- Fixed issue where refreshing on the User Page would cause library section options to not load correctly.

---

## [0.9.64] - 2025-12-11

### Breaking

- SeasonNamingConvention config option has been removed. Please update your configuration accordingly. Read below for more information.

### Added

- Standardized naming convention for image files. This is to help future proof users who want to migrate from Plex to Emby/Jellyfin. The new naming conventions are as follows:
  - Posters: Movie/poster.jpg or Show/poster.jpg
  - Backdrops: Movie/backdrop.jpg or Show/backdrop.jpg
  - Season Posters: Show/seasonXX-poster.jpg
  - Special Season Posters: Show/season-specials-poster.jpg
  - Titlecards: Show/Season #/episode.jpg

  Please note that if you were using SeasonNamingConvention before, this is no longer supported. SeasonNamingConvention was using to determine the Season number but is no longer needed for the new format since all images are saved in root folder. Episode naming conventions remain unchanged. Episode naming for those using "static" will now use the currrent episode numbering format (e.g. S01E01.jpg or S1E1.jpg).

### Fixed

- Fixed issue where running aura in Docker for Windows would cause errors with path names not matching.

---

## [0.9.63] - 2025-12-09

### Fixed

- Fixed issue where response is nil when MediUX returns an error, causing a panic.

---

## [0.9.62] - 2025-12-09

### Fixed

- Fixed issue where Special Season Posters were not being properly named.
- [#120](https://github.com/mediux-team/AURA/issues/120) - Fixed issue where aura would fail to start when external applications were unreachable during startup (e.g. MediUX, Media Server, Sonarr, Radarr).
- Clarify port number for Sonarr in Webhook documentation.

---

## [0.9.61] - 2025-11-18

### Added

- Added Saved Sets to search functionality.
- Added image to Saved Sets table for better visual identification of sets.

### Fixed

- Fixed the layout of the cards so that the badges are aligned properly in cards.
- [#116](https://github.com/mediux-team/AURA/issues/116) - Fixed issue where MediUX token validation would fail if the MediUX service was unreachable, now it properly handles connection errors.
- Improved date formatting to show hours and minutes for recent updates
- Fixed issue where search queries with multiple words would not return expected results.
- Fixed issue where search bar was not being updated when clicking on Database icon in Media Item Page.
- Fixed alignment of Uploader name and avatar in Download Modal for better visual consistency.

---

## [0.9.60] - 2025-11-17

### Added

- Added more breakpoints for larger screens (3xl, 4xl, 5xl, 6xl) to support ultra-wide and 4K/5K/8K monitors.

### Fixed

- Fixed issue with backdrops not working in Emby.
- Fixed issue where multi-set Saved Sets would not save correctly when one was marked for deletion.
- Fixed issue where Selected Types would throw error when undefined in Saved Sets Page.

---

## [0.9.59] - 2025-11-16

### Added

- Added ability to Redownload titlecards when Sonarr episode file is upgrade. This requires you to set up a custom webhook connection from Sonarr to aura. View the [documentation](https://mediux-team.github.io/AURA/sonarr-webhook-integration) for more details.

### Fixed

- Fixed issue where undefined possible action paths would cause error when determining main label for log entries.

---

## [0.9.58] - 2025-11-15

### Added

- Added Bulk Actions to the Saved Sets Page. You can now, force recheck of autodownload, apply tags/labels and delete sets.
- Added total number of sets for each MediUX User in the search results for better context.
- Changed default tab on User Page to "Show Sets" and "Movie Sets" when no Box Sets are available.
- Changed library filter option on User Page to not require unselecting of previous library selection.

### Fixed

- Fixed issue where using the back button would revert page number to 1 instead of the last visited page.

---

## [0.9.57] - 2025-11-14

### Breaking

- The LabelsAndTagsProvider config section has been updated. The field `AddLabelsForSelectedTypes` has been renamed to `AddLabelTagForSelectedTypes` to better reflect its purpose of adding labels in Plex and tags in Sonarr/Radarr. Please update your configuration accordingly. This is a hidden setting (not available in the UI) to add labels/tags for each selected image type during downloads to Plex/Sonarr/Radarr.

### Added

- Added new search bar component to allow searching for Media Items and MediUX Users from anywhere in the app.
- Added Avatar images to the MediUX Users for better visual identification.
- Added some color to the Edit button on the Settings Page for better visibility.
- Added option to add tags in Sonarr/Radarr for each selected image type during downloads. This is a hidden setting (not available in the UI) called `AddLabelTagForSelectedTypes` under the LabelsAndTagsProvider config section.
- Updated changelog format to show which version you are currently on and the changes since your last update.
- Updated Movie Boxsets to use the new Responsive Grid layout for better visibility of items.

### Fixed

- Fixed issue where saving the new config would create a new config.yaml file instead of overwriting existing config.yml.
- Fixed issue where clicking on a Media Item from the Collection Items Page would throw an error for Emby/Jellyfin media servers.
- Fixed issue where images were not being applied correctly for Emby/Jellyfin.
- Fixed issue where Media Item Title on Collection Items Page was causing misalignment in the Carousel.
- Fixed issue where Force Recheck for Auto-Download was not working correctly for large sets.
- Fixed Collections Download modal "Cancel" button to match Main Download modal.
- Cleaned up some inconsistent naming for MediUX in various places.

---

## [0.9.56] - 2025-11-11

### Added

- Added support for Collections in Emby and Jellyfin media servers.
- Changed the Carousel within Collections to be a Responsive Grid for viewing more items at once.

### Fixed

- Fixed issue with Emby/Jellyfin where downloading a Backdrop image would cause it to be uploaded but not selected.

---

## [0.9.55] - 2025-11-11

### Fixed

- Fixed issue where backend didn't pass back info about whether media item exists in database to frontend for download modal.
- Fixed panic error where Sonarr/Radarr didn't find the TMDB ID in the response.
- Fixed issue where login page would not redirect after successful login if user was already authenticated.

---

## [0.9.54] - 2025-11-10

### Added

- Added responsive grid for all pages to improve layout on different screen sizes.
- Added hidden option to add labels to Plex for each selected image type.
- Added support for TMDB Poster and Backdrop URLs in the download queue image selection logic.

### Fixed

- Fixed missing User-Agent header in requests to MediUX GraphQL API.
- Fixed issue where download queue was having panics when Poster for set was empty.
- Fixed issue where pagination was not being reset when number of items per page was changed on another page.

---

## [0.9.53] - 2025-11-09

### Added

- Added a view density slider to allow users to customize the size of Images in the carousel views. This setting is saved in User Preferences.

---

## [0.9.52] - 2025-11-09

### Added

- [#112](https://github.com/mediux-team/AURA/issues/112) - Collections Page will now respect User Preferences for Download Defaults when opening the Collections Download Modal.

### Fixed

- [#113](https://github.com/mediux-team/AURA/issues/113) - Fixed issue where Collections with no media items were being shown on the Collections Page.

---

## [0.9.51] - 2025-11-07

### Added

- Added new route and function to get status of last download in the download queue.

### Fixed

- Fixed issue where download modal was not selecting correct default image type based on user preferences.

---

## [0.9.50] - 2025-11-06

### Added

- Added Collections Page to handle applying Posters and Backdrops to a Collection within Plex. This is a Plex exclusive feature (for now).
- Added aura logo to blank images for better user experience when images are missing.

### Fixed

- Fixed issue with Autodownload not filtering out Seasons/Titlecards that are not present on Media Server.
- Fixed issue where trying to enable "Save Images Locally" during initial onboarding would cause error.
- Fixed issue where Media Server images were no longer being downscaled correctly.
- Fixed issue where Cache Images would cause smaller images to be used even when Mediux.DownloadQuality was set to "original".
- Fixed issue where fetching image from Media Server would not throw an error if the media item did not exist.
- Fixed Documentation to show how to manually edit Config file for MediaServer.Libraries Section.
- Fixed issue where Log Filter actions were not sorted within the Group.

---

## [0.9.49] - 2025-11-02

### Breaking

- If you use Plex as your Media Server, the config option for Season Naming Convention has been moved under the Images -> SaveImagesLocally section. Please update your configuration accordingly. View the [documentation](https://mediux-team.github.io/AURA/config#saveimageslocallyseasonnamingconvention) for more details.

### Added

- Added support for Episode Naming Convention under the Images -> SaveImagesLocally section for Plex Media Servers. This allows you to customize how episode files are named when saving images locally. View the [documentation](https://mediux-team.github.io/AURA/config#saveimageslocallyepisodenamingconvention) for more details.
- Added new Not Found (404) page for better user experience when navigating to invalid routes.
- Added new Error (500) page for better user experience when the application encounters server errors.
- Added Browser Source Mapping for easier debugging of frontend issues.

### Fixed

- Fixed issue where adding first Notification provider would throw an error due to undefined config state

---

## [0.9.48] - 2025-11-02

### Added

- [#108](https://github.com/mediux-team/AURA/issues/108) MediUX images that have a Blurhash will now show a Blurhash placeholder while loading for a better user experience.
- [#110](https://github.com/mediux-team/AURA/issues/110) Added support for custom Webhook notification provider

### Fixed

- [#106](https://github.com/mediux-team/AURA/issues/106) Fixed issue where images for Download Queue were not showing centered correctly on larger screens
- [#107](https://github.com/mediux-team/AURA/issues/107) Fixed issue where season posters were not being downloaded when in Download Queue
- [#109](https://github.com/mediux-team/AURA/issues/109) Fixed issue where large poster sets were not being added to the database.

---

## [0.9.47] - 2025-11-02

### Added

- Added a new Download Queue Page to help manage failed and in-progress downloads. You can redownload items with warnings or errors, and remove files from the queue.
- Added notifications for Download Queue events so you are informed of progress and issues as they happen.
- Added logging details to App Startup to help diagnose issues during initialization.

### Fixed

- Fixed issue with download queue not processing multiple downloads correctly when queued in quick succession.
- Fixed issue with Logs Page not showing up correctly on mobile devices.
- Fixed error handling when Plex doesn't return posters the first time.
- Changed Plex/Sonarr/Radarr label and tag handling to only occur when items are added to the database, instead of during every file download.
- Moved database queue route logic to a separate function for better organization.

---

## [0.9.46] - 2025-11-01

### Added

- Plex Only: Try to dynamically get the season path from episodes on file (falls back to Season 1 or Season 01 - based on Season Naming Conventions)

### Fixed

- Changed exported log file name for clarity

---

## [0.9.45] - 2025-11-01

### Added

- Added 🎉 emojis to changelog headings for better visibility
- Added border to dialog content for better visual distinction
- Updated all filters to use dialog for better visual consistency

---

## [0.9.44] - 2025-11-01

### Added

- Logs Page will now remember filter settings between visits using local storage
- Added backend pagination support for log entries to improve performance on large log files
- Added backend filtering support for log levels, statuses, and actions to enhance log retrieval

### Fixed

- Add image validation and loading state to DimmedBackground component
- Include timestamp in download queue JSON file names to handle multiple sets
- Removed frontend log filtering logic to rely solely on backend filtering for consistency and performance

---

## [0.9.43] - 2025-10-31

### Fixed

- Fixed issue with Plex token not being sent in headers for FetchLibrarySectionOptions and GetMediaServerStatus requests

---

## [0.9.42] - 2025-10-31

### Added

- Standardized Filters on Home Screen to match Saved Sets and Logs page filters
- Combined Sort and Filter into one section for better UX

### Fixed

- Fixed Docker Pulls badge link in README
- Fixed issue on Saved Sets page DB Query where pagination was not working correctly when multiple poster sets exist for a media item
- Fixed issue on Saved Sets page where sort order was not being reset when changed
- Fixed text on Logs Filter drawer description

---

## [0.9.42] - 2025-10-30

### Fixed

- [#104](https://github.com/mediux-team/AURA/issues/104) - Fixed issue with padding on download modal causing misalignment

---

## [0.9.41] - 2025-10-29

### Added

- Added support for adding items to a download queue for better management of multiple downloads

---

## [0.9.40] - 2025-10-27

### Breaking

- Updated log storage format to JSONL, previous log files will not be compatible

### Added

- Revamped the logging system to use JSONL format for better structure and parsing
- Revamped the Logs page to display structured log entries with expandable details
- Added ability to export individual log entries as JSON files
- Logs will also now auto-rotate based on size and age to manage disk space better

---

## [0.9.30] - 2025-10-03

### Added

- Enhance Download Modal to include previous download history for better user tracking
- Can now cycle through poster and season posters on the media item page for series (using touch or mouse drag)
- Added --user support for docker images to run as non-root user
- Added UMASK environment variable support for setting file permissions on downloaded images
- Support for configuring Sonarr/Radarr instances
- Support for setting tags in Sonarr
- Support for setting tags in Radarr
- Added support for testing Sonarr and Radarr connections individually
- Added status indicators for Sonarr and Radarr in settings
- Added support for testing Notification providers individually
- Added status indicators for Notification providers in settings
- Added support for force checking Movies for Rating Key and Path changes on Saved Sets page
- Show already downloaded poster sets at the top of the poster selection carousels

### Fixed

- Updated error details to use structured maps instead of formatted strings for better clarity and consistency
- Reduce size of docker image by switching to a smaller base image and multi-stage builds
- Migrated Database to new structure. TMDB is the main key for Media Items. See breaking changes below.
- Plex labels are now added asynchronously to improve performance when downloading images
- Autodownload will now check for changes to Rating Key (which can change when Media Items are deleted/re-added). This uses TMDB ID as the unique identifier.
- Autodownload will now check for changes to Media Item path (which can change on upgrade or if the file is moved). This is for movies and episodes.
- Fixed issue with clutter on Settings/Onboarding page when item is changed or error on field validation.
- Return Media Item details, Posters and User/Follow Hides in one response to reduce number of API calls

### Breaking

- Database schema has changed. Previous database file should be backed up automatically. All previous entries should be migrated automatically. Any issues should be available in a file called
  `migration_warning_v1.txt` in the same directory as your database.

---

## [0.9.29] - 2025-10-02

### Added

- Change button variant to ghost and update styles for consistency in JumpToTop and RefreshButton components
- [#98](https://github.com/mediux-team/AURA/issues/98) Mask sensitive information in logging for Pushover notifications and media server configuration
- Change home page loading progress bar to be front and center for better visibility on larger libraries
- Changed home page loading sections to use a skeleton loader for better user experience

### Fixed

- [#87](https://github.com/mediux-team/AURA/issues/87) Fixed issue with poster update failing after Plex movie file is replaced
- Adjust footer padding and link text size for improved layout consistency

---

## [0.9.28] - 2025-10-01

### Added

- Added ability to save images locally with configurable path
- Added icons to changelog headings for better visibility
- Added breaking section to changelog for important changes

### Fixed

- Remove cache images from Media Server logic so that images are always fresh
- [#99](https://github.com/mediux-team/AURA/issues/99) - Fixed issue with aura logo in Home Screen icon not having enough padding
- Remove option for Tags from non-Plex media servers
- Remove option for SaveImagesLocally from non-Plex media servers

### Breaking

- If you use SaveImagesNextToContent, please change over to the new SaveImagesLocally option in your config file. The old option has been removed. View the [documentation](https://mediux-team.github.io/AURA/config#saveimageslocallyenabled) for more details.

---

## [0.9.27] - 2025-10-01

### Added

- Added tab navigation for settings and user preferences, enhancing UI organization
- Added release notes dialog to display changelog updates upon new version detection
- Enhance Media Server and MediUX connection with status indicators

### Fixed

- Update search bar to remove on-click animation for improved user experience
- Fixed issue with plex not returning posters
- Update tab triggers in UserSetPage for improved styling and user interaction
- Changed settings cog color to grey for better visual integration
- Update layout and metadata for improved web app manifest and icons
- Add 'select-none' class to SelectTrigger components for improved styling
- Fixed Media Item Page background so that it doesn't move when scrollbar is hidden/shown
- Stop flickering on test connection button by adding an artificial delay

---

## [0.9.26] - 2025-09-25

### Added

- Added GitHub icon next to issue links in changelog for better visibility

### Fixed

- Improve button active state on click for enhanced user experience
- Prevent text selection in badge component for improved usability
- Standardize Destructive button styles across the application
- Rename "Default Image Types" to "Download Defaults" in User Preferences for clarity

---

## [0.9.25] - 2025-09-25

### Added

- [#96](https://github.com/mediux-team/AURA/issues/96) - Added new popup confirmation for destructive actions

### Fixed

- Fixed issue with clearing app cache not working properly on User Preferences Store

---

## [0.9.24] - 2025-09-25

### Added

- Added new changelog page

### Fixed

- Fixed issue with auth token handling

---
