package main

const (
	ansiRed     = "\x1b[1;31m"
	ansiGreen   = "\x1b[1;32m"
	ansiYellow  = "\x1b[1;33m"
	ansiBlue    = "\x1b[1;34m"
	ansiMagenta = "\x1b[1;35m"
	ansiCyan    = "\x1b[1;36m"
	ansiReset   = "\x1b[0m"
)

func sgrBoldRed(text string) string     { return ansiRed + text + ansiReset }
func sgrBoldGreen(text string) string   { return ansiGreen + text + ansiReset }
func sgrBoldYellow(text string) string  { return ansiYellow + text + ansiReset }
func sgrBoldBlue(text string) string    { return ansiBlue + text + ansiReset }
func sgrBoldMagenta(text string) string { return ansiMagenta + text + ansiReset }
func sgrBoldCyan(text string) string    { return ansiCyan + text + ansiReset }
