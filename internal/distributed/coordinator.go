// Cr. Vanterion
package distributed

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
)

type Task struct {
	Mode   string   `json:"mode"`
	Target string   `json:"target"`
	Port   int      `json:"port"`
	Dur    int      `json:"dur"`
	Preset string   `json:"preset"`
	Extra  []string `json:"extra"`
}

type Worker struct {
	ID   string
	Addr string
	Conn net.Conn
	Sent atomic.Int64
	Err  atomic.Int64
}

type Coordinator struct {
	listenAddr string
	workers    map[string]*Worker
	mu         sync.Mutex
	ln         net.Listener
}

func NewCoordinator(listen string) *Coordinator {
	return &Coordinator{listenAddr: listen, workers: map[string]*Worker{}}
}

func (c *Coordinator) Start() error {
	ln, err := net.Listen("tcp", c.listenAddr)
	if err != nil {
		return err
	}
	c.ln = ln
	fmt.Printf("[coord] listening %s\n", c.listenAddr)
	go c.acceptLoop()
	return nil
}

func (c *Coordinator) acceptLoop() {
	for {
		conn, err := c.ln.Accept()
		if err != nil {
			continue
		}
		go c.handleWorker(conn)
	}
}

func (c *Coordinator) handleWorker(conn net.Conn) {
	sc := bufio.NewScanner(conn)
	if !sc.Scan() {
		conn.Close()
		return
	}
	var hello struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(sc.Bytes(), &hello); err != nil || hello.ID == "" {
		conn.Close()
		return
	}
	w := &Worker{ID: hello.ID, Addr: conn.RemoteAddr().String(), Conn: conn}
	c.mu.Lock()
	c.workers[hello.ID] = w
	c.mu.Unlock()
	fmt.Printf("[coord] +worker %s (%s)\n", hello.ID, w.Addr)
	for sc.Scan() {
		var stat struct {
			Sent int64 `json:"sent"`
			Err  int64 `json:"err"`
		}
		if json.Unmarshal(sc.Bytes(), &stat) == nil {
			w.Sent.Store(stat.Sent)
			w.Err.Store(stat.Err)
		}
	}
	c.mu.Lock()
	delete(c.workers, hello.ID)
	c.mu.Unlock()
	conn.Close()
	fmt.Printf("[coord] -worker %s\n", hello.ID)
}

func (c *Coordinator) Broadcast(task Task) int {
	data, _ := json.Marshal(task)
	line := append(data, '\n')
	sent := 0
	c.mu.Lock()
	for _, w := range c.workers {
		if _, err := w.Conn.Write(line); err == nil {
			sent++
		}
	}
	c.mu.Unlock()
	return sent
}

func (c *Coordinator) Stats() (int64, int64, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var sent, errs int64
	for _, w := range c.workers {
		sent += w.Sent.Load()
		errs += w.Err.Load()
	}
	return sent, errs, len(c.workers)
}
