# Changelog

## [v0.2.1](https://github.com/ostendorf-cloud/wishlist/compare/v0.2.0...v0.2.1) (2026-12-26)

### Bug Fixes

- stop the signature check and the release on unclear lookups ([#31](https://github.com/ostendorf-cloud/wishlist/pull/31))

## [v0.2.0](https://github.com/ostendorf-cloud/wishlist/compare/v0.1.0...v0.2.0) (2026-12-25)

### Features

- add the server command reset-password ([#30](https://github.com/ostendorf-cloud/wishlist/pull/30))
- let an owner change their password ([#29](https://github.com/ostendorf-cloud/wishlist/pull/29))
- let an owner delete their account ([#28](https://github.com/ostendorf-cloud/wishlist/pull/28))

### Bug Fixes

- rewrite the German texts of the app, landing page and docs ([#25](https://github.com/ostendorf-cloud/wishlist/pull/25))

## v0.1.0 (2026-12-25)

### Features

- **auth:** close sign-up by default for the first release ([#24](https://github.com/ostendorf-cloud/wishlist/pull/24))
- **auth:** sign in owners through one OpenID Connect provider ([#22](https://github.com/ostendorf-cloud/wishlist/pull/22))
- **guest:** tell a guest why a comment was refused at the cap ([#20](https://github.com/ostendorf-cloud/wishlist/pull/20))
- **landing:** add the landing page of my-wishes ([#17](https://github.com/ostendorf-cloud/wishlist/pull/17))
- serve MCP on /api/mcp behind API tokens ([#21](https://github.com/ostendorf-cloud/wishlist/pull/21))
- **owner:** answer the 51st answer on a comment with answer_limit ([#19](https://github.com/ostendorf-cloud/wishlist/pull/19))
- cap comments per wish and flag a truncated comment list ([#18](https://github.com/ostendorf-cloud/wishlist/pull/18))
- **docs:** add the user documentation at docs.my-wishes.de ([#16](https://github.com/ostendorf-cloud/wishlist/pull/16))
- **guest:** rate limit guest writes ([#11](https://github.com/ostendorf-cloud/wishlist/pull/11))
- **owner:** bound the stored wish pictures per owner ([#15](https://github.com/ostendorf-cloud/wishlist/pull/15))
- **chart:** add the object store settings for the wish pictures ([#14](https://github.com/ostendorf-cloud/wishlist/pull/14))
- **app:** serve the locale paths /en-US and /de-DE ([#9](https://github.com/ostendorf-cloud/wishlist/pull/9))
- add wish pictures in an S3-compatible object store ([#10](https://github.com/ostendorf-cloud/wishlist/pull/10))
- import a wish from a shop link ([#7](https://github.com/ostendorf-cloud/wishlist/pull/7))
- add guest comments and owner answers ([#6](https://github.com/ostendorf-cloud/wishlist/pull/6))
- **auth:** add a second factor with TOTP ([#5](https://github.com/ostendorf-cloud/wishlist/pull/5))
- **chart:** add the wishlist Helm chart and its release ([#3](https://github.com/ostendorf-cloud/wishlist/pull/3))
- let guests pledge money for a wish ([#4](https://github.com/ostendorf-cloud/wishlist/pull/4))
- add the repository base and the first wishlist slice ([#1](https://github.com/ostendorf-cloud/wishlist/pull/1))

### Bug Fixes

- **db:** apply migrations that have a lower version than the database ([#23](https://github.com/ostendorf-cloud/wishlist/pull/23))
- **e2e:** run the browser tests on free ports ([#13](https://github.com/ostendorf-cloud/wishlist/pull/13))
