// Cr. Vanterion
package main

import (
	"fmt"

	"ddostool/internal/preset"
)

const (
	R   = "\033[0m"
	B   = "\033[1m"
	RED = "\033[38;5;196m"
	ORG = "\033[38;5;208m"
	YLW = "\033[38;5;220m"
	GRN = "\033[38;5;46m"
	CYN = "\033[38;5;51m"
	BLU = "\033[38;5;75m"
	MAG = "\033[38;5;201m"
	GRY = "\033[38;5;245m"
	WHT = "\033[38;5;255m"
)

func clr(c, s string) string { return c + s + R }

func clearScreen() {
	if !isTTY() {
		return
	}
	fmt.Print("\033[2J\033[H")
}

func banner() {
	fmt.Println()
	fmt.Println(clr(CYN, "  ╔══════════════════════════════════════════════════════════╗"))
	fmt.Println(clr(CYN, "  ║") + clr(WHT, B+"   ██████╗ ██████╗  ██████╗ ███████╗████████╗ ██████╗  ") + clr(CYN, "║"))
	fmt.Println(clr(CYN, "  ║") + clr(RED, B+"   ██╔══██╗██╔══██╗██╔═══██╗██╔════╝╚══██╔══╝██╔═══██╗ ") + clr(CYN, "║"))
	fmt.Println(clr(CYN, "  ║") + clr(ORG, B+"   ██║  ██║██║  ██║██║   ██║███████╗   ██║   ██║   ██║ ") + clr(CYN, "║"))
	fmt.Println(clr(CYN, "  ║") + clr(YLW, B+"   ██║  ██║██║  ██║██║   ██║╚════██║   ██║   ██║   ██║ ") + clr(CYN, "║"))
	fmt.Println(clr(CYN, "  ║") + clr(GRN, B+"   ██████╔╝██████╔╝╚██████╔╝███████║   ██║   ╚██████╔╝ ") + clr(CYN, "║"))
	fmt.Println(clr(CYN, "  ║") + clr(GRY, "           terminal multi-tool | v1.0 | Cr. Vanterion  ") + clr(CYN, "║"))
	fmt.Println(clr(CYN, "  ╚══════════════════════════════════════════════════════════╝"))
	fmt.Println()
}

func modeLine() {
	p := preset.Current
	fmt.Printf("  %s %s %s\n\n",
		clr(GRY, "preset:"), clr(CYN, B+p.Name),
		clr(GRY, fmt.Sprintf("(threads=%d batch=%d sndbuf=%dMB payload=%dB)",
			p.Threads, p.Batch, p.Sndbuf>>20, p.PayloadSize)))
}

func step(n int, title string) {
	fmt.Printf("  %s %s\n\n", clr(CYN, fmt.Sprintf("▸ [%d]", n)), clr(WHT, B+title))
}
