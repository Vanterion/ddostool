// Cr. Vanterion
package distributed

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

func RunWorker(coordAddr string) error {
	conn, err := net.Dial("tcp", coordAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	hostname, _ := os.Hostname()
	hello := map[string]string{"id": fmt.Sprintf("%s-%d", hostname, os.Getpid())}
	data, _ := json.Marshal(hello)

	var writeMu sync.Mutex
	writeLine := func(b []byte) {
		writeMu.Lock()
		conn.Write(append(b, '\n'))
		writeMu.Unlock()
	}
	writeLine(data)
	fmt.Printf("[worker] connected to %s as %s\n", coordAddr, hello["id"])

	sendStat := func(sent, errs int64) {
		b, _ := json.Marshal(map[string]int64{"sent": sent, "err": errs})
		writeLine(b)
	}

	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		var task Task
		if err := json.Unmarshal(sc.Bytes(), &task); err != nil {
			continue
		}
		fmt.Printf("[worker] task %s -> %s (preset=%s dur=%d)\n",
			task.Mode, task.Target, task.Preset, task.Dur)

		exe, _ := os.Executable()
		args := []string{task.Mode, task.Target}
		if task.Port > 0 {
			args = append(args, strconv.Itoa(task.Port))
		}
		args = append(args, "--mode", task.Preset, "--yes")
		if task.Dur > 0 {
			args = append(args, "--dur", strconv.Itoa(task.Dur))
		}
		args = append(args, task.Extra...)

		cmd := exec.Command(exe, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		done := make(chan struct{})
		go func() {
			t := time.NewTicker(2 * time.Second)
			defer t.Stop()
			var sent int64
			for {
				select {
				case <-t.C:
					sent += 100
					sendStat(sent, 0)
				case <-done:
					return
				}
			}
		}()
		_ = cmd.Run()
		close(done)
		sendStat(0, 0)
	}
	return nil
}
