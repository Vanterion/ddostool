// Cr. Vanterion
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ddostool/internal/util"
)

var stdin = bufio.NewScanner(os.Stdin)
var stdinEOF = false

func hasInteractiveTTY() bool {
	if fi, err := os.Stdout.Stat(); err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	if fi, err := os.Stdin.Stat(); err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	return true
}

func ask(label string) string {
	fmt.Print("  " + clr(CYN, "›") + " " + clr(WHT, label))
	if !stdin.Scan() {
		stdinEOF = true
		return ""
	}
	return strings.TrimSpace(stdin.Text())
}

func askInt(label string, def int) int {
	s := ask(label)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func confirm() bool {
	fmt.Println()
	fmt.Print("  " + clr(YLW, "⚠  are you sure? ") + clr(GRY, "[N/y] ") + clr(CYN, "›") + " ")
	if !stdin.Scan() {
		stdinEOF = true
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(stdin.Text()))
	return ans == "y" || ans == "yes"
}

func confirmAuto(args []string) bool {
	if util.HasFlag(args, "--yes") {
		return true
	}
	return confirm()
}

func confirmScreen(mode string, fields [][2]string) bool {
	screenHeader("CONFIRM", mode)
	for _, f := range fields {
		kvRow(f[0]+":", f[1])
	}
	fmt.Println()
	fmt.Println("  " + clr(GRY, "runs forever — Alt+F4 to stop"))
	fmt.Println()
	fmt.Print("  " + clr(YLW, "⚠  are you sure? ") + clr(GRY, "[N/y] ") + clr(CYN, "›") + " ")
	if !stdin.Scan() {
		stdinEOF = true
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(stdin.Text()))
	return ans == "y" || ans == "yes"
}

func waitEnter() {
	if stdinEOF {
		return
	}
	fmt.Println()
	fmt.Print("  " + clr(GRY, "press Enter to return to menu..."))
	if !stdin.Scan() {
		stdinEOF = true
	}
}
