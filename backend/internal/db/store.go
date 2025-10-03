package db

import "sync"

var (
	cowCount int
	mu       sync.Mutex
)

func init() {
	cowCount = 0
}

func GetCowCount() int {
	mu.Lock()
	defer mu.Unlock()
	return cowCount
}

func IncreaseCowCount() int {
	mu.Lock()
	defer mu.Unlock()
	cowCount++
	return cowCount
}

func DecreaseCowCount() int {
	mu.Lock()
	defer mu.Unlock()
	if cowCount > 0 {
		cowCount--
	}
	return cowCount
}
