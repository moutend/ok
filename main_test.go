package main

import (
	"path/filepath"
	"testing"
)

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{name: "default", args: nil, want: 0},
		{name: "first argument", args: []string{"1", "0"}, want: 1},
		{name: "invalid", args: []string{"x"}, want: 127},
		{name: "negative", args: []string{"-1"}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseStatus(tt.args)
			if got != tt.want {
				t.Fatalf("parseStatus(%v) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}

func TestSoundForStatus(t *testing.T) {
	tests := []struct {
		name string
		code int
		want string
	}{
		{name: "zero", code: 0, want: "good.wav"},
		{name: "positive", code: 1, want: "bad.wav"},
		{name: "invalid fallback", code: 127, want: "bad.wav"},
		{name: "negative", code: -1, want: "bad.wav"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := soundForStatus(tt.code)
			if got.name != tt.want {
				t.Fatalf("soundForStatus(%d) = %q, want %q", tt.code, got.name, tt.want)
			}
			if len(got.data) == 0 {
				t.Fatalf("soundForStatus(%d) returned empty sound data", tt.code)
			}
		})
	}
}

func TestSoundCommand(t *testing.T) {
	tests := []struct {
		name string
		goos string
		path string
		want string
		args []string
	}{
		{name: "macOS", goos: "darwin", path: "/tmp/ok.wav", want: "afplay", args: []string{"/tmp/ok.wav"}},
		{name: "Linux", goos: "linux", path: "/tmp/ok.wav", want: "aplay", args: []string{"/tmp/ok.wav"}},
		{
			name: "Windows",
			goos: "windows",
			path: `C:\tmp\ok.wav`,
			want: "powershell",
			args: []string{"-c", `(New-Object Media.SoundPlayer 'C:\tmp\ok.wav').PlaySync()`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := soundCommand(tt.goos, tt.path)
			if err != nil {
				t.Fatalf("soundCommand(%q, %q) returned error: %v", tt.goos, tt.path, err)
			}
			if filepath.Base(got.Path) != tt.want {
				t.Fatalf("command path = %q, want command %q", got.Path, tt.want)
			}
			if len(got.Args) != len(tt.args)+1 {
				t.Fatalf("command args = %v, want executable plus %v", got.Args, tt.args)
			}
			for i, want := range tt.args {
				if got.Args[i+1] != want {
					t.Fatalf("command args = %v, want executable plus %v", got.Args, tt.args)
				}
			}
		})
	}
}

func TestSoundCommandUnsupported(t *testing.T) {
	if _, err := soundCommand("plan9", "/tmp/ok.wav"); err == nil {
		t.Fatal("soundCommand returned nil error for unsupported platform")
	}
}
