package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type AuthToken struct {
	Token string `json:"token"`
}

type Price struct {
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price Price  `json:"price"`
}

type OrderLine struct {
	Product  Product `json:"product"`
	Quantity int     `json:"quantity"`
	Price    Price   `json:"price"`
}

type Order struct {
	ID         string      `json:"id"`
	Items      []OrderLine `json:"items"`
	TotalPrice Price       `json:"total_price"`
	OrderedAt  string      `json:"ordered_at"`
}

type CreateOrderRequest struct {
	Items []struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	} `json:"items"`
}

type CreateProductRequest struct {
	Name  string `json:"name"`
	Price Price  `json:"price"`
}

type ErrorMessage struct {
	Error string `json:"error"`
}

var (
	products = make(map[string]Product)
	orders   = make(map[string]Order)
	mu       sync.RWMutex
)

func homePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Awesome Hurl - API Demo Server</title>
</head>
<body>
    <h1>Welcome to Awesome Hurl</h1>
    <p>A demo API server for demonstrating <a href="https://hurl.dev">hurl</a> capabilities.</p>
    <h2>Available Endpoints:</h2>
    <ul>
        <li>GET /product - List all products</li>
        <li>GET /product/{id} - Get a specific product</li>
        <li>POST /product - Create a product (requires auth)</li>
        <li>DELETE /product/{id} - Delete a product (requires auth)</li>
        <li>GET /order - List all orders</li>
        <li>GET /order/{id} - Get a specific order</li>
        <li>POST /order - Create an order (requires auth)</li>
        <li>POST /auth - Get authentication token</li>
        <li>GET /reflect - Echo request data</li>
    </ul>
