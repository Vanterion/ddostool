// Cr. Vanterion
package harvest

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ddostool/internal/stats"
)

var sources = []string{
	"https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/http.txt",
	"https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks4.txt",
	"https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks5.txt",
	"https://raw.githubusercontent.com/monosans/proxy-list/main/proxies/all.txt",
	"https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/all/data.txt",
	"https://raw.githubusercontent.com/officialputuid/KangProxy/KangProxy/http/http.txt",
	"https://raw.githubusercontent.com/officialputuid/KangProxy/KangProxy/socks4/socks4.txt",
	"https://raw.githubusercontent.com/officialputuid/KangProxy/KangProxy/socks5/socks5.txt",
	"https://api.proxyscrape.com/v2/?request=displayproxies&protocol=http&timeout=10000&ssl=all",
	"https://api.proxyscrape.com/v2/?request=displayproxies&protocol=socks4&timeout=10000",
	"https://api.proxyscrape.com/v2/?request=displayproxies&protocol=socks5&timeout=10000",
	"https://raw.githubusercontent.com/roosterkid/openproxylist/main/HTTPS_RAW.txt",
	"https://raw.githubusercontent.com/roosterkid/openproxylist/main/SOCKS4_RAW.txt",
	"https://raw.githubusercontent.com/roosterkid/openproxylist/main/SOCKS5_RAW.txt",
}

const (
	testURL         = "http://1.1.1.1/"
	fetchTimeout    = 5 * time.Second
	tcpDialTimeout  = 1200 * time.Millisecond
	httpReqTimeout  = 2500 * time.Millisecond
	tcpConcurrency  = 1000
	httpConcurrency = 500
	earlyExitTarget = 200
	maxTestCap      = 8000
)

var (
	seenMu sync.Mutex
	seen   = map[string]bool{}
	fileMu sync.Mutex
)

func Run(ctx context.Context, outFile string, st *stats.Job) error {
	start := time.Now()

	seenMu.Lock()
	if data, err := os.ReadFile(outFile); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			if s := strings.TrimSpace(l); s != "" {
				seen[s] = true
			}
		}
	}
	seenMu.Unlock()
	st.SetExtra("fetching...")

	raw := fetchAll(ctx)
	proxies := expand(raw)
	st.SetExtra(fmt.Sprintf("fetched=%d expanded=%d tcp-testing", len(raw), len(proxies)))

	if len(proxies) == 0 {
		fmt.Println("[harvest] no proxies fetched")
		return nil
	}

	if len(proxies) > maxTestCap {
		rand.Shuffle(len(proxies), func(i, j int) { proxies[i], proxies[j] = proxies[j], proxies[i] })
		proxies = proxies[:maxTestCap]
	}

	tcpAlive := tcpFilter(ctx, proxies, st)
	st.SetExtra(fmt.Sprintf("tcp-alive=%d http-testing", len(tcpAlive)))

	if len(tcpAlive) == 0 {
		fmt.Printf("[harvest] 0 tcp-alive from %d — sources dead\n", len(proxies))
		return nil
	}

	okCount := httpTestSave(ctx, tcpAlive, outFile, st)

	elapsed := time.Since(start).Round(time.Second)
	fmt.Printf("[harvest] %v | tested=%d tcp-alive=%d working=%d -> %s\n",
		elapsed, len(proxies), len(tcpAlive), okCount, outFile)
	return nil
}

func fetchAll(ctx context.Context) []string {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var all []string
	client := &http.Client{Timeout: fetchTimeout}

	for _, u := range sources {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			fctx, cancel := context.WithTimeout(ctx, fetchTimeout)
			defer cancel()
			req, _ := http.NewRequestWithContext(fctx, "GET", u, nil)
			req.Header.Set("User-Agent", "Mozilla/5.0")
			resp, err := client.Do(req)
			if err != nil || resp.StatusCode != 200 {
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
			mu.Lock()
			sc := bufio.NewScanner(bytes.NewReader(body))
			sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
			for sc.Scan() {
				l := strings.TrimSpace(sc.Text())
				if l != "" && !strings.HasPrefix(l, "#") {
					all = append(all, l)
				}
			}
			mu.Unlock()
		}(u)
	}
	wg.Wait()
	return all
}

func expand(lines []string) []string {
	local := map[string]bool{}
	var out []string

	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || local[s] {
			return
		}
		local[s] = true
		out = append(out, s)
	}

	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if strings.Contains(l, "://") {
			add(l)
			continue
		}
		if _, _, err := net.SplitHostPort(l); err == nil {
			ps := []string{"http", "socks4", "socks5"}
			rand.Shuffle(len(ps), func(i, j int) { ps[i], ps[j] = ps[j], ps[i] })
			for _, p := range ps {
				add(p + "://" + l)
			}
			continue
		}
		parts := strings.Split(l, ":")
		if len(parts) == 4 {
			add(fmt.Sprintf("http://%s:%s@%s:%s", parts[2], parts[3], parts[0], parts[1]))
		}
	}
	return out
}

func hostPort(proxyURL string) (string, bool) {
	u, err := url.Parse(proxyURL)
	if err != nil {
		return "", false
	}
	hp := u.Host
	if !strings.Contains(hp, ":") {
		return "", false
	}
	return hp, true
}

func tcpFilter(ctx context.Context, proxies []string, st *stats.Job) []string {
	workers := tcpConcurrency
	if workers > len(proxies) {
		workers = len(proxies)
	}

	jobCh := make(chan string, 200)
	var wg sync.WaitGroup
	var aliveMu sync.Mutex
	var alive []string
	var tested atomic.Int64

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobCh {
				select {
				case <-ctx.Done():
					continue
				default:
				}
				hp, ok := hostPort(p)
				if !ok {
					tested.Add(1)
					continue
				}
				conn, err := net.DialTimeout("tcp", hp, tcpDialTimeout)
				if err == nil {
					conn.Close()
					aliveMu.Lock()
					alive = append(alive, p)
					aliveMu.Unlock()
				}
				n := tested.Add(1)
				if n%200 == 0 {
					st.SetExtra(fmt.Sprintf("tcp-testing %d/%d alive=%d",
						n, len(proxies), len(alive)))
					st.Sent.Store(n)
				}
			}
		}()
	}

feedLoop:
	for _, p := range proxies {
		select {
		case <-ctx.Done():
			break feedLoop
		case jobCh <- p:
		}
	}
	close(jobCh)
	wg.Wait()

	st.Sent.Store(tested.Load())
	return alive
}

func checkOne(ctx context.Context, proxyURL string) bool {
	u, err := url.Parse(proxyURL)
	if err != nil {
		return false
	}
	tr := &http.Transport{
		Proxy:               http.ProxyURL(u),
		DialContext:         (&net.Dialer{Timeout: httpReqTimeout}).DialContext,
		TLSHandshakeTimeout: httpReqTimeout,
		DisableKeepAlives:   true,
	
