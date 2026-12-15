package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gcp-cli-trainer/internal/challenge"
	"gcp-cli-trainer/internal/progress"
	"gcp-cli-trainer/internal/validator"
)

type viewState int

const (
	viewMenu viewState = iota
	viewPractice
	viewStats
	viewSummary
)

type menuEntry struct {
	label     string
	sublabel  string
	kind      string // "smart", "domain", "stats"
	domain    challenge.Domain
	highlight bool
}

// Model is the root Bubble Tea model for the GCP ACE CLI Trainer.
type Model struct {
	state   viewState
	width   int
	height  int
	all     []challenge.Challenge
	store   *progress.Store
	saveErr string

	// Menu state
	menuItems []menuEntry
	cursor    int

	// Practice session state
	sessionTitle   string
	queue          []challenge.Challenge
	currentIdx     int
	input          textinput.Model
	hintsShown     int
	hadMistake     bool
	solved         bool
	revealed       bool
	lastResult     *validator.Result
	lastInput      string
	sessionSolved  int
	sessionClean   int
	sessionSkipped int
	sessionMissed  int
}

// NewModel constructs the interactive TUI model.
func NewModel(store *progress.Store) Model {
	ti := textinput.New()
	ti.Placeholder = "Digite o comando gcloud / kubectl / bq / gsutil..."
	ti.Prompt = promptSignStyle.Render("$ ")
	ti.CharLimit = 512
	ti.Width = 76

	m := Model{
		state:  viewMenu,
		width:  96,
		height: 30,
		all:    challenge.All(),
		store:  store,
		input:  ti,
	}
	m.rebuildMenu()
	return m
}

func (m *Model) rebuildMenu() {
	now := time.Now()
	overall := m.store.Summarize(m.all, now)

	smartSub := fmt.Sprintf("Prioriza erros e revisões pendentes (%d pendentes de %d)", overall.Due, overall.Total)
	if overall.Practiced == 0 {
		smartSub = fmt.Sprintf("Sequência guiada pelos %d cenários da prova ACE", overall.Total)
	}

	items := []menuEntry{
		{
			label:     "★ Revisão Inteligente (Recomendado)",
			sublabel:  smartSub,
			kind:      "smart",
			highlight: true,
		},
	}

	for _, dom := range challenge.AllDomains() {
		chs := challenge.ByDomain(dom.ID)
		sum := m.store.Summarize(chs, now)
		sub := fmt.Sprintf("%s  •  %d/%d dominados", dom.PrimaryCLIs, sum.Mastered, sum.Total)
		if sum.Due > 0 {
			sub += fmt.Sprintf("  •  %d p/ revisar", sum.Due)
		}
		items = append(items, menuEntry{
			label:    dom.Name,
			sublabel: sub,
			kind:     "domain",
			domain:   dom.ID,
		})
	}

	items = append(items, menuEntry{
		label:    "📊 Estatísticas & Pontos Fracos",
		sublabel: fmt.Sprintf("Precisão geral: %d%%  •  %d/%d praticados", overall.Accuracy(), overall.Practiced, overall.Total),
		kind:     "stats",
	})

	m.menuItems = items
	if m.cursor >= len(m.menuItems) {
		m.cursor = 0
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		inputWidth := m.contentWidth() - 8
		if inputWidth < 24 {
			inputWidth = 24
		}
		m.input.Width = inputWidth
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	switch m.state {
	case viewMenu:
		return m.updateMenu(msg)
	case viewPractice:
		return m.updatePractice(msg)
	case viewStats:
		return m.updateStats(msg)
	case viewSummary:
		return m.updateSummary(msg)
	}
	return m, nil
}

func (m Model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		} else {
			m.cursor = len(m.menuItems) - 1
		}
	case "down", "j":
		if m.cursor < len(m.menuItems)-1 {
			m.cursor++
		} else {
			m.cursor = 0
		}
	case "s":
		m.state = viewStats
	case "enter", " ":
		entry := m.menuItems[m.cursor]
		switch entry.kind {
		case "smart":
			queue := m.store.SmartQueue(m.all, time.Now())
			m.startSession("Revisão Inteligente", queue)
			return m, textinput.Blink
		case "domain":
			chs := challenge.ByDomain(entry.domain)
			queue := m.store.SmartQueue(chs, time.Now())
			m.startSession(challenge.DomainName(entry.domain), queue)
			return m, textinput.Blink
		case "stats":
			m.state = viewStats
		}
	}
	return m, nil
}

