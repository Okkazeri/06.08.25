package domain

import "errors"

var (
	ErrTaskNotFound = errors.New("Task not found")
)

type Archive struct {
	Id      int64    `json:"id"`
	URLs    []string `json:"urls"`
	Status  string   `json:"status"`
	ZipPath string   `json:"zip_path"`
}
