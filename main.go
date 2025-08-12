// Package main implements a customer relationship management (CRM) web application backend.
// The server supports CRUD operations for customer data including:
// - Getting a list of all customers
// - Getting data for a single customer
// - Adding a customer
// - Updating a customer's information
// - Removing a customer
//
// The application provides the following endpoints:
// - GET /customers - returns all customers
// - GET /customers/{id} - returns a single customer
// - POST /customers - creates a new customer
// - PUT /customers/{id} - updates an existing customer
// - DELETE /customers/{id} - deletes a customer
//
// The home route ("/") serves static HTML with API documentation.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"

	"github.com/gorilla/mux"
)

// Customer represents a customer in the CRM system.
type Customer struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`      // Full name of the customer
	Role      string `json:"role"`      // Role of the customer in the company
	Email     string `json:"email"`     // Email of the customer
	Phone     string `json:"phone"`     // Phone number of the customer
	Contacted bool   `json:"contacted"` // Indicates if the customer has been contacted
}

// customers is the in-memory database of customers with seed data.
// Key is the customer ID.
var customers = map[int]Customer{
	1: {ID: 1, Name: "John Doe", Role: "CEO", Email: "john.doe@example.com", Phone: "123-456-7890", Contacted: true},
	2: {ID: 2, Name: "Jane Smith", Role: "CTO", Email: "jane.smith@example.com", Phone: "123-456-7890", Contacted: false},
	3: {ID: 3, Name: "Jim Beam", Role: "CFO", Email: "jim.beam@example.com", Phone: "123-456-7890", Contacted: false},
}

// createCustomer handles POST /customers and creates a new customer.
func createCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()

	var c Customer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	c.ID = getNextID()
	customers[c.ID] = c

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(c)
}

// deleteCustomer handles DELETE /customers/{id} and removes a customer.
// For convenience (and to mirror the original behavior), it returns the full list after deletion.
func deleteCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "invalid customer ID", http.StatusBadRequest)
		return
	}

	if _, ok := customers[id]; !ok {
		http.Error(w, "customer not found", http.StatusNotFound)
		return
	}

	delete(customers, id)

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(getCustomersList())
}

// getCustomer handles GET /customers/{id} and returns a single customer as a JSON object.
func getCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "invalid customer ID", http.StatusBadRequest)
		return
	}

	c, ok := customers[id]
	if !ok {
		http.Error(w, "customer not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(c)
}

// getCustomers handles GET /customers and returns all customers as a JSON array.
func getCustomers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	list := getCustomersList()
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(list)
}

// getCustomersList returns customers from the map as a slice ordered by ID ascending.
func getCustomersList() []Customer {
	if len(customers) == 0 {
		return []Customer{}
	}

	ids := make([]int, 0, len(customers))
	for id := range customers {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	out := make([]Customer, 0, len(customers))
	for _, id := range ids {
		out = append(out, customers[id])
	}
	return out
}

// getNextID returns the next available ID for a new customer.
func getNextID() int {
	for i := 1; i <= len(customers); i++ {
		if _, ok := customers[i]; !ok {
			return i
		}
	}
	return len(customers) + 1
}

// updateCustomer handles PUT /customers/{id} and updates an existing customer.
// To mirror the original behavior, this responds with the full list after update.
func updateCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	defer r.Body.Close()

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "invalid customer ID", http.StatusBadRequest)
		return
	}

	if _, ok := customers[id]; !ok {
		http.Error(w, "customer not found", http.StatusNotFound)
		return
	}
	
	var c Customer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	
	// Ensure the ID from the URL is authoritative.
	c.ID = id
	customers[id] = c
	
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(getCustomersList())
}

// main starts the HTTP server and registers routes.
func main() {
	r := mux.NewRouter()

	// Serve static HTML at the home route.
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})

	// Customer API routes.
	r.HandleFunc("/customers", getCustomers).Methods(http.MethodGet)
	r.HandleFunc("/customers/{id}", getCustomer).Methods(http.MethodGet)
	r.HandleFunc("/customers", createCustomer).Methods(http.MethodPost)
	r.HandleFunc("/customers/{id}", updateCustomer).Methods(http.MethodPut)
	r.HandleFunc("/customers/{id}", deleteCustomer).Methods(http.MethodDelete)

	log.Println("Server is running on port 3000...")
	log.Fatal(http.ListenAndServe(":3000", r))
}
