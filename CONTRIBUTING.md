# Contributing

## Set up

```sh
mise install
git config core.hooksPath hooks/git
```

The commit hook needs `python3` on the path.

## Run it locally

You need a container engine with Compose. PostgreSQL runs through it.

```sh
task up      # build the images and run the API, the app, the landing page and PostgreSQL
task down    # stop
```

Open the app at <http://localhost:3000> and the landing page at <http://localhost:3001>. The API listens on `http://localhost:8080` and the metrics on `http://localhost:9090`. Use `localhost` for the app and the API, so the browser treats them as one site. Set `COMPOSE="docker compose"` when you use Docker.

To change code with reload, run:

```sh
task dev     # PostgreSQL through Compose, the API with reload, the app and the landing page with reload
```

The settings of the API are in the table in the [README](README.md).

## Checks

```sh
task check
```

Each check is its own task named `check:<name>`. CI runs one job per check, named like the check. Each job is a required status of `main`.

- `check:go-test` needs PostgreSQL. It starts one through Compose. Set `WISHLIST_TEST_POSTGRES_URL` to a database that is already running to skip that. It also runs the guards of the blind owner view in `internal/blindness`.
- `check:web-e2e` runs the static build in Chromium against a mock API in `apps/app/e2e/mock-api.ts`, with axe and a phone width. `task install:web-browsers` installs the browser.
- `check:landing-e2e` runs the static build of the landing page in Chromium, with axe and a phone width. `task landing:screenshots` and `task landing:og-images` make its pictures again when the app changes its look.
- `check:image-run` starts the built images as they ship and loads the app, the docs and the landing page in Chromium under their content security policy.
- `check:docs-links` builds the documentation site and runs `duxt report` on it. `check:docs-i18n` fails when `docs/` and `docs/de/` differ in pages, front matter, headings, code blocks or links. A change that alters what a user sees changes the pages in both languages.
- `check:generate` and `check:web-generate` fail when the generated code is stale. `task generate` writes it again.
- `check:gitignore` fails when the `.gitignore` differs from the stacks in its managed region. `task gitignore:sync` renders the region again. Add own lines below the region, with a comment that says why.

## Commits and pull requests

- Conventional Commit: `type(scope): subject`, at most 72 characters.
- Every commit is signed and has a `Signed-off-by` line: `git commit -s`.
- Three checks guard this: `commit-subjects`, `commit-signoff` and `commit-signatures`.
- One feature per pull request, with its tests and its documentation.
- Pull requests are squash merged.

## Releases

Releases are cut with `release-me`. It keeps one release pull request open with the next version and the changelog. Merging that pull request tags the commit and creates the release as a draft. The workflow `release` then builds, signs and pushes `ghcr.io/<owner>/wishlist-api`, `ghcr.io/<owner>/wishlist-app`, `ghcr.io/<owner>/wishlist-docs` and `ghcr.io/<owner>/wishlist-landing` for `linux/amd64` and `linux/arm64`, with an SBOM per platform, and makes the release public. `latest` moves only on a stable release. `task release:next` shows the next version.

The workflow needs the variable `GH_APP_RELEASE_CLIENT_ID` and the secret `GH_APP_RELEASE_PRIVATE_KEY` of a GitHub App with write access to contents, pull requests and issues. Until they exist the release job is skipped. After the first release make the packages `wishlist-api`, `wishlist-app`, `wishlist-docs` and `wishlist-landing` public in the package settings.

To repeat a failed publish for an existing tag, run the workflow by hand on `main` with the tag. The repeat completes what is missing and never overwrites a published version.
