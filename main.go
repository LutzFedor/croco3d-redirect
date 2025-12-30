package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Получаем URL для редиректа из переменной окружения или используем значение по умолчанию
	redirectURL := os.Getenv("REDIRECT_URL")
	if redirectURL == "" {
		redirectURL = "https://t.me/croco3D"
	}

	// Создаем обработчик для всех запросов
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Redirecting request from %s to %s", r.RemoteAddr, redirectURL)
		http.Redirect(w, r, redirectURL, http.StatusFound)
	})

	// Обработчик для проверки здоровья
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := ":80"
	log.Printf("Starting redirect server on port %s, redirecting to: %s", port, redirectURL)

	// Запускаем сервер
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
