package main

import "testing"

func TestYAMLCommentStart(t *testing.T) {
	tests := []struct {
		line string
		want int
	}{
		{"# whole line", 0},
		{"    # indented", 4},
		{`- cron: "7 16 * * *" # trailing`, 21},
		{`url: "https://x.test/#anchor"`, -1},
		{`key: 'a # b'`, -1},
		{"color: red#notacomment", -1},
		{"plain: value", -1},
	}
	for _, tt := range tests {
		if got := yamlCommentStart(tt.line); got != tt.want {
			t.Errorf("yamlCommentStart(%q) = %d, want %d", tt.line, got, tt.want)
		}
	}
}
