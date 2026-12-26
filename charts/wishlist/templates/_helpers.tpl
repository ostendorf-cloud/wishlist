{{/* SPDX-License-Identifier: Apache-2.0 */}}

{{- define "wishlist.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "wishlist.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "wishlist.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* The name of a component resource, at most 63 characters whatever the component. Argument: dict "root" . "component" "api" */}}
{{- define "wishlist.componentName" -}}
{{- $room := sub 62 (len .component) | int }}
{{- printf "%s-%s" (include "wishlist.fullname" .root | trunc $room | trimSuffix "-") .component }}
{{- end }}

{{/* Selector labels. Argument: dict "root" . "component" "api" */}}
{{- define "wishlist.selectorLabels" -}}
app.kubernetes.io/name: {{ include "wishlist.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{/* All labels. Argument: dict "root" . "component" "api" */}}
{{- define "wishlist.labels" -}}
helm.sh/chart: {{ include "wishlist.chart" .root }}
{{ include "wishlist.selectorLabels" . }}
app.kubernetes.io/version: {{ .root.Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .root.Release.Service }}
app.kubernetes.io/part-of: wishlist
{{- end }}

{{/* The image reference. Argument: dict "root" . "image" the block `image` of a component */}}
{{- define "wishlist.image" -}}
{{- if .image.digest -}}
{{ .image.repository }}@{{ .image.digest }}
{{- else -}}
{{ .image.repository }}:{{ default .root.Chart.AppVersion .image.tag }}
{{- end -}}
{{- end }}

{{/* The image of the test pod: repository, tag and digest. Argument: the value `testImage`. */}}
{{- define "wishlist.testImage" -}}
{{- if .digest -}}
{{- printf "%s:%s@%s" .repository .tag .digest -}}
{{- else -}}
{{- printf "%s:%s" .repository .tag -}}
{{- end -}}
{{- end }}

{{/*
The one host of the application. The API refuses to start without an allowed host and an allowed origin,
and both follow the host, so the chart needs it always.
*/}}
{{- define "wishlist.host" -}}
{{- required "set host: the one host name of the app and the API" .Values.host -}}
{{- end }}

{{/*
The own host of the landing page. The landing page is never served on the host of the app and the API: the `__Host-`
cookies of the app belong to that host. Used only when `landing.enabled` is true.
*/}}
{{- define "wishlist.landingHost" -}}
{{- $host := required "set landing.host: the own host name of the landing page, for example my-wishes.de" .Values.landing.host -}}
{{- if eq $host .Values.host -}}
{{- fail "landing.host must differ from host: the landing page is never served on the host of the app and the API" -}}
{{- end -}}
{{- $host -}}
{{- end }}

{{/*
The addresses of the landing page for static-server. The link to the app is `landing.appUrl`, else `https://` plus
`host`, else the default of the image. The link to the repository is set only when `landing.repositoryUrl` is set.
*/}}
{{- define "wishlist.landingEnv" -}}
{{- $app := .Values.landing.appUrl -}}
{{- if and (not $app) .Values.host -}}
{{- $app = printf "https://%s" .Values.host -}}
{{- end -}}
{{- with $app }}
- name: STATIC_SERVER_VAR_APP_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.landing.repositoryUrl }}
- name: STATIC_SERVER_VAR_REPOSITORY_URL
  value: {{ . | quote }}
{{- end }}
{{- end }}

{{/* The path of the API on the host, without a trailing slash. */}}
{{- define "wishlist.apiPath" -}}
{{- trimSuffix "/" (default "/api" .Values.apiPath) -}}
{{- end }}

{{/* The path of the docs on their host, without a trailing slash. Empty means the root. */}}
{{- define "wishlist.docsPath" -}}
{{- trimSuffix "/" (default "" .Values.docs.path) -}}
{{- end }}

{{/* The path of the routing rules of the docs: the path of the docs, or `/` at the root. */}}
{{- define "wishlist.docsRulePath" -}}
{{- default "/" (include "wishlist.docsPath" .) -}}
{{- end }}

{{/* The public address of the docs for static-server, with the path. Empty without a host. */}}
{{- define "wishlist.docsUrl" -}}
{{- with .Values.docs.host -}}
{{- printf "https://%s%s" . (include "wishlist.docsPath" $) -}}
{{- end -}}
{{- end }}

{{/* The name of the ServiceAccount. Argument: dict "root" . "component" "api" "values" .Values.api */}}
{{- define "wishlist.serviceAccountName" -}}
{{- if .values.serviceAccount.create -}}
{{- default (include "wishlist.componentName" (dict "root" .root "component" .component)) .values.serviceAccount.name }}
{{- else -}}
{{- default "default" .values.serviceAccount.name }}
{{- end -}}
{{- end }}

{{/* The database environment variable, shared by the server and the migration. */}}
{{- define "wishlist.databaseEnv" -}}
- name: WISHLIST_DATABASE_URL
  valueFrom:
    secretKeyRef:
      name: {{ required "set database.existingSecret" .Values.database.existingSecret }}
      key: {{ .Values.database.secretKey }}
{{- end }}

{{/* The key of the second factor secrets. Only the server needs it. */}}
{{- define "wishlist.totpEnv" -}}
- name: WISHLIST_TOTP_KEY
  valueFrom:
    secretKeyRef:
      name: {{ required "set totp.existingSecret" .Values.totp.existingSecret }}
      key: {{ .Values.totp.secretKey }}
{{- end }}

{{/*
The object store of the wish pictures. Without an endpoint there is no variable and the pictures are off. The keys
come from the Secret by name.
*/}}
{{- define "wishlist.objectStoreEnv" -}}
{{- with .Values.objectStore.endpoint }}
- name: WISHLIST_OBJECT_STORE_ENDPOINT
  value: {{ . | quote }}
{{- with $.Values.objectStore.region }}
- name: WISHLIST_OBJECT_STORE_REGION
  value: {{ . | quote }}
{{- end }}
- name: WISHLIST_OBJECT_STORE_BUCKET
  value: {{ required "set objectStore.bucket when objectStore.endpoint is set" $.Values.objectStore.bucket | quote }}
- name: WISHLIST_OBJECT_STORE_ACCESS_KEY
  valueFrom:
    secretKeyRef:
      name: {{ required "set objectStore.existingSecret when objectStore.endpoint is set" $.Values.objectStore.existingSecret }}
      key: {{ $.Values.objectStore.accessKeyKey }}
- name: WISHLIST_OBJECT_STORE_SECRET_KEY
  valueFrom:
    secretKeyRef:
      name: {{ required "set objectStore.existingSecret when objectStore.endpoint is set" $.Values.objectStore.existingSecret }}
      key: {{ $.Values.objectStore.secretKeyKey }}
{{- end }}
{{- end }}

{{/*
The port of objectStore.endpoint: the explicit port, otherwise 443 for https and 80 for http.
*/}}
{{- define "wishlist.objectStorePort" -}}
{{- $url := urlParse .Values.objectStore.endpoint -}}
{{- $port := regexFind ":[0-9]+$" $url.host | trimPrefix ":" -}}
{{- if $port }}{{ $port }}{{ else if eq $url.scheme "https" }}443{{ else }}80{{ end }}
{{- end }}

{{/*
Says whether sign-in through OpenID Connect is on: "true" when the issuer, the client ID and the Secret are set, else
empty. A partial setting fails the render, so nobody installs a half-set provider.
*/}}
{{- define "wishlist.oidcEnabled" -}}
{{- $o := .Values.oidc -}}
{{- if and $o.requiredClaim (not $o.requiredValue) -}}
{{- fail "set oidc.requiredValue together with oidc.requiredClaim: a claim alone limits nothing" -}}
{{- end -}}
{{- if and $o.issuer $o.clientId $o.existingSecret -}}
true
{{- else if or $o.issuer $o.clientId $o.existingSecret $o.name $o.requiredValue $o.requiredClaim -}}
{{- fail "set oidc.issuer, oidc.clientId and oidc.existingSecret together, or none of the oidc values" -}}
{{- end -}}
{{- end }}

{{/* The environment variables of the provider. Argument: the root context. Empty when OpenID Connect is off. */}}
{{- define "wishlist.oidcEnv" -}}
{{- if include "wishlist.oidcEnabled" . }}
- name: WISHLIST_OIDC_ISSUER
  value: {{ .Values.oidc.issuer | quote }}
- name: WISHLIST_OIDC_CLIENT_ID
  value: {{ .Values.oidc.clientId | quote }}
- name: WISHLIST_OIDC_CLIENT_SECRET
  valueFrom:
    secretKeyRef:
      name: {{ .Values.oidc.existingSecret }}
      key: {{ .Values.oidc.secretKey }}
{{- with .Values.oidc.name }}
- name: WISHLIST_OIDC_NAME
  value: {{ . | quote }}
{{- end }}
- name: WISHLIST_OIDC_REDIRECT_URL
  value: {{ include "wishlist.oidcRedirectUrl" . | quote }}
{{- with .Values.oidc.requiredValue }}
- name: WISHLIST_OIDC_REQUIRED_VALUE
  value: {{ . | quote }}
{{- end }}
{{- with .Values.oidc.requiredClaim }}
- name: WISHLIST_OIDC_REQUIRED_CLAIM
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- end }}

