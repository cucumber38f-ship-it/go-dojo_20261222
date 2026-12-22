package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

func main() {
	os.Exit(run())
}

func run() int {
	flags := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	timeout := flags.Duration("timeout", 3*time.Second, "maximum command execution time")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [-timeout duration] <command> [args...]\n", flags.Name())
		flags.PrintDefaults()
	}

	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		flags.Usage()
		return 2
	}

	args := flags.Args()
	if len(args) == 0 || *timeout <= 0 {
		flags.Usage()
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			log.Printf("command timed out after %s: %s", *timeout, args[0])
		} else {
			log.Printf("command failed: %s: %v", args[0], err)
		}
		return 1
	}

	log.Printf("command completed successfully: %s", args[0])
	return 0
}
