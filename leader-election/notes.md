
  To run:

  1. Install Go from https://go.dev/dl/
  2. Open a terminal in the leader-election directory
  3. Run:
  go mod init leader-election
  go run main.go

  What the program does:

  - Creates 5 goroutines, each with a unique numeric ID (1–5)
  - Thread 1 is the leader — it performs periodic heartbeat checks on the workers
  - Threads 2–5 are workers — each independently executes 3 tasks with random delays
  - A sync.WaitGroup ensures the program waits for all goroutines to finish before exiting
