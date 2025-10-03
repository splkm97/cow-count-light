package db

import (
	"encoding/json"
	"log"
	"os"
	"sync"
)

const dataFile = "data/cow_count.json"

type CowData struct {
	Count int `json:"count"`
}

var (
	cowCount int
	mu       sync.Mutex
)

func init() {
	// 데이터 디렉토리 생성
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Printf("Failed to create data directory: %v", err)
	}

	// 파일에서 데이터 로드
	cowCount = loadFromFile()
	log.Printf("Loaded cow count from file: %d", cowCount)
}

func loadFromFile() int {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("Data file not found, starting with count 0")
			return 0
		}
		log.Printf("Error reading data file: %v", err)
		return 0
	}

	var data CowData
	if err := json.Unmarshal(file, &data); err != nil {
		log.Printf("Error parsing data file: %v", err)
		return 0
	}

	return data.Count
}

func saveToFile(count int) error {
	data := CowData{Count: count}
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(dataFile, jsonData, 0644)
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
	if err := saveToFile(cowCount); err != nil {
		log.Printf("Failed to save count: %v", err)
	}
	return cowCount
}

func DecreaseCowCount() int {
	mu.Lock()
	defer mu.Unlock()
	if cowCount > 0 {
		cowCount--
	}
	if err := saveToFile(cowCount); err != nil {
		log.Printf("Failed to save count: %v", err)
	}
	return cowCount
}

func IncreaseByAmount(amount int) int {
	mu.Lock()
	defer mu.Unlock()
	cowCount += amount
	if err := saveToFile(cowCount); err != nil {
		log.Printf("Failed to save count: %v", err)
	}
	return cowCount
}

func DecreaseByAmount(amount int) int {
	mu.Lock()
	defer mu.Unlock()
	if cowCount >= amount {
		cowCount -= amount
	} else {
		cowCount = 0
	}
	if err := saveToFile(cowCount); err != nil {
		log.Printf("Failed to save count: %v", err)
	}
	return cowCount
}
