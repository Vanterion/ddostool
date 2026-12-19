// Cr. Vanterion
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"ddostool/internal/stats"
)

const barWidth = 40

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func isTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func barColor(pct float64) string {
	switch {
	case pct < 30:
		return GRN
	case pct < 60:
		return YLW
	case pct < 85:
		return ORG
	default:
		return RED
	}
}

func renderBar(elapsed, total float64) (string, float64) {
	pct := 0.0
	if total > 0 {
		pct = elapsed / total * 100
		if pct > 100 {
			pct = 100
		}
	}
	filled := int(pct / 100 * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	c := barColor(pct)
	return clr(c, strings.Repeat("█", filled)) +
		clr(GRY, strings.Repeat("░", barWidth-filled)), pct
}

func fmtDur(sec float64) string {
	s := int(sec)
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	if s < 3600 {
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh%02dm", s/3600, (s%3600)/60)
}

func fmtRate(n int64, elapsed float64) string {
	if elapsed < 1 {
		elapsed = 1
	}
	r := float64(n) / elapsed
	if r < 1000 {
		return fmt.Sprintf("%.0f/s", r)
	}
	if r < 1e6 {
		return fmt.Sprintf("%.1fk/s", r/1000)
	}
	return fmt.Sprintf("%.1fM/s", r/1e6)
}

func fmtBytes(b int64) string {
	switch {
	case b < 1024:
		return fmt.Sprintf("%d B", b)
	case b < 1048576:
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	case b < 1073741824:
		return fmt.Sprintf("%.2f MB", float64(b)/1048576)
	default:
		return fmt.Sprintf("%.2f GB", float64(b)/1073741824)
	}
}

func buildLineBounded(name string, elapsed, duration float64, st *stats.Job) string {
	bar, pct := renderBar(elapsed, duration)
	c := barColor(pct)
	sent := st.Sent.Load()
	errs := st.Errors.Load()
	bytes := st.Bytes.Load()
	errStr := ""
	if errs > 0 {
		errStr = clr(RED, fmt.Sprintf(" err=%d", errs))
	}
	extra := st.GetExtra()
	extraStr := ""
	if extra != "" {
		extraStr = " " + clr(GRY, extra)
	}
	return fmt.Sprintf("  %s %s %s %s %s %s %s %s %s%s",
		clr(MAG, B+"["+name+"]"),
		clr(GRY, "["+bar+clr(GRY, "]")),
		clr(c, fmt.Sprintf("%5.1f%%", pct)),
		clr(WHT, fmtDur(elapsed)),
		clr(GRY, "/"),
		clr(GRY, fmtDur(duration)),
		clr(GRN, fmt.Sprintf("sent=%d", sent)),
		clr(CYN, fmtRate(sent, elapsed)),
		errStr,
		clr(BLU, fmt.Sprintf(" %s", fmtBytes(bytes)))+extraStr,
	)
}

func buildLineInfinite(name string, elapsed float64, frame int, st *stats.Job) string {
	sp := spinner[frame%len(spinner)]
	sent := st.Sent.Load()
	errs := st.Errors.Load()
	bytes := st.Bytes.Load()
	errStr := ""
	if errs > 0 {
		errStr = clr(RED, fmt.Sprintf(" err=%d", errs))
	}
	extra := st.GetExtra()
	extraStr := ""
	if extra != "" {
		extraStr = " " + clr(GRY, extra)
	}
	return fmt.Sprintf("  %s %s %s %s %s %s %s%s",
		clr(MAG, B+"["+name+"]"),
		clr(CYN, sp),
		clr(WHT, fmtDur(elapsed)),
		clr(GRY, "|"),
		clr(GRN, fmt.Sprintf("sent=%d", sent)),
		clr(CYN, "("+fmtRate(sent, elapsed)+")"),
		errStr,
		clr(BLU, " "+fmtBytes(bytes))+extraStr,
	)
}

func runWithProgress(name string, st *stats.Job, duration int,
	fn func(context.Context, *stats.Job) error) {

	var ctx context.Context
	var cancel context.CancelFunc
	if duration > 0 {
		ctx, cancel = context.WithTimeout(context.Background(),
			time.Duration(duration+5)*time.Second)
	} else {
		ctx, cancel = context.WithCancel(context.Background())
	}
	defer cancel()

	start := time.Now()
	done := make(chan struct{})
	tty := isTTY()
	fmt.Println()

	go func() {
		t := time.NewTicker(1 * time.Second)
		defer t.Stop()
		frame := 0
		for {
			select {
			case <-t.C:
				elapsed := time.Since(start).Seconds()
				var line string
				if duration > 0 {
					line = buildLineBounded(name, elapsed, float64(duration), st)
				} else {
					line = buildLineInfinite(name, elapsed, frame, st)
					frame++
				}
				if tty {
					fmt.Printf("\r%s\033[K", line)
				} else {
					fmt.Println(line)
				}
			case <-done:
				return
			}
		}
	}()

	err := fn(ctx, st)
	close(done)

	if tty {
		fmt.Print("\033[2K\r")
	}

	elapsed := time.Since(start).Seconds()
	if duration > 0 {
		final := buildLineBounded(name, elapsed, float64(duration), st)
		fmt.Println(final + " " + clr(GRN, B+"✓ DONE"))
	} else {
		final := buildLineInfinite(name, elapsed, 0, st)
		fmt.Println(final + " " + clr(YLW, B+"■ STOP"))
	}
	if err != nil {
		fmt.Println("  " + clr(RED, "✗ error: "+err.Error()))
	}
}
