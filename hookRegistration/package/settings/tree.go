package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

func (s *settings) parse(data []byte) (*node, error) {
	tokens := utils.NewJSONTokens(data)
	root, err := s.parseValue(data, tokens)
	if err != nil {
		return nil, fmt.Errorf("the file is not valid JSON: %w", err)
	}
	if _, err := tokens.Token(); err != io.EOF {
		return nil, fmt.Errorf("the file is not valid JSON: there is text after its end")
	}
	if root.kind != '{' {
		return nil, fmt.Errorf("the file must contain one JSON object")
	}
	return root, nil
}

func (s *settings) parseValue(data []byte, tokens *json.Decoder) (*node, error) {
	start := s.nextValue(data, int(tokens.InputOffset()))
	token, err := tokens.Token()
	if err != nil {
		return nil, err
	}
	delimiter, isContainer := token.(json.Delim)
	if !isContainer {
		return &node{start: start, end: int(tokens.InputOffset()), value: token}, nil
	}

	container := &node{start: start, kind: rune(delimiter)}
	for tokens.More() {
		key, keyStart := "", 0
		if container.kind == '{' {
			keyStart = s.nextValue(data, int(tokens.InputOffset()))
			keyToken, err := tokens.Token()
			if err != nil {
				return nil, err
			}
			key = keyToken.(string)
			if container.child(key) != nil {
				return nil, fmt.Errorf("%q appears twice in the same object", key)
			}
		}
		child, err := s.parseValue(data, tokens)
		if err != nil {
			return nil, err
		}
		child.key, child.keyStart = key, child.start
		if container.kind == '{' {
			child.keyStart = keyStart
		}
		container.children = append(container.children, child)
	}
	if _, err := tokens.Token(); err != nil {
		return nil, err
	}
	container.end = int(tokens.InputOffset())
	return container, nil
}

func (s *settings) nextValue(data []byte, offset int) int {
	for offset < len(data) && strings.ContainsRune(" \t\r\n,:", rune(data[offset])) {
		offset++
	}
	return offset
}

func (n *node) child(key string) *node {
	for _, child := range n.children {
		if child.key == key {
			return child
		}
	}
	return nil
}

func (s *settings) appendTo(data []byte, value any, path ...string) ([]byte, error) {
	root, err := s.parse(data)
	if err != nil {
		return nil, err
	}
	container := root
	for i, key := range path {
		wantedKind := '{'
		if i == len(path)-1 {
			wantedKind = '['
		}
		child := container.child(key)
		if child == nil {
			missing := value
			for j := len(path) - 1; j >= i; j-- {
				if j == len(path)-1 {
					missing = []any{missing}
				} else {
					missing = map[string]any{path[j+1]: missing}
				}
			}
			return s.insert(data, container, key, missing)
		}
		if child.kind != wantedKind {
			return nil, fmt.Errorf("%q in the settings has an unexpected type", strings.Join(path[:i+1], "."))
		}
		container = child
	}
	return s.insert(data, container, "", value)
}

func (s *settings) insert(data []byte, container *node, key string, value any) ([]byte, error) {
	encoded, err := utils.FromObjectToStringOrByteArray[any, []byte](value)
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}
	newLine, indent := s.style(data)
	separator, closing := "", ""
	if len(container.children) > 0 {
		first := container.children[0]
		separator = string(data[container.start+1 : first.keyStart])
		if last := container.children[len(container.children)-1]; last != first {
			separator = string(data[s.nextComma(data, container.children[len(container.children)-2].end)+1 : last.keyStart])
		}
	} else if newLine != "" {
		lineStart := bytes.LastIndexByte(data[:container.start], '\n') + 1
		line := string(data[lineStart:container.start])
		ownIndent := line[:len(line)-len(strings.TrimLeftFunc(line, unicode.IsSpace))]
		separator, closing = newLine+ownIndent+indent, newLine+ownIndent
	}

	if lineBreak := strings.LastIndexByte(separator, '\n'); lineBreak >= 0 {
		encoded, err = utils.IndentJSON(encoded, separator[lineBreak+1:], indent)
		if err != nil {
			return nil, fmt.Errorf("format settings: %w", err)
		}
		if newLine == "\r\n" {
			encoded = bytes.ReplaceAll(encoded, []byte("\n"), []byte("\r\n"))
		}
	}
	text := string(encoded)
	if container.kind == '{' {
		encodedKey, err := utils.FromObjectToStringOrByteArray[string, string](key)
		if err != nil {
			return nil, fmt.Errorf("encode settings key: %w", err)
		}
		space := ""
		if newLine != "" {
			space = " "
		}
		text = encodedKey + ":" + space + text
	}

	if len(container.children) == 0 {
		return s.replace(data, container.start+1, container.end-1, separator+text+closing), nil
	}
	end := container.children[len(container.children)-1].end
	return s.replace(data, end, end, ","+separator+text), nil
}

func (s *settings) remove(data []byte, container *node, index int) []byte {
	children := container.children
	switch {
	case len(children) == 1:
		return s.replace(data, container.start+1, container.end-1, "")
	case index == len(children)-1:
		return s.replace(data, children[index-1].end, children[index].end, "")
	}
	return s.replace(data, children[index].keyStart, children[index+1].keyStart, "")
}

func (s *settings) replace(data []byte, start int, end int, text string) []byte {
	result := make([]byte, 0, len(data)+len(text))
	result = append(result, data[:start]...)
	result = append(result, text...)
	return append(result, data[end:]...)
}

func (s *settings) nextComma(data []byte, offset int) int {
	return offset + bytes.IndexByte(data[offset:], ',')
}

func (s *settings) style(data []byte) (newLine string, indent string) {
	lineBreak := bytes.IndexByte(data, '\n')
	if lineBreak < 0 {
		if len(bytes.TrimSpace(data)) > 2 {
			return "", ""
		}
		return "\n", "  "
	}
	newLine = "\n"
	if lineBreak > 0 && data[lineBreak-1] == '\r' {
		newLine = "\r\n"
	}
	rest := data[lineBreak+1:]
	indent = string(rest[:len(rest)-len(bytes.TrimLeft(rest, " \t"))])
	if indent == "" {
		indent = "  "
	}
	return newLine, indent
}
