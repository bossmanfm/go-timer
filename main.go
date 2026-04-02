package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-timer <seconds>")
		fmt.Println("       go-timer stopwatch")
		os.Exit(1)
	}

	if os.Args[1] == "stopwatch" {
		stopwatch()
	} else {
		seconds, _ := strconv.Atoi(os.Args[1])
		timer(seconds)
	}
}

func timer(seconds int) {
	fmt.Printf("⏱️  Timer started: %d seconds\n", seconds)

	for i := seconds; i > 0; i-- {
		fmt.Printf("\r⏳ %d seconds remaining...", i)
		time.Sleep(time.Second)
	}

	fmt.Println("\r✅ Timer done!          ")
}

func stopwatch() {
	fmt.Println("⏱️  Stopwatch started (Press Ctrl+C to stop)")
	start := time.Now()

	for {
		elapsed := time.Since(start)
		fmt.Printf("\r🕐 %s", elapsed.Round(time.Second))
		time.Sleep(time.Second)
	}
}
