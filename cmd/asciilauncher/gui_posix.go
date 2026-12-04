//go:build !windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func noArgs() int {
	printUsage()
	return 0
}

func installHint() {
	fmt.Println("Les commandes console sont actives dans les nouveaux terminaux.")
}

func waitEnter() {
	fmt.Print("\nAppuyez sur Entrée pour fermer…")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func stopSignals() <-chan struct{} {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	out := make(chan struct{})
	go func() { <-ch; close(out) }()
	return out
}
