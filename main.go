package main

import (
	"fmt"
	"math"
	"os"
	"time"
)

func run(args []string) error {

	if len(args) != 1 {
		return fmt.Errorf("usage: go-timer-board DURATION (e.g. 10s or 5m)")
	}
	duration, err := time.ParseDuration(args[0])
	if err != nil || duration <= 0 {
		return fmt.Errorf("expected a positive duration")
	}
	deadline := time.Now().Add(duration)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			break
		}
		fmt.Printf("%ds remaining\n", int64(math.Ceil(left.Seconds())))
		time.Sleep(min(left, time.Second))
	}
	fmt.Println("Done")

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
