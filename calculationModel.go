package main

import (
	"fmt"
	"math"
	"strconv"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
)

var (
	agencyRentCutRatio     float64 = 0.1
	maintainanceRatio      float64 = 0.1
	yearlyTaxFreeAllowance float64 = 1000
)

type CalculationModel struct {
	message  string
	viewport viewport.Model
	inputs   *[]textinput.Model
}

func (calculationModel *CalculationModel) Init() tea.Cmd {
	return nil
}

func (calculationModel *CalculationModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case quitShortcut, escape:
			return calculationModel, tea.Quit
		}
	}
	var cmd tea.Cmd
	calculationModel.viewport, cmd = calculationModel.viewport.Update(msg)
	return calculationModel, cmd

}

func (calculationModel *CalculationModel) View() tea.View {
	const glamourGutter = 3

	calculationModel.viewport.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		PaddingRight(2)

	glamourRenderWidth := calculationModel.viewport.Width() - calculationModel.viewport.Style.GetHorizontalFrameSize() - glamourGutter

	style := styles.DarkStyleConfig
	renderer, _ := glamour.NewTermRenderer(
		glamour.WithStyles(style),
		glamour.WithWordWrap(glamourRenderWidth),
	)

	inputs := *calculationModel.inputs
	housePrice, view, shouldReturn := parseInputStringToFloat(inputs[0], "House Price")
	if shouldReturn {
		return view
	}

	deposit, view, shouldReturn := parseInputStringToFloat(inputs[1], "Deposit")
	if shouldReturn {
		return view
	}

	loanAmount := housePrice - deposit

	interestRate, view, shouldReturn := parseInputStringToFloat(inputs[2], "Interest Rate")
	if shouldReturn {
		return view
	}

	termLength, view, shouldReturn := parseInputStringToFloat(inputs[3], "Term Length")
	if shouldReturn {
		return view
	}

	monthlyExpectedRent, view, shouldReturn := parseInputStringToFloat(inputs[4], "Monthly Expected Rent")
	if shouldReturn {
		return view
	}

	yearlyGroundRentAndServiceCharge, view, shouldReturn := parseInputStringToFloat(inputs[5], "Yearly Ground Rent and Service Charge")
	if shouldReturn {
		return view
	}

	incomeTaxPercentage, view, shouldReturn := parseInputStringToFloat(inputs[6], "Income Tax Percentage")
	if shouldReturn {
		return view
	}

	var r float64 = interestRate / (100 * 12)
	var n float64 = termLength * 12
	var monthlyMortgage float64 = (loanAmount * r * math.Pow((1+r), n)) / (math.Pow((1+r), n) - 1)
	var yearlyExpectedRent float64 = monthlyExpectedRent * 12
	var taxableIncome float64 = yearlyExpectedRent - yearlyTaxFreeAllowance - yearlyGroundRentAndServiceCharge - ((yearlyExpectedRent * maintainanceRatio) / 2) - (yearlyExpectedRent * agencyRentCutRatio)
	var tax float64 = taxableIncome * (incomeTaxPercentage / 100)
	var netYearlyIncome float64 = yearlyExpectedRent - yearlyGroundRentAndServiceCharge - (yearlyExpectedRent * maintainanceRatio) - (yearlyExpectedRent * agencyRentCutRatio) - tax
	var netMonthlyIncome float64 = netYearlyIncome / 12
	var monthlyProfit = netMonthlyIncome - monthlyMortgage

	content := fmt.Sprintf(
		`
# Mortgage Calculations
## Loan Amount:
%.2f
## Monthly Mortgage:
%.2f
## Net Monthly Income:
%.2f
## Monthly Profit:
%.2f
`, loanAmount, monthlyMortgage, netMonthlyIncome, monthlyProfit)
	renderedString, _ := renderer.Render(content)

	calculationModel.viewport.SetContent(renderedString)

	return tea.NewView(calculationModel.viewport.View() + helpStyleRenderer("\n\nPress ^+c to exit"))
}

func parseInputStringToFloat(inputs textinput.Model, errorSuffix string) (float64, tea.View, bool) {
	value, err := strconv.ParseFloat(inputs.Value(), 64)
	if err != nil {
		fmt.Println("Error:", err)
		return 0, tea.NewView("Invalid " + errorSuffix), true
	}
	return value, tea.View{}, false
}
