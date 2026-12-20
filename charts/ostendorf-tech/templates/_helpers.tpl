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

{{/* The variables the chart sets itself. extraEnv may not name one of them. */}}
{{- define "ostendorf-tech.ownedEnv" -}}
LISTEN_ADDR ADMIN_ADDR LOG_LEVEL POST_COUNT POSTS_PER_REQUEST SYNC_INTERVAL TOKEN_REFRESH_AGE API_VERSION OPENBAO_ADDR OPENBAO_AUTH_METHOD OPENBAO_AUTH_PATH OPENBAO_ROLE OPENBAO_JWT_FILE OPENBAO_TOKEN OPENBAO_TOKEN_FILE OPENBAO_SECRET_PATH OPENBAO_SECRET_KEY_ACCESS_TOKEN OPENBAO_SECRET_KEY_REFRESHED_AT GOMEMLIMIT
{{- end }}

{{/* Fails when extraEnv names a variable that the chart owns. Argument: the map. */}}
{{- define "ostendorf-tech.checkExtraEnv" -}}
{{- $owned := splitList " " (include "ostendorf-tech.ownedEnv" .) }}
{{- range $name, $_ := . }}
{{- if has $name $owned }}
{{- fail (printf "extraEnv: %s is set by the chart. Use the values of the chart instead" $name) }}
{{- end }}
{{- end }}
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
{{- with $feed.extraEnv }}
{{- include "ostendorf-tech.checkExtraEnv" . }}
{{- range $name := keys . | sortAlpha }}
- name: {{ $name }}
  value: {{ get $feed.extraEnv $name | quote }}
{{- end }}
{{- end }}
{{- end }}
