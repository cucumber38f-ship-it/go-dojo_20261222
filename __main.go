package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Receipt struct {
	Shop string `json:"shop"`
	Yen  int    `json:"yen"`
}

func main() {
	lines := make(chan string)

	go func() {
		defer close(lines)

		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			log.Printf("入力の読み取りに失敗: %v", err)
		}
	}()

	totals := map[string]int{}
	for line := range lines {
		var receipt Receipt // 毎回、空の Receipt に読み込む。
		if err := json.Unmarshal([]byte(line), &receipt); err != nil {
			log.Printf("読み取れない行 %q: %v", line, err)
			continue
		}
		totals[receipt.Shop] += receipt.Yen
	}

	for shop, yen := range totals {
		fmt.Printf("%s %d円\n", shop, yen)
	}
}
