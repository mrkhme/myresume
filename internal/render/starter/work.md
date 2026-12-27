{{- $shown := false}}
{{- range .work}}
{{- if not (or .position .name .startDate .endDate .summary .highlights)}}{{continue}}{{end}}
{{- if not $shown}}{{$shown = true}}

## Experience{{end}}{{with .position}}

### {{literal .}}
{{- end}}{{if or .name .startDate .endDate}}

{{with .name}}{{literal .}}{{end}}
{{- if and .name (or .startDate .endDate)}} · {{end}}
{{- with .startDate}}{{literal .}}{{end}}{{if and .startDate .endDate}} – {{end}}{{with .endDate}}{{literal .}}{{end}}
{{- end}}
{{- with .summary}}

{{profile .}}{{end}}{{with .highlights}}
{{range .}}
- {{literal .}}{{end}}{{end}}
{{- end}}
