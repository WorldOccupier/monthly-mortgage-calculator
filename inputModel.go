package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	focusedStyleColor = lipgloss.Color("205")
	focusedStyle      = lipgloss.NewStyle().Foreground(focusedStyleColor)
	blurredStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	blurredText       = lipgloss.NewStyle().Foreground(lipgloss.Color("#dddddd"))
	errorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	infoStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#fbff00"))

	focusedButton = lipgloss.NewStyle().Foreground(lipgloss.Color("#0cce2c")).Render("[ Submit ]")
	blurredButton = fmt.Sprintf("[ %s ]", blurredStyle.Render("Submit"))

	quitShortcut = "ctrl+c"
	escape       = "esc"
	tab          = "tab"
	reverseTab   = "shift+tab"
	enter        = "enter"
	up           = "up"
	down         = "down"
)

type InputModel struct {
	focusIndex   int
	inputs       []textinput.Model
	cursorMode   cursor.Mode
	quitting     bool
	errorMessage string
	infoMessage  string
	submitted    bool
}

func (inputModel *InputModel) initialModel() {
	for i := range inputModel.inputs {
		t := textinput.New()
		s := getInitStyle(&t)
		t.SetStyles(s)

		setInputSpecificsBasedOnIndex(i, &t)

		const charLimit = 50
		t.CharLimit = charLimit
		t.SetWidth(charLimit)
		inputModel.inputs[i] = t
	}
}

func setInputSpecificsBasedOnIndex(i int, t *textinput.Model) {
	switch i {
	case 0:
		t.Placeholder = "HousePrice"
		t.Focus()
	case 1:
		t.Placeholder = "Deposit"
	case 2:
		t.Placeholder = "Interest Rate"
	case 3:
		t.Placeholder = "Term length"
	case 4:
		t.Placeholder = "Expected Monthly Rent"
	case 5:
		t.Placeholder = "Yearly Ground Rent and Service Charge"
	case 6:
		t.Placeholder = "Tax Percentage"
	}
}

func getInitStyle(t *textinput.Model) textinput.Styles {
	s := t.Styles()
	s.Cursor.Color = focusedStyleColor
	s.Focused.Prompt = focusedStyle
	s.Focused.Text = focusedStyle
	s.Blurred.Prompt = blurredStyle
	s.Blurred.Text = blurredText
	return s
}

func (inputModel *InputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (inputModel *InputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		returnModel, cmd, shouldReturn := inputModel.handleKeyPress(msg)
		if shouldReturn {
			return returnModel, cmd
		}
	}

	cmds := make([]tea.Cmd, inputsCount)
	inputModel.updateInputs(cmds, msg)

	return inputModel, tea.Batch(cmds...)
}

func (inputModel *InputModel) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
	switch msg.String() {
	case quitShortcut, escape:
		inputModel.quitting = true
		return inputModel, tea.Quit, true

	case tab, reverseTab, enter, up, down:
		s := msg.String()

		if s == enter {
			if inputModel.focusIndex == len(inputModel.inputs) {
				hasEmptyValues := inputModel.anyInputsHaveEmptyValue()
				if hasEmptyValues {
					time.Sleep(time.Millisecond / 750)
					inputModel.infoMessage = infoStyle.Render("Please fill all fields before submitting")
					return inputModel, tea.Quit, true
				} else {
					inputModel.infoMessage = ""
					inputModel.submitted = true
					return inputModel, tea.ClearScreen, true
				}

			}
		}

		if inputModel.focusIndex != len(inputModel.inputs) {
			shouldQuit := inputModel.validateInputAndReturnShouldQuitDecision()
			if shouldQuit {
				return inputModel, tea.Quit, true
			}
		}

		if s == up || s == reverseTab {
			inputModel.focusIndex--
		} else {
			inputModel.focusIndex++
		}

		if inputModel.focusIndex > len(inputModel.inputs) {
			inputModel.focusIndex = 0
		} else if inputModel.focusIndex < 0 {
			inputModel.focusIndex = len(inputModel.inputs)
		}

		cmds := make([]tea.Cmd, inputsCount)
		inputModel.handleInputsFocus(cmds)

		return inputModel, tea.Batch(cmds...), true
	}

	return nil, nil, false
}

func (inputModel *InputModel) anyInputsHaveEmptyValue() bool {
	var hasEmptyValues bool = false
	for _, input := range inputModel.inputs {
		if input.Value() == "" {
			hasEmptyValues = true
			break
		}
	}
	return hasEmptyValues
}

func (inputModel *InputModel) handleInputsFocus(cmds []tea.Cmd) {
	for i := 0; i <= len(inputModel.inputs)-1; i++ {
		if i == inputModel.focusIndex {

			cmds[i] = inputModel.inputs[i].Focus()
			continue
		}

		inputModel.inputs[i].Blur()
	}
}

func (inputModel *InputModel) validateInputAndReturnShouldQuitDecision() bool {
	var inputValidationRegex = regexp.MustCompile(`^[0-9.]+$`)
	inputValidated := inputValidationRegex.MatchString(inputModel.inputs[inputModel.focusIndex].Value())

	if !inputValidated {
		inputModel.errorMessage = errorStyle.Render("❌ Invalid inputs")
		return true
	}
	return false
}

func (inputModel *InputModel) updateInputs(cmds []tea.Cmd, msg tea.Msg) {
	for i := range inputModel.inputs {
		inputModel.inputs[i], cmds[i] = inputModel.inputs[i].Update(msg)
	}
}

func (inputModel *InputModel) View() tea.View {
	var b strings.Builder

	for i := range inputModel.inputs {
		b.WriteString(inputModel.inputs[i].View())
		if i < len(inputModel.inputs)-1 {
			b.WriteRune('\n')
		}
	}

	if inputModel.quitting {
		b.WriteRune('\n')
	}

	button := &blurredButton
	if inputModel.focusIndex == len(inputModel.inputs) {
		button = &focusedButton
	}
	fmt.Fprintf(&b, "\n\n%s\n\n", *button)

	if inputModel.errorMessage != "" {
		fmt.Fprintf(&b, "%s\n", inputModel.errorMessage)
	}

	if inputModel.infoMessage != "" {
		fmt.Fprintf(&b, "%s\n", inputModel.infoMessage)
	}

	fmt.Fprintf(&b, "%s\n", helpStyleRenderer("Press ^+c to exit"))

	v := tea.NewView(b.String())
	return v
}
