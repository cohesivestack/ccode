package ccode

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/dop251/goja"
	"go.yaml.in/yaml/v4"
)

func (ctx *RunnerContext) ParseYAMLFromBytes(yamlBytes []byte) (goja.Value, error) {
	if ctx == nil || ctx.ccodeContext == nil || ctx.runtime == nil {
		return nil, fmt.Errorf("runner context is not initialized")
	}
	return ctx.parseYAML(yamlBytes)
}

func (ctx *RunnerContext) ParseYAMLFromString(yamlString string) (goja.Value, error) {
	return ctx.ParseYAMLFromBytes([]byte(yamlString))
}

func (ctx *RunnerContext) ParseYAMLFromFile(filePath string) (goja.Value, error) {
	if ctx == nil || ctx.ccodeContext == nil || ctx.runtime == nil {
		return nil, fmt.Errorf("runner context is not initialized")
	}

	fullPath := filepath.Join(ctx.ccodeContext.config.CCodePath, filePath)
	if !fileExists(fullPath) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", filePath, err)
	}
	return ctx.parseYAML(data)
}

func (ctx *RunnerContext) parseYAML(input []byte) (goja.Value, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(input, &document); err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	if len(document.Content) == 0 || document.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("YAML root must be an object")
	}

	// Decode once before walking the nodes so the YAML library validates
	// duplicate keys, merge sources, recursive aliases, and alias expansion limits.
	var decoded any
	if err := document.Decode(&decoded); err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	value, err := ctx.yamlNodeToValue(document.Content[0], make(map[*yaml.Node]bool))
	if err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	return value, nil
}

func (ctx *RunnerContext) yamlNodeToValue(node *yaml.Node, active map[*yaml.Node]bool) (goja.Value, error) {
	if active[node] {
		return nil, fmt.Errorf("recursive YAML alias at line %d", node.Line)
	}
	active[node] = true
	defer delete(active, node)

	if node.Kind == yaml.AliasNode {
		return ctx.yamlNodeToValue(node.Alias, active)
	}
	switch node.Kind {
	case yaml.MappingNode:
		object := ctx.runtime.NewObject()
		var merges []*yaml.Node
		for i := 0; i < len(node.Content); i += 2 {
			key, child := node.Content[i], node.Content[i+1]
			if key.ShortTag() == "!!merge" {
				merges = append(merges, child)
				continue
			}
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				return nil, fmt.Errorf("object key at line %d must be a string", key.Line)
			}
			value, err := ctx.yamlNodeToValue(child, active)
			if err != nil {
				return nil, err
			}
			// Define an own property so keys such as __proto__ remain data.
			if err := object.DefineDataProperty(key.Value, value, goja.FLAG_TRUE, goja.FLAG_TRUE, goja.FLAG_TRUE); err != nil {
				return nil, err
			}
		}
		// Explicit entries win over merged entries; earlier merge sources win
		// over later sources. Preserve source order within each mapping.
		seen := make(map[string]bool)
		for _, key := range object.Keys() {
			seen[key] = true
		}
		for _, merge := range merges {
			sources := []*yaml.Node{merge}
			if merge.Kind == yaml.SequenceNode {
				sources = merge.Content
			}
			for _, source := range sources {
				value, err := ctx.yamlNodeToValue(source, active)
				if err != nil {
					return nil, err
				}
				mapping := value.ToObject(ctx.runtime)
				for _, key := range mapping.Keys() {
					if !seen[key] {
						if err := object.DefineDataProperty(key, mapping.Get(key), goja.FLAG_TRUE, goja.FLAG_TRUE, goja.FLAG_TRUE); err != nil {
							return nil, err
						}
						seen[key] = true
					}
				}
			}
		}
		return object, nil
	case yaml.SequenceNode:
		items := make([]any, len(node.Content))
		for i, child := range node.Content {
			value, err := ctx.yamlNodeToValue(child, active)
			if err != nil {
				return nil, err
			}
			items[i] = value
		}
		return ctx.runtime.NewArray(items...), nil
	case yaml.ScalarNode:
		var value any
		if err := node.Decode(&value); err != nil {
			return nil, err
		}
		if timestamp, ok := value.(time.Time); ok {
			value = timestamp.Format(time.RFC3339Nano)
		}
		return ctx.runtime.ToValue(value), nil
	default:
		return nil, fmt.Errorf("unsupported YAML node kind %d at line %d", node.Kind, node.Line)
	}
}
