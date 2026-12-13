{{- define "kubepqc.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- define "kubepqc.fullname" -}}
{{- $name := "kubepqc-dashboard" -}}
{{- if .Values.nameOverride -}}
{{- $name = printf "%s-%s" .Release.Name .Values.nameOverride -}}
{{- end -}}
{{- default $name .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- end }}
{{- define "kubepqc.labels" -}}
app.kubernetes.io/name: {{ include "kubepqc.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end }}
{{- define "kubepqc.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}{{ default (include "kubepqc.fullname" .) .Values.serviceAccount.name }}{{ else }}{{ required "serviceAccount.name is required when serviceAccount.create=false" .Values.serviceAccount.name }}{{ end }}
{{- end }}
{{- define "kubepqc.namespace" -}}
{{- if .Values.scanner.namespace -}}
{{- .Values.scanner.namespace -}}
{{- else if not .Values.rbac.clusterWide -}}
{{- .Release.Namespace -}}
{{- end -}}
{{- end }}
{{- define "kubepqc.postgresName" -}}
{{- $base := .Release.Name -}}
{{- /* Preserve the StatefulSet and PVC names for explicit naming overrides. */ -}}
{{- if or .Values.fullnameOverride .Values.nameOverride -}}
{{- $base = include "kubepqc.fullname" . -}}
{{- end -}}
{{- printf "%s-postgres" ($base | trunc 54 | trimSuffix "-") -}}
{{- end }}
{{- define "kubepqc.postgresSelector" -}}
app.kubernetes.io/name: postgresql
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: history
{{- end }}
{{- define "kubepqc.scannerSelector" -}}
app.kubernetes.io/name: {{ include "kubepqc.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: scanner
{{- end }}
