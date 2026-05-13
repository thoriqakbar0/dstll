package ui

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/quick"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	m.message = ""

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.handleKey(msg, &cmds) {
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.handleWindowSize(msg)
	case hideHelpMsg:
		m.showHelp = false
	case FileRead:
		m.handleFileRead(msg)
	case FileResultsReceivedMsg:
		m.handleFileResults(msg)
	}

	var cmd tea.Cmd
	switch m.activePane {
	case fileExplorerPane:
		m.filepicker, cmd = m.filepicker.Update(msg)
		cmds = append(cmds, cmd)
		if m.filepicker.CanSelect(m.filepicker.Current) {
			m.selectedFile = m.filepicker.Current
			resultFromCache, ok := m.resultsCache[m.filepicker.Current]
			if !ok {
				cmds = append(cmds, getFileResults(m.filepicker.Current))
			} else {
				m.resultVP.SetContent(resultFromCache)
			}
		} else {
			m.resultVP.SetContent(unsupportedFileStyle.Render(m.unsupportedFileMsg))
		}
	case resultPane:
		m.resultVP, cmd = m.resultVP.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) handleKey(msg tea.KeyMsg, cmds *[]tea.Cmd) bool {
	switch msg.String() {
	case "ctrl+c", "q":
		return true
	case "tab", "shift+tab":
		m.toggleActivePane()
	case "v", " ":
		m.openSelectedFile(cmds)
	}
	return false
}

func (m *Model) toggleActivePane() {
	if m.activePane == fileExplorerPane {
		m.activePane = resultPane
		return
	}
	m.activePane = fileExplorerPane
	m.resultVP.GotoTop()
}

func (m *Model) openSelectedFile(cmds *[]tea.Cmd) {
	if len(m.config.ViewFileCmd) == 0 {
		m.message = "you haven't configured view_file_command, run dstll -help to learn more"
		return
	}
	if m.activePane == fileExplorerPane && m.filepicker.IsCurrentAFile {
		*cmds = append(*cmds, openFile(m.filepicker.Current, m.config.ViewFileCmd))
	}
}

func (m *Model) handleWindowSize(msg tea.WindowSizeMsg) {
	m.terminalWidth = msg.Width
	m.terminalHeight = msg.Height
	m.filepicker.Height = msg.Height - 8

	if !m.resultVPReady {
		m.resultVP = viewport.New(msg.Width-m.fileExplorerPaneWidth-10, msg.Height-8)
		m.resultVPReady = true
		return
	}
	m.resultVP.Width = msg.Width - m.fileExplorerPaneWidth - 10
	m.resultVP.Height = msg.Height - 8
}

func (m *Model) handleFileRead(msg FileRead) {
	if msg.err != nil {
		m.message = msg.err.Error()
		return
	}
	m.resultVP.SetContent(msg.contents)
}

func (m *Model) handleFileResults(msg FileResultsReceivedMsg) {
	if msg.result.Err != nil {
		m.message = msg.result.Err.Error()
		return
	}
	if len(msg.result.Results) == 0 {
		m.cacheResult(msg.result.FPath, m.noConstructsMsg)
		return
	}
	m.cacheResult(msg.result.FPath, renderResult(msg))
}

func (m *Model) cacheResult(path string, contents string) {
	m.resultVP.SetContent(contents)
	m.resultsCache[path] = contents
}

func renderResult(msg FileResultsReceivedMsg) string {
	var s strings.Builder
	s.WriteString("👉 " + filePathStyleTUI.Render(msg.result.FPath) + "\n\n")
	for _, elem := range msg.result.Results {
		s.WriteString(renderResultElement(elem, msg.result.FPath))
		s.WriteString("\n\n")
	}
	return s.String()
}

func renderResultElement(elem string, filePath string) string {
	var b bytes.Buffer
	err := quick.Highlight(&b, elem, filePath, "terminal16m", "xcode-dark")
	if err != nil {
		return tsElementStyle.Render(elem)
	}
	return b.String()
}
