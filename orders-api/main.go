package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Order struct {
	ID        int64   `json:"id"`
	Product   string  `json:"product"`
	Quantity  int     `json:"quantity"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

var db *sql.DB

func send(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func find(id any) (Order, error) {
	var o Order
	err := db.QueryRow("SELECT id, product, quantity, total, status, created_at FROM orders WHERE id = ?", id).
		Scan(&o.ID, &o.Product, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt)
	return o, err
}

func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "data/orders.db"
	}
	os.MkdirAll(filepath.Dir(path), 0755)

	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		total REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pendiente',
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, map[string]string{"status": "ok", "service": "orders-api"})
	})

	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var in Order
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Product == "" || in.Quantity <= 0 {
			send(w, 400, map[string]string{"error": "product y quantity (>0) son obligatorios"})
			return
		}
		res, err := db.Exec("INSERT INTO orders (product, quantity, total) VALUES (?, ?, ?)", in.Product, in.Quantity, in.Total)
		if err != nil {
			send(w, 500, map[string]string{"error": err.Error()})
			return
		}
		id, _ := res.LastInsertId()
		o, _ := find(id)
		send(w, 201, o)
	})

	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, product, quantity, total, status, created_at FROM orders")
		if err != nil {
			send(w, 500, map[string]string{"error": err.Error()})
			return
		}
		defer rows.Close()
		orders := []Order{}
		for rows.Next() {
			var o Order
			rows.Scan(&o.ID, &o.Product, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt)
			orders = append(orders, o)
		}
		send(w, 200, orders)
	})

	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		o, err := find(r.PathValue("id"))
		if err != nil {
			send(w, 404, map[string]string{"error": "Pedido no encontrado"})
			return
		}
		send(w, 200, o)
	})

	mux.HandleFunc("PUT /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Status string `json:"status"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Status == "" {
			send(w, 400, map[string]string{"error": "status es obligatorio"})
			return
		}
		res, _ := db.Exec("UPDATE orders SET status = ? WHERE id = ?", in.Status, r.PathValue("id"))
		if n, _ := res.RowsAffected(); n == 0 {
			send(w, 404, map[string]string{"error": "Pedido no encontrado"})
			return
		}
		o, _ := find(r.PathValue("id"))
		send(w, 200, o)
	})

	mux.HandleFunc("DELETE /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		res, _ := db.Exec("DELETE FROM orders WHERE id = ?", r.PathValue("id"))
		if n, _ := res.RowsAffected(); n == 0 {
			send(w, 404, map[string]string{"error": "Pedido no encontrado"})
			return
		}
		send(w, 200, map[string]string{"message": "Pedido eliminado"})
	})

	log.Println("orders-api escuchando en :8002")
	log.Fatal(http.ListenAndServe(":8002", mux))
}
