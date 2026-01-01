package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/yatiac/go-panama-api/internal/models"
)

var phrases []string
var chatPhrases []string

func init() {
	// Load data once
	file, err := os.Open("data/data.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var categories []models.Category
	if err := json.NewDecoder(file).Decode(&categories); err != nil {
		panic(err)
	}
	for _, cat := range categories {
		phrases = append(phrases, cat.Phrase...)
		if cat.Category == "chat" {
			chatPhrases = append(chatPhrases, cat.Phrase...)
		}
	}

	// Seed random
	rand.Seed(time.Now().UnixNano())
}

func GetRandomPhrase(w http.ResponseWriter, r *http.Request) {
	if len(phrases) == 0 {
		http.Error(w, "No phrases available", http.StatusInternalServerError)
		return
	}

	randomPhrase := phrases[rand.Intn(len(phrases))]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(randomPhrase)
}

func GetChatPhrase(w http.ResponseWriter, r *http.Request) {
	if len(chatPhrases) == 0 {
		http.Error(w, "No phrases available", http.StatusInternalServerError)
		return
	}
	chatPhrase := chatPhrases[rand.Intn(len(chatPhrases))]
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chatPhrase)
}