func (m *Model) startSession(title string, queue []challenge.Challenge) {
	m.sessionTitle = title
	m.queue = queue
	m.currentIdx = 0
	m.sessionSolved = 0
	m.sessionClean = 0
	m.sessionSkipped = 0
	m.sessionMissed = 0
	m.state = viewPractice
	m.prepareChallenge()
}

func (m *Model) prepareChallenge() {
	m.hintsShown = 0
	m.hadMistake = false
	m.solved = false
	m.revealed = false
	m.lastResult = nil
	m.lastInput = ""
	m.input.SetValue("")
	m.input.Focus()
}

func (m Model) updatePractice(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, isKey := msg.(tea.KeyMsg)
	if !isKey {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	// Global practice navigation keys
	switch key.String() {
	case "esc":
		m.input.Blur()
		m.rebuildMenu()
		m.state = viewMenu
		return m, nil
	}

	// When already solved or revealed, Enter moves to next challenge and 'r' retries.
	if m.solved || m.revealed {
		switch key.String() {
		case "enter", " ", "n", "ctrl+n":
			m.advanceChallenge()
			return m, textinput.Blink
		case "r":
			m.prepareChallenge()
			return m, textinput.Blink
		}
		return m, nil
	}

	switch key.String() {
	case "tab", "f1":
		m.showNextHint()
		return m, nil
	case "ctrl+r", "f2":
		m.revealSolution()
		return m, nil
	case "ctrl+n", "f3":
		m.sessionSkipped++
		m.advanceChallenge()
		return m, textinput.Blink
	case "enter":
		raw := strings.TrimSpace(m.input.Value())
		lower := strings.ToLower(raw)
		if lower == "dica" || lower == "hint" {
			m.input.SetValue("")
			m.showNextHint()
			return m, nil
		}
		if lower == "resposta" || lower == "solucao" || lower == "solução" || lower == "show" {
			m.input.SetValue("")
			m.revealSolution()
			return m, nil
		}
		m.evaluateCurrent(raw)
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) showNextHint() {
	ch := m.queue[m.currentIdx]
	if m.hintsShown < len(ch.Hints) {
		m.hintsShown++
	}
}

func (m *Model) revealSolution() {
	ch := m.queue[m.currentIdx]
	m.revealed = true
	m.hadMistake = true
	m.sessionMissed++
	m.input.Blur()
	m.store.RecordWrong(ch.ID, time.Now())
	m.persistProgress()
}

func (m *Model) evaluateCurrent(raw string) {
	ch := m.queue[m.currentIdx]
	res := validator.Validate(ch, raw)
	m.lastResult = &res
	m.lastInput = raw

	now := time.Now()
	if res.Correct {
		m.solved = true
		m.sessionSolved++
		clean := !m.hadMistake && m.hintsShown == 0
		if clean {
			m.sessionClean++
		}
		m.input.Blur()
		m.store.RecordCorrect(ch.ID, clean, now)
		m.persistProgress()
		return
	}

	m.hadMistake = true
	m.sessionMissed++
	m.store.RecordWrong(ch.ID, now)
	m.persistProgress()
}

func (m *Model) advanceChallenge() {
	if m.currentIdx+1 < len(m.queue) {
		m.currentIdx++
		m.prepareChallenge()
		return
	}
	m.input.Blur()
	m.rebuildMenu()
	m.state = viewSummary
}

func (m *Model) persistProgress() {
	if err := m.store.Save(); err != nil {
		m.saveErr = err.Error()
	} else {
		m.saveErr = ""
	}
}

func (m Model) updateStats(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "esc", "enter", "q", "backspace":
		m.rebuildMenu()
		m.state = viewMenu
	}
	return m, nil
}

func (m Model) updateSummary(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "enter", "esc", "q":
		m.rebuildMenu()
		m.state = viewMenu
	case "r":
		m.startSession(m.sessionTitle, m.store.SmartQueue(m.queue, time.Now()))
		return m, textinput.Blink
	}
	return m, nil
}

