// Cr. Vanterion
package origin

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

var cfCIDRs []*net.IPNet

func init() {
	for _, cidr := range []string{
		"103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
		"104.16.0.0/13", "104.24.0.0/14", "108.162.192.0/18",
		"131.0.72.0/22", "141.101.64.0/18", "162.158.0.0/15",
		"172.64.0.0/13", "173.245.48.0/20", "188.114.96.0/20",
		"190.93.240.0/20", "197.234.240.0/22", "198.41.128.0/17",
	} {
		if _, ipnet, err := net.ParseCIDR(cidr); err == nil {
			cfCIDRs = append(cfCIDRs, ipnet)
		}
	}
}

func isCF(ip net.IP) bool {
	for _, n := range cfCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

var subPrefixes = []string{
	"direct", "origin", "direct-connect", "backend",
	"mail", "smtp", "pop", "imap", "webmail",
	"dev", "staging", "stage", "test", "beta", "old", "legacy",
	"admin", "panel", "cpanel", "ftp", "sftp",
	"cdn-origin", "static-origin", "api-origin", "origin-www",
	"www2", "www3", "vpn", "remote", "portal",
	"crm", "erp", "app", "m", "mobile",
}

type Candidate struct {
	Host   string
	IP     string
	Source string
	SSL    bool
}

func Discover(ctx context.Context, domain string) ([]Candidate, error) {
	fmt.Printf("[origin] discovering for %s\n", domain)
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("resolve: %w", err)
	}
	var ips []net.IP
	for _, a := range addrs {
		if a.IP.To4() != nil {
			ips = append(ips, a.IP.To4())
		}
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no IPv4 records")
	}
	allCF := true
	for _, ip := range ips {
		if !isCF(ip) {
			allCF = false
			break
		}
	}
	if !allCF {
		fmt.Printf("[origin] NOT behind CF — direct: %s\n", ips[0])
		return []Candidate{{Host: domain, IP: ips[0].String(), Source: "direct", SSL: true}}, nil
	}
	fmt.Printf("[origin] behind CF — enumerating origin\n")
	seen := map[string]struct{}{}
	var cands []Candidate
	var mu sync.Mutex
	add := func(h, ip, src string) {
		parsed := net.ParseIP(ip).To4()
		if parsed == nil || isCF(parsed) {
			return
		}
		mu.Lock()
		if _, ok := seen[ip]; !ok {
			seen[ip] = struct{}{}
			cands = append(cands, Candidate{Host: h, IP: ip, Source: src})
		}
		mu.Unlock()
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 20)
	for _, p := range subPrefixes {
		wg.Add(1)
		go func(prefix string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			host := prefix + "." + domain
			ctx2, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			addrs, err := net.DefaultResolver.LookupIPAddr(ctx2, host)
			if err != nil {
				return
			}
			for _, a := range addrs {
				if a.IP.To4() != nil {
					add(host, a.IP.To4().String(), "subdomain")
				}
			}
		}(p)
	}
	wg.Wait()
	for _, c := range crtSh(ctx, domain) {
		add(c.Host, c.IP, "crt.sh")
	}
	for i := range cands {
		if verifyTLS(ctx, cands[i].IP, domain, "443") {
			cands[i].SSL = true
		} else if verifyTLS(ctx, cands[i].IP, domain, "80") {
			cands[i].SSL = true
		}
	}
	for i := 0; i < len(cands); i++ {
		for j := i + 1; j < len(cands); j++ {
			if !cands[i].SSL && cands[j].SSL {
				cands[i], cands[j] = cands[j], cands[i]
			}
		}
	}
	return cands, nil
}

func crtSh(ctx context.Context, domain string) []Candidate {
	url := fmt.Sprintf("https://crt.sh/?q=%%25.%s&output=json", domain)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	var entries []struct {
		NameValue string `json:"name_value"`
	}
	if json.Unmarshal(body, &entries) != nil {
		return nil
	}
	seen := map[string]struct{}{}
	var out []Candidate
	for _, e := range entries {
		for _, name := range strings.Split(e.NameValue, "\n") {
			name = strings.TrimSpace(strings.TrimPrefix(name, "*."))
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			ctx2, cancel := context.WithTimeout(ctx, 3*time.Second)
			addrs, err := net.DefaultResolver.LookupIPAddr(ctx2, name)
			cancel()
			if err != nil {
				continue
			}
			for _, a := range addrs {
				if a.IP.To4() != nil {
					out = append(out, Candidate{Host: name, IP: a.IP.To4().String(), Source: "crt.sh"})
					break
				}
			}
		}
	}
	return out
}

func verifyTLS(ctx context.Context, ip, domain, port string) bool {
	ctx2, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	d := &net.Dialer{Timeout: 3 * time.Second}
	raw, err := d.DialContext(ctx2, "tcp", net.JoinHostPort(ip, port))
	if err != nil {
		return false
	}
	defer raw.Close()
	if port == "443" {
		c := tls.Client(raw, &tls.Config{
			ServerName:         domain,
			InsecureSkipVerify: true,
		})
		if err := c.HandshakeContext(ctx2); err != nil {
			return false
		}
	}
	return true
}
