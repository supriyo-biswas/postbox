package api

import "testing"

func TestEmailSanitizer(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{
			name: "drops title contents",
			in:   `<html><head><title>Finish your signup</title></head><body><p>Hello</p></body></html>`,
			want: `<p>Hello</p>`,
		},
		{
			name: "drops title contents regardless of case",
			in:   `<TITLE>Finish your signup</TITLE><p>Hello</p>`,
			want: `<p>Hello</p>`,
		},
		{
			name: "keeps table layout attributes",
			in:   `<table width="100%" cellpadding="0" cellspacing="0"><tr><td align="center" valign="top" bgcolor="#ffffff">Hi</td></tr></table>`,
			want: `<table width="100%" cellpadding="0" cellspacing="0"><tr><td align="center" valign="top" bgcolor="#ffffff">Hi</td></tr></table>`,
		},
		{
			name: "still drops scripts and event handlers",
			in:   `<table onclick="alert(1)"><tr><td align="center" onmouseover="alert(1)">Hi</td></tr></table><script>alert(1)</script>`,
			want: `<table><tr><td align="center">Hi</td></tr></table>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newEmailSanitizer().Sanitize([]byte(tt.in))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