func (m Model) contentWidth() int {
	w := m.width - 4
	if w > 104 {
		w = 104
	}
	if w < 56 {
		w = 56
	}
	return w
}

func (m Model) View() string {
	switch m.state {
	case viewPractice:
		return m.viewPractice()
	case viewStats:
		return m.viewStats()
	case viewSummary:
		return m.viewSummary()
	default:
		return m.viewMenu()
	}
}

func (m Model) viewMenu() string {
	w := m.contentWidth()
	now := time.Now()
	overall := m.store.Summarize(m.all, now)

	var b strings.Builder
	b.WriteString(titleBannerStyle.Render("☁  GCP ACE CLI TRAINER"))
	b.WriteString("  ")
	b.WriteString(subtitleStyle.Render("Simulador de terminal para Google Cloud Associate Cloud Engineer"))
	b.WriteString("\n\n")

	// Overall progress banner
	progBar := renderProgressBar(overall.Mastered, overall.Total, 28)
	summaryLine := fmt.Sprintf("Domínio ACE: %s  %d/%d dominados   •   Precisão: %d%%   •   Revisões pendentes: %d",
		progBar, overall.Mastered, overall.Total, overall.Accuracy(), overall.Due)
	b.WriteString(cardStyle.Width(w).Render(summaryLine))
	b.WriteString("\n\n")

	b.WriteString(sectionTitleStyle.Render("Escolha um modo ou tópico para praticar:"))
	b.WriteString("\n\n")

	for i, item := range m.menuItems {
		cursor := "  "
		lineStyle := menuItemStyle
		if i == m.cursor {
			cursor = "▸ "
			lineStyle = menuSelectedStyle
		}
		label := lineStyle.Width(w - 2).Render(fmt.Sprintf("%s%-38s  %s", cursor, item.label, subtitleStyle.Render(item.sublabel)))
		if i == m.cursor {
			// Keep selected sublabel readable on blue highlight
			label = lineStyle.Width(w - 2).Render(fmt.Sprintf("%s%-38s  %s", cursor, item.label, item.sublabel))
		}
		b.WriteString(label)
		b.WriteString("\n")
	}

	b.WriteString(helpBarStyle.Render("↑/↓ (ou j/k) navegar  •  Enter iniciar  •  s estatísticas  •  q sair"))
	return lipgloss.NewStyle().Margin(1, 2).Render(b.String())
}

