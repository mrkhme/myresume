{{- $shown := false}}
{{- range .skills}}
{{- if not (or .name .level)}}{{continue}}{{end}}
{{- if not $shown}}{{$shown = true}}

## Skills
{{end}}
- {{with .name}}{{literal .}}{{end}}{{if and .name .level}} · {{end}}{{with .level}}{{literal .}}{{end}}
{{- end}}
