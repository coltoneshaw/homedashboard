{{/* The app's name, from the one value. */}}
{{- define "hd.name" -}}
{{- .Values.name -}}
{{- end -}}

{{/* The database cluster's name. */}}
{{- define "hd.db" -}}
{{- printf "%s-db" .Values.name -}}
{{- end -}}

{{/* Labels every object carries. */}}
{{- define "hd.labels" -}}
app.kubernetes.io/name: homedashboard
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{/* The app image: a release tag and its digest, both required. */}}
{{- define "hd.image" -}}
{{- $tag := required "image.tag is required: the release's tag, as vX.Y.Z (the release notes give it)" .Values.image.tag -}}
{{- $digest := required "image.digest is required: the release's digest, as sha256:... (the release notes give it)" .Values.image.digest -}}
{{- printf "%s:%s@%s" .Values.image.repository $tag $digest -}}
{{- end -}}

{{/* The host people type, from publicUrl. */}}
{{- define "hd.host" -}}
{{- $url := required "publicUrl is required: the https address people type, as https://dashboard.example.com" .Values.publicUrl -}}
{{- (urlParse $url).host -}}
{{- end -}}

{{/* The integrations Secret's name, required: the chart never makes it. */}}
{{- define "hd.integrationsSecret" -}}
{{- required "secrets.integrations is required: create a Secret with INTEGRATIONS_SEAL_KEY and name it here (the chart never makes one)" .Values.secrets.integrations -}}
{{- end -}}

{{/* The database's read-write address, from the Secret CloudNativePG makes. */}}
{{- define "hd.databaseUrl" -}}
- name: DATABASE_URL
  valueFrom:
    secretKeyRef:
      name: {{ include "hd.db" . }}-app
      key: uri
{{- end -}}

{{/* Each container's security settings. */}}
{{- define "hd.containerSecurity" -}}
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities:
  drop: [ALL]
{{- end -}}
