package links

import "testing"

func TestMovedMap(t *testing.T) {
	mv := Moved{From: "A", To: "B/A"}
	for in, want := range map[string]string{"A": "B/A", "A/n.md": "B/A/n.md", "AB/n.md": "AB/n.md", "C.md": "C.md"} {
		if got := mv.Map(in); got != want {
			t.Errorf("Map(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRelPath(t *testing.T) {
	tests := []struct{ dir, p, want string }{
		{".", "A/n.md", "A/n.md"},
		{"A", "A/n.md", "n.md"},
		{"A/B", "C/n.md", "../../C/n.md"},
		{"A/B", "A/n.md", "../n.md"},
		{"A", "AB/n.md", "../AB/n.md"},
	}
	for _, tt := range tests {
		if got := relPath(tt.dir, tt.p); got != tt.want {
			t.Errorf("relPath(%q, %q) = %q, want %q", tt.dir, tt.p, got, tt.want)
		}
	}
}

func TestRewrite(t *testing.T) {
	ix := NewIndex([]string{"Home.md", "Projects/Plan.md", "Projects/Sub/Deep.md", "Other/Note.md", "Inbox/Idea.md"})
	files := map[string]bool{"Projects/img.png": true, "Other/doc.pdf": true}
	exists := func(rel string) bool { return files[rel] }

	tests := []struct {
		name, from  string
		mv          Moved
		text, want  string
		wantChanged int
	}{
		{"path wikilink to moved note", "Home.md", Moved{"Projects/Plan.md", "Archive/Plan.md"},
			"see [[Projects/Plan]] and [[Projects/Plan.md]]",
			"see [[Archive/Plan]] and [[Archive/Plan.md]]", 2},
		{"heading and alias kept", "Home.md", Moved{"Projects/Plan.md", "Archive/Plan.md"},
			"[[Projects/Plan#Goals|the plan]] [[ Projects/Plan | x]]",
			"[[Archive/Plan#Goals|the plan]] [[ Archive/Plan | x]]", 2},
		{"bare wikilink untouched", "Home.md", Moved{"Projects/Plan.md", "Archive/Plan.md"},
			"[[Plan]] [[plan#x]]", "[[Plan]] [[plan#x]]", 0},
		{"partial path gets full path", "Home.md", Moved{"Projects/Sub/Deep.md", "Deep.md"},
			"[[Sub/Deep]]", "[[Deep]]", 1},
		{"moved folder", "Home.md", Moved{"Projects", "Archive/Projects"},
			"[[Projects/Sub/Deep]] [p](Projects/Plan.md)",
			"[[Archive/Projects/Sub/Deep]] [p](Archive/Projects/Plan.md)", 2},
		{"relative link to moved note", "Other/Note.md", Moved{"Projects/Plan.md", "Other/Plan.md"},
			"[p](../Projects/Plan.md#Top)", "[p](Plan.md#Top)", 1},
		{"encoded spaces kept", "Home.md", Moved{"Inbox/Idea.md", "My Ideas/Idea.md"},
			"[i](Inbox/Idea.md) [j](<Inbox/Idea.md>)", "[i](My Ideas/Idea.md) [j](<My Ideas/Idea.md>)", 2},
		{"relative links inside a moved note", "Projects/Plan.md", Moved{"Projects/Plan.md", "Other/Deeper/Plan.md"},
			"[h](../Home.md) [d](Sub/Deep) ![i](img.png) [[Projects/Sub/Deep]]",
			"[h](../../Home.md) [d](../../Projects/Sub/Deep) ![i](../../Projects/img.png) [[Projects/Sub/Deep]]", 3},
		{"links inside a moved folder stay", "Projects/Plan.md", Moved{"Projects", "Archive/Projects"},
			"[d](Sub/Deep.md) ![i](./img.png) [o](../Other/doc.pdf)",
			"[d](Sub/Deep.md) ![i](./img.png) [o](../../Other/doc.pdf)", 1},
		{"./ kept", "Other/Note.md", Moved{"Other/Note.md", "Other/Sub/Note.md"},
			"[x](./doc.pdf)", "[x](../doc.pdf)", 1},
		{"encoded relative link", "Other/Note.md", Moved{"Inbox/Idea.md", "My Ideas/Idea.md"},
			"[i](../Inbox/Idea.md) [j](../Inbox/Idea%2Emd)", "[i](../My Ideas/Idea.md) [j](../My Ideas/Idea.md)", 2},
		{"unrelated links untouched", "Home.md", Moved{"Inbox/Idea.md", "Idea.md"},
			"[p](./projects/plan.md) [w](https://x.org/Inbox/Idea.md) [[Other/Note]]",
			"[p](./projects/plan.md) [w](https://x.org/Inbox/Idea.md) [[Other/Note]]", 0},
		{"code left alone", "Home.md", Moved{"Projects/Plan.md", "Plan.md"},
			"`[[Projects/Plan]]`\n```\n[[Projects/Plan]]\n```\n[[Projects/Plan]]",
			"`[[Projects/Plan]]`\n```\n[[Projects/Plan]]\n```\n[[Plan]]", 1},
		{"several lines, windows endings", "Home.md", Moved{"Projects/Plan.md", "Plan.md"},
			"a [[Projects/Plan]]\r\nb [[Projects/Plan]] [[Projects/Plan]]\r\n",
			"a [[Plan]]\r\nb [[Plan]] [[Plan]]\r\n", 3},
	}
	for _, tt := range tests {
		got, n := Rewrite(tt.text, tt.from, tt.mv, ix, exists)
		if got != tt.want || n != tt.wantChanged {
			t.Errorf("%s:\n got %q (%d)\nwant %q (%d)", tt.name, got, n, tt.want, tt.wantChanged)
		}
	}
}
