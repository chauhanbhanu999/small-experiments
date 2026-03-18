package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Thread struct {
	ID       int
	IsLeader bool
}

func worker(t Thread, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("[Worker Thread ID=%d] started — waiting for tasks from leader\n", t.ID)
	for i := 0; i < 3; i++ {
		sleepMs := rand.Intn(500) + 100
		time.Sleep(time.Duration(sleepMs) * time.Millisecond)
		fmt.Printf("[Worker Thread ID=%d] completed task %d of 3 (took ~%dms)\n", t.ID, i+1, sleepMs)
	}
	fmt.Printf("[Worker Thread ID=%d] all tasks done — thread exiting\n", t.ID)
}

func leader(t Thread, workers []Thread, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("[Leader Thread ID=%d] elected as leader — managing worker threads: ", t.ID)
	for i, w := range workers {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("ID=%d", w.ID)
	}
	fmt.Println()

	fmt.Printf("[Leader Thread ID=%d] dispatching tasks to all workers\n", t.ID)

	for i := 0; i < 3; i++ {
		time.Sleep(600 * time.Millisecond)
		fmt.Printf("[Leader Thread ID=%d] heartbeat check #%d — monitoring worker health\n", t.ID, i+1)
	}
	fmt.Printf("[Leader Thread ID=%d] all workers finished — leader thread exiting\n", t.ID)
}

func main() {
	threads := []Thread{
		{ID: 1, IsLeader: true},
		{ID: 2, IsLeader: false},
		{ID: 3, IsLeader: false},
		{ID: 4, IsLeader: false},
		{ID: 5, IsLeader: false},
	}

	fmt.Println("Leader-Worker Thread Demo")
	fmt.Println("========================")
	fmt.Println("5 goroutines (threads), each with a unique ID:")
	fmt.Println("  - 1 leader thread: coordinates and monitors workers")
	fmt.Println("  - 4 worker threads: execute tasks assigned by the leader")
	fmt.Println()

	var wg sync.WaitGroup

	var leaderThread Thread
	var workers []Thread

	for _, t := range threads {
		if t.IsLeader {
			leaderThread = t
		} else {
			workers = append(workers, t)
		}
	}

	// Start workers
	for _, w := range workers {
		wg.Add(1)
		go worker(w, &wg)
	}

	// Start leader
	wg.Add(1)
	go leader(leaderThread, workers, &wg)

	wg.Wait()
	fmt.Println()
	fmt.Println("========================")
	fmt.Println("All 5 threads completed — leader and workers exited cleanly")
}
