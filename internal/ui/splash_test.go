package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimonFrom/notat/internal/config"
)

const logoLine = `/\ "-.\ \   /\  __ \`

func TestLogoOnFirstLaunchAndEmptyEditor(t *testing.T) {
	m, _, _ := newTestModel(t)
	if !strings.Contains(m.View().Content, logoLine) {
		t.Error("the first launch screen should show the logo")
	}
	m, _ = setUp(t)
	if !strings.Contains(m.View().Content, logoLine) {
		t.Error("the empty editor should show the logo")
	}
	m, _ = press(t, m, "f", "a", "enter")
	if strings.Contains(m.View().Content, logoLine) {
		t.Error("the logo should go away when a note is open")
	}
}

func TestLogoHiddenWhenTooSmall(t *testing.T) {
	m, _ := setUp(t)
	next, _ := m.Update(windowSize(40, 12))
	if content := next.(Model).View().Content; strings.Contains(content, logoLine) || !strings.Contains(content, "No note open") {
		t.Error("a small window shows only the hint")
	}
}

func TestSplashChoosesCollection(t *testing.T) {
	cfgPath, first, second := twoCollections(t)
	m := New(cfgPath)
	if m.screen != screenSplash || m.initCmd != nil || m.root != "" {
		t.Fatal("several collections should show the splash, without opening one yet")
	}
	if strings.Join(m.splash.folders, ",") != first+","+second {
		t.Errorf("folders = %v, missing folders should be left out", m.splash.folders)
	}
	next, _ := m.Update(windowSize(100, 30))
	m = next.(Model)
	view := m.View().Content
	if !strings.Contains(view, logoLine) || !strings.Contains(view, "Open a collection") || !strings.Contains(view, "home") {
		t.Errorf("splash view:\n%s", view)
	}
	m, _ = press(t, m, "down", "enter")
	if m.screen != screenMain || m.root != second {
		t.Fatalf("root = %q", m.root)
	}
	if cfg, _ := config.Load(cfgPath); cfg.BaseFolder != second {
		t.Error("the chosen collection should be remembered")
	}
}

func TestOneCollectionSkipsSplash(t *testing.T) {
	m, _ := setUp(t)
	again := New(m.configPath)
	if again.screen != screenMain || again.splash != nil {
		t.Error("with one collection, notat opens it straight away")
	}
}

func TestSplashQuits(t *testing.T) {
	cfgPath, _, _ := twoCollections(t)
	_, cmd := press(t, New(cfgPath), "ctrl+q")
	if cmd == nil {
		t.Error("ctrl+q should quit from the splash")
	}
}

func TestSplashNewCollection(t *testing.T) {
	cfgPath, first, _ := twoCollections(t)
	m := New(cfgPath)
	m.width, m.height = 100, 30
	m, _ = press(t, m, "down", "down")
	if !strings.Contains(m.View().Content, "+ New collection") || m.splash.cursor != 2 {
		t.Fatalf("cursor %d should be on + New collection", m.splash.cursor)
	}
	m, _ = press(t, m, "enter", "esc")
	if m.splash.naming {
		t.Error("esc should go back to the list")
	}
	fresh := filepath.Join(filepath.Dir(first), "fresh")
	m, _ = press(t, m, "enter")
	m.splash.input.SetValue(fresh)
	m, _ = press(t, m, "enter")
	if m.screen != screenMain || m.root != fresh || !dirExists(fresh) {
		t.Fatalf("root = %q, message %q", m.root, m.message)
	}
	if cfg, _ := config.Load(cfgPath); cfg.BaseFolder != fresh || len(cfg.RecentFolders) != 4 {
		t.Errorf("config = %+v", cfg)
	}
}
