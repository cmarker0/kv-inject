package main

import (
	"os"

	"golang.org/x/term"
)

// ANSI color codes for terminal output
const (
	// Reset
	ColorReset = "\033[0m"

	// Regular colors
	ColorBlack   = "\033[30m"
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorWhite   = "\033[37m"

	// Bold colors
	ColorBoldBlack   = "\033[1;30m"
	ColorBoldRed     = "\033[1;31m"
	ColorBoldGreen   = "\033[1;32m"
	ColorBoldYellow  = "\033[1;33m"
	ColorBoldBlue    = "\033[1;34m"
	ColorBoldMagenta = "\033[1;35m"
	ColorBoldCyan    = "\033[1;36m"
	ColorBoldWhite   = "\033[1;37m"

	// Background colors
	ColorBgBlack   = "\033[40m"
	ColorBgRed     = "\033[41m"
	ColorBgGreen   = "\033[42m"
	ColorBgYellow  = "\033[43m"
	ColorBgBlue    = "\033[44m"
	ColorBgMagenta = "\033[45m"
	ColorBgCyan    = "\033[46m"
	ColorBgWhite   = "\033[47m"
)

// Global flag to control color output
var colorsEnabled = true

// InitColors determines if colors should be enabled based on terminal detection
func InitColors() {
	colorsEnabled = term.IsTerminal(int(os.Stdout.Fd()))
}

// Colorize wraps text with color codes (only if colors are enabled)
func Colorize(color, text string) string {
	if !colorsEnabled {
		return text
	}
	return color + text + ColorReset
}

// Helper functions for common color use cases
func Red(text string) string {
	return Colorize(ColorRed, text)
}

func Green(text string) string {
	return Colorize(ColorGreen, text)
}

func Yellow(text string) string {
	return Colorize(ColorYellow, text)
}

func Blue(text string) string {
	return Colorize(ColorBlue, text)
}

func Cyan(text string) string {
	return Colorize(ColorCyan, text)
}

func Bold(text string) string {
	return Colorize(ColorBoldWhite, text)
}

func BoldGreen(text string) string {
	return Colorize(ColorBoldGreen, text)
}

func BoldRed(text string) string {
	return Colorize(ColorBoldRed, text)
}

func BoldYellow(text string) string {
	return Colorize(ColorBoldYellow, text)
}

func BoldBlue(text string) string {
	return Colorize(ColorBoldBlue, text)
}
