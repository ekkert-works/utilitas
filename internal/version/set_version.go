package version

import (
	"bytes"

	"gopkg.in/yaml.v3"
)

// versionKey is the top-level utilitas.yaml field this package rewrites.
const versionKey = "version"

// SetVersion returns the utilitas.yaml content with its top-level version field
// set to next. It rewrites through a yaml.Node so comments, key order, and keys
// it does not model (name, depends_on, tasks) are preserved.
func SetVersion(existing, next string) (string, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(existing), &doc); err != nil {
		return "", err
	}
	if len(doc.Content) == 0 {
		return existing, nil
	}

	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == versionKey {
			root.Content[i+1].Value = next
			return encode(&doc)
		}
	}

	root.Content = append(root.Content, scalar(versionKey), scalar(next))
	return encode(&doc)
}

// scalar builds a plain string scalar node, used to add the version key and
// value to a file that has none.
func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

// encode serializes a yaml document with the two-space indentation utilitas.yaml
// files use.
func encode(doc *yaml.Node) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}
