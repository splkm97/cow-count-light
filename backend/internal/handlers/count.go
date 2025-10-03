package handlers

import (
	"cow-count-light/internal/db"
	"cow-count-light/internal/models"
	"encoding/json"
	"net/http"
)

func GetCount(w http.ResponseWriter, r *http.Request) {
	count := db.GetCowCount()

	response := models.Response{
		Success: true,
		Data:    models.CowCount{Count: count},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func IncreaseCount(w http.ResponseWriter, r *http.Request) {
	count := db.IncreaseCowCount()

	response := models.Response{
		Success: true,
		Message: "소 개체수가 증가했습니다",
		Data:    models.CowCount{Count: count},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func DecreaseCount(w http.ResponseWriter, r *http.Request) {
	count := db.DecreaseCowCount()

	response := models.Response{
		Success: true,
		Message: "소 개체수가 감소했습니다",
		Data:    models.CowCount{Count: count},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func IncreaseBulk(w http.ResponseWriter, r *http.Request) {
	count := db.IncreaseByAmount(10)

	response := models.Response{
		Success: true,
		Message: "소 개체수가 10마리 증가했습니다",
		Data:    models.CowCount{Count: count},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func DecreaseBulk(w http.ResponseWriter, r *http.Request) {
	count := db.DecreaseByAmount(10)

	response := models.Response{
		Success: true,
		Message: "소 개체수가 10마리 감소했습니다",
		Data:    models.CowCount{Count: count},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
