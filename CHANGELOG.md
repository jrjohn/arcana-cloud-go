# Changelog

## [1.5.5](https://github.com/jrjohn/arcana-cloud-go/compare/v1.5.4...v1.5.5) (2027-01-02)


### Bug Fixes

* end the session on sign-out ([#207](https://github.com/jrjohn/arcana-cloud-go/issues/207)) ([390ff9a](https://github.com/jrjohn/arcana-cloud-go/commit/390ff9a9b747f7a12f56fa12aaa1866add06e91e))

## [1.5.4](https://github.com/jrjohn/arcana-cloud-go/compare/v1.5.3...v1.5.4) (2026-12-30)


### Bug Fixes

* make the development and Kubernetes steps of the README work ([#205](https://github.com/jrjohn/arcana-cloud-go/issues/205)) ([018c757](https://github.com/jrjohn/arcana-cloud-go/commit/018c757d09eee2b9499962ce189fd9910dc01018))

## [1.5.3](https://github.com/jrjohn/arcana-cloud-go/compare/v1.5.2...v1.5.3) (2026-12-29)


### Bug Fixes

* **ci:** the smoke test no longer misses text that is there ([#202](https://github.com/jrjohn/arcana-cloud-go/issues/202)) ([72a2559](https://github.com/jrjohn/arcana-cloud-go/commit/72a2559d0e46feb8f260687791252e606ad98b51))
* **deps:** update module gorm.io/driver/mysql to v1.6.1 ([#204](https://github.com/jrjohn/arcana-cloud-go/issues/204)) ([e5c19e0](https://github.com/jrjohn/arcana-cloud-go/commit/e5c19e06738c29d7e414b49cc62b2eec91c2c707))

## [1.5.2](https://github.com/jrjohn/arcana-cloud-go/compare/v1.5.1...v1.5.2) (2026-12-29)


### Bug Fixes

* **deps:** update dependency jrjohn/arcana-arch-qube to v0.8.1 ([#195](https://github.com/jrjohn/arcana-cloud-go/issues/195)) ([ac30eda](https://github.com/jrjohn/arcana-cloud-go/commit/ac30eda44d74b04bd8d60467bbc2c4900268fcf4))
* **deps:** update dependency jrjohn/arcana-arch-qube to v0.8.3 ([#198](https://github.com/jrjohn/arcana-cloud-go/issues/198)) ([18556dd](https://github.com/jrjohn/arcana-cloud-go/commit/18556dd2724aa751a8cf1369a892b314e9a8cc6b))
* **deps:** update dependency jrjohn/arcana-arch-qube to v0.8.4 ([#201](https://github.com/jrjohn/arcana-cloud-go/issues/201)) ([1a3a402](https://github.com/jrjohn/arcana-cloud-go/commit/1a3a40230d5c297f541ace7d8c51f276549bd1c3))
* job workers and scheduler stopped when the start-up context ended ([2dd17ed](https://github.com/jrjohn/arcana-cloud-go/commit/2dd17edde06408e7362bfa17c5391840392771f5))
* job workers and scheduler stopped when the start-up context ended ([6f72d55](https://github.com/jrjohn/arcana-cloud-go/commit/6f72d5515c55ef703dca78a57e2e125f5c8af3cf))
* never allow credentials for a wildcard CORS origin ([#190](https://github.com/jrjohn/arcana-cloud-go/issues/190)) ([1beaf18](https://github.com/jrjohn/arcana-cloud-go/commit/1beaf18e20e8adf9ac80bea0340060f342fc14bc))
* real readiness checks, a clean-up job that cleans up, and admin-only job routes ([#194](https://github.com/jrjohn/arcana-cloud-go/issues/194)) ([2dd17ed](https://github.com/jrjohn/arcana-cloud-go/commit/2dd17edde06408e7362bfa17c5391840392771f5))
* the layered compose file starts on a clean computer ([#199](https://github.com/jrjohn/arcana-cloud-go/issues/199)) ([9998466](https://github.com/jrjohn/arcana-cloud-go/commit/99984667fdb6a184b5c8e5fd02344d66a569e94f))

## [1.5.1](https://github.com/jrjohn/arcana-cloud-go/compare/v1.5.0...v1.5.1) (2026-12-26)


### Bug Fixes

* **deps:** update module github.com/gin-gonic/gin to v1.13.0 ([#188](https://github.com/jrjohn/arcana-cloud-go/issues/188)) ([47e5bf9](https://github.com/jrjohn/arcana-cloud-go/commit/47e5bf916299064f11c6eb1a2e41989c3d250a75))

## [1.5.0](https://github.com/jrjohn/arcana-cloud-go/compare/v1.4.3...v1.5.0) (2026-12-25)


### Features

* **plugin:** run native plugins in the server ([#184](https://github.com/jrjohn/arcana-cloud-go/issues/184)) ([0b338fa](https://github.com/jrjohn/arcana-cloud-go/commit/0b338fae871b2954bb118e69103ed760f497ab49))


### Bug Fixes

* **config:** require a signing secret and start with the default settings ([#186](https://github.com/jrjohn/arcana-cloud-go/issues/186)) ([83a0523](https://github.com/jrjohn/arcana-cloud-go/commit/83a0523303c062054349e4a8762bd72db1e46251))

## [1.4.3](https://github.com/jrjohn/arcana-cloud-go/compare/v1.4.2...v1.4.3) (2026-12-23)


### Bug Fixes

* **ci:** push build-N tag to registry before long test/scan window ([#158](https://github.com/jrjohn/arcana-cloud-go/issues/158)) ([8e15400](https://github.com/jrjohn/arcana-cloud-go/commit/8e154008488d24c8272accc17e7a8dece33cbb4e))

## [1.4.2](https://github.com/jrjohn/arcana-cloud-go/compare/v1.4.1...v1.4.2) (2026-12-22)


### Bug Fixes

* **deps:** update dependency jrjohn/arcana-arch-qube to v0.7.7 ([#181](https://github.com/jrjohn/arcana-cloud-go/issues/181)) ([cfbb166](https://github.com/jrjohn/arcana-cloud-go/commit/cfbb1665013b0b78ecb7bc06e161c8e4edb05db0))

## [1.4.1](https://github.com/jrjohn/arcana-cloud-go/compare/v1.4.0...v1.4.1) (2026-12-21)


### Bug Fixes

* **deps:** update dependency jrjohn/arcana-arch-qube to v0.7.6 ([#179](https://github.com/jrjohn/arcana-cloud-go/issues/179)) ([c61a701](https://github.com/jrjohn/arcana-cloud-go/commit/c61a7017a502a48bb1b51ef0b63db3e60d49e15f))

## [1.4.0](https://github.com/jrjohn/arcana-cloud-go/compare/v1.3.0...v1.4.0) (2026-12-20)


### Features

* **grpc:** 層間 gRPC 接上 mTLS(預設關),與共享密鑰並存 ([#176](https://github.com/jrjohn/arcana-cloud-go/issues/176)) ([0103865](https://github.com/jrjohn/arcana-cloud-go/commit/0103865b939469e98cf83136d7c21dd304db978c))

## [1.3.0](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.15...v1.3.0) (2026-12-20)


### Features

* 限流/斷路器/重試/監控接上並轉正,README 拿掉 SSR/GraphQL/WebSocket/config server ([#174](https://github.com/jrjohn/arcana-cloud-go/issues/174)) ([521c385](https://github.com/jrjohn/arcana-cloud-go/commit/521c3855c227d9246335693196e5092a6046f88c))

## [1.2.15](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.14...v1.2.15) (2026-12-16)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.62.0 ([#172](https://github.com/jrjohn/arcana-cloud-go/issues/172)) ([3418865](https://github.com/jrjohn/arcana-cloud-go/commit/34188653073129925101a4bc5003d1bbb9a91bb3))

## [1.2.14](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.13...v1.2.14) (2026-12-15)


### Bug Fixes

* **deps:** update dependency jrjohn/arcana-arch-qube to v0.7.3 ([#170](https://github.com/jrjohn/arcana-cloud-go/issues/170)) ([f1cc30f](https://github.com/jrjohn/arcana-cloud-go/commit/f1cc30f26c0d017cd40e777597e632b63f322803))

## [1.2.13](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.12...v1.2.13) (2026-12-11)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.11.0 ([#167](https://github.com/jrjohn/arcana-cloud-go/issues/167)) ([fbc15b1](https://github.com/jrjohn/arcana-cloud-go/commit/fbc15b1ab694d7aaa5f392e5ca0ca9ce7f02a415))
* **deps:** update module google.golang.org/grpc to v1.86.0 ([#168](https://github.com/jrjohn/arcana-cloud-go/issues/168)) ([da51343](https://github.com/jrjohn/arcana-cloud-go/commit/da51343ea85aa283b8ed331171974436bc35b1c4))

## [1.2.12](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.11...v1.2.12) (2026-12-11)


### Bug Fixes

* **security:** 強化層間 gRPC 存取控制 ([#161](https://github.com/jrjohn/arcana-cloud-go/issues/161)) ([781adbc](https://github.com/jrjohn/arcana-cloud-go/commit/781adbc143e8d706ff7925d4e21bda80f9b67249))

## [1.2.11](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.10...v1.2.11) (2026-12-10)


### Bug Fixes

* **deps:** update dependency jrjohn/arcana-arch-qube to v0.7.2 ([#163](https://github.com/jrjohn/arcana-cloud-go/issues/163)) ([9956c6e](https://github.com/jrjohn/arcana-cloud-go/commit/9956c6eab02311bc649a2a2cbe1d636aecf20fcb))
* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.10.2 ([#164](https://github.com/jrjohn/arcana-cloud-go/issues/164)) ([7dd8115](https://github.com/jrjohn/arcana-cloud-go/commit/7dd811509d2786f81947ca04b33f688be3fe93da))

## [1.2.10](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.9...v1.2.10) (2026-12-09)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.61.0 ([#156](https://github.com/jrjohn/arcana-cloud-go/issues/156)) ([ffbc72e](https://github.com/jrjohn/arcana-cloud-go/commit/ffbc72e86dad8610144e80d9967690d672c3e545))

## [1.2.9](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.8...v1.2.9) (2026-12-09)


### Bug Fixes

* **deps:** update dependency jrjohn/arcana-arch-qube to v0.7.0 ([#154](https://github.com/jrjohn/arcana-cloud-go/issues/154)) ([741e432](https://github.com/jrjohn/arcana-cloud-go/commit/741e4320ccb8134e7a52a484811427dabb19072e))
* **deps:** update module google.golang.org/grpc to v1.85.1 ([#153](https://github.com/jrjohn/arcana-cloud-go/issues/153)) ([654fa55](https://github.com/jrjohn/arcana-cloud-go/commit/654fa5504d2c5f8c3759d9b5e19b011baf0c7e60))

## [1.2.8](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.7...v1.2.8) (2026-12-07)


### Bug Fixes

* **security:** 使用者紀錄只限本人或管理員讀取(IDOR) ([cdd649c](https://github.com/jrjohn/arcana-cloud-go/commit/cdd649c9769d832f3a8a04d7030feaf668c0624c))
* **security:** 使用者紀錄限本人或管理員讀取(IDOR) ([#148](https://github.com/jrjohn/arcana-cloud-go/issues/148)) ([cdd649c](https://github.com/jrjohn/arcana-cloud-go/commit/cdd649c9769d832f3a8a04d7030feaf668c0624c))

## [1.2.7](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.6...v1.2.7) (2026-12-05)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.60.0 ([#145](https://github.com/jrjohn/arcana-cloud-go/issues/145)) ([676ea0f](https://github.com/jrjohn/arcana-cloud-go/commit/676ea0ff1d38fd0a07d18cf7e34b47b816cce80f))

## [1.2.6](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.5...v1.2.6) (2026-12-04)


### Bug Fixes

* **deps:** update alpine docker tag to v3.25 ([#143](https://github.com/jrjohn/arcana-cloud-go/issues/143)) ([d54cf45](https://github.com/jrjohn/arcana-cloud-go/commit/d54cf45c1659fad45196a4824106434e055ab080))

## [1.2.5](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.4...v1.2.5) (2026-12-04)


### Bug Fixes

* **deps:** update opentelemetry-go monorepo ([#141](https://github.com/jrjohn/arcana-cloud-go/issues/141)) ([7831786](https://github.com/jrjohn/arcana-cloud-go/commit/7831786213643e4b75407631f4632a71d9aca837))

## [1.2.4](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.3...v1.2.4) (2026-12-03)


### Bug Fixes

* **deps:** update github.com/gorilla/websocket digest to e064f32 ([#139](https://github.com/jrjohn/arcana-cloud-go/issues/139)) ([5413d67](https://github.com/jrjohn/arcana-cloud-go/commit/5413d671d2c525317faa2e8a0b56ae0130d1e868))

## [1.2.3](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.2...v1.2.3) (2026-12-03)


### Bug Fixes

* **security:** safe-qube 71.1 → 95.8 ([#137](https://github.com/jrjohn/arcana-cloud-go/issues/137)) ([b826ce0](https://github.com/jrjohn/arcana-cloud-go/commit/b826ce017a16d2533951115647ab28a23bba2d15))

## [1.2.2](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.1...v1.2.2) (2026-12-01)


### Bug Fixes

* **deps:** update module github.com/golang-jwt/jwt/v5 to v5.4.0 ([#133](https://github.com/jrjohn/arcana-cloud-go/issues/133)) ([a20228c](https://github.com/jrjohn/arcana-cloud-go/commit/a20228c429409b1b6a8f3a2ff18753fb27769ab2))

## [1.2.1](https://github.com/jrjohn/arcana-cloud-go/compare/v1.2.0...v1.2.1) (2026-11-28)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.24.1 ([#127](https://github.com/jrjohn/arcana-cloud-go/issues/127)) ([cc2016d](https://github.com/jrjohn/arcana-cloud-go/commit/cc2016d46f1102c23208118c3b84d16f64d101a8))

## [1.2.0](https://github.com/jrjohn/arcana-cloud-go/compare/v1.1.2...v1.2.0) (2026-11-25)


### Features

* enforce arch-check locally (Claude Code Stop hook + pre-push) ([#124](https://github.com/jrjohn/arcana-cloud-go/issues/124)) ([9a62d50](https://github.com/jrjohn/arcana-cloud-go/commit/9a62d505540263ece129e35e4e6add2460a2814c))

## [1.1.2](https://github.com/jrjohn/arcana-cloud-go/compare/v1.1.1...v1.1.2) (2026-11-24)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.24.0 ([#119](https://github.com/jrjohn/arcana-cloud-go/issues/119)) ([c7052f5](https://github.com/jrjohn/arcana-cloud-go/commit/c7052f57694cc70a183e1aac557f988f01283069))

## [1.1.1](https://github.com/jrjohn/arcana-cloud-go/compare/v1.1.0...v1.1.1) (2026-11-24)


### Bug Fixes

* **ci:** go test failures now fail the CI build; align OTel semconv with SDK ([#117](https://github.com/jrjohn/arcana-cloud-go/issues/117)) ([07d0750](https://github.com/jrjohn/arcana-cloud-go/commit/07d0750e5a250e1a54a63821ac81ea58ff2c582b))

## [1.1.0](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.37...v1.1.0) (2026-11-24)


### Features

* AGENTS.md + scaffolding so any AI agent follows the layered architecture ([#115](https://github.com/jrjohn/arcana-cloud-go/issues/115)) ([f9dfea8](https://github.com/jrjohn/arcana-cloud-go/commit/f9dfea8ef6ad1b04c36d6e3d9b5b78c840654664))

## [1.0.37](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.36...v1.0.37) (2026-11-20)


### Bug Fixes

* **deps:** update postgres docker tag to v19 ([#113](https://github.com/jrjohn/arcana-cloud-go/issues/113)) ([7859511](https://github.com/jrjohn/arcana-cloud-go/commit/7859511f925663bd310479d68e471da43de3dcd4))

## [1.0.36](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.35...v1.0.36) (2026-11-20)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.10.1 ([#111](https://github.com/jrjohn/arcana-cloud-go/issues/111)) ([8438763](https://github.com/jrjohn/arcana-cloud-go/commit/843876354da3d43145a40ee234d2a0b79efaf318))

## [1.0.35](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.34...v1.0.35) (2026-11-11)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.59.0 ([#108](https://github.com/jrjohn/arcana-cloud-go/issues/108)) ([4b851aa](https://github.com/jrjohn/arcana-cloud-go/commit/4b851aa30f03a5734d7514c3dba8bd146d5712d2))

## [1.0.34](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.33...v1.0.34) (2026-11-07)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.10.0 ([#106](https://github.com/jrjohn/arcana-cloud-go/issues/106)) ([a49005a](https://github.com/jrjohn/arcana-cloud-go/commit/a49005a3e814af38edb21925e06a9a34db283ff8))

## [1.0.33](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.32...v1.0.33) (2026-11-03)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.9.3 ([#104](https://github.com/jrjohn/arcana-cloud-go/issues/104)) ([46f5cd6](https://github.com/jrjohn/arcana-cloud-go/commit/46f5cd6796cb9e15ac06bea70d7f5a8be7d18aa1))

## [1.0.32](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.31...v1.0.32) (2026-10-27)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.85.0 ([#102](https://github.com/jrjohn/arcana-cloud-go/issues/102)) ([981f5b9](https://github.com/jrjohn/arcana-cloud-go/commit/981f5b9eb3d9bf1e732322395bc0b45e3245bc2b))

## [1.0.31](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.30...v1.0.31) (2026-10-21)


### Bug Fixes

* **deps:** update mysql docker tag to v26.10 ([#100](https://github.com/jrjohn/arcana-cloud-go/issues/100)) ([ed3400a](https://github.com/jrjohn/arcana-cloud-go/commit/ed3400a3a29576234b87f12331cd01fb99b9df93))

## [1.0.30](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.29...v1.0.30) (2026-10-09)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.58.0 ([#98](https://github.com/jrjohn/arcana-cloud-go/issues/98)) ([a08b81d](https://github.com/jrjohn/arcana-cloud-go/commit/a08b81dcd4dd1d949e4988045a6afb5a7e438125))

## [1.0.29](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.28...v1.0.29) (2026-10-08)


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#96](https://github.com/jrjohn/arcana-cloud-go/issues/96)) ([4154d91](https://github.com/jrjohn/arcana-cloud-go/commit/4154d91905182becc502adf4fe32034f4e11ff3f))

## [1.0.28](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.27...v1.0.28) (2026-10-07)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.9.2 ([#94](https://github.com/jrjohn/arcana-cloud-go/issues/94)) ([5014aa1](https://github.com/jrjohn/arcana-cloud-go/commit/5014aa18129c578cc50005c93fd2f1a307e488c2))

## [1.0.27](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.26...v1.0.27) (2026-10-05)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.23.0 ([#92](https://github.com/jrjohn/arcana-cloud-go/issues/92)) ([19d89b3](https://github.com/jrjohn/arcana-cloud-go/commit/19d89b365dd8c9519fb73b37ce51a9a3fac48dbd))

## [1.0.26](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.25...v1.0.26) (2026-10-02)


### Bug Fixes

* **deps:** update opentelemetry-go monorepo ([#90](https://github.com/jrjohn/arcana-cloud-go/issues/90)) ([51e741d](https://github.com/jrjohn/arcana-cloud-go/commit/51e741d9d4496c0285b6f8d637860842a5ab671a))

## [1.0.25](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.24...v1.0.25) (2026-10-01)


### Bug Fixes

* **deps:** update mongo docker tag to v9 ([#88](https://github.com/jrjohn/arcana-cloud-go/issues/88)) ([b2565ba](https://github.com/jrjohn/arcana-cloud-go/commit/b2565babd3f1a4c2cd0222e83893d1bea3779279))

## [1.0.24](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.23...v1.0.24) (2026-09-24)


### Bug Fixes

* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#74](https://github.com/jrjohn/arcana-cloud-go/issues/74)) ([e4b2f3e](https://github.com/jrjohn/arcana-cloud-go/commit/e4b2f3e9daf4d918780b69b5f847a9c1af9dee93))

## [1.0.23](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.22...v1.0.23) (2026-09-23)


### Bug Fixes

* **deps:** update opentelemetry-go monorepo ([#81](https://github.com/jrjohn/arcana-cloud-go/issues/81)) ([e0dbe1c](https://github.com/jrjohn/arcana-cloud-go/commit/e0dbe1cdb2e818dda0cc37f71d7e9be1d76c0adc))

## [1.0.22](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.21...v1.0.22) (2026-09-21)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.84.0 ([#79](https://github.com/jrjohn/arcana-cloud-go/issues/79)) ([5cc7170](https://github.com/jrjohn/arcana-cloud-go/commit/5cc7170166dafbd133aada75e4dcb77a07ea8281))

## [1.0.21](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.20...v1.0.21) (2026-09-17)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.57.0 ([#77](https://github.com/jrjohn/arcana-cloud-go/issues/77)) ([f48e2c6](https://github.com/jrjohn/arcana-cloud-go/commit/f48e2c6c729d238185cb3e5e3e1bf7159a4f43c5))

## [1.0.20](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.19...v1.0.20) (2026-09-16)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.9.1 ([#75](https://github.com/jrjohn/arcana-cloud-go/issues/75)) ([60aceb9](https://github.com/jrjohn/arcana-cloud-go/commit/60aceb9c73d029a7fe1d3e85d8395c04331c8625))

## [1.0.19](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.18...v1.0.19) (2026-09-15)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.22.0 ([#71](https://github.com/jrjohn/arcana-cloud-go/issues/71)) ([3099ffc](https://github.com/jrjohn/arcana-cloud-go/commit/3099ffcacff9cd5b514c11faff9c32e182f3270c))

## [1.0.18](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.17...v1.0.18) (2026-09-15)


### Bug Fixes

* **deps:** update golang docker tag to v1.27 ([#70](https://github.com/jrjohn/arcana-cloud-go/issues/70)) ([7f3e645](https://github.com/jrjohn/arcana-cloud-go/commit/7f3e6459d5eb2cbcc6f4b260ff91ceee294e7751))

## [1.0.17](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.16...v1.0.17) (2026-09-15)


### Bug Fixes

* **deps:** update module gorm.io/driver/postgres to v1.6.3 ([#67](https://github.com/jrjohn/arcana-cloud-go/issues/67)) ([b0b7a59](https://github.com/jrjohn/arcana-cloud-go/commit/b0b7a59ff1c1fae8dadfe43ac2c5f997eef95603))

## [1.0.16](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.15...v1.0.16) (2026-09-15)


### Bug Fixes

* **deps:** update module google.golang.org/protobuf to v1.36.12 ([#66](https://github.com/jrjohn/arcana-cloud-go/issues/66)) ([b88e8fe](https://github.com/jrjohn/arcana-cloud-go/commit/b88e8fef074603f884549c8872680734f8b29353))

## [1.0.15](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.14...v1.0.15) (2026-09-14)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.83.2 ([#64](https://github.com/jrjohn/arcana-cloud-go/issues/64)) ([67be246](https://github.com/jrjohn/arcana-cloud-go/commit/67be24680119123d851247a731f168e256dffe14))
* **deps:** update module google.golang.org/protobuf/cmd/protoc-gen-go to v1.36.12 ([#63](https://github.com/jrjohn/arcana-cloud-go/issues/63)) ([a51d94e](https://github.com/jrjohn/arcana-cloud-go/commit/a51d94e9f970bb04ba776729c2b929c0ee95d660))

## [1.0.14](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.13...v1.0.14) (2026-08-21)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.83.0 ([#58](https://github.com/jrjohn/arcana-cloud-go/issues/58)) ([ccfe630](https://github.com/jrjohn/arcana-cloud-go/commit/ccfe630c2420332ae3c62b03ca6cdd3f01f80208))

## [1.0.13](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.12...v1.0.13) (2026-08-21)


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([#55](https://github.com/jrjohn/arcana-cloud-go/issues/55)) ([5e3dc0a](https://github.com/jrjohn/arcana-cloud-go/commit/5e3dc0a2f071d7794d21f7f20092d7c30cda7bb5))

## [1.0.12](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.11...v1.0.12) (2026-08-03)


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.24.0 ([#54](https://github.com/jrjohn/arcana-cloud-go/issues/54)) ([fde5628](https://github.com/jrjohn/arcana-cloud-go/commit/fde56288d02b463d387c9ed37ba04f5233859986))

## [1.0.11](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.10...v1.0.11) (2026-07-18)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.54.0 ([#50](https://github.com/jrjohn/arcana-cloud-go/issues/50)) ([0f4b2ad](https://github.com/jrjohn/arcana-cloud-go/commit/0f4b2adc6694b98fc778ee663930d7f63c3cd761))
* **test:** correct stale dao package import path in integration tests ([1147626](https://github.com/jrjohn/arcana-cloud-go/commit/1147626178c629cc127adbad58441fdd31685216))

## [1.0.10](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.9...v1.0.10) (2026-07-01)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.82.0 ([#48](https://github.com/jrjohn/arcana-cloud-go/issues/48)) ([de6f068](https://github.com/jrjohn/arcana-cloud-go/commit/de6f06857c3a5b98878437318cdcb0dda7d77a1b))

## [1.0.9](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.8...v1.0.9) (2026-06-25)


### Bug Fixes

* **deps:** update module gorm.io/gorm to v1.31.2 ([#46](https://github.com/jrjohn/arcana-cloud-go/issues/46)) ([56c756a](https://github.com/jrjohn/arcana-cloud-go/commit/56c756a43223509f40807b87ef0c51ed596a15c1))

## [1.0.8](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.7...v1.0.8) (2026-06-24)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.21.0 ([#44](https://github.com/jrjohn/arcana-cloud-go/issues/44)) ([37dcb3e](https://github.com/jrjohn/arcana-cloud-go/commit/37dcb3eb85e7418af99e5567f3170cf983d974bd))

## [1.0.7](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.6...v1.0.7) (2026-06-18)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.7.0 ([#42](https://github.com/jrjohn/arcana-cloud-go/issues/42)) ([ef21954](https://github.com/jrjohn/arcana-cloud-go/commit/ef21954ba27441ab71c0e29ee6d8596706228c10))

## [1.0.6](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.5...v1.0.6) (2026-06-17)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver/v2 to v2.6.1 ([#40](https://github.com/jrjohn/arcana-cloud-go/issues/40)) ([770820c](https://github.com/jrjohn/arcana-cloud-go/commit/770820cb7eed1b8dfedcbcc978e4991335d3e92e))
* **deps:** update opentelemetry-go monorepo ([#39](https://github.com/jrjohn/arcana-cloud-go/issues/39)) ([4d0a20b](https://github.com/jrjohn/arcana-cloud-go/commit/4d0a20bfae20e97765e43d147d8b8a6fa1e1c89f))

## [1.0.5](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.4...v1.0.5) (2026-06-14)


### Bug Fixes

* **deps:** update module gorm.io/driver/postgres to v1.6.0 ([#36](https://github.com/jrjohn/arcana-cloud-go/issues/36)) ([c5cba8c](https://github.com/jrjohn/arcana-cloud-go/commit/c5cba8c2862ae4626670153ae6b71e9e1626dbd2))
* **deps:** update module gorm.io/gorm to v1.31.1 ([#37](https://github.com/jrjohn/arcana-cloud-go/issues/37)) ([27ff6a5](https://github.com/jrjohn/arcana-cloud-go/commit/27ff6a573cae22b138d9d769dec8844ba1e40a0e))

## [1.0.4](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.3...v1.0.4) (2026-06-14)


### Bug Fixes

* **deps:** update module go.mongodb.org/mongo-driver to v2 ([#31](https://github.com/jrjohn/arcana-cloud-go/issues/31)) ([c6a5ca7](https://github.com/jrjohn/arcana-cloud-go/commit/c6a5ca7252b4cdecbae325d66d09e5c3d23c331a))

## [1.0.3](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.2...v1.0.3) (2026-06-14)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.81.1 ([#32](https://github.com/jrjohn/arcana-cloud-go/issues/32)) ([eced208](https://github.com/jrjohn/arcana-cloud-go/commit/eced2085c155f107dadbfe1aa98c66996d8e9bcd))
* **deps:** update module gorm.io/driver/mysql to v1.6.0 ([#33](https://github.com/jrjohn/arcana-cloud-go/issues/33)) ([046d3a0](https://github.com/jrjohn/arcana-cloud-go/commit/046d3a09fa86a80e965cdcd2876aa39d8442953e))

## [1.0.2](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.1...v1.0.2) (2026-06-12)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.53.0 ([#24](https://github.com/jrjohn/arcana-cloud-go/issues/24)) ([5d79aaf](https://github.com/jrjohn/arcana-cloud-go/commit/5d79aaf4f831f5495eca638c6739bf7acb73279b))

## [1.0.1](https://github.com/jrjohn/arcana-cloud-go/compare/v1.0.0...v1.0.1) (2026-06-12)


### Bug Fixes

* **deps:** sync go.sum for go.uber.org/fx v1.24.0 ([#19](https://github.com/jrjohn/arcana-cloud-go/issues/19)) ([db11594](https://github.com/jrjohn/arcana-cloud-go/commit/db1159484aee251918c4133f4523e1da9594e3cc))
* **deps:** update module github.com/fsnotify/fsnotify to v1.10.1 ([#10](https://github.com/jrjohn/arcana-cloud-go/issues/10)) ([cca1105](https://github.com/jrjohn/arcana-cloud-go/commit/cca1105c28e76df854d1a78b3e3b0e471bb5b11a))
* **deps:** update module github.com/gin-gonic/gin to v1.12.0 ([#12](https://github.com/jrjohn/arcana-cloud-go/issues/12)) ([9f555ed](https://github.com/jrjohn/arcana-cloud-go/commit/9f555ed0158747a14d07178ffd7742d0c9e223e5))
* **deps:** update module github.com/gorilla/websocket to v1.5.3 ([#3](https://github.com/jrjohn/arcana-cloud-go/issues/3)) ([776d089](https://github.com/jrjohn/arcana-cloud-go/commit/776d08987f0ae42dea7251e46ed6b0ec423e00dd))
* **deps:** update module github.com/redis/go-redis/v9 to v9.20.0 ([#13](https://github.com/jrjohn/arcana-cloud-go/issues/13)) ([c451dd3](https://github.com/jrjohn/arcana-cloud-go/commit/c451dd3773a2c48a2ce3b1ce74764ed4ba3513b9))
* **deps:** update module github.com/redis/go-redis/v9 to v9.20.1 ([#22](https://github.com/jrjohn/arcana-cloud-go/issues/22)) ([6b68c5e](https://github.com/jrjohn/arcana-cloud-go/commit/6b68c5efa5307d2fddb5b7ee24dbc4f2868f56ce))
* **deps:** update module github.com/spf13/viper to v1.21.0 ([#15](https://github.com/jrjohn/arcana-cloud-go/issues/15)) ([156f4db](https://github.com/jrjohn/arcana-cloud-go/commit/156f4dba34e40fe4fec289044c56a48631600cb5))
* **deps:** update module go.mongodb.org/mongo-driver to v1.17.9 ([#16](https://github.com/jrjohn/arcana-cloud-go/issues/16)) ([c2588f1](https://github.com/jrjohn/arcana-cloud-go/commit/c2588f1a450c66c6536c49956b24509d8b74f20f))
* **deps:** update module go.uber.org/zap to v1.28.0 ([#21](https://github.com/jrjohn/arcana-cloud-go/issues/21)) ([2ac44bb](https://github.com/jrjohn/arcana-cloud-go/commit/2ac44bb895daf00b08ceed24522642e605762e1e))
* **deps:** update module google.golang.org/protobuf to v1.36.11 ([#5](https://github.com/jrjohn/arcana-cloud-go/issues/5)) ([5f0c286](https://github.com/jrjohn/arcana-cloud-go/commit/5f0c286c0bbb85c5226d3dc71c8a695ea51f470d))
