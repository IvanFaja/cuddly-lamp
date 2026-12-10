package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
)

type focusPane int

const (
	focusList focusPane = iota
	focusHeader
	focusBody
)

func (f focusPane) next() focusPane { return (f + 1) % 3 }
func (f focusPane) prev() focusPane { return (f + 2) % 3 }

// GlobalKeyMap defines global commands and implements help.KeyMap.
type GlobalKeyMap struct {
	NextPane key.Binding
	PrevPane key.Binding
	Execute  key.Binding
	Navigate key.Binding
	Help     key.Binding
	Quit     key.Binding
}

func NewGlobalKeyMap() GlobalKeyMap {
	return GlobalKeyMap{
		NextPane: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next pane"),
		),
		PrevPane: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "prev pane"),
		),
		Execute: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "run request"),
		),
		Navigate: key.NewBinding(
			key.WithKeys("up", "down", "k", "j"),
			key.WithHelp("↑/↓", "scroll"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "more commands"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
	}
}

// ShortHelp returns bindings shown in the single-line global footer bar.
func (k GlobalKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.NextPane, k.Execute, k.Navigate, k.Help, k.Quit}
}

// FullHelp returns columns of bindings shown when the user presses '?'.
func (k GlobalKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.NextPane, k.PrevPane},
		{k.Execute, k.Navigate},
		{k.Help, k.Quit},
	}
}

// expandedHelpKeyMap combines global commands with all list.Model commands.
type expandedHelpKeyMap struct {
	global GlobalKeyMap
	list   list.KeyMap
}

func (e expandedHelpKeyMap) ShortHelp() []key.Binding {
	return e.global.ShortHelp()
}

func (e expandedHelpKeyMap) FullHelp() [][]key.Binding {
	cols := make([][]key.Binding, 0, len(e.global.FullHelp())+3)
	cols = append(cols, e.global.FullHelp()...)

	listColumns := [][]key.Binding{
		{e.list.CursorUp, e.list.CursorDown, e.list.GoToStart, e.list.GoToEnd},
		{e.list.PrevPage, e.list.NextPage, e.list.Filter, e.list.ClearFilter},
		{e.list.AcceptWhileFiltering, e.list.CancelWhileFiltering},
	}

	for _, col := range listColumns {
		var enabled []key.Binding
		for _, b := range col {
			if b.Enabled() {
				enabled = append(enabled, b)
			}
		}
		if len(enabled) > 0 {
			cols = append(cols, enabled)
		}
	}

	return cols
}

var docStyle = lipgloss.NewStyle().Margin(1, 2)
var barTitleStyle = lipgloss.NewStyle().Padding(0, 1).Bold(true)
var activeBarTitleStyle = lipgloss.NewStyle().Padding(0, 1).Bold(true).Foreground(lipgloss.Color("212"))
var barInfoStyle = lipgloss.NewStyle().Padding(0, 1)
var spinnerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
var globalMenuStyle = lipgloss.NewStyle().Padding(0, 1)
var errorBodyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
var errorDetailStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))

type Request struct {
	Title string
	Name  string
}

type Response struct {
	Status  int
	Headers map[string]string
	Data    []byte
	Err     error
}
type Flow struct {
	Req Request
	Res Response
}

type responseMsg struct {
	Id       int
	response Response
}

type panelBar struct {
	topBar string
}

func (f Flow) OK() bool {
	return f.Res.Err == nil && f.Res.Status >= 200 && f.Res.Status < 300
}

func makePanelBar(title string, focused bool, loading bool, sp spinner.Model, vp viewport.Model, width int) panelBar {
	prefix := " "
	style := barTitleStyle
	if focused {
		prefix = "▸"
		style = activeBarTitleStyle
	}

	spinnerWidth := max(1, lipgloss.Width(sp.View()))
	spinnerSlot := strings.Repeat(" ", spinnerWidth)
	if loading {
		spinnerSlot = spinnerStyle.Render(sp.View())
	}

	titlePart := style.Render(fmt.Sprintf("%s %s", prefix, title))
	left := lipgloss.JoinHorizontal(lipgloss.Center, spinnerSlot, " ", titlePart)

	scrollText := fmt.Sprintf("%3.f%%:%3.f%%", vp.ScrollPercent()*100, vp.HorizontalScrollPercent()*100)
	right := barInfoStyle.Render(scrollText)

	fillWidth := max(0, width-lipgloss.Width(left)-lipgloss.Width(right))
	middle := strings.Repeat("─", fillWidth)

	return panelBar{
		topBar: lipgloss.JoinHorizontal(lipgloss.Center, left, middle, right),
	}
}

type layout struct {
	listX, listY          int
	listWidth, listHeight int

	rightX, panelWidth int

	headerBarY, headerVPY, headerVPH int
	bodyBarY, bodyVPY, bodyVPH       int

	menuX, menuY, menuWidth int
}

