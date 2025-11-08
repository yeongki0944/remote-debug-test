package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"remote-debug-test/debugonly"
	"remote-debug-test/worker"
)

func main() {
	// 디버그 모드 확인
	if debugonly.Enabled() {
		log.Println("🔧 DEBUG MODE ENABLED - Breakpoints are active")
	} else {
		log.Println("🚀 PRODUCTION MODE - Breakpoints are disabled")
	}

	// HTTP 핸들러 설정
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/process", handleProcess)
	http.HandleFunc("/health", handleHealth)

	// 서버 설정
	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown 설정
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("HTTP server Shutdown error: %v", err)
		}
	}()

	// 서버 시작
	log.Printf("Server starting on %s", server.Addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server ListenAndServe error: %v", err)
	}

	log.Println("Server stopped")
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	response := `
Remote Debug Test Server
========================

Endpoints:
- GET  /          : This help message
- GET  /process   : Start worker processing with goroutine labels
- GET  /health    : Health check

Debug Mode: %s

Try: curl http://localhost:8080/process
`
	debugStatus := "DISABLED"
	if debugonly.Enabled() {
		debugStatus = "ENABLED"
	}

	fmt.Fprintf(w, response, debugStatus)
}

func handleProcess(w http.ResponseWriter, r *http.Request) {
	log.Println("📋 Processing request received")

	// 워커 목록 생성
	workers := []worker.Worker{
		{ID: "node1", Channel: 0},
		{ID: "node2", Channel: 1}, // 이 워커에서 breakpoint 발동
		{ID: "node3", Channel: 2},
		{ID: "node1", Channel: 1}, // 중복 ID, 다른 채널 (breakpoint 발동)
	}

	// Context 생성
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 워커 실행
	log.Println("🚀 Starting workers...")
	startTime := time.Now()

	if err := worker.ProcessTasks(ctx, workers); err != nil {
		http.Error(w, fmt.Sprintf("Worker processing error: %v", err), http.StatusInternalServerError)
		return
	}

	duration := time.Since(startTime)
	log.Printf("✅ All workers completed in %v", duration)

	fmt.Fprintf(w, "Processing completed successfully in %v\n", duration)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK\n")
}
