package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/shipping", func(w http.ResponseWriter, r *http.Request) {
		grams, err := strconv.Atoi(r.URL.Query().Get("grams"))
		if err != nil || grams <= 0 {
			http.Error(w, "grams must be a positive integer", http.StatusBadRequest)
			return
		}

		var product struct {
			ShippingYen int `json:"shipping_yen"`
		}
		if grams <= 1000 {
			product.ShippingYen = 500
		} else {
			product.ShippingYen = 900
		}
		b, err := json.Marshal(product)
		if err != nil {
			log.Print(err)
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if _, err := w.Write(b[:]); err != nil {
			log.Print(err)
		}
	})
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: mux}

	go func() {
		log.Println("http://127.0.01:8080/health")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Print(err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Print(err)
	}
}
