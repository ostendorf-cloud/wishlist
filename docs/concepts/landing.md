# Landing page on the apex host

A landing page with the imprint, the privacy notice and a footer on its own apex host. The app moves
to `app.<domain>`. Issue 125. The app itself is described in [wishlist.md](wishlist.md).

## Problem

- A visitor who hears the name reaches the sign in. Nothing public says what wishlist does.
- The blind reservation, the reason to use wishlist over a shared note, is told nowhere before a
  visitor signs in.
- The imprint and the privacy notice ship inside the app bundle and the app binary. A product page
  cannot show them without the app.
- Public pages and the app share one process. Registration is closed by default
  (`REGISTRATION_OPEN`), so a visitor who wants to try the product has no path to it. The owner
  concept of 2026-12-03 says local registration is always offered, see "Registration and OIDC".
- The app runs one replica, because its sessions live in process memory. A public page tied to it
  inherits that limit and every app rollout.

## State today

Read from this repository on 2026-12-03.

- The app is one Go binary with the Vue SPA embedded. One chart, `charts/wishlist`, one image.
- The binary serves the imprint and privacy pages, prerendered, in `de` and `en`, plus their
  redirects. Source: `internal/legal`, `web/src/legal`.
- The footer of the SPA links the imprint and the privacy notice on every route.
  Source: `web/src/App.vue`.
- The public origin is `SITE_URL`. Its binary default is `https://my-wishes.de`. The sitemap
  origin of the legal pages is the same host. Source: `internal/config/config.go`,
  `web/src/legal/site.ts`.
- The operator facts of the imprint, among them the contact `info@my-wishes.de`, are written
  into the repository in `web/src/legal/operator.ts`. The owner rule is that operator facts come
  from the govue `operator` package, loaded from `OPERATOR_*` variables.
- The chart names no real host. `ingress.hosts` and `httpRoute.hostnames` default to
  `wishlist.example.com` or empty. The infrastructure repository was not read.
- So `my-wishes.de` is the host the code assumes. The owner says the page was never live.
- `SITE_URL` also builds the OIDC callback and the post logout URL, and names the Umami hostname.
- The app has no terms. `/terms` and `/agb` do not exist, by design. Source: `AGENTS.md`.
- Registration is closed by default: the binary default of `REGISTRATION_OPEN` and the chart value
  `auth.registrationOpen` are false. Only docker-compose opens it.
- Cookies are host only: `__Host-session`, `__Host-login` and `__Host-guest`.
  Share links have the form `/s/<token>` on the app origin.

## Goals

- The apex serves prerendered start, imprint and privacy pages under `/de` and `/en`.
- The imprint, the privacy notice and, where it exists, the terms are served on the apex only.
- The app host answers `/imprint`, `/impressum`, `/privacy`, `/datenschutz` and
  `/datenschutzerklaerung` with a 3xx to the page on the apex. The `/de/...` and `/en/...` forms
  of the app host do the same. A request without JavaScript proves it.
- Every page of the landing and of the app carries a footer. Its legal links are absolute and
  point to the apex.
- The landing deploys, scales and fails independently of the app. It has its own chart and image.
- The landing holds no secret, keeps no state and reads no app data. The operator facts are public
  imprint data, not secrets.
- A capability on the page is called available only if the code has it. The rest says planned.
  A test fails on a present tense claim without a planned word.
- The start page has a login button to the app host. Whether a sign up button shows follows the
  `REGISTRATION_OPEN` default of the app, see the open questions. The landing chart holds no
  second copy of that flag.
- Light and dark mode with govue's theme and theme switch, in both languages.

## Non goals

- A waitlist, a newsletter, mail sending or any form.
- A new app capability. The landing describes what the app does and invents nothing.
- Prices, a checkout or terms. The product sells nothing.
- Changing the sign in, the sessions or the guest flow.
- Site code that govue provides or should provide. A missing piece becomes a govue issue first.
- Copying legal text from another site. The texts here are the site's own and the owner reviews
  them. They are not legal advice.

## Decisions

