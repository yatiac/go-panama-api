package models

type Category struct {
	Category string   `json:"category"`
	Phrase   []string `json:"phrase"`
}
