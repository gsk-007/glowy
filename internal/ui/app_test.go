package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glowy/cli/internal/config"
	"github.com/glowy/cli/internal/discovery"
)

func TestAppFolderModeControls(t *testing.T) {
	tempDir := t.TempDir()
	origAppData := os.Getenv("APPDATA")
	defer os.Setenv("APPDATA", origAppData)
	_ = os.Setenv("APPDATA", tempDir)

	samplePath := filepath.Join(tempDir, "sample.md")
	if err := os.WriteFile(samplePath, []byte("# Hello\n\nBody line.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	theme := config.NewUITheme(cfg.GetScheme(cfg.DefaultScheme))
	files := []discovery.MarkdownFile{
		{Name: "b.md", Path: samplePath, RelativePath: "b.md", ModifiedAt: time.Now()},
		{Name: "a.md", Path: samplePath, RelativePath: "a.md", ModifiedAt: time.Now().Add(-time.Minute)},
	}

	app, err := NewAppModel(files, nil, "", false, cfg, theme, "formatted", false, 0)
	if err != nil {
		t.Fatalf("NewAppModel failed: %v", err)
	}

	model, _ := app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	app = model.(AppModel)

	// 1. Open Theme Modal with 't' (and uppercase 'T') in folder mode, confirm with Enter
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'T'}})
	app = model.(AppModel)
	if !app.ShowingTheme {
		t.Fatalf("expected ShowingTheme=true after pressing 'T' in folder mode")
	}
	if !strings.Contains(StripANSI(app.View()), "COLOR SCHEMES") {
		t.Fatalf("expected COLOR SCHEMES modal in view")
	}

	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app = model.(AppModel)
	if app.Theme.Scheme.Name != "SlateDark" {
		t.Fatalf("expected live preview to switch to SlateDark, got %s", app.Theme.Scheme.Name)
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(AppModel)
	if app.ShowingTheme || app.Theme.Scheme.Name != "SlateDark" || app.Config.DefaultScheme != "SlateDark" {
		t.Fatalf("expected Enter to confirm SlateDark, got showing=%v theme=%s default=%s", app.ShowingTheme, app.Theme.Scheme.Name, app.Config.DefaultScheme)
	}

	// 2. Help Modal with '?'
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	app = model.(AppModel)
	if !app.ShowingHelp {
		t.Fatalf("expected ShowingHelp=true after pressing '?'")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(AppModel)
	if app.ShowingHelp {
		t.Fatalf("expected Esc to close Help modal")
	}

	// 3. Sort 's' / 'S'
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	app = model.(AppModel)
	if app.Browser.SortMode != "name" {
		t.Fatalf("expected SortMode='name', got %s", app.Browser.SortMode)
	}

	// 4. Filter '/' + live typing + arrow navigation + single-Enter open clears filter for return
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	app = model.(AppModel)
	if !app.Browser.Filtering {
		t.Fatalf("expected Filtering=true after '/'")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	app = model.(AppModel)
	if len(app.Browser.DisplayedFiles) != 1 || app.Browser.DisplayedFiles[0].Name != "b.md" {
		t.Fatalf("expected live filter to narrow to b.md, got %+v", app.Browser.DisplayedFiles)
	}

	// Single Enter while filtering opens the highlighted file directly and clears filter
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(AppModel)
	if app.State != StatePager || app.Pager == nil {
		t.Fatalf("expected single Enter while filtering to open file in StatePager")
	}
	if app.Browser.Filtering || app.Browser.FilterInput.Value() != "" || len(app.Browser.DisplayedFiles) != 2 {
		t.Fatalf("expected selecting a file to clear filter and restore full folder list, got filtering=%v val=%q len=%d", app.Browser.Filtering, app.Browser.FilterInput.Value(), len(app.Browser.DisplayedFiles))
	}

	// 5. Toggle raw ('r') and line numbers ('l') -> return with 'b' -> open another file -> mode resets to formatted
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	app = model.(AppModel)
	if app.Pager.Mode != "raw" {
		t.Fatalf("expected 'r' to toggle pager into raw mode, got %s", app.Pager.Mode)
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'L'}})
	app = model.(AppModel)
	if !app.Pager.LineNumbers {
		t.Fatalf("expected 'L' to toggle line numbers on in pager")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'B'}})
	app = model.(AppModel)
	if app.State != StateBrowser || app.Pager != nil || !app.LineNumbers || app.DefaultMode != "formatted" {
		t.Fatalf("expected 'B' to return to browser keeping DefaultMode=formatted and LineNumbers=true, got state=%v pager=%v mode=%s ln=%v", app.State, app.Pager, app.DefaultMode, app.LineNumbers)
	}

	// Re-open file from browser: must open in formatted mode, not raw
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(AppModel)
	if app.State != StatePager || app.Pager == nil || app.Pager.Mode != "formatted" {
		t.Fatalf("expected newly opened file to default to formatted mode, got state=%v mode=%v", app.State, app.Pager.Mode)
	}
}
