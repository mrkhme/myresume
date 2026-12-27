{{- $shown := false}}
{{- range .education}}
{{- if not (or .institution .studyType .area)}}{{continue}}{{end}}
{{- if not $shown}}{{$shown = true}}

## Education{{end}}{{with .institution}}

### {{literal .}}
{{- end}}{{if or .studyType .area}}

{{with .studyType}}{{literal .}}{{end}}{{if and .studyType .area}} {{end}}{{with .area}}{{literal .}}{{end}}
{{- end}}
{{- end}}
