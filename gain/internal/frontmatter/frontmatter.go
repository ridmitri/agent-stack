// Package frontmatter extracts generic YAML frontmatter from Markdown files.
package frontmatter

import (
	"bytes"
	"errors"
	"fmt"
	"math"

	"gopkg.in/yaml.v3"
)

// Parse returns the top-level mapping in a Markdown file's YAML frontmatter.
// Files without frontmatter and empty frontmatter are represented as an empty
// mapping. The Markdown body is not parsed.
func Parse(markdown []byte) (map[string]any, error) {
	firstLineEnd := bytes.IndexByte(markdown, '\n')
	firstLine := markdown
	if firstLineEnd >= 0 {
		firstLine = markdown[:firstLineEnd]
		if len(firstLine) > 0 && firstLine[len(firstLine)-1] == '\r' {
			firstLine = firstLine[:len(firstLine)-1]
		}
	}
	firstLine = bytes.TrimPrefix(firstLine, []byte{0xef, 0xbb, 0xbf})
	if !bytes.Equal(firstLine, []byte("---")) {
		return map[string]any{}, nil
	}
	if firstLineEnd < 0 {
		return nil, errors.New("frontmatter opening delimiter is not closed")
	}

	blockStart := firstLineEnd + 1
	for lineStart := blockStart; lineStart <= len(markdown); {
		lineEnd := bytes.IndexByte(markdown[lineStart:], '\n')
		line := markdown[lineStart:]
		nextLine := len(markdown) + 1
		if lineEnd >= 0 {
			line = markdown[lineStart : lineStart+lineEnd]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			nextLine = lineStart + lineEnd + 1
		}
		if bytes.Equal(line, []byte("---")) {
			return parseMapping(markdown[blockStart:lineStart])
		}
		if lineEnd < 0 {
			break
		}
		lineStart = nextLine
	}
	return nil, errors.New("frontmatter opening delimiter is not closed")
}

func parseMapping(block []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(block)) == 0 {
		return map[string]any{}, nil
	}

	var document yaml.Node
	if err := yaml.Unmarshal(block, &document); err != nil {
		// Keep the YAML decoder error available to callers when adding context.
		return nil, fmt.Errorf("decode YAML frontmatter: %w", err)
	}
	if len(document.Content) == 0 || document.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("YAML frontmatter must be a top-level mapping")
	}
	converted, err := convertNode(document.Content[0], "$", make(map[*yaml.Node]bool))
	if err != nil {
		return nil, err
	}
	mapping, ok := converted.(map[string]any)
	if !ok {
		return nil, errors.New("YAML frontmatter must be a top-level mapping")
	}
	return mapping, nil
}

func convertNode(node *yaml.Node, path string, active map[*yaml.Node]bool) (any, error) {
	if node.Kind == yaml.AliasNode {
		if node.Alias == nil {
			return nil, fmt.Errorf("invalid YAML alias at %s", path)
		}
		return convertNode(node.Alias, path, active)
	}
	if active[node] {
		return nil, fmt.Errorf("recursive YAML alias at %s is not JSON-compatible", path)
	}
	active[node] = true
	defer delete(active, node)

	switch node.Kind {
	case yaml.MappingNode:
		if node.Tag != "!!map" {
			return nil, fmt.Errorf("unsupported YAML tag %s at %s", node.Tag, path)
		}
		if len(node.Content)%2 != 0 {
			return nil, fmt.Errorf("invalid YAML mapping at %s: key has no value", path)
		}
		converted := make(map[string]any, len(node.Content)/2)
		for index := 0; index < len(node.Content); index += 2 {
			keyValue, err := convertNode(node.Content[index], path, active)
			if err != nil {
				return nil, err
			}
			key, ok := keyValue.(string)
			if !ok {
				return nil, fmt.Errorf("YAML mapping key at %s must be a string, got %T (%v)", path, keyValue, keyValue)
			}
			if _, exists := converted[key]; exists {
				return nil, fmt.Errorf("duplicate YAML mapping key %q at %s", key, path)
			}
			value, err := convertNode(node.Content[index+1], path+fmt.Sprintf("[%q]", key), active)
			if err != nil {
				return nil, err
			}
			converted[key] = value
		}
		return converted, nil
	case yaml.SequenceNode:
		if node.Tag != "!!seq" {
			return nil, fmt.Errorf("unsupported YAML tag %s at %s", node.Tag, path)
		}
		converted := make([]any, len(node.Content))
		for index, item := range node.Content {
			value, err := convertNode(item, fmt.Sprintf("%s[%d]", path, index), active)
			if err != nil {
				return nil, err
			}
			converted[index] = value
		}
		return converted, nil
	case yaml.ScalarNode:
		if node.Tag == "!!timestamp" {
			return node.Value, nil
		}
		switch node.Tag {
		case "!!null", "!!str", "!!bool", "!!int", "!!float":
		default:
			return nil, fmt.Errorf("unsupported YAML tag %s at %s", node.Tag, path)
		}
		var value any
		if err := node.Decode(&value); err != nil {
			return nil, fmt.Errorf("decode YAML value at %s: %w", path, err)
		}
		switch value := value.(type) {
		case nil, string, bool, int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64:
			return value, nil
		case float32:
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return nil, fmt.Errorf("non-finite number at %s is not JSON-compatible", path)
			}
			return value, nil
		case float64:
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, fmt.Errorf("non-finite number at %s is not JSON-compatible", path)
			}
			return value, nil
		default:
			return nil, fmt.Errorf("unsupported YAML value at %s: %T is not JSON-compatible", path, value)
		}
	default:
		return nil, fmt.Errorf("unsupported YAML node kind %d at %s", node.Kind, path)
	}
}
