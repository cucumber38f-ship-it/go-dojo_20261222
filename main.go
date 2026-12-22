package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/exec"
	"time"
)

func run(limit time.Duration, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func main() {
	limit := flag.Duration("timeout", 2*time.Second, "実行時間の上限")
	flag.Parse()

	if flag.NArg() == 0 {
		log.Fatal("usage: go run main.go [-timeout=2s] <command> [args...]")
	}

	done := make(chan error)

	go func() {
		// run が戻ったら、成功なら nil、失敗なら error を送る。
		done <- run(*limit, flag.Args())
	}()

	ticker := time.NewTicker(200 * time.Millisecond)
	for {
		select {
		case <-ticker.C:
			log.Print("実行中")
		case err := <-done:
			ticker.Stop()
			if err != nil {
				log.Fatal(err)
			}
			log.Print("実行完了")
			return
		}
	}
}
