package console

import "github.com/fatih/color"

var (
	InfoNormal = color.New(color.FgWhite).SprintFunc()
	SuccessNormal = color.New(color.FgGreen).SprintFunc()
	WarnNormal = color.New(color.FgYellow).SprintFunc()
	ErrorNormal   = color.New(color.FgRed).SprintFunc()
	TitleNormal  = color.New(color.FgMagenta).SprintFunc()
	InfoBold = color.New(color.FgWhite, color.Bold).SprintFunc()
	SuccessBold = color.New(color.FgGreen, color.Bold).SprintFunc()
	WarnBold = color.New(color.FgYellow, color.Bold).SprintFunc()
	ErrorBold   = color.New(color.FgRed, color.Bold).SprintFunc()
	TitleBold  = color.New(color.FgMagenta, color.Bold).SprintFunc()
)