package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func checkHealth() error {
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		return fmt.Errorf("ошибка при запросе: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("ошибка при чтении ответа: %v", err)
	}

	var healthResp HealthResponse
	if err := json.Unmarshal(body, &healthResp); err != nil {
		return fmt.Errorf("ошибка при разборе JSON: %v", err)
	}

	fmt.Printf("Статус сервера: %s\n", healthResp.Status)
	return nil
}

func main() {
	for {
		if err := checkHealth(); err != nil {
			log.Printf("Ошибка: %v\n", err)
		}
		time.Sleep(5 * time.Second)
	}
}
