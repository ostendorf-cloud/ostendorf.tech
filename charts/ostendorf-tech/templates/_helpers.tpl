{{/* SPDX-License-Identifier: Apache-2.0 */}}
{{/* The chart name. */}}
{{- define "ostendorf-tech.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* The base of every resource name. */}}
{{- define "ostendorf-tech.fullname" -}}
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

{{/* The name of a component resource. Argument: dict "root" . "component" "feed" */}}
{{- define "ostendorf-tech.componentName" -}}
{{- printf "%s-%s" (include "ostendorf-tech.fullname" .root) .component | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "ostendorf-tech.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* Argument: dict "root" . "component" "feed" */}}
{{- define "ostendorf-tech.selectorLabels" -}}
app.kubernetes.io/name: {{ include "ostendorf-tech.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{- define "ostendorf-tech.labels" -}}
helm.sh/chart: {{ include "ostendorf-tech.chart" .root }}
{{ include "ostendorf-tech.selectorLabels" . }}
app.kubernetes.io/version: {{ .root.Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .root.Release.Service }}
{{- end }}

{{/* The image reference. A digest wins over a tag. The tag defaults to appVersion. Argument: dict "root" . "values" <component values> */}}
{{- define "ostendorf-tech.image" -}}
{{- if .values.imageDigest -}}
{{- printf "%s@%s" .values.imageRepository .values.imageDigest -}}
{{- else -}}
{{- printf "%s:%s" .values.imageRepository (default .root.Chart.AppVersion .values.imageTag) -}}
{{- end -}}
{{- end }}

{{/*
The security context of the pod. With hardeningEnabled it is fixed and a value cannot weaken it (the
schema rejects one). Without it the chart sets none and the operator's podSecurityContext applies.
Argument: the values of the component.
*/}}
{{- define "ostendorf-tech.podSecurityContext" -}}
{{- if .hardeningEnabled -}}
runAsNonRoot: true
runAsUser: 65532
runAsGroup: 65532
fsGroup: 65532
seccompProfile:
  type: RuntimeDefault
{{- else -}}
{{- with .podSecurityContext }}{{ toYaml . }}{{ end -}}
{{- end -}}
{{- end }}

{{/* The security context of the container, by the same rule. Argument: the values of the component. */}}
{{- define "ostendorf-tech.securityContext" -}}
{{- if .hardeningEnabled -}}
privileged: false
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
runAsNonRoot: true
runAsUser: 65532
runAsGroup: 65532
capabilities:
  drop: ["ALL"]
seccompProfile:
  type: RuntimeDefault
{{- else -}}
{{- with .securityContext }}{{ toYaml . }}{{ end -}}
{{- end -}}
{{- end }}

{{/* The image of the test pod: repository, tag and digest. */}}
{{- define "ostendorf-tech.testImage" -}}
{{- if .digest -}}
{{- printf "%s:%s@%s" .repository .tag .digest -}}
{{- else -}}
{{- printf "%s:%s" .repository .tag -}}
{{- end -}}
{{- end }}

{{/* The variables the chart sets itself in the feed. extraEnv may not name one of them. */}}
{{- define "ostendorf-tech.feedOwnedEnv" -}}
LISTEN_ADDR ADMIN_ADDR LOG_LEVEL POST_COUNT POSTS_PER_REQUEST SYNC_INTERVAL TOKEN_REFRESH_AGE API_VERSION OPENBAO_ADDR OPENBAO_AUTH_METHOD OPENBAO_AUTH_PATH OPENBAO_ROLE OPENBAO_JWT_FILE OPENBAO_TOKEN OPENBAO_TOKEN_FILE OPENBAO_SECRET_PATH OPENBAO_SECRET_KEY_ACCESS_TOKEN OPENBAO_SECRET_KEY_REFRESHED_AT GOMEMLIMIT
{{- end }}

{{/* The same for the API. */}}
{{- define "ostendorf-tech.apiOwnedEnv" -}}
LISTEN_ADDR ADMIN_ADDR LOG_LEVEL SITE_URL API_URL FEED_URL TRUSTED_PROXIES CONTACT_TO CONTACT_FROM CONTACT_RATE_LIMIT_BURST CONTACT_RATE_LIMIT_PER OPERATOR_NAME OPERATOR_CITY OPERATOR_EMAIL OPERATOR_PHONE SMTP_HOST SMTP_PORT SMTP_PLAIN SMTP_USERNAME SMTP_USERNAME_FILE SMTP_PASSWORD SMTP_PASSWORD_FILE
{{- end }}

{{/* The same for the frontend. */}}
{{- define "ostendorf-tech.frontendOwnedEnv" -}}
STATIC_SERVER_VAR_API_URL STATIC_SERVER_VAR_IMPRINT_URL STATIC_SERVER_VAR_PRIVACY_URL STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING STATIC_SERVER_VAR_PRIVACY_HETZNER_HOSTING STATIC_SERVER_VAR_PRIVACY_CLOUDFLARE STATIC_SERVER_VAR_PRIVACY_HETZNER_MAIL STATIC_SERVER_VAR_OPERATOR_NAME STATIC_SERVER_VAR_OPERATOR_STREET STATIC_SERVER_VAR_OPERATOR_POSTAL_CODE STATIC_SERVER_VAR_OPERATOR_CITY STATIC_SERVER_VAR_OPERATOR_EMAIL STATIC_SERVER_VAR_OPERATOR_COUNTRY STATIC_SERVER_VAR_OPERATOR_PHONE STATIC_SERVER_VAR_OPERATOR_REPRESENTATIVE STATIC_SERVER_VAR_OPERATOR_REGISTER STATIC_SERVER_VAR_OPERATOR_VAT_ID STATIC_SERVER_VAR_OPERATOR_CONTENT_RESPONSIBLE STATIC_SERVER_VAR_OPERATOR_DATA_PROTECTION
{{- end }}

{{/* Fails when extraEnv names a variable that the chart owns. Argument: dict "env" <the map> "owned" <the names, space separated>. */}}
{{- define "ostendorf-tech.checkExtraEnv" -}}
{{- $owned := splitList " " .owned }}
{{- range $name, $_ := .env }}
{{- if has $name $owned }}
{{- fail (printf "extraEnv: %s is set by the chart. Use the values of the chart instead" $name) }}
{{- end }}
{{- end }}
{{- end }}

{{/* The extraEnv items, sorted by name. Argument: dict "env" <the map> "owned" <the names>. */}}
{{- define "ostendorf-tech.extraEnv" -}}
{{- with .env }}
{{- include "ostendorf-tech.checkExtraEnv" $ }}
{{- range $name := keys . | sortAlpha }}
- name: {{ $name }}
  value: {{ get $.env $name | quote }}
{{- end }}
{{- end }}
{{- end }}

{{/* The path of a route rule: a leading slash and no trailing one. Empty and "/" mean the root. Argument: the path. */}}
{{- define "ostendorf-tech.rulePath" -}}
{{- $path := trimSuffix "/" (trimPrefix "/" (default "" .)) -}}
{{- printf "/%s" $path -}}
{{- end }}

{{/*
The public origin of the API on its own host, or nothing when it shares the host of the site. On the
host of the site its route at "/" would take the pages, so that fails. Argument: the root context.
*/}}
{{- define "ostendorf-tech.apiUrl" -}}
{{- with .Values.api.publicHost -}}
{{- $site := (urlParse $.Values.api.siteUrl).host | splitList ":" | first | lower -}}
{{- if or (eq . $site) (eq . (lower $.Values.frontend.ingressHost)) -}}
{{- fail "api.publicHost must differ from the host of the site. Leave it empty to serve the API below the site" -}}
{{- end -}}
{{- printf "https://%s" . -}}
{{- end -}}
{{- end }}

{{/* The host of the routes of a component. Argument: dict "root" . "component" "api" */}}
{{- define "ostendorf-tech.routeHost" -}}
{{- $values := index .root.Values .component -}}
{{- if and (eq .component "api") (include "ostendorf-tech.apiUrl" .root) -}}
{{- $values.publicHost -}}
{{- else -}}
{{- $values.ingressHost -}}
{{- end -}}
{{- end }}

{{/* The path of the routes of a component. Argument: dict "root" . "component" "api" */}}
{{- define "ostendorf-tech.routePath" -}}
{{- $values := index .root.Values .component -}}
{{- if and (eq .component "api") $values.publicHost -}}
/
{{- else -}}
{{- include "ostendorf-tech.rulePath" $values.ingressPath -}}
{{- end -}}
{{- end }}

{{/* The environment of the feed container, as the items of an env list. Argument: the root context. */}}
{{- define "ostendorf-tech.feedEnv" -}}
{{- $feed := .Values.feed -}}
- name: LOG_LEVEL
  value: {{ $feed.logLevel | quote }}
- name: POST_COUNT
  value: {{ $feed.postCount | quote }}
- name: POSTS_PER_REQUEST
  value: {{ $feed.postsPerRequest | quote }}
- name: SYNC_INTERVAL
  value: {{ $feed.syncInterval | quote }}
- name: TOKEN_REFRESH_AGE
  value: {{ $feed.tokenRefreshAge | quote }}
- name: API_VERSION
  value: {{ $feed.apiVersion | quote }}
- name: OPENBAO_ADDR
  value: {{ required "feed.openBaoAddr is required" $feed.openBaoAddr | quote }}
{{- /* The feed always logs in with the token of its service account. */}}
- name: OPENBAO_AUTH_METHOD
  value: kubernetes
- name: OPENBAO_AUTH_PATH
  value: {{ $feed.openBaoAuthPath | quote }}
- name: OPENBAO_ROLE
  value: {{ required "feed.openBaoRole is required" $feed.openBaoRole | quote }}
- name: OPENBAO_JWT_FILE
  value: /var/run/secrets/kubernetes.io/serviceaccount/token
- name: OPENBAO_SECRET_PATH
  value: {{ $feed.openBaoSecretPath | quote }}
- name: OPENBAO_SECRET_KEY_ACCESS_TOKEN
  value: {{ $feed.openBaoSecretKeyAccessToken | quote }}
- name: OPENBAO_SECRET_KEY_REFRESHED_AT
  value: {{ $feed.openBaoSecretKeyRefreshedAt | quote }}
{{- with $feed.goMemLimit }}
- name: GOMEMLIMIT
  value: {{ . | quote }}
{{- end }}
{{- include "ostendorf-tech.extraEnv" (dict "env" $feed.extraEnv "owned" (include "ostendorf-tech.feedOwnedEnv" .)) }}
{{- end }}

{{/* The environment of the API container. Argument: the root context. The SMTP password never appears here: it is read from a file. */}}
{{- define "ostendorf-tech.apiEnv" -}}
{{- $api := .Values.api -}}
- name: LOG_LEVEL
  value: {{ $api.logLevel | quote }}
- name: SITE_URL
  value: {{ $api.siteUrl | quote }}
{{- with include "ostendorf-tech.apiUrl" . }}
- name: API_URL
  value: {{ . | quote }}
{{- end }}
- name: FEED_URL
  value: {{ default (printf "http://%s:8080" (include "ostendorf-tech.componentName" (dict "root" . "component" "feed"))) $api.feedUrl | quote }}
{{- with $api.trustedProxies }}
- name: TRUSTED_PROXIES
  value: {{ join "," . | quote }}
{{- end }}
- name: CONTACT_TO
  value: {{ required "api.contactTo is required" $api.contactTo | quote }}
{{- with $api.contactFrom }}
- name: CONTACT_FROM
  value: {{ . | quote }}
{{- end }}
- name: CONTACT_RATE_LIMIT_BURST
  value: {{ $api.contactRateLimitBurst | quote }}
- name: CONTACT_RATE_LIMIT_PER
  value: {{ $api.contactRateLimitPer | quote }}
- name: OPERATOR_NAME
  value: {{ required "operator.name is required" .Values.operator.name | quote }}
- name: OPERATOR_CITY
  value: {{ required "operator.city is required" .Values.operator.city | quote }}
- name: OPERATOR_EMAIL
  value: {{ required "operator.email is required" .Values.operator.email | quote }}
{{- with .Values.operator.phone }}
- name: OPERATOR_PHONE
  value: {{ . | quote }}
{{- end }}
{{- with $api.smtpHost }}
- name: SMTP_HOST
  value: {{ . | quote }}
- name: SMTP_PORT
  value: {{ $api.smtpPort | quote }}
{{- if $api.smtpPlain }}
- name: SMTP_PLAIN
  value: "true"
{{- end }}
{{- end }}
{{- with $api.smtpExistingSecret }}
- name: SMTP_USERNAME_FILE
  value: /var/run/ostendorf-tech/smtp/username
- name: SMTP_PASSWORD_FILE
  value: /var/run/ostendorf-tech/smtp/password
{{- end }}
{{- include "ostendorf-tech.extraEnv" (dict "env" $api.extraEnv "owned" (include "ostendorf-tech.apiOwnedEnv" .)) }}
{{- end }}

{{/*
The environment of the frontend container. Argument: the root context. Every value is optional, and a
switch that is off writes no variable: static-server treats any text, also "false", as set.
*/}}
{{- define "ostendorf-tech.frontendEnv" -}}
{{- $frontend := .Values.frontend -}}
{{- with include "ostendorf-tech.apiUrl" . }}
- name: STATIC_SERVER_VAR_API_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.imprintUrl }}
- name: STATIC_SERVER_VAR_IMPRINT_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.privacyUrl }}
- name: STATIC_SERVER_VAR_PRIVACY_URL
  value: {{ . | quote }}
{{- end }}
{{- range $switch := list "privacySelfHosting" "privacyHetznerHosting" "privacyCloudflare" "privacyHetznerMail" }}
{{- if index $.Values $switch }}
- name: STATIC_SERVER_VAR_{{ $switch | snakecase | upper }}
  value: "true"
{{- end }}
{{- end }}
{{- range $field := list "name" "street" "postalCode" "city" "email" "country" "phone" "representative" "register" "vatId" "contentResponsible" "dataProtection" }}
{{- with index $.Values.operator $field }}
- name: STATIC_SERVER_VAR_OPERATOR_{{ $field | snakecase | upper }}
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- include "ostendorf-tech.extraEnv" (dict "env" $frontend.extraEnv "owned" (include "ostendorf-tech.frontendOwnedEnv" .)) }}
{{- end }}
