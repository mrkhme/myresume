package resume

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

const SchemaVersion = "1.11.0"

//go:embed schema.json
var schemaData []byte

type offlineLoader struct{}

func (offlineLoader) Load(string) (any, error) {
	return nil, errors.New("external schema references disabled")
}

var compiled = sync.OnceValues(func() (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaData))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft7)
	c.AssertFormat()
	c.UseLoader(offlineLoader{})
	const id = "urn:myresume:schema"
	if err := c.AddResource(id, doc); err != nil {
		return nil, err
	}
	return c.Compile(id)
})

// Validate checks the full document against the embedded JSON Resume schema.
func Validate(doc map[string]any) error {
	schema, err := compiled()
	if err != nil {
		return fmt.Errorf("compile JSON Resume schema: %w", err)
	}
	err = schema.Validate(doc)
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
		var issues []string
		collectIssues(e, &issues)
		slices.Sort(issues)
		return errors.New(strings.Join(slices.Compact(issues), "\n"))
	}
	return errors.New("cannot validate CV")
}

func collectIssues(e *jsonschema.ValidationError, issues *[]string) {
	if len(e.Causes) > 0 {
		for _, child := range e.Causes {
			collectIssues(child, issues)
		}
		return
	}
	path := ""
	for _, part := range e.InstanceLocation {
		if _, err := strconv.Atoi(part); err == nil {
			path += "[" + part + "]"
		} else {
			if path != "" {
				path += "."
			}
			path += part
		}
	}
	if path == "" {
		path = "$"
	}
	// Library messages can include private field values.
	reason := "failed " + strings.Join(e.ErrorKind.KeywordPath(), "/")
	switch k := e.ErrorKind.(type) {
	case *kind.Type:
		reason = "expected " + strings.Join(k.Want, " or ") + ", got " + k.Got
	case *kind.Format:
		reason = "expected format " + k.Want
	case *kind.Pattern:
		reason = "value does not match required pattern"
	}
	*issues = append(*issues, path+": "+reason)
}
