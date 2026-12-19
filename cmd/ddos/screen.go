// Cr. Vanterion
package main

import (
	"fmt"
	"strings"
)

const boxW = 60

func center(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	pad := w - len(s)
	left := pad / 2
	right := pad - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func boxTop()    { fmt.Println(clr(CYN, "  ╔"+strings.Repeat("═", boxW)+"╗")) }
func boxMid()    { fmt.Println(clr(CYN, "  ╠"+strings.Repeat("═", boxW)+"╣")) }
func boxBottom() { fmt.Println(clr(CYN, "  ╚"+strings.Repeat("═", boxW)+"╝")) }

func boxTitle(s string) {
	fmt.Println(clr(CYN, "  ║") + clr(WHT, B+center(s, boxW)) + clr(CYN, "║"))
}

func boxSub(s string) {
	fmt.Println(clr(CYN, "  ║") + clr(GRY, center(s, boxW)) + clr(CYN, "║"))
}

func boxRow(s string) {
	if len(s) > boxW {
		s = s[:boxW]
	}
	for len(s) < boxW {
		s += " "
	}
	fmt.Println(clr(CYN, "  ║") + clr(WHT, s) + clr(CYN, "║"))
}

func screenHeader(title, subtitle string) {
	clearScreen()
	fmt.Println()
	boxTop()
	boxTitle(title)
	if subtitle != "" {
		boxMid()
		boxSub(subtitle)
	}
	boxBottom()
	fmt.Println()
}

func screenBackHint() {
	fmt.Println(clr(GRY, "  (empty = back)"))
	fmt.Println()
}

func kvRow(key, value string) {
	fmt.Printf("  %s %s\n", clr(GRY, fmt.Sprintf("%-10s", key)), clr(WHT, value))
}
