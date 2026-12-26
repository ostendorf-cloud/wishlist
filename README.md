<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="wishlist" height="48">
  </picture>
</h1>

**Wish lists you share with a link, where the people you share them with can take a wish and you never see which one**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/wishlist/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/wishlist/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/wishlist?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/wishlist)

**[📚 Documentation](https://docs.my-wishes.de)** · **[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

As the owner you make a list for an occasion and add wishes to it. You get your account through the OpenID Connect provider of the operator, or you sign up with an email address and a password when the operator opened sign-up. You turn on a guest link and send it to family and friends. A guest opens the link without an account, sees what is still open and takes a wish. A guest can give it back, change how many pieces they take and add a name of their choice.

A guest can also leave a comment on a wish. Only you read it, and you answer only that guest. Other guests see neither the comment nor the answer. A guest can delete their own comments, and you can delete any comment on your lists.

You never see what the guests took. The API does not send it to you, the database queries of your side do not read it, and tests fail when a change breaks that. So a gift stays a surprise.

- A wish can have one picture: JPEG, PNG, GIF or WebP, up to 5 MiB and 6000 pixels on a side. The API keeps it in an S3 compatible object store and serves it to you and to the guests of your list. The browser never talks to the store, and a picture says nothing about what a guest took. A file that you upload replaces the picture that came from a product link.
- Two languages, German and English, and a light, a dark and a system theme.
- A guest link is a secret. Revoke it or replace it and the old one stops working.
- A guest is known by a cookie in their browser. The server stores only a hash of it.
- Guests can pool money for a wish with a price and one piece. Each guest pledges an amount, the pledges stop at the price, and the owner sees none of it.
- Passwords are hashed with Argon2id. Sessions live in PostgreSQL.
- Paste the link of a product page into the wish form to fill the wish. The server fetches the page, reads the title, the shop, the price and the picture, and stores the picture. You check the fields and save. Guests see the picture.
- A second factor is optional: in the settings you scan a QR code with an authenticator app (TOTP), keep ten recovery codes and then sign in with the password and a code. A code works once, five wrong codes lock the code entry of the account for 15 minutes, and the secret is stored encrypted.
- You can change your password in the settings. Your other sessions end, your API tokens stay valid.
- You can delete your account in the settings, with your lists, their pictures and everything guests entered on them.

The app is a rebuild of the earlier wishlist on a Go API and a Nuxt app.

## 🚧 Status

The [releases page](https://github.com/ostendorf-cloud/wishlist/releases) lists the released versions. A release publishes the four images and the Helm chart below. `task up` builds and runs the application from this repository.

## 📋 What you need

- A container engine with Compose, Podman or Docker.
- [mise](https://mise.jdx.dev) for the tools and [Task](https://taskfile.dev), which mise installs.

## 🚀 Quick start

```sh
mise install
task up
```

Open <http://localhost:3000>, sign up (Compose opens sign-up), make a list and a wish, and turn on the guest link. The landing page of the product runs next to it at <http://localhost:3001>. Open the link in a private window to take the wish as a guest. Then look at your own view: it shows nothing of it. `curl localhost:9090/metrics | grep wishlist_` lists the counters of the server.

`task down` stops it. Set `COMPOSE="docker compose"` when you use Docker.

To change the code, run `task dev` instead. It starts PostgreSQL and the object store (SeaweedFS) through Compose, the API with reload, the app with reload and the landing page with reload, and they open at the same addresses. `task dev:landing` starts only the landing page.

Compose binds these ports to 127.0.0.1: PostgreSQL 5432, the object store 8333, the API 8080, the metrics 9090, the app 3000 and the landing page 3001.

## 🔌 API tokens and MCP

An AI assistant or a script can read your lists and wishes through the Model Context Protocol. Open "API tokens" in the app, name a token and choose its access: read only, or read and write. The app shows the token once, with the endpoint. Connect the client to `https://<your host>/api/mcp` and send the token as `Authorization: Bearer <token>`.

A read token lists lists and reads a list with its wishes. A read and write token also creates and changes lists and wishes and deletes wishes. No token deletes a list, shares it or shows what guests took. Calls the server refuses for a valid token show under "Refused calls" for 90 days. [`skills/wishlist-mcp`](skills/wishlist-mcp/SKILL.md) tells an agent how to connect, and [the decision record](decisions/0001-mcp-endpoint-behind-api-tokens.md) gives the reasons.

## ⚙️ Configuration

The API reads its settings from environment variables. A value that is invalid stops the start and the log names every problem at once.

| Variable | Default | Meaning |
| --- | --- | --- |
| `WISHLIST_DATABASE_URL` | required | PostgreSQL connection string. `WISHLIST_DATABASE_URL_FILE` reads it from a file. |
| `WISHLIST_TOTP_KEY` | required | The key that encrypts the second factor secrets in the database: the base64 of exactly 32 bytes, made with `openssl rand -base64 32`. `WISHLIST_TOTP_KEY_FILE` reads it from a file. There is one key and no key rotation: when the key is lost or changed, every enabled second factor stops working and its owner can no longer sign in. The operator lets such an owner back in with `reset-password --remove-second-factor`. |
| `WISHLIST_LISTEN_ADDR` | `:8080` | Address of the API. |
| `WISHLIST_METRICS_ADDR` | `:9090` | Address of `/healthz`, `/readyz` and `/metrics`. It must differ from the API address. |
| `WISHLIST_ALLOWED_ORIGINS` | none | Origins of the app, for example `https://app.my-wishes.de`. A change from another origin is refused. |
| `WISHLIST_ALLOWED_HOSTS` | none | Host names the API answers to. |
| `WISHLIST_INSECURE_COOKIES` | `false` | Plain http on localhost only: drops `Secure` and the `__Host-` prefix of the cookies. The server refuses it for any other origin. |
| `WISHLIST_SESSION_TTL` | `720h` | How long a session lives. |
| `WISHLIST_SIGNUP_ENABLED` | `false` | Anyone may create an account with an email address and a password, see [Who gets an account](#-who-gets-an-account). |
| `WISHLIST_AUTH_ATTEMPTS` | `10` | Signups and logins one client may try in the window. |
| `WISHLIST_AUTH_WINDOW` | `15m` | The window of the attempts. |
| `WISHLIST_GUEST_WRITES` | `30` | Writes (comments, reservations, pledges and their removal) one client address may make on one shared list in the window. |
| `WISHLIST_GUEST_WINDOW` | `10m` | The window of the guest writes. |
| `WISHLIST_CLIENT_IP_HEADER` | none | Header of a trusted proxy with the address of the client, for the limits above. |
| `WISHLIST_DATABASE_WAIT` | `60s` | How long a command waits for the database at start. |
| `WISHLIST_SHUTDOWN_DRAIN_DELAY` | `0s` | How long the server fails readiness before it closes the listener. |
| `WISHLIST_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `WISHLIST_OBJECT_STORE_ENDPOINT` | none | Address of the S3 compatible object store for the pictures, for example `http://seaweedfs:8333`. Empty turns pictures off: every picture request answers `503` and no wish has a picture. |
| `WISHLIST_OBJECT_STORE_REGION` | `us-east-1` | Region of the store. It is part of the signature of every request. |
| `WISHLIST_OBJECT_STORE_BUCKET` | required with an endpoint | The bucket of the pictures. It must exist. |
| `WISHLIST_OBJECT_STORE_ACCESS_KEY` | required with an endpoint | Access key. `WISHLIST_OBJECT_STORE_ACCESS_KEY_FILE` reads it from a file. |
| `WISHLIST_OBJECT_STORE_SECRET_KEY` | required with an endpoint | Secret key. `WISHLIST_OBJECT_STORE_SECRET_KEY_FILE` reads it from a file. |
| `WISHLIST_OIDC_ISSUER` | none | URL of the OpenID Connect issuer. Sign-in through a provider is on when this, the client ID, the secret and the redirect URL are set. A partial setting stops the start. The URL is `https`, or `http` for localhost. |
| `WISHLIST_OIDC_CLIENT_ID` | none | Client ID the provider gave to the API. |
| `WISHLIST_OIDC_CLIENT_SECRET` | none | Client secret. `WISHLIST_OIDC_CLIENT_SECRET_FILE` reads it from a file. |
| `WISHLIST_OIDC_REDIRECT_URL` | none | The callback the provider returns the browser to: `https://<host>/api/auth/oidc/callback`. |
| `WISHLIST_OIDC_NAME` | host of the issuer | Name on the button "Sign in with …". |
| `WISHLIST_OIDC_REQUIRED_VALUE` | none | The group, or other value, that the claim must hold at each sign-in through the provider, for example `Wishlist`. Empty means no limit. A value without a provider stops the start. |
| `WISHLIST_OIDC_REQUIRED_CLAIM` | `groups` | Name of the claim in the ID token that holds the required value. A claim without a value or without a provider stops the start. |

The app image is [static-server](https://github.com/ostendorf-cloud/static-server) with the built app. It reads these variables:

| Variable | Meaning |
| --- | --- |
| `STATIC_SERVER_VAR_API_URL` | Origin of the API. Leave it empty when the API answers on the same host below `/api`, as it does on the live site. |
| `STATIC_SERVER_VAR_IMPRINT_URL` | Address of the imprint. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_PRIVACY_URL` | Address of the privacy policy. The footer shows no link while it is empty. |
| `STATIC_SERVER_PUBLIC_URL` | Public address, when the app runs below a path. |

## 👤 Who gets an account

Sign-up with an email address and a password is closed unless `WISHLIST_SIGNUP_ENABLED` is `true` (chart: `api.signupEnabled`). While it is closed, the app shows no sign-up and the API answers `signup_closed`. Accounts that exist still sign in with their password. New accounts come through the [OpenID Connect provider](#-sign-in-with-oidc), and `WISHLIST_OIDC_REQUIRED_VALUE` limits them to a group.

To make the first account of an installation without a provider:

1. Set `WISHLIST_SIGNUP_ENABLED=true` (chart: `api.signupEnabled=true`) and restart or upgrade.
2. Create the account in the app.
3. Set it back to `false` and restart or upgrade again.

Anyone who reaches the address can sign up between steps 1 and 3, so do this before the address is public.

### 🔑 Sign in with OIDC

An operator can set one OpenID Connect provider. Owners then sign in through it, and a first sign-in creates an account, also while sign-up is closed. The flow is the authorization code flow with PKCE, `state` and `nonce`, and the scopes are `openid email`.

- Register the redirect URL at the provider: `https://<host>/api/auth/oidc/callback`, and for `task dev` `http://localhost:3000/api/auth/oidc/callback`. `helm install` prints it too.
- An owner is identified by the issuer and the subject of the provider, not by the email address.
- A first sign-in whose address matches an existing owner links to that owner only when the ID token says `email_verified: true`. Without a verified address the sign-in is refused. Sign-up does not prove that a person owns the address, so a link ends the password, the sessions and the API tokens of that owner and makes the provider the only way in. An owner with a second factor is not linked and cannot sign in through the provider.
- A first sign-in with no matching owner creates one without a password, also only with a verified address.
- With `WISHLIST_OIDC_REQUIRED_VALUE` set, every sign-in needs the value in the claim of the **ID token**: a text equal to it, or a list that has it, with the same upper and lower case. Otherwise nothing is signed in, linked or created. The scopes stay `openid email`, so the provider must send the claim without another scope.
- In Keycloak, add a mapper of the type "Group Membership" with the claim name `groups` and "Add to ID token" on. With "Full group path" on, the value is `/Name`, not `Name`.
- Losing the group stops the next sign-in. A running session lasts until `WISHLIST_SESSION_TTL` ends (30 days by default), and API tokens work until they are revoked.
- Signing out ends only the session of the wishlist, not the one at the provider.
- The footer links the privacy policy that `STATIC_SERVER_VAR_PRIVACY_URL` (`legal.privacyUrl` in the chart) names: the page of the landing page or any other address. The button on the sign-in page names the provider, and the privacy policy says what it receives and names the cookie `__Host-wishlist_oidc` that holds the state of a sign-in for at most 10 minutes.

### 🛟 Let a locked-out owner back in

An owner who forgot the password, or lost the second factor with all recovery codes, gets a new password from the operator. `/server reset-password <email>` in the container of the API sets one and prints it once. It ends every session and revokes every API token of the account. `--remove-second-factor` before the address also removes the second factor. See [the command](https://docs.my-wishes.de/en-US/reference/reset-password-command).

The landing page of the product, `apps/landing`, is a prerendered Nuxt site in English and German with its own image on static-server. It links to the app and describes what the product does. Old guest links of the form `/s/<token>` are not redirected there: the landing page answers them with its 404 page. Its image reads these variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `STATIC_SERVER_PUBLIC_URL` | `https://my-wishes.de` | Public address of the landing page. |
| `STATIC_SERVER_VAR_APP_URL` | `https://app.my-wishes.de` | Address that the buttons "Open the app" open. It is only a link. |
| `STATIC_SERVER_VAR_REPOSITORY_URL` | `https://github.com/ostendorf-cloud/wishlist` | Address of the source code in the footer. |
| `STATIC_SERVER_VAR_IMPRINT_URL` | none | Address of the imprint. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_PRIVACY_URL` | none | Address of the privacy policy. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_OPERATOR_NAME`, `_STREET`, `_POSTAL_CODE`, `_CITY`, `_EMAIL` | none | The operator on `/imprint` and `/privacy`. The pages show their text only when all five are set. ASCII only. |
| `STATIC_SERVER_VAR_OPERATOR_COUNTRY`, `_PHONE`, `_REPRESENTATIVE`, `_REGISTER`, `_VAT_ID`, `_CONTENT_RESPONSIBLE`, `_DATA_PROTECTION` | none | Further lines of the operator. Each one shows when it is set. |
| `STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING`, `_HETZNER_HOSTING`, `_CLOUDFLARE`, `_HETZNER_MAIL` | none | Blocks of the privacy page: hosting on own hardware in Germany, hosting on a server rented from Hetzner, Cloudflare in front of the site, a mail server at Hetzner. Any value turns a block on, also `false`. |

The landing page has its own imprint under `/imprint` and its own privacy page under `/privacy`. To link them, set the two addresses to them, for example `https://example.com/imprint`. The texts describe the sites of their author. If you run an installation of your own, set `STATIC_SERVER_VAR_IMPRINT_URL` and `STATIC_SERVER_VAR_PRIVACY_URL` to pages of your own and leave the operator empty. The legal texts are not part of the Apache license, see [NOTICE](NOTICE).

The pictures of the hero come from the real app. `task landing:screenshots` builds the app, starts its mock API and takes the pictures in both languages and themes at 1280 and 2560 pixels into `apps/landing/public/screenshots`. `task landing:og-images` cuts the pictures for link previews from them. Both files are committed, so run the tasks again when the look of the app changes.

The API fetches shop pages for the wish form, so it needs outbound access on the ports 80 and 443. Without it, filling a wish from a link answers `preview_failed` and everything else works.

The server exposes six counters on the metrics port: `wishlist_accounts_created_total`, `wishlist_lists_created_total`, `wishlist_wishes_created_total`, `wishlist_share_tokens_set_total`, `wishlist_wishes_reserved_total` and `wishlist_wish_previews_total`, next to the HTTP and Go metrics. Only the last has a label, `result`, with the values `ok`, `invalid`, `failed` and `limited`.

## ☸️ Install with Helm

The chart `charts/wishlist` installs the API, the app and a migration Job that runs before every install and upgrade. It can also run the documentation site (`docs.enabled`) and the landing page (`landing.enabled`). It does not install PostgreSQL: the connection string comes from a Secret that you create, and so does the key of the second factor secrets (`WISHLIST_TOTP_KEY`).

```sh
kubectl create namespace wishlist
kubectl --namespace wishlist create secret generic wishlist-database \
  --from-literal=database-url='postgres://user:password@postgres.example.com:5432/wishlist?sslmode=require'
kubectl --namespace wishlist create secret generic wishlist-totp \
  --from-literal=totp-key="$(openssl rand -base64 32)"

helm install wishlist oci://ghcr.io/ostendorf-cloud/charts/wishlist \
  --namespace wishlist \
  --version <version> \
  --set host=wishlist.example.com \
  --set database.existingSecret=wishlist-database \
  --set totp.existingSecret=wishlist-totp \
  --set ingress.enabled=true
```

Pictures of wishes need an S3 compatible object store with an existing bucket. The chart does not install one either. Without `objectStore.endpoint` pictures are off and every picture request answers 503. To turn them on, create a Secret with the two keys and add the three values:

```sh
kubectl --namespace wishlist create secret generic wishlist-object-store \
  --from-literal=access-key='...' --from-literal=secret-key='...'

  --set objectStore.endpoint=https://s3.example.com \
  --set objectStore.bucket=wishlist-pictures \
  --set objectStore.existingSecret=wishlist-object-store
```

The app and the API share one host, because the session cookies are `__Host-` cookies. The API answers below `/api` and the app on every other path. The Ingress and the HTTPRoute of the chart route the host this way, and you do the same when you route it yourself. The chart sets the allowed host and origin from `host`. The landing page is off by default. Turn it on with `--set landing.enabled=true --set landing.host=my-wishes.de`. It needs a host of its own and is never served on `host`, because the `__Host-` cookies of the app belong to that host. With `ingress.enabled` the Ingress gets a second rule for `landing.host`, and with `httpRoute.enabled` a second HTTPRoute. The values `landing.appUrl`, `landing.repositoryUrl` and `legal.*` set the links of the page, and the buttons open `https://` plus `host` when `landing.appUrl` is empty. Add `landing.host` to `ingress.tls` for a certificate. Values, network policies, the signature of the chart and `helm test` are in [charts/wishlist/README.md](charts/wishlist/README.md).

## 📚 Documentation

The user documentation is in English and German at [docs.my-wishes.de](https://docs.my-wishes.de). Its pages are the folder `docs`, and its API reference is built from `api/openapi.yaml`. The image `wishlist-docs` is [static-server](https://github.com/ostendorf-cloud/static-server) with the built site. It reads `STATIC_SERVER_PUBLIC_URL`, `STATIC_SERVER_VAR_API_URL`, `STATIC_SERVER_VAR_IMPRINT_URL` and `STATIC_SERVER_VAR_PRIVACY_URL`, as the app image does. The chart turns it on with `docs.enabled` and `docs.host`, see [charts/wishlist/README.md](charts/wishlist/README.md). `task dev:docs` runs it with reload on `http://localhost:3100`.

## 🔒 Security

See [SECURITY.md](SECURITY.md) to report a vulnerability.

The server fetches the link of a wish itself. It connects to public addresses only and checks the address at the moment of the connection, so a name that resolves to an internal host, a redirect to one and a changing DNS answer are all refused. It follows at most five redirects, uses the ports 80 and 443, reads at most 1 MiB of a page and 2 MiB of a picture, and gives up after 10 seconds. Each owner may make 20 previews in 10 minutes.

## 📄 License

[Apache-2.0](LICENSE). The legal texts of the landing page are content, all rights reserved, see [NOTICE](NOTICE).
