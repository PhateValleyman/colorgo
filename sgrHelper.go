package main

const (
	ansiRed   = "\x1b[1;31m"
	ansiBlue  = "\x1b[1;34m"
	ansiReset = "\x1b[0m"
)

func sgrBoldRed(text string) string {
	return ansiRed + text + ansiReset
}

func sgrBoldBlue(text string) string {
	return ansiBlue + text + ansiReset
}
