package frontmatter

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		want     map[string]any
		wantErr  string
	}{
		{
			name:     "nested JSON-compatible values",
			markdown: "---\ntitle: Example\ncount: 3\nenabled: true\nitems:\n  - name: first\n    labels: [one, two]\n  - name: second\n    labels: []\nempty: null\n---\nBody\n---\nnot: metadata\n",
			want: map[string]any{
				"title":   "Example",
				"count":   3,
				"enabled": true,
				"items": []any{
					map[string]any{"name": "first", "labels": []any{"one", "two"}},
					map[string]any{"name": "second", "labels": []any{}},
				},
				"empty": nil,
			},
		},
		{
			name:     "BOM CRLF and closing delimiter at EOF",
			markdown: "\xef\xbb\xbf---\r\nname: value\r\n---",
			want:     map[string]any{"name": "value"},
		},
		{
			name:     "missing frontmatter",
			markdown: "# Heading\n---\nbody: not metadata\n",
			want:     map[string]any{},
		},
		{
			name:     "empty frontmatter",
			markdown: "---\n---\nBody",
			want:     map[string]any{},
		},
		{
			name:     "opening delimiter at EOF is unterminated",
			markdown: "---",
			wantErr:  "opening delimiter is not closed",
		},
		{
			name:     "unterminated frontmatter",
			markdown: "---\ntitle: Example\n",
			wantErr:  "opening delimiter is not closed",
		},
		{
			name:     "invalid YAML",
			markdown: "---\nitems: [unterminated\n---\n",
			wantErr:  "decode YAML frontmatter",
		},
		{
			name:     "top-level sequence",
			markdown: "---\n- item\n---\n",
			wantErr:  "top-level mapping",
		},
		{
			name:     "non-string mapping key",
			markdown: "---\n1: value\n---\n",
			wantErr:  "mapping key at $ must be a string",
		},
		{
			name: "Gain plan frontmatter",
			markdown: "---\r\nid: example\r\ntitle: Example plan\r\nstatus: null\r\n" +
				"repos: [gain, control]\r\napproval_stamp:\r\n  approver: user\r\n" +
				"  timestamp: 2025-01-02T12:34:56Z\r\nextra: retained\r\n---\r\n# Plan\r\n",
			want: map[string]any{
				"id": "example", "title": "Example plan", "status": nil,
				"repos": []any{"gain", "control"}, "extra": "retained",
				"approval_stamp": map[string]any{"approver": "user", "timestamp": "2025-01-02T12:34:56Z"},
			},
		},
		{
			name:     "non-finite number",
			markdown: "---\nnumber: .nan\n---\n",
			wantErr:  `non-finite number at $["number"]`,
		},
		{
			name:     "recursive alias",
			markdown: "---\nself: &self\n  value: *self\n---\n",
			wantErr:  "recursive YAML alias",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse([]byte(test.markdown))
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("Parse() error = %v, want substring %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("Parse() = %#v, want %#v", got, test.want)
			}
		})
	}
}
