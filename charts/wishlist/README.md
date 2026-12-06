# wishlist

Installs [wishlist](https://github.com/ostendorf-cloud/wishlist) on a Kubernetes cluster.

## Prerequisites

- Kubernetes 1.27 or newer.
- Only if `httpRoute.enabled` is set: the Gateway API CRDs and a running `Gateway` with a
  listener that allows this release's namespace. See "External routing" below; this chart
  ships neither.
- Only if `metrics.serviceMonitor.enabled` is set: the `ServiceMonitor` CRD of the Prometheus
  Operator. See "Health, readiness and metrics" below; this chart ships no CRD.

## Installing

```sh
helm install wishlist charts/wishlist
```

This chart is also published as an OCI artifact, at `oci://ghcr.io/ostendorf-cloud/charts/wishlist`,
versioned in lock-step with every release:

```sh
helm install wishlist oci://ghcr.io/ostendorf-cloud/charts/wishlist --version <version>
```

or pull it without installing:

```sh
helm pull oci://ghcr.io/ostendorf-cloud/charts/wishlist --version <version>
```

## Secrets

The database password is read from a `Secret` the installer already has, never created from
plaintext values here. `database.existingSecret.name` and `database.existingSecret.passwordKey`
name it. The chart mounts the key as a file and passes `DB_PASSWORD_FILE`, so the password is
never an environment value. The rest of the connection (`database.host`, `port`, `name`,
`user`, `sslMode`, `maxConns`, `connectTimeout`) is plain values; the defaults assume a
CloudNativePG cluster named `wishlist-postgres`, bootstrapped without custom names: host
`wishlist-postgres-rw`, database and role `app`, password in the Secret
`wishlist-postgres-app` under the key `password`. Set the values when the cluster differs. The
chart creates no database.

`database.sslMode` defaults to `verify-full`: the service checks that the server certificate is
signed by a root it trusts and names the host. The root comes from
`database.sslRootCert.secretName` and `key`, default the CloudNativePG cluster CA Secret
`wishlist-postgres-ca` and its key `ca.crt`. The chart mounts only that key, read only, under
`/etc/wishlist/database-ca` and sets `DB_SSLROOTCERT`. The CA Secret of a CloudNativePG cluster
also holds the CA's private key, which is never projected into the pod. The render fails for
`verify-ca` or `verify-full` without a Secret name, and for `disable`, `allow` or `prefer` with
one. `require` encrypts and checks nothing unless a root is set, which makes it check the
chain. With `verify-full` `database.host` must be a name the server certificate carries. An IP
address usually is not one.

`/readyz` reports unready while the database is unreachable or the schema is not applied
yet, so a pod without a database receives no traffic. `/healthz` does not depend on it.

## Health, readiness and metrics

`/healthz`, `/readyz` and `/metrics` are served on a second listener, the metrics port
(`service.metricsPort`, default `8081`), never on the public `service.port`:
`templates/deployment.yaml`'s `startupProbe`, `livenessProbe` and `readinessProbe` all point
at the `metrics` container port, and `templates/ingress.yaml`/`templates/httproute.yaml` only
ever route to `service.port`.

The chart ships an optional `ServiceMonitor` (`templates/servicemonitor.yaml`) for the
Prometheus Operator. It is off by default, because the CRD must exist:

- `metrics.serviceMonitor.enabled` renders it. It selects this release's `Service` and scrapes
  the port named `metrics` on the path `/metrics`.
- `metrics.serviceMonitor.interval` is a Prometheus duration such as `30s`. Empty leaves the
  field out, so the scrape interval of the Prometheus applies.
- `metrics.serviceMonitor.labels` are extra labels on the `ServiceMonitor`, for example the label
  its Prometheus selects monitors by. A key that the chart also sets takes the value from here.
- The `NetworkPolicy` admits the scraper to the metrics port whether or not the `ServiceMonitor` is
  on, see "Network policy" below.

```yaml
metrics:
  serviceMonitor:
    enabled: true
    interval: 30s
    labels:
      release: prometheus
```

The template is a copy of the reference in the `ostendorf-netpol` library chart. A library chart
renders no CRD, so each application chart carries its own copy.

## External routing

This chart reaches external traffic to its own `Service` two ways, chosen by
`ingress.enabled` and `httpRoute.enabled`. Both default to `false`: a default install creates
neither, reachable only from inside the cluster, until one is deliberately turned on. They are
mutually exclusive: turning both on fails the install or upgrade with a readable message
naming which one to turn off, enforced once in `templates/deployment.yaml`, the one template
that always renders regardless of which routing flag is set.

### Ingress

Set `ingress.enabled: true`. `ingress.hosts` names the host and path rules, and `ingress.tls`
carries the certificate configuration directly on the `Ingress` object: this chart owns that
configuration.

### Gateway API HTTPRoute

Set `httpRoute.enabled: true`, `httpRoute.parentRefs.name` and `httpRoute.parentRefs.namespace`
to the `Gateway` this release attaches to. The namespace is required, not optional the way
`ingress.className` is: a `Gateway` is almost always platform owned and lives in a different
namespace than this release, and the Gateway API's own default for an unset
`parentRefs.namespace` is the `HTTPRoute`'s own namespace, normally wrong here.

This chart never creates the `Gateway` and never ships the Gateway API CRDs (`Gateway`,
`HTTPRoute` and the rest): both are cluster-level prerequisites, installed and operated once
per cluster by the cluster operator, outside this chart. The `Gateway`'s own `allowedRoutes`
decides whether it actually accepts this `HTTPRoute`.

Unlike `Ingress`, an `HTTPRoute` carries no `tls` field of its own. TLS terminates on the
`Gateway`'s listener instead, which the cluster operator, not this chart, owns and configures.

Routing itself is fixed to this chart's own `Service`, on `service.port`, never
`service.metricsPort`: no values-driven way to add a second backend or a per-path rule, the same
single-backend assumption `ingress.hosts` already makes.

### Trusted proxies

Behind an `Ingress` or an `HTTPRoute` every request reaches the pod from the proxy. With no
trusted proxy the sign in limits would key by the proxy's address, and all callers would share
one bucket. So the render fails when `ingress.enabled` or `httpRoute.enabled` is true and
`auth.trustedProxies` is empty.

The value lists the controller or gateway pods only, not the whole pod range: the service
believes the `X-Forwarded-For` of every address listed. Use the address or the narrowest range
that covers the controller pods. `values.schema.json` refuses a range with the prefix length 0,
such as `0.0.0.0/0` or `::/0`.

### Network policy

`networkPolicy.enabled` is `true` by default and renders a `NetworkPolicy` that restricts
ingress to the pod:

- It selects this release's pods and has the policy type `Ingress` only.
- It admits the http port (`service.port`) from `networkPolicy.ingressController.from`, a list of
  raw `NetworkPolicy` peers, and from nothing else.
- It does not restrict egress. The database, the object store, OIDC, Umami and DNS work as they
  do without the policy.
- It also admits the metrics port (`service.metricsPort`) from `networkPolicy.scraper.from`, a
  list of raw `NetworkPolicy` peers. This rule is always on while the policy is on, whether or not
  `metrics.serviceMonitor.enabled` is `true`. It comes from the `ostendorf-netpol.scraperRule`
  helper of the `ostendorf-netpol` library chart, which this chart uses for that helper only. The
  default peer is every pod of the namespace `monitoring`. It is not verified against a running
  collector, so override it where the scraper lives elsewhere. The list replaces the default and
  does not merge into it.
- The render fails when `networkPolicy.scraper.from` is empty, because the metrics port would open
  to every source. To run without the rule, turn the whole policy off with
  `networkPolicy.enabled: false`.
- It admits no other port. Probe traffic of the kubelet comes from the node of the pod and is
  always allowed.
- The render fails when `networkPolicy.enabled` and a route are on and
  `networkPolicy.ingressController.from` is empty, because the policy would drop every request
  to the http port. With no route and no source the policy admits the scraper on the metrics port
  only.
- It has an effect only on a cluster whose network plugin enforces `NetworkPolicy`.

Name the controller pods, not a whole namespace:

```yaml
networkPolicy:
  ingressController:
    from:
      - namespaceSelector:
          matchLabels:
            kubernetes.io/metadata.name: ingress-nginx
        podSelector:
          matchLabels:
            app.kubernetes.io/name: ingress-nginx
```

An `ipBlock` peer with the prefix length 0 is refused by `values.schema.json`.

### Registration

`auth.registrationOpen` is `false` by default: the signup route answers 403 and creates
nothing. Open it only while somebody has to register. An account that never confirms its TOTP
secret is deleted at the next signup that comes 24 hours or more after its creation, unless it
already owns a list.

### OIDC sign in

OIDC is a second way in beside the own account. It is off by default. It turns on when
`auth.oidc.issuer`, `auth.oidc.clientId` and `auth.oidc.existingSecret.name` are all set.
One or two of them fail the render, and so does a missing `config.siteUrl`, because the
callback URL is built from it.

The client secret is read from a Secret in the release's namespace. It is mounted as a file and
passed as `OIDC_CLIENT_SECRET_FILE`, never as an environment value.

Register these two URLs at the provider, with `<siteUrl>` as set in `config.siteUrl`:

- Redirect URL: `<siteUrl>/api/v1/account/oidc/callback`
- Post logout redirect URL: `<siteUrl>/login`

A new owner is created from an unknown OIDC identity only while `auth.registrationOpen` is
`true`. An owner who signed in with the own account can link an identity through the API
(`POST oidc/link`) only, because no page starts it until the account settings page exists. A
known identity signs in as that owner afterwards.

### Replicas

`replicaCount` is at most `1`: the sessions live in the memory of the process.
`values.schema.json` (`maximum: 1`) and a guard in `templates/deployment.yaml` both refuse a
higher value.

## Values

See `values.yaml` for the full, commented list. The ones most deployments touch:

| Key | Description | Default |
| --- | --- | --- |
| `image.repository` | Container image | `ghcr.io/ostendorf-cloud/wishlist` |
| `image.tag` | Image tag | `.Chart.AppVersion` |
| `replicaCount` | Pod replicas. At most `1`: sessions live in the memory of the process, a higher value fails the render. Scaling out needs a shared session store in the service first. | `1` |
| `auth.registrationOpen` | Anybody can create an owner account. `true` opens registration (`REGISTRATION_OPEN`). Closed by default, like the binary. Only docker-compose sets it open, for local development. Accounts whose TOTP secret is not confirmed are deleted at the next signup after 24 hours | `false` |
| `auth.trustedProxies` | Addresses or CIDR ranges of the controller or gateway pods whose `X-Forwarded-For` is believed (`TRUSTED_PROXIES`). List the controller pods only, not the whole pod range. Required when `ingress.enabled` or `httpRoute.enabled` is true: the render fails with it empty. A range with the prefix length 0 is refused. Without the controller addresses no page view is counted either | `[]` |
| `networkPolicy.enabled` | Render a `NetworkPolicy` of the type `Ingress` that admits the http port from `networkPolicy.ingressController.from` and the metrics port from `networkPolicy.scraper.from`. It does not restrict egress. See "Network policy" above | `true` |
| `networkPolicy.ingressController.from` | `NetworkPolicy` peers (`podSelector`, `namespaceSelector`, `ipBlock`) of the ingress controller or Gateway pods. Required while a route and the policy are on: the render fails with it empty | `[]` |
| `networkPolicy.scraper.from` | `NetworkPolicy` peers (`podSelector`, `namespaceSelector`, `ipBlock`) of the metrics scraper. Always admitted to `service.metricsPort` while the policy is on, whether or not `metrics.serviceMonitor.enabled` is true. It must not be empty: the render fails. Replaces the default, does not merge into it. The namespace `monitoring` is an unverified default | every pod of the namespace `monitoring` |
| `metrics.serviceMonitor.enabled` | Render a `ServiceMonitor` for the port `metrics` and the path `/metrics`. Needs the CRD of the Prometheus Operator. Does not change the `NetworkPolicy`, which admits the scraper in any case. See "Health, readiness and metrics" above | `false` |
| `metrics.serviceMonitor.interval` | Scrape interval as a Prometheus duration, for example `30s`. Empty leaves the field out | `""` |
| `metrics.serviceMonitor.labels` | Extra labels on the `ServiceMonitor`, for example the label the Prometheus selects monitors by | `{}` |
| `operator.name`, `operator.street`, `operator.postalCode`, `operator.city`, `operator.email` | The operator of the site (`OPERATOR_*`), shown on the imprint and the privacy page. Required: the render fails while one is empty | `""` |
| `operator.country`, `operator.phone`, `operator.representative`, `operator.register`, `operator.vatId`, `operator.contentResponsible`, `operator.dataProtection` | Optional facts of the operator. Each is left out of the pages and of the environment when empty | `""` |
| `auth.oidc.issuer` | OIDC issuer URL (`OIDC_ISSUER`). Set together with the next two, or none. Needs `config.siteUrl` | `""` |
| `auth.oidc.clientId` | OIDC client id (`OIDC_CLIENT_ID`). Not a secret | `""` |
| `auth.oidc.existingSecret.name` | Secret holding the client secret. Mounted as a file, read through `OIDC_CLIENT_SECRET_FILE` | `""` |
| `auth.oidc.existingSecret.secretKey` | Key of the client secret in that Secret | `client-secret` |
| `service.port` | Public Service and container port, the only one the `Ingress`/`HTTPRoute` ever route to | `8080` |
| `service.metricsPort` | The metrics port: health, readiness and metrics, in-cluster only | `8081` |
| `ingress.enabled` | Create an `Ingress`. Mutually exclusive with `httpRoute.enabled`; see "External routing" above. | `false` |
| `ingress.annotations` | Annotations for the `Ingress` | `{}` |
| `ingress.tls` | TLS configuration for the `Ingress` | `[]` |
| `httpRoute.enabled` | Create a Gateway API `HTTPRoute`. Mutually exclusive with `ingress.enabled`; see "External routing" above. | `false` |
| `httpRoute.hostnames` | Hostnames the `HTTPRoute` matches | `[]` |
| `httpRoute.parentRefs.name` | Name of the `Gateway` to attach to. Required when `httpRoute.enabled` is true | `""` |
| `httpRoute.parentRefs.namespace` | Namespace the `Gateway` lives in. Required when `httpRoute.enabled` is true | `""` |
| `resources` | Pod resource requests/limits | see `values.yaml` |
| `config.umami.url` | `UMAMI_URL`: Umami base URL; counting is on only with the website id too. Not a secret | `""` |
| `config.umami.websiteId` | `UMAMI_WEBSITE_ID`: Umami website id, a UUID. Not a secret | `""` |
| `config.siteUrl` | `SITE_URL`: public origin; its host is sent to Umami and the OIDC callback URL is built from it. Empty keeps `https://my-wishes.de`, and is refused when OIDC is set | `""` |
| `objectStore.endpoint` | `OBJECT_STORE_ENDPOINT`: S3 compatible gateway (SeaweedFS) with a scheme, no bucket. Empty turns the picture upload off. When set, the region, the bucket and the Secret are required and the render fails without them | `""` |
| `objectStore.region` | `OBJECT_STORE_REGION`: part of every request signature | `""` |
| `objectStore.bucket` | `OBJECT_STORE_BUCKET`: the bucket must exist, the chart never creates it | `""` |
| `objectStore.existingSecret.name` | Secret in the release namespace with the access key and the secret key. Mounted read only as files, read through `OBJECT_STORE_ACCESS_KEY_FILE` and `OBJECT_STORE_SECRET_KEY_FILE`, never as environment values | `""` |
| `objectStore.existingSecret.accessKeyKey`, `.secretKeyKey` | Keys in that Secret. Only these two are projected | `access-key`, `secret-key` |

## Upgrading

No breaking change has shipped yet; `Chart.yaml`'s `version` tracks that going forward.

The chart depends on the library chart `ostendorf-netpol` (`oci://ghcr.io/ostendorf-cloud/charts`,
version `0.2.0`), for its `scraperRule` helper only. Run `helm dependency build charts/wishlist`
before `helm lint`, `helm template` or `helm package` from a checkout. The published chart carries
the dependency. The `ServiceMonitor` is off by default and renders nothing. The `NetworkPolicy`
changes with this version: it now also admits the metrics port from `networkPolicy.scraper.from`,
by default every pod of the namespace `monitoring`. Before, nothing reached the port, then called
the admin port, from another pod. The value `service.adminPort` is now `service.metricsPort`, and
the port name `admin` is now `metrics`. Set `networkPolicy.scraper.from` where the scraper lives
elsewhere.

## Uninstalling

```sh
helm uninstall wishlist
```

Removes the `Deployment`, `Service`, `ServiceAccount`, the `NetworkPolicy`, the `ServiceMonitor`
if it was enabled, and the `Ingress` or `HTTPRoute`, whichever was enabled, all created by this
chart.

## Verification

This chart is verified with:

- `helm lint`
- `helm template`, for the default values and for the documented ingress-enabled and
  httpRoute-enabled combinations.
- `kubeconform`, against the rendered manifests. The default schema set carries no Gateway API
  schemas, so an httpRoute-enabled render's `HTTPRoute` is validated with a second
  `-schema-location` added after the default one, pointing at the community
  [CRDs-catalog](https://github.com/datreeio/CRDs-catalog):

  ```sh
  kubeconform -strict -summary \
    -schema-location default \
    -schema-location 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'
  ```

- [`helm-unittest`](https://github.com/helm-unittest/helm-unittest), run with
  `helm unittest charts/wishlist`; see `mise.toml` for how the plugin is pinned.

`task lint:helm`, `task validate:kubeconform` and `task test:helm` run each of these, one job
per check in CI. Each of them first builds the chart dependency into `charts/wishlist/charts/`
(`task helm:deps`), which needs read access to `ghcr.io`.