</body>
</html>`
	fmt.Fprint(w, html)
}

func echo(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"method":   r.Method,
		"path":     r.URL.Path,
		"protocol": r.Proto,
		"headers":  r.Header,
		"query":    r.URL.Query(),
		"cookies":  r.Cookies(),
		"payload":  string(body),
	})
}

func getToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthToken{Token: "demo-token-123"})
}

func setCookie(w http.ResponseWriter, r *http.Request) {
	cookie := &http.Cookie{
		Name:  "session_id",
		Value: "abc123def456",
		Path:  "/",
	}
	http.SetCookie(w, cookie)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Cookie set successfully"})
}

func getProducts(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	search := strings.ToLower(r.URL.Query().Get("search"))

	productList := make([]Product, 0, len(products))
	for _, product := range products {
		if search == "" || strings.Contains(strings.ToLower(product.Name), search) {
			productList = append(productList, product)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(productList)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mu.RLock()
	defer mu.RUnlock()

	product, exists := products[id]
	if !exists {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorMessage{Error: "Product not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	json.NewDecoder(r.Body).Decode(&req)

	product := Product{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Price: req.Price,
	}

	mu.Lock()
	products[product.ID] = product
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mu.Lock()
	defer mu.Unlock()

	if _, exists := products[id]; !exists {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorMessage{Error: "Product not found"})
		return
	}

	delete(products, id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
	json.NewEncoder(w).Encode(map[string]string{"message": "Product deleted successfully"})
}

func getOrders(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	orderList := make([]Order, 0, len(orders))
	for _, order := range orders {
		orderList = append(orderList, order)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderList)
}

func getOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mu.RLock()
	defer mu.RUnlock()

	order, exists := orders[id]
	if !exists {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorMessage{Error: "Order not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func calculatePrice(amount1, amount2 string) string {
	val1, _ := strconv.ParseFloat(amount1, 64)
	val2, _ := strconv.ParseFloat(amount2, 64)

	// Convert to cents to avoid floating point errors
	cents1 := int64(val1 * 100)
	cents2 := int64(val2 * 100)
	resultCents := cents1 + cents2

	// Convert back to decimal
	result := float64(resultCents) / 100
	return fmt.Sprintf("%.2f", result)
}

func multiplyPrice(amount string, quantity int) string {
	val, _ := strconv.ParseFloat(amount, 64)

	// Convert to cents to avoid floating point errors
	cents := int64(val * 100)
	resultCents := cents * int64(quantity)

	// Convert back to decimal
	result := float64(resultCents) / 100
	return fmt.Sprintf("%.2f", result)
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	time.Sleep(1 * time.Second)

	var req CreateOrderRequest
	json.NewDecoder(r.Body).Decode(&req)

	mu.Lock()
	defer mu.Unlock()

	var orderLines []OrderLine
	totalAmount := "0.00"

	for _, item := range req.Items {
		product := products[item.ProductID]
		linePrice := multiplyPrice(product.Price.Amount, item.Quantity)
		orderLine := OrderLine{
			Product:  product,
			Quantity: item.Quantity,
			Price:    Price{Currency: "EUR", Amount: linePrice},
		}

		orderLines = append(orderLines, orderLine)
		totalAmount = calculatePrice(totalAmount, linePrice)
	}

	order := Order{
		ID:         uuid.New().String(),
		Items:      orderLines,
		TotalPrice: Price{Currency: "EUR", Amount: totalAmount},
		OrderedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	orders[order.ID] = order

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(ErrorMessage{Error: "Authentication required"})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token != "demo-token-123" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(ErrorMessage{Error: "Invalid token"})
			return
		}

		next(w, r)
	}
}

func initData() {
	mu.Lock()
	defer mu.Unlock()

	// Initialize products as per README
	products["00c9d5b7-d67e-4781-9b30-9f8fa9433d93"] = Product{
		ID:    "00c9d5b7-d67e-4781-9b30-9f8fa9433d93",
		Name:  "A book",
		Price: Price{Currency: "EUR", Amount: "10.00"},
	}
	products["27154a6b-6771-487e-9355-6f9b9a1bb2e6"] = Product{
		ID:    "27154a6b-6771-487e-9355-6f9b9a1bb2e6",
		Name:  "Bluray reader",
		Price: Price{Currency: "EUR", Amount: "100.00"},
	}
	products["436319bb-6f1a-4d0f-ae89-d538fce1f3df"] = Product{
		ID:    "436319bb-6f1a-4d0f-ae89-d538fce1f3df",
		Name:  "Computer",
		Price: Price{Currency: "EUR", Amount: "3004.99"},
	}
	products["cf979665-50ad-4455-94e8-af783c760380"] = Product{
		ID:    "cf979665-50ad-4455-94e8-af783c760380",
		Name:  "Linux",
		Price: Price{Currency: "EUR", Amount: "0.01"},
	}
	products["3edc6006-6643-4260-b195-11cd1b0a47d9"] = Product{
		ID:    "3edc6006-6643-4260-b195-11cd1b0a47d9",
		Name:  "Watch",
		Price: Price{Currency: "EUR", Amount: "35.23"},
	}

	// Create sample order with A book, Bluray reader, and Watch
	orderID := "40e6e392-491e-46c1-8176-fe78501d59ce"
	bookProduct := products["00c9d5b7-d67e-4781-9b30-9f8fa9433d93"]
	blurayProduct := products["27154a6b-6771-487e-9355-6f9b9a1bb2e6"]
	watchProduct := products["3edc6006-6643-4260-b195-11cd1b0a47d9"]

	orderLines := []OrderLine{
		{
			Product:  bookProduct,
			Quantity: 1,
			Price:    Price{Currency: "EUR", Amount: "10.00"},
		},
		{
			Product:  blurayProduct,
			Quantity: 1,
			Price:    Price{Currency: "EUR", Amount: "100.00"},
		},
		{
			Product:  watchProduct,
			Quantity: 1,
			Price:    Price{Currency: "EUR", Amount: "35.23"},
		},
	}

	orders[orderID] = Order{
		ID:         orderID,
		Items:      orderLines,
		TotalPrice: Price{Currency: "EUR", Amount: "145.23"},
		OrderedAt:  "2025-08-01T15:45:00Z",
	}
}

func main() {
	initData()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", homePage)
	mux.HandleFunc("GET /reflect", echo)
	mux.HandleFunc("POST /reflect", echo)
	mux.HandleFunc("POST /auth", getToken)
	mux.HandleFunc("GET /cookie", setCookie)

	mux.HandleFunc("GET /product", getProducts)
	mux.HandleFunc("GET /product/{id}", getProduct)
	mux.HandleFunc("POST /product", requireAuth(createProduct))
	mux.HandleFunc("DELETE /product/{id}", requireAuth(deleteProduct))

	mux.HandleFunc("GET /order", getOrders)
	mux.HandleFunc("GET /order/{id}", getOrder)
	mux.HandleFunc("POST /order", requireAuth(createOrder))

	fmt.Printf("Server starting on localhost:8000\n")
	http.ListenAndServe(":8000", mux)
}