- 2026-12-03, issue 125: the landing is built like the solobill site, see its
  [site concept](https://github.com/ostendorf-cloud/solobill/blob/main/docs/concepts/site.md).
- 2026-12-03, issue 125: that means a top level `landing/` folder, its own Vite project with
  prerender, its own chart and its own deployment.
- 2026-12-03, issue 125: imprint, privacy notice and terms live on the landing. The app host
  redirects them there with a 3xx.
- 2026-12-03, issue 125: a footer with legal links shows on every page, the app included. Its
  links point to the landing host.
- 2026-12-03, owner: the domain stays `my-wishes.de`. The apex is the landing. The app runs on
  `app.my-wishes.de`.
- 2026-12-03, owner: the page was never live, so nothing migrates. Old share links
  `/s/<token>` need no redirect, and the host only cookies need no handling.
- 2026-12-03, owner: local registration is always offered, OIDC logins are linked per account,
  and OIDC providers come only from environment variables. Wishlist issues 100 and 122 build it.
- Owner rule, govue concept: operator facts come from the govue `operator` package, loaded from
  `OPERATOR_*` variables. No site writes them into its repository.
- 2026-12-03, issue 125: product wording and sections are the owner's decisions.
  They are open questions below.

## Approach

### Landing

- `landing/` holds the Vue project on govue, with its own `package.json` and `pnpm-lock.yaml`.
  It shares no code with `web/`.
- The theme comes from one `seeds.json` for both projects. govue's `generate-theme` writes the
  CSS of `web/` and of `landing/` from it, so no copy exists and no drift test is needed. Each
  project keeps its own contrast test.
- `pnpm run build` is `vite build`, then `govue-prerender` and `govue-check-legal`, as in `web/`.
- Routes: the start page, the imprint and the privacy notice per language, a 404 per language and
  a sitemap. Legal routes, aliases and the `/` redirect come from govue.
- The server is `cmd/site-frontend`: govue's `frontend` package in prerendered mode. No API.
- Operator facts come from the govue `operator` package. The server calls `operator.Load` on the
  `OPERATOR_*` variables at startup and `Inject` on the build, so the values reach the imprint and
  the privacy page as one JSON meta tag. A missing required variable stops the start. The chart
  passes the variables from its values. The prerendered legal pages carry the placeholder token as
  the content of the meta tag, and `landing/` writes the script that reads it.
  `web/src/legal/operator.ts` leaves the repository, and with it the address and the contact.
- Runtime values come from one mechanism, a meta tag filled by the server at startup, never baked
  into the build. This is govue's own mechanism, as `operator.Inject` uses it. `Inject` carries
  the operator JSON only, so the login URL, the app origin and any other value need a generic
  value tag in govue first. That is a govue issue, and it is step 0 of the rollout. There is no
  `/config.json`. The build is the same for every environment.
- The footer is `GovueFooter` with the imprint and the privacy notice. Dark and light mode through
  the theme switch.
- Page counting is configuration only. govue `analytics` runs when `UMAMI_URL` and
  `UMAMI_WEBSITE_ID` are both set and is off when either is empty. The chart passes both from its
  values. The privacy text covers both states.

### Deployment

- Chart `charts/wishlist-site`, apart from `charts/wishlist`. One `frontend` Deployment of the
  image `wishlist-site-frontend`, built from a new stage of the shared `Dockerfile`.
- The images target `linux/amd64` and `linux/arm64`, with digest pinned bases and a non root user.
- App and landing share one release tag and deploy on their own. `release-me.yaml` and
  `publish.yaml` list the new chart and image.
- The landing scales freely. It has a NetworkPolicy and trusted proxies like the app chart.
- `internal/depsync` and the Renovate group `govue` also cover `landing/package.json`.
  The govue Go module and both Vue packages stay on one tag.

### App changes

- `SITE_URL` becomes the app origin, `https://app.<domain>`. The OIDC callback URLs and the Umami
  hostname follow it. The redirect URL changes at every configured provider, not at one. The Umami
  site of the app needs the new host too.
- A new setting names the landing origin, `LANDING_URL` in the binary and `config.landingUrl` in
  the chart. The binary refuses a value that is not an origin.
- `internal/legal` stops serving pages. It keeps the redirects: `language.HandleLegal` with
  `Origin` set to the landing origin. The handler layer tests follow.
- The SPA drops `web/src/legal` and its prerender step. The texts move to `landing/` and are
  updated for the landing and the app in one pull request, in German and English. What else
  `operator.ts` holds, such as the storage names, moves with the texts.
- The SPA footer uses `GovueFooter` with `legalOrigin`, filled at runtime from the server through
  the same meta tag mechanism as the landing.
- The app link of the landing is the `/login` route.

### Registration and OIDC

- The owner concept of 2026-12-03 applies: local registration is always offered, OIDC logins are
  linked per account, and providers load only from environment variables. Issue 122 loads any
  number of providers and creates an account on first sign in under `REGISTRATION_OPEN`. Issue 100
  adds the identity list and the link control to the account view.
- The landing changes none of this. It links to the app and builds no sign in of its own.
- The landing holds no copy of `REGISTRATION_OPEN`. The sign up button is a question of the
  default of that flag, see the open questions. A deployment that deviates from the default
  deviates from the page.
- Issue 122 waits for govue#352 and govue#353 in a release. The landing does not depend on them.

### Capabilities and wording

- Each "available" claim cites the code that backs it in the pull request. Nothing else is stated.
- Backed today: owner account with email, password and TOTP (`internal/auth`). Lists and wishes
  (`internal/webapp/owner`). Share links, reserving, releasing, comments and pledges without a guest
  account (`internal/guest`). Blind reservation, with its own tests (ADR 0001). Link import
  (`internal/preview`). Picture upload (`internal/picture`). German and English (`web/src/i18n`).
- Backed only when the deployment sets it: picture upload needs `OBJECT_STORE_*`, OIDC needs its
  variables, the MCP endpoint needs a minted token. The page names these as options, not as given.
- Link import cannot read Amazon or Otto, checked 2026-11-28. The page does not promise it.
- Planned or absent: passkeys, account recovery, a screen for MCP tokens, notifications.
  The page says planned or leaves them out.

### Rollout order

0. Release govue. The `operator` package is on govue main and in no tag. Release PR 345 cuts
   v0.16.0, which the owner merges. The generic value tag needs its own govue issue and release
   too. Both govue halves move to the new tag together.
1. Land the landing, its chart and the image. Nothing routes to it yet.
2. Register the new redirect URL at every configured OIDC provider.
3. In one change, route the apex to the landing and `app.<domain>` to the app, and switch
   `SITE_URL` and `LANDING_URL`. The OIDC callback then never points at the apex. If the change
   must split, the window is accepted, because the page was never live.
4. Check the redirects and the footer links on the live hosts.

## Alternatives

- Landing pages inside the SPA under `web/`: one build and one release for two audiences, and
  public pages need prerender and a rule that the app serves them. Dropped.
- Landing served by `cmd/wishlist` through host based routing: it couples both to one release and to
  the one replica limit of the sessions. Dropped.
- A static host without govue's `frontend`: no security headers, no locale redirect and no
  alias set from govue, and a second way to serve legal pages. Dropped.
- One chart with two Deployments: the owner wants independent deployment, as for solobill. Dropped.
- Legal pages kept in the app with the landing linking to them: contradicts the owner rule that the
  landing host carries them. Dropped.
- Relative footer links in the app, redirected by the app host, as solobill does: works, but adds
  a hop and does not point to the landing host. Kept as the fallback.

## Open questions

- Are the DNS and the route of both hosts in the infrastructure repository? Recommendation: name it
  in the issue for that repository, with the redirect URL change of every OIDC provider and the
  `OPERATOR_*` values of the landing chart.
- Terms: the issue lists `/terms` and `/agb`, but wishlist has no terms and sells nothing.
  Recommendation: leave both out, `LegalConfig.Terms` false, so no redirect points at a missing page.
- Product wording: name, tagline and tone, German formal (Sie) or informal (du).
  Recommendation: name Wishlist, one line on blind reservation, German with Sie as in solobill.
- Sections of the start page. Recommendation: hero with login, how it works in three steps, blind
  reservation, guests need no account, pledges and link import, an honest status line, footer.
- Which optional features the page may name: picture upload, OIDC and MCP depend on the deployment.
  Recommendation: name the picture upload and MCP only after production has them enabled.
- Default of `REGISTRATION_OPEN`: the owner concept says local registration is always offered, and
  the default is false today. Issue 100 puts a change of the default out of scope. Does the default
  become true? Recommendation: decide it before the page text. If true, the start page always
  shows a sign up button. If false, it shows login only. Either way the landing chart holds no flag.
- Umami on the landing: its own website id, set through `UMAMI_URL` and `UMAMI_WEBSITE_ID`, or off
  while empty? Recommendation: its own id, cookie free, with the privacy text covering both states.
  Needs the owner's Umami setup, and the Umami site of the app needs the new host.
- The generic value tag in govue (see "Landing"): the govue issue is filed first. Its name and
  shape are for that issue.
- `SITE_URL` default today is `https://my-wishes.de`, which would be the landing. Recommendation:
  default to the app origin and refuse a start without `LANDING_URL`. Breaking for installs that
  rely on the default.
- Imprint contact `info@my-wishes.de` and the other operator facts: the values move to the
  `OPERATOR_*` variables of the landing chart. Do they stay as they are? The owner reviews both
  texts again for the landing before they go live.
- Logo and preview images for the page. Recommendation: none at first, a wordmark only.

## Related decisions

- [ADR 0001](../adr/0001-blind-reservations.md): the blind reservation stays backed by its tests.
  Any page claim about it rests on them.
- An ADR for the landing as its own deployment is still to write, like solobill's ADR 0002.
