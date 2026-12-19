// Cr. Vanterion
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Println("\n" + clr(YLW, "  interrupted — shell relaunch. close window (Alt+F4) to stop."))
		os.Exit(130)
	}()
	dispatch(os.Args[1:])
}
