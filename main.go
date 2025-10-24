package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
)

func run(args []string) (*os.ProcessState, error) {

	cmd := exec.Command(args[0], args[1:]...)

	var wg sync.WaitGroup
	defer wg.Wait()

	tty, err := os.Open("/dev/tty")
	if err != nil {
		return nil, err
	}
	defer tty.Close()

	cmd.Stdin = tty

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Pdeathsig: syscall.SIGKILL,
		Noctty:    true,
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	wg.Go(func() {
		if _, err := io.Copy(os.Stdout, stdout); err != nil {
			log.Print(err)
		}
	})
	wg.Go(func() {
		if _, err := io.Copy(os.Stderr, stderr); err != nil {
			log.Print(err)
		}
	})

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH)
	defer func() {
		signal.Stop(ch)
		close(ch)
	}()
	wg.Go(func() {
		for s := range ch {
			if err := cmd.Process.Signal(s); err != nil {
				log.Printf("failed to send %s: %v", s, err)
				break
			}
		}
	})
	return cmd.Process.Wait()
}

func main() {
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "No cmd provided")
		os.Exit(1)
	}
	state, err := run(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if !state.Success() {
		os.Exit(1)
	}
}
