package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func WriteJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func WriteJSONFiltered(w io.Writer, value any, fields []string) error {
	if len(fields) == 0 {
		return WriteJSON(w, value)
	}

	var generic any
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return err
	}

	filtered := filterJSONValue(generic, fields)
	return WriteJSON(w, filtered)
}

func filterJSONValue(value any, fields []string) any {
	switch typed := value.(type) {
	case []any:
		items := make([]any, 0, len(typed))
		for _, item := range typed {
			items = append(items, filterJSONValue(item, fields))
		}
		return items
	case map[string]any:
		result := map[string]any{}
		for _, field := range fields {
			path := splitFieldPath(field)
			if len(path) == 0 {
				continue
			}
			selected, ok := getPathValue(typed, path)
			if !ok {
				continue
			}
			setPathValue(result, path, selected)
		}
		return result
	default:
		return value
	}
}

func splitFieldPath(field string) []string {
	parts := strings.Split(strings.TrimSpace(field), ".")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getPathValue(source map[string]any, path []string) (any, bool) {
	current := any(source)
	for _, step := range path {
		currentMap, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		next, ok := currentMap[step]
		if !ok {
			return nil, false
		}
		current = next
	}
	return current, true
}

func setPathValue(target map[string]any, path []string, value any) {
	current := target
	for i, step := range path {
		if i == len(path)-1 {
			current[step] = value
			return
		}
		next, ok := current[step]
		if !ok {
			child := map[string]any{}
			current[step] = child
			current = child
			continue
		}
		nextMap, ok := next.(map[string]any)
		if !ok {
			child := map[string]any{}
			current[step] = child
			current = child
			continue
		}
		current = nextMap
	}
}

func WriteText(w io.Writer, format string, args ...any) error {
	_, err := fmt.Fprintf(w, format, args...)
	return err
}