func (m Model) viewPractice() string {
	w := m.contentWidth()
	ch := m.queue[m.currentIdx]
	rec := m.store.Records[ch.ID]

	var b strings.Builder

	// Top header badges
	diffBadge := badgeGreen
	if ch.Difficulty == "Intermediário" {
		diffBadge = badgeYellow
	} else if ch.Difficulty == "Avançado" {
		diffBadge = badgeRed
	}

	statusBadge := badgeMuted.Render("Novo")
	if rec.Mastered() {
		statusBadge = okTextStyle.Render(fmt.Sprintf("★ Dominado (%dx)", rec.Streak))
	} else if rec.Attempts > 0 {
		statusBadge = warnTextStyle.Render(fmt.Sprintf("Acertos: %d/%d • Seq: %d", rec.Correct, rec.Attempts, rec.Streak))
	}

	header := fmt.Sprintf("%s  %s  %s   %s",
		badgeBlue.Render(m.sessionTitle),
		badgeMuted.Render(fmt.Sprintf("Desafio %d/%d", m.currentIdx+1, len(m.queue))),
		diffBadge.Render(ch.Difficulty),
		statusBadge,
	)
	b.WriteString(header)
	b.WriteString("\n\n")

	// Scenario card
	scenarioBody := fmt.Sprintf("%s\n\n%s",
		lipgloss.NewStyle().Bold(true).Foreground(colorWhite).Render(fmt.Sprintf("[%s] %s", challenge.DomainName(ch.Domain), ch.Title)),
		lipgloss.NewStyle().Foreground(colorWhite).Width(w-6).Render(ch.Prompt),
	)
	b.WriteString(activeCardStyle.Width(w).Render(scenarioBody))
	b.WriteString("\n\n")

	// Command input prompt card
	b.WriteString(cardStyle.Width(w).Render(m.input.View()))
	b.WriteString("\n")

	// Progressive hints (if requested)
	if m.hintsShown > 0 {
		var hLines []string
		for i := 0; i < m.hintsShown && i < len(ch.Hints); i++ {
			hLines = append(hLines, fmt.Sprintf("💡 Dica %d: %s", i+1, ch.Hints[i]))
		}
		b.WriteString("\n")
		b.WriteString(hintCardStyle.Width(w).Render(lipgloss.NewStyle().Width(w - 6).Render(strings.Join(hLines, "\n"))))
		b.WriteString("\n")
	}

	// Feedback area
	if m.solved {
		var lines []string
		if !m.hadMistake && m.hintsShown == 0 {
			lines = append(lines, okTextStyle.Render("✓ Perfeito! Comando validado de primeira (sem dicas)."))
		} else {
			lines = append(lines, okTextStyle.Render("✓ Correto! Comando validado com sucesso."))
		}
		if strings.TrimSpace(m.lastInput) != ch.Canonical {
			lines = append(lines, fmt.Sprintf("%s %s", subtitleStyle.Render("Forma canônica:"), codeStyle.Render(ch.Canonical)))
		}
		lines = append(lines, "")
		lines = append(lines, lipgloss.NewStyle().Foreground(colorWhite).Width(w-6).Render("📘 "+ch.Explanation))
		lines = append(lines, "")
		lines = append(lines, subtitleStyle.Render("Pressione Enter para o próximo desafio  •  r para refazer  •  Esc menu"))

		b.WriteString("\n")
		b.WriteString(successCardStyle.Width(w).Render(strings.Join(lines, "\n")))
	} else if m.revealed {
		lines := []string{
			warnTextStyle.Render("👀 Solução revelada (marcado para revisão inteligente):"),
			"",
			codeStyle.Render("$ " + ch.Canonical),
			"",
			lipgloss.NewStyle().Foreground(colorWhite).Width(w-6).Render("📘 "+ch.Explanation),
			"",
			subtitleStyle.Render("Pressione Enter para o próximo desafio  •  r para praticar digitando  •  Esc menu"),
		}
		b.WriteString("\n")
		b.WriteString(hintCardStyle.Width(w).Render(strings.Join(lines, "\n")))
	} else if m.lastResult != nil && !m.lastResult.Correct {
		lines := []string{errTextStyle.Render("✗ Ainda não está certo. Revise os pontos abaixo:")}
		for _, fb := range m.lastResult.Feedback {
			lines = append(lines, "  • "+fb)
		}
		b.WriteString("\n")
		b.WriteString(errorCardStyle.Width(w).Render(lipgloss.NewStyle().Width(w - 6).Render(strings.Join(lines, "\n"))))
	}

	if m.saveErr != "" {
		b.WriteString("\n")
		b.WriteString(errTextStyle.Render("Aviso: não foi possível salvar progresso: " + m.saveErr))
	}

	if !m.solved && !m.revealed {
		b.WriteString("\n")
		b.WriteString(helpBarStyle.Render("Enter validar  •  Tab (ou 'dica') dica  •  Ctrl+R (ou 'resposta') ver solução  •  Ctrl+N pular  •  Esc menu"))
	}

	return lipgloss.NewStyle().Margin(1, 2).Render(b.String())
}

