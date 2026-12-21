package links

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		line string
		want []Link
	}{
		{"see [[Note]] here", []Link{{Start: 4, End: 12, Target: "Note", Wiki: true, TargetStart: 6, TargetEnd: 10, TextStart: 6, TextEnd: 10}}},
		{"[[Folder/Note#Plan|the plan]]", []Link{{Start: 0, End: 29, Target: "Folder/Note", Heading: "Plan", Wiki: true, TargetStart: 2, TargetEnd: 13, TextStart: 19, TextEnd: 27}}},
		{"[text](My%20Note.md#Top)", []Link{{Start: 0, End: 24, Target: "My Note.md", Heading: "Top", TargetStart: 7, TargetEnd: 19, TextStart: 1, TextEnd: 5}}},
		{"[web](https://x.org) [mail](mailto:a@b) [here](#top)", nil},
		{"![[image.png]] ![alt](pic.md)", nil},
		{"`[[not a link]]` [[a]]", []Link{{Start: 17, End: 22, Target: "a", Wiki: true, TargetStart: 19, TargetEnd: 20, TextStart: 19, TextEnd: 20}}},
		{"[[]] [[open", nil},
		{"[a]( <My Note.md> )", []Link{{Start: 0, End: 19, Target: "My Note.md", TargetStart: 6, TargetEnd: 16, TextStart: 1, TextEnd: 2}}},
		{`| [[Job\|job]] |`, []Link{{Start: 2, End: 14, Target: "Job", Wiki: true, TargetStart: 4, TargetEnd: 7, TextStart: 9, TextEnd: 12}}},
	}
	for _, tt := range tests {
		if got := Parse(tt.line); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Parse(%q)\n got %+v\nwant %+v", tt.line, got, tt.want)
		}
	}
}

func TestParseAllEmbeds(t *testing.T) {
	got := ParseAll("x ![alt](img/pic.png) [[a]]")
	want := []Link{
		{Start: 2, End: 21, Target: "img/pic.png", Embed: true, TargetStart: 9, TargetEnd: 20, TextStart: 4, TextEnd: 7},
		{Start: 22, End: 27, Target: "a", Wiki: true, TargetStart: 24, TargetEnd: 25, TextStart: 24, TextEnd: 25},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseAll\n got %+v\nwant %+v", got, want)
	}
}

func TestAt(t *testing.T) {
	line := "a [[Note]] b"
	for col, want := range map[int]bool{0: false, 2: true, 6: true, 10: true, 11: false} {
		if _, ok := At(line, col); ok != want {
			t.Errorf("At(%d) = %v, want %v", col, ok, want)
		}
	}
}

func TestResolve(t *testing.T) {
	ix := NewIndex([]string{
		"Plan.md", "Projects/Plan.md", "Projects/notat/Ideas.md",
		"Archive/Old/Ideas.md", "Daily/2026-12-10.md", "Projects/Sub/Deep.md", "Claude/CLAUDE.md.md",
	})
	tests := []struct{ target, from, want string }{
		{"Plan", "", "Plan.md"},
		{"plan.md", "", "Plan.md"},
		{"Projects/Plan", "", "Projects/Plan.md"},
		{"Ideas", "", "Archive/Old/Ideas.md"}, // equally deep: first path wins
		{"Old/Ideas", "", "Archive/Old/Ideas.md"},
		{"Sub/Deep", "", "Projects/Sub/Deep.md"},
		{"2026-12-10", "", "Daily/2026-12-10.md"},
		{"Plan.md", "Projects/notat/Ideas.md", "Plan.md"},
		{"../Plan.md", "Projects/notat/Ideas.md", "Projects/Plan.md"},
		{"Missing", "", ""},
		{"CLAUDE.md", "", "Claude/CLAUDE.md.md"},
		{"claude.md.md", "", "Claude/CLAUDE.md.md"},
		{"Plan.md", "", "Plan.md"},
	}
	for _, tt := range tests {
		got, ok := ix.Resolve(tt.target, tt.from)
		if got != tt.want || ok != (tt.want != "") {
			t.Errorf("Resolve(%q, %q) = %q, %v; want %q", tt.target, tt.from, got, ok, tt.want)
		}
	}
	if ix.LinkName("Projects/Plan.md") != "Projects/Plan" || ix.LinkName("Daily/2026-12-10.md") != "2026-12-10" {
		t.Errorf("LinkName: %q %q", ix.LinkName("Projects/Plan.md"), ix.LinkName("Daily/2026-12-10.md"))
	}
}

func TestAttachmentsAndNewNames(t *testing.T) {
	for target, want := range map[string]bool{"pic.PNG": true, "Overblik.base": true, "Note": false, "v1.2 plan": false, "Note.md": false} {
		if IsAttachment(target) != want {
			t.Errorf("IsAttachment(%q) = %v", target, !want)
		}
	}
	for target, want := range map[string]string{"Ideas/New.md": "Ideas/New", "CLAUDE.md": "CLAUDE", "v1.2 plan": "v1.2 plan"} {
		if got := NoteName(target); got != want {
			t.Errorf("NoteName(%q) = %q, want %q", target, got, want)
		}
	}
}