{{/* The address the provider returns the browser to. The operator registers it at the provider. */}}
{{- define "wishlist.oidcRedirectUrl" -}}
{{ printf "https://%s%s/auth/oidc/callback" (include "wishlist.host" .) (include "wishlist.apiPath" .) }}
{{- end }}

{{/*
The listen addresses of static-server. The metrics endpoint binds all addresses of the pod, because its Service
reaches it through the pod address. It has its own Service and the chart never puts it on the HTTP Service.
*/}}
{{- define "wishlist.staticListenEnv" -}}
- name: STATIC_SERVER_LISTEN_ADDR
  value: ":3000"
- name: STATIC_SERVER_METRICS_LISTEN_ADDR
  value: "0.0.0.0:9091"
{{- end }}

{{/*
The links to the imprint and the privacy policy for static-server of the app, the documentation and the landing page. A value that is
empty gives no variable, and every site then shows no link.
*/}}
{{- define "wishlist.legalEnv" -}}
{{- with .Values.legal.imprintUrl }}
- name: STATIC_SERVER_VAR_IMPRINT_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.legal.privacyUrl }}
- name: STATIC_SERVER_VAR_PRIVACY_URL
  value: {{ . | quote }}
{{- end }}
{{- end }}

{{/*
The switches of the privacy page and the operator of the legal pages, for static-server of the landing page only. A switch gives a
variable only when it is on, because the image takes every text as on, also "false". An empty operator value gives no variable.
*/}}
{{- define "wishlist.landingLegalEnv" -}}
{{- range $key := list "privacySelfHosting" "privacyHetznerHosting" "privacyCloudflare" "privacyHetznerMail" }}
{{- if index $.Values.legal $key }}
- name: STATIC_SERVER_VAR_{{ $key | snakecase | upper }}
  value: "true"
{{- end }}
{{- end }}
{{- range $key, $value := .Values.legal.operator }}
{{- if $value }}
- name: STATIC_SERVER_VAR_OPERATOR_{{ $key | snakecase | upper }}
  value: {{ $value | quote }}
{{- end }}
{{- end }}
{{- end }}

{{/*
The security context of a pod. With `hardeningEnabled` the fixed hardened context, else the value `podSecurityContext`.
The result is empty when that value is empty. Argument: the block of values of the component.
*/}}
{{- define "wishlist.podSecurityContext" -}}
{{- if .hardeningEnabled -}}
fsGroup: 65532
runAsGroup: 65532
runAsNonRoot: true
runAsUser: 65532
seccompProfile:
  type: RuntimeDefault
{{- else if .podSecurityContext -}}
{{ toYaml .podSecurityContext }}
{{- end -}}
{{- end }}

{{/*
The security context of a container. With `hardeningEnabled` the fixed hardened context, else the value `securityContext`.
The result is empty when that value is empty. Argument: the block of values of the component.
*/}}
{{- define "wishlist.securityContext" -}}
{{- if .hardeningEnabled -}}
allowPrivilegeEscalation: false
capabilities:
  drop:
  - ALL
readOnlyRootFilesystem: true
{{- else if .securityContext -}}
{{ toYaml .securityContext }}
{{- end -}}
{{- end }}
