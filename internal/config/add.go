package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v4"
)

// AddBuild extends the loaded YAML, never persisting resolved paths or overrides.
func (w Workspace) AddBuild(b Build) error {
	if w.ConfigFile == "" {
		return errors.New("build add requires an existing configuration")
	}
	want, got := rawDefaults(), rawDefaults()
	if err := want.decode(w.original); err != nil {
		return err
	}
	want.Builds = append(want.Builds, b)
	data, err := insertBuild(w.original, b)
	if err != nil {
		return err
	}
	if err := got.decode(data); err != nil {
		return err
	}
	if !reflect.DeepEqual(got, want) {
		return errors.New("could not safely extend builds")
	}

	info, err := os.Lstat(w.ConfigFile)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0 {
		return errors.New("expected a writable regular configuration file")
	}
	tmp, err := os.CreateTemp(filepath.Dir(w.ConfigFile), ".myresume-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	current, err := os.ReadFile(w.ConfigFile)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, w.original) {
		return errors.New("configuration changed while adding build")
	}
	return os.Rename(tmp.Name(), w.ConfigFile)
}

func insertBuild(data []byte, b Build) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Load(data, &doc); err != nil {
		return nil, err
	}
	root := doc.Content[0].Content
	lines := strings.SplitAfter(string(data), "\n")
	for i := 0; i < len(root); i += 2 {
		if root[i].Value != "builds" {
			continue
		}
		list := root[i+1]
		if list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
			break
		}
		if list.Style&yaml.FlowStyle != 0 {
			var item yaml.Node
			if err := item.Encode(b); err != nil {
				return nil, err
			}
			item.Style = yaml.FlowStyle
			raw, err := yaml.Dump(item, yaml.WithLineWidth(-1))
			if err != nil {
				return nil, err
			}
			// YAML exposes start positions only. Match the end of the last mapping,
			// allowing a trailing comma and comments before the closing bracket.
			last := list.Content[len(list.Content)-1]
			if last.Line > len(lines) {
				break
			}
			tail := strings.Join(lines[last.Line-1:], "")
			end := regexp.MustCompile(`}(?:\s|#[^\n]*\n)*(,?)(?:\s|#[^\n]*\n)*\]`).FindStringSubmatchIndex(tail)
			if end == nil {
				break
			}
			pos := len(data) - len(tail) + end[1] - 1
			sep := ", "
			if end[2] != end[3] {
				sep = " "
			}
			return []byte(string(data[:pos]) + sep + strings.TrimSuffix(string(raw), "\n") + string(data[pos:])), nil
		}
		raw, err := yaml.Dump([]Build{b}, yaml.WithLineWidth(-1))
		if err != nil {
			return nil, err
		}
		end := len(lines)
		if i+2 < len(root) {
			end = root[i+2].Line - 1
			if end > len(lines) {
				break
			}
		}
		for end > 0 {
			s := strings.TrimSpace(lines[end-1])
			if s != "" && !strings.HasPrefix(s, "#") && !strings.HasPrefix(s, "...") {
				break
			}
			end--
		}
		newline := "\n"
		if strings.HasSuffix(lines[0], "\r\n") {
			newline = "\r\n"
		}
		if list.Line > len(lines) {
			break
		}
		start := list.Line - 1
		for start < end && !strings.HasPrefix(strings.TrimSpace(lines[start]), "-") {
			start++
		}
		if start == end {
			break
		}
		indent, _, _ := strings.Cut(lines[start], "-")
		item := indent + strings.ReplaceAll(strings.TrimSuffix(string(raw), "\n"), "\n", newline+indent)
		head := strings.Join(lines[:end], "")
		if strings.HasSuffix(head, "\n") {
			return []byte(head + item + newline + strings.Join(lines[end:], "")), nil
		}
		return []byte(head + newline + item), nil
	}
	return nil, errors.New("could not locate builds list")
}