func (m Model) viewStats() string {
	w := m.contentWidth()
	now := time.Now()
	overall := m.store.Summarize(m.all, now)

	var b strings.Builder
	b.WriteString(titleBannerStyle.Render("📊 ESTATÍSTICAS & PROGRESSO ACE"))
	b.WriteString("\n\n")

	headerStats := fmt.Sprintf("Total de cenários: %d   •   Praticados: %d   •   Dominados: %d   •   Tentativas: %d   •   Precisão: %d%%",
		overall.Total, overall.Practiced, overall.Mastered, overall.Attempts, overall.Accuracy())
	b.WriteString(cardStyle.Width(w).Render(headerStats))
	b.WriteString("\n\n")

	b.WriteString(sectionTitleStyle.Render("Domínio por tópico da prova:"))
	b.WriteString("\n\n")

	var domLines []string
	for _, dom := range challenge.AllDomains() {
		chs := challenge.ByDomain(dom.ID)
		sum := m.store.Summarize(chs, now)
		bar := renderProgressBar(sum.Mastered, sum.Total, 18)
		domLines = append(domLines, fmt.Sprintf("%-24s %s  %2d/%-2d dominados  •  Precisão: %3d%%  •  Revisar: %d",
			dom.Name, bar, sum.Mastered, sum.Total, sum.Accuracy(), sum.Due))
	}
	b.WriteString(cardStyle.Width(w).Render(strings.Join(domLines, "\n")))
	b.WriteString("\n")

	// Top weak spots
	type weakSpot struct {
		ch  challenge.Challenge
		rec progress.Record
	}
	var weak []weakSpot
	for _, ch := range m.all {
		r := m.store.Records[ch.ID]
		if r.Wrong > 0 {
			weak = append(weak, weakSpot{ch: ch, rec: r})
		}
	}
	sort.Slice(weak, func(i, j int) bool {
		if weak[i].rec.Wrong != weak[j].rec.Wrong {
			return weak[i].rec.Wrong > weak[j].rec.Wrong
		}
		return weak[i].rec.Streak < weak[j].rec.Streak
	})

	b.WriteString(sectionTitleStyle.Render("Comandos que mais precisam de reforço:"))
	b.WriteString("\n\n")
	if len(weak) == 0 {
		b.WriteString(cardStyle.Width(w).Render(subtitleStyle.Render("Nenhum erro registrado ainda. Comece uma sessão para acompanhar seus pontos fracos!")))
	} else {
		limit := 5
		if len(weak) < limit {
			limit = len(weak)
		}
		var weakLines []string
		for i := 0; i < limit; i++ {
			item := weak[i]
			weakLines = append(weakLines, fmt.Sprintf("%d. [%s] %s  —  %s",
				i+1,
				challenge.DomainName(item.ch.Domain),
				item.ch.Title,
				errTextStyle.Render(fmt.Sprintf("%d erro(s), %d acerto(s)", item.rec.Wrong, item.rec.Correct)),
			))
		}
		b.WriteString(cardStyle.Width(w).Render(strings.Join(weakLines, "\n")))
	}

	b.WriteString("\n\n")
	b.WriteString(subtitleStyle.Render("Progresso salvo em: " + m.store.Path()))
	b.WriteString("\n")
	b.WriteString(helpBarStyle.Render("Esc / Enter voltar ao menu"))

	return lipgloss.NewStyle().Margin(1, 2).Render(b.String())
}

func (m Model) viewSummary() string {
	w := m.contentWidth()
	var b strings.Builder

	b.WriteString(titleBannerStyle.Render("🏁 SESSÃO CONCLUÍDA"))
	b.WriteString("\n\n")

	lines := []string{
		fmt.Sprintf("Modo: %s", lipgloss.NewStyle().Bold(true).Render(m.sessionTitle)),
		"",
		fmt.Sprintf("✓ Resolvidos: %d / %d", m.sessionSolved, len(m.queue)),
		fmt.Sprintf("★ Resolvidos de primeira (sem dicas): %d", m.sessionClean),
		fmt.Sprintf("✗ Erros / revelados: %d", m.sessionMissed),
		fmt.Sprintf("⏭ Pulados: %d", m.sessionSkipped),
		"",
		subtitleStyle.Render("Seu progresso foi salvo automaticamente e a fila de Revisão Inteligente foi atualizada."),
	}
	b.WriteString(successCardStyle.Width(w).Render(strings.Join(lines, "\n")))
	b.WriteString("\n")
	b.WriteString(helpBarStyle.Render("Enter voltar ao menu  •  r praticar este grupo novamente"))

	return lipgloss.NewStyle().Margin(1, 2).Render(b.String())
}

func renderProgressBar(done, total, width int) string {
	if total <= 0 || width <= 0 {
		return ""
	}
	filled := (done * width) / total
	if filled > width {
		filled = width
	}
	empty := width - filled
	return okTextStyle.Render(strings.Repeat("█", filled)) + subtitleStyle.Render(strings.Repeat("░", empty))
}
