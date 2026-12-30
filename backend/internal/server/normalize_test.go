package server

import (
	"strings"
	"testing"
)

func TestNormalizeComment(t *testing.T) {
	value := func(value string) *string { return &value }
	maxComment := strings.Repeat("я", maxBookingCommentLen)

	tests := []struct {
		name   string
		input  *string
		want   *string
		wantOK bool
	}{
		{name: "omitted", input: nil, want: nil, wantOK: true},
		{name: "empty", input: value(""), want: nil, wantOK: true},
		{name: "whitespace only", input: value(" \t\n "), want: nil, wantOK: true},
		{name: "trimmed", input: value("  заметка  "), want: value("заметка"), wantOK: true},
		{name: "exactly 200 characters", input: value(maxComment), want: value(maxComment), wantOK: true},
		{name: "200 characters with surrounding whitespace", input: value("  " + maxComment + "  "), want: value(maxComment), wantOK: true},
		{name: "201 characters", input: value(maxComment + "я"), want: nil, wantOK: false},
		{name: "201 characters with surrounding whitespace", input: value("  " + maxComment + "я  "), want: nil, wantOK: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := normalizeComment(test.input)
			if ok != test.wantOK {
				t.Fatalf("normalizeComment() valid = %t, want %t", ok, test.wantOK)
			}
			if test.want == nil {
				if got != nil {
					t.Fatalf("normalizeComment() = %q, want nil", *got)
				}
				return
			}
			if got == nil || *got != *test.want {
				t.Fatalf("normalizeComment() = %v, want %q", got, *test.want)
			}
		})
	}
}