func computeLayout(totalW, totalH int, helpHeight int) layout {
	const (
		gap      = 2
		minListW = 22
		maxListW = 34
		barH     = 1
	)

	w := max(60, totalW)
	h := max(12, totalH)

	menuH := max(1, helpHeight)
	contentH := max(6, h-menuH-1)

	listWidth := min(maxListW, max(minListW, w/4))
	rightX := listWidth + gap
	panelWidth := max(20, w-rightX)

	headerBlockH := max(barH+1, (contentH*2)/5)
	bodyBlockH := max(barH+1, contentH-headerBlockH)

	headerBarY := 0
	headerVPY := headerBarY + barH
	headerVPH := max(1, headerBlockH-barH)

	bodyBarY := headerBlockH
	bodyVPY := bodyBarY + barH
	bodyVPH := max(1, bodyBlockH-barH)

	return layout{
		listX:      0,
		listY:      0,
		listWidth:  listWidth,
		listHeight: contentH,
		rightX:     rightX,
		panelWidth: panelWidth,
		headerBarY: headerBarY,
		headerVPY:  headerVPY,
		headerVPH:  headerVPH,
		bodyBarY:   bodyBarY,
		bodyVPY:    bodyVPY,
		bodyVPH:    bodyVPH,
		menuX:      0,
		menuY:      contentH,
		menuWidth:  w,
	}
}

func formatError(res Response) string {
	var parts []string
	parts = append(parts, errorBodyStyle.Render("Error"))
	if res.Status != 0 {
		parts = append(parts, errorDetailStyle.Render(fmt.Sprintf("Status: %d", res.Status)))
	}
	parts = append(parts, errorDetailStyle.Render(res.Err.Error()))
	if len(res.Data) > 0 {
		parts = append(parts, "", formatBody(res.Data))
	}
	return strings.Join(parts, "\n")
}

type model struct {
	width              int
	height             int
	ready              bool
	loading            bool
	focus              focusPane
	keys               GlobalKeyMap
	help               help.Model
	data               []Flow
	requestList        list.Model
	spinner            spinner.Model
	responseBodyView   viewport.Model
	responseHeaderView viewport.Model
	executor           Executor
}

type Executor func(id int) Response

func configureRequestList(l *list.Model) {
	l.Title = "Requests"
	l.SetShowHelp(false)
}

func NewModel(data []Flow, executor Executor) model {
	items := make([]list.Item, len(data))
	for n, r := range data {
		items[n] = item{id: n, title: r.Req.Title, desc: r.Req.Name}
	}

	keys := NewGlobalKeyMap()
	h := help.New()
	h.ShowAll = false

	l := list.New(items, list.NewDefaultDelegate(), 26, 15)
	configureRequestList(&l)

	return model{
		data:        data,
		focus:       focusList,
		keys:        keys,
		help:        h,
		requestList: l,
		spinner:     spinner.New(spinner.WithSpinner(spinner.Dot)),
		executor:    executor,
	}
}

func (m model) activeHelpKeyMap() help.KeyMap {
	if m.help.ShowAll {
		return expandedHelpKeyMap{
			global: m.keys,
			list:   m.requestList.KeyMap,
		}
	}
	return m.keys
}

func (m *model) currentHelpHeight() int {
	rendered := m.help.View(m.activeHelpKeyMap())
	return max(1, lipgloss.Height(rendered))
}

func (m *model) applyLayout() {
	if !m.ready {
		return
	}
	m.help.SetWidth(m.width)
	l := computeLayout(m.width, m.height, m.currentHelpHeight())
	m.requestList.SetSize(l.listWidth, l.listHeight)
	m.responseHeaderView.SetWidth(l.panelWidth)
	m.responseHeaderView.SetHeight(l.headerVPH)
	m.responseBodyView.SetWidth(l.panelWidth)
	m.responseBodyView.SetHeight(l.bodyVPH)
}

