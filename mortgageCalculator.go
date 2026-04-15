package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	inputsCount       = 7
	helpStyleRenderer = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render
)

type Model struct {
	inputModel       *InputModel
	calculationModel *CalculationModel
}

func initialModel() *Model {
	v := viewport.New()
	v.SetWidth(50)
	v.SetHeight(21)
	inputs := make([]textinput.Model, inputsCount)
	inputModel := &InputModel{
		inputs: inputs,
	}
	m := Model{
		inputModel: inputModel,
		calculationModel: &CalculationModel{
			viewport: v,
			inputs:   &inputs,
		},
	}

	m.inputModel.initialModel()

	return &m
}

func (m *Model) Init() tea.Cmd {
	return m.inputModel.Init()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.inputModel.submitted {
		_, cmd := m.calculationModel.Update(msg)
		return m, cmd
	}

	_, cmd := m.inputModel.Update(msg)
	return m, cmd
}

func (m *Model) View() tea.View {
	if m.inputModel.submitted {
		return m.calculationModel.View()
	}

	return m.inputModel.View()
}

func main() {
	if _, err := tea.NewProgram(initialModel()).Run(); err != nil {
		fmt.Printf("could not start program: %s\n", err)
		os.Exit(1)
	}
}
