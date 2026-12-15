package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"gcp-cli-trainer/internal/progress"
)

func TestTUIFlowsRenderAndUpdateCleanly(t *testing.T) {
	store, err := progress.Load(filepath.Join(t.TempDir(), "progress.json"))
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	var model tea.Model = NewModel(store)

	// Resize
	model, _ = model.Update(tea.WindowSizeMsg{Width: 110, Height: 34})
	menuView := model.View()
	if !strings.Contains(menuView, "GCP ACE CLI TRAINER") {
		t.Fatalf("menu view missing banner")
	}

	// Start Smart Review (cursor 0 -> Enter)
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m := model.(Model)
	if m.state != viewPractice {
		t.Fatalf("expected viewPractice, got %v", m.state)
	}

	// Request hint via Tab
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})
	if !strings.Contains(model.View(), "Dica 1:") {
		t.Fatalf("expected hint 1 to be rendered")
	}

	// Submit canonical command
	ch := model.(Model).queue[0]
	for _, r := range ch.Canonical {
		model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})

	m = model.(Model)
	if !m.solved {
		t.Fatalf("expected challenge %s to be solved by canonical command %q, lastResult=%+v", ch.ID, ch.Canonical, m.lastResult)
	}
	if !strings.Contains(model.View(), "Correto!") {
		t.Fatalf("expected success feedback in view")
	}

	// Return to menu via Esc and open stats via 's'
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if model.(Model).state != viewStats {
		t.Fatalf("expected viewStats, got %v", model.(Model).state)
	}
	if !strings.Contains(model.View(), "ESTATÍSTICAS") {
		t.Fatalf("expected stats header in view")
	}
}