type item struct {
	id          int
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

func (m model) Init() tea.Cmd {
	return nil
}

func formatHeaders(m map[string]string) string {
	var sb strings.Builder
	for k, v := range m {
		fmt.Fprintf(&sb, "%s: %s\n", k, v)
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

func formatBody(raw []byte) string {
	var prettyJSON bytes.Buffer
	err := json.Indent(&prettyJSON, raw, "", "  ")
	if err != nil {
		return string(raw)
	}
	return renderHighlighted(prettyJSON.String(), "json")
}

func renderHighlighted(payload, lang string) string {
	markdownBlock := fmt.Sprintf("```%s\n%s\n```", lang, payload)

	out, err := glamour.Render(markdownBlock, "dark")
	if err != nil {
		return payload
	}

	return strings.TrimSpace(out)
}

func defaultGutter(info viewport.GutterContext) string {
	if info.Soft {
		return "     │ "
	}
	if info.Index >= info.TotalLines {
		return "   ~ │ "
	}
	return fmt.Sprintf("%4d │ ", info.Index+1)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.SetWidth(m.width)
		l := computeLayout(m.width, m.height, m.currentHelpHeight())

		if !m.ready {
			m.requestList = list.New(m.requestList.Items(), list.NewDefaultDelegate(), l.listWidth, l.listHeight)
			configureRequestList(&m.requestList)

			m.responseHeaderView = viewport.New(viewport.WithWidth(l.panelWidth), viewport.WithHeight(l.headerVPH))
			m.responseHeaderView.LeftGutterFunc = defaultGutter
			m.responseHeaderView.SetContent("")

			m.responseBodyView = viewport.New(viewport.WithWidth(l.panelWidth), viewport.WithHeight(l.bodyVPH))
			m.responseBodyView.LeftGutterFunc = defaultGutter
			m.responseBodyView.SetContent("")

			m.ready = true
		} else {
			m.applyLayout()
		}

	case tea.KeyMsg:
		isFiltering := m.focus == focusList && m.requestList.FilterState() == list.Filtering

		if !isFiltering {
			switch {
			case key.Matches(msg, m.keys.Quit):
				return m, tea.Quit

			case key.Matches(msg, m.keys.Help):
				m.help.ShowAll = !m.help.ShowAll
				m.applyLayout()
				return m, nil

			case key.Matches(msg, m.keys.NextPane):
				m.focus = m.focus.next()
				return m, nil

			case key.Matches(msg, m.keys.PrevPane):
				m.focus = m.focus.prev()
				return m, nil

			case key.Matches(msg, m.keys.Execute):
				if m.focus == focusList && !m.loading {
					i, ok := m.requestList.SelectedItem().(item)
					if ok {
						m.loading = true
						execCmd := func() tea.Msg {
							data := m.executor(i.id)
							return responseMsg{Id: i.id, response: data}
						}
						return m, tea.Batch(m.spinner.Tick, execCmd)
					}
				}
				return m, nil
			}
		}

	case responseMsg:
		m.loading = false

		if msg.Id >= 0 && msg.Id < len(m.data) {
			m.data[msg.Id].Res = msg.response
		}

		if msg.response.Err != nil {
			m.responseBodyView.SetContent(formatError(msg.response))
		} else {
			m.responseBodyView.SetContent(formatBody(msg.response.Data))
		}
		m.responseHeaderView.SetContent(formatHeaders(msg.response.Headers))
		m.responseHeaderView.GotoTop()
		m.responseBodyView.GotoTop()
	}

	if m.loading {
		var spCmd tea.Cmd
		m.spinner, spCmd = m.spinner.Update(msg)
		if spCmd != nil {
			cmds = append(cmds, spCmd)
		}
	}

	var paneCmd tea.Cmd
	switch m.focus {
	case focusList:
		m.requestList, paneCmd = m.requestList.Update(msg)
	case focusHeader:
		m.responseHeaderView, paneCmd = m.responseHeaderView.Update(msg)
	case focusBody:
		m.responseBodyView, paneCmd = m.responseBodyView.Update(msg)
	}
	if paneCmd != nil {
		cmds = append(cmds, paneCmd)
	}

	return m, tea.Batch(cmds...)
}

func (m model) RenderRequestList() tea.View {
	v := tea.NewView(docStyle.Render(m.requestList.View()))
	return v
}

func (m model) View() tea.View {
	l := computeLayout(m.width, m.height, m.currentHelpHeight())

	listTitlePrefix := "  "
	if m.focus == focusList {
		listTitlePrefix = "▸ "
	}
	m.requestList.Title = listTitlePrefix + "Requests"
	listContent := lipgloss.NewStyle().
		Width(l.listWidth).
		MaxWidth(l.listWidth).
		Render(m.requestList.View())

	headerBar := makePanelBar("Response Header", m.focus == focusHeader, m.loading, m.spinner, m.responseHeaderView, l.panelWidth)
	bodyBar := makePanelBar("Response Body", m.focus == focusBody, m.loading, m.spinner, m.responseBodyView, l.panelWidth)

	divider := strings.Repeat("─", l.menuWidth)
	helpContent := globalMenuStyle.Render(m.help.View(m.activeHelpKeyMap()))
	globalMenu := lipgloss.JoinVertical(lipgloss.Left, divider, helpContent)

	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(listContent).X(l.listX).Y(l.listY).Z(0),

		lipgloss.NewLayer(headerBar.topBar).X(l.rightX).Y(l.headerBarY).Z(0),
		lipgloss.NewLayer(m.responseHeaderView.View()).X(l.rightX).Y(l.headerVPY).Z(0),

		lipgloss.NewLayer(bodyBar.topBar).X(l.rightX).Y(l.bodyBarY).Z(0),
		lipgloss.NewLayer(m.responseBodyView.View()).X(l.rightX).Y(l.bodyVPY).Z(0),

		lipgloss.NewLayer(globalMenu).X(l.menuX).Y(l.menuY).Z(1),
	}

	v := tea.NewView(lipgloss.NewCompositor(layers...).Render())
	v.AltScreen = true
	return v
}
