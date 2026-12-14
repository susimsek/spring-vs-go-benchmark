{{- define "benchmark.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- define "benchmark.livenessPath" -}}
{{- default (ternary "/livez" "/actuator/health/liveness" (eq .Values.candidate "go")) .Values.probes.livenessPath -}}
{{- end -}}
{{- define "benchmark.readinessPath" -}}
{{- default (ternary "/readyz" "/actuator/health/readiness" (eq .Values.candidate "go")) .Values.probes.readinessPath -}}
{{- end -}}
{{- define "benchmark.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name (include "benchmark.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- define "benchmark.selectorLabels" -}}
app.kubernetes.io/name: {{ include "benchmark.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}
{{- define "benchmark.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{ include "benchmark.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}
{{- define "benchmark.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default (include "benchmark.fullname" .) .Values.serviceAccount.name -}}
{{- else -}}
{{- default "default" .Values.serviceAccount.name -}}
{{- end -}}
{{- end -}}
