package clipboard

import (
	"errors"
	"strings"
	"testing"
)

func TestTool(t *testing.T) {
	installed := func(names ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			for _, n := range names {
				if n == name {
					return "/usr/bin/" + n, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	env := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}
	cases := []struct {
		name string
		env  map[string]string
		have []string
		want string
	}{
		{"wayland", map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}, []string{"wl-copy", "xclip"}, "wl-copy"},
		{"x11", map[string]string{"DISPLAY": ":0"}, []string{"wl-copy", "xclip"}, "xclip -selection clipboard"},
		{"xsel only", map[string]string{"DISPLAY": ":0"}, []string{"xsel"}, "xsel --clipboard --input"},
		{"wayland without wl-copy", map[string]string{"WAYLAND_DISPLAY": "w", "DISPLAY": ":0"}, []string{"xclip"}, "xclip -selection clipboard"},
		{"no display", map[string]string{}, []string{"wl-copy", "xclip"}, ""},
		{"nothing installed", map[string]string{"WAYLAND_DISPLAY": "w"}, nil, ""},
	}
	for _, c := range cases {
		got := strings.Join(tool(env(c.env), installed(c.have...)), " ")
		if got != c.want {
			t.Errorf("%s: tool = %q, want %q", c.name, got, c.want)
		}
	}
}
