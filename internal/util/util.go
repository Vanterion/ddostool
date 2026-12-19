// Cr. Vanterion
package util

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func LoadLines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	seen := map[string]struct{}{}
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 64*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		out = append(out, line)
	}
	return out
}

func ArgFlag(args []string, name, def string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return def
}

func ArgInt(args []string, name string, def int) int {
	v := ArgFlag(args, name, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func HasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func flagTakesValue(a string) bool {
	switch a {
	case "--mode", "--dur", "--proxies", "--count", "--out",
		"--threads", "--streams", "--reflectors", "--vector":
		return true
	}
	return false
}

func Positional(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			if flagTakesValue(a) {
				i++
			}
			continue
		}
		out = append(out, a)
	}
	return out
}
