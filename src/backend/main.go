package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Product struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Discount int     `json:"discount"`
	InStock  bool    `json:"inStock"`
}

type OrderRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Comment string `json:"comment,omitempty"`
	Items   []int  `json:"items,omitempty"`
}

type OrderResponse struct {
	ID        int          `json:"id"`
	Order     OrderRequest `json:"order"`
	Status    string       `json:"status"`
	CreatedAt string       `json:"createdAt"`
}

var products = []Product{
	{ID: 1, Title: "Механическая клавиатура Keychron K2", Category: "keyboards", Price: 8990, Discount: 10, InStock: true},
	{ID: 2, Title: "Игровая мышь Logitech G Pro X", Category: "mice", Price: 12490, Discount: 0, InStock: true},
	{ID: 3, Title: "Монитор 27\" 180Hz IPS", Category: "monitors", Price: 24990, Discount: 15, InStock: true},
	{ID: 4, Title: "Наушники HyperX Cloud II", Category: "audio", Price: 7990, Discount: 5, InStock: false},
}

var (
	orders   []OrderResponse
	ordersMu sync.Mutex
)

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// GET /api/products?search=...&category=...
func handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается"})
		return
	}

	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
	category := strings.TrimSpace(r.URL.Query().Get("category"))

	result := make([]Product, 0)
	for _, p := range products {
		if category != "" && category != "all" && p.Category != category {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(p.Title), search) {
			continue
		}
		result = append(result, p)
	}

	writeJSON(w, http.StatusOK, result)
}

// GET /api/orders — посмотреть все заявки
// POST /api/orders — создать новую заявку
func handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ordersMu.Lock()
		defer ordersMu.Unlock()
		writeJSON(w, http.StatusOK, orders)

	case http.MethodPost:
		var req OrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Некорректный JSON"})
			return
		}

		// Базовая серверная валидация
		if strings.TrimSpace(req.Name) == "" || !strings.Contains(req.Email, "@") || len(strings.TrimSpace(req.Phone)) < 10 {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "Проверьте корректность имени, email и телефона",
			})
			return
		}

		ordersMu.Lock()
		newOrder := OrderResponse{
			ID:        len(orders) + 1,
			Order:     req,
			Status:    "accepted",
			CreatedAt: time.Now().Format(time.RFC3339),
		}
		orders = append(orders, newOrder)
		ordersMu.Unlock()

		log.Printf("Новая заявка #%d от %s (%s)\n", newOrder.ID, req.Name, req.Phone)
		writeJSON(w, http.StatusCreated, newOrder)

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается"})
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}))
	mux.HandleFunc("/api/products", enableCORS(handleProducts))
	mux.HandleFunc("/api/orders", enableCORS(handleOrders))

	port := ":8081"
	fmt.Printf("Сервер магазина запущен на http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
