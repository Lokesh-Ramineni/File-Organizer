package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	purple = lipgloss.Color("#7D56F4")
	green  = lipgloss.Color("#04B575")
	yellow = lipgloss.Color("#F5A623")
	red    = lipgloss.Color("#FF4D4D")
	gray   = lipgloss.Color("#888888")

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(purple).
			Padding(0, 2)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(purple).
			Padding(0, 1)

	labelStyle = lipgloss.NewStyle().Foreground(gray)
)

func Banner() {
	fmt.Println()
	fmt.Println(titleStyle.Render("📁 File Organizer"))
	fmt.Println()
}

func Success(msg string) { fmt.Println(lipgloss.NewStyle().Foreground(green).Render("✔ " + msg)) }
func Warn(msg string)    { fmt.Println(lipgloss.NewStyle().Foreground(yellow).Render("! " + msg)) }
func Error(msg string)   { fmt.Println(lipgloss.NewStyle().Foreground(red).Render("✘ " + msg)) }
func Info(msg string)    { fmt.Println(labelStyle.Render("• " + msg)) }

func Box(lines ...string) {
	fmt.Println(boxStyle.Render(strings.Join(lines, "\n")))
}

func KV(key, value string) string {
	return labelStyle.Render(fmt.Sprintf("%-10s", key)) + value
}
