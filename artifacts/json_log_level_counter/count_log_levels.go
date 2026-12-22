package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	lines := make(chan string)
	go func() {
		defer close(lines) // 読み終わったら、集計側に知らせる。
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			log.Print(err)
		}
	}()

	counts := map[string]int{}
	for line := range lines {
		var entry struct {
			Level string `json:"level"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			log.Print(err)
			continue
		}
		counts[entry.Level]++
	}
	fmt.Printf("info=%d error=%d\n", counts["info"], counts["error"])
}
