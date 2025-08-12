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
	"fmt"
	"net/http"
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
var customers = []Customer{
	{ID: 1, Name: "John Doe", Role: "CEO", Email: "john.doe@example.com", Phone: "123-456-7890", Contacted: true},
	{ID: 2, Name: "Jane Smith", Role: "CTO", Email: "jane.smith@example.com", Phone: "123-456-7890", Contacted: false},
	{ID: 3, Name: "Jim Beam", Role: "CFO", Email: "jim.beam@example.com", Phone: "123-456-7890", Contacted: false},
}

// getNextID returns the next available ID for a new customer.
func getNextID() int {
	maxID := 0
	for _, customer := range customers {
		if customer.ID > maxID {
			maxID = customer.ID
		}
	}
	return maxID + 1
}

// getCustomers handles GET /customers and returns all customers as a JSON array.
func getCustomers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customers)
}

// getCustomer handles GET /customers/{id} and returns a single customer as a JSON object.
func getCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}
	
	for _, customer := range customers {
		if customer.ID == id {
			json.NewEncoder(w).Encode(customer)
			w.WriteHeader(http.StatusOK)
			return
		}
	}
	
	http.Error(w, "Customer not found", http.StatusNotFound)
}

// createCustomer handles POST /customers and creates a new customer.
func createCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var newCustomer Customer
	json.NewDecoder(r.Body).Decode(&newCustomer)
	
	newCustomer.ID = getNextID()
	customers = append(customers, newCustomer)
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newCustomer)
}

// updateCustomer handles PUT /customers/{id} and updates an existing customer.
func updateCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}
	
	for i, customer := range customers {
		if customer.ID == id {
			var updatedCustomer Customer
			json.NewDecoder(r.Body).Decode(&updatedCustomer)
			customers[i] = updatedCustomer
			json.NewEncoder(w).Encode(customers)
			w.WriteHeader(http.StatusOK)
			return
		}
	}
	
	http.Error(w, "Customer not found", http.StatusNotFound)
}

// deleteCustomer handles DELETE /customers/{id} and removes a customer.
func deleteCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}
	
	for i, customer := range customers {
		if customer.ID == id {
			customers = append(customers[:i], customers[i+1:]...)
			json.NewEncoder(w).Encode(customers)
			w.WriteHeader(http.StatusOK)
			return
		}
	}
	
	http.Error(w, "Customer not found", http.StatusNotFound)
}

func main() {
	r := mux.NewRouter()
	
	// Serve static HTML at the home route
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})
	
	// Customer API routes
	r.HandleFunc("/customers", getCustomers).Methods("GET")
	r.HandleFunc("/customers/{id}", getCustomer).Methods("GET")
	r.HandleFunc("/customers", createCustomer).Methods("POST")
	r.HandleFunc("/customers/{id}", updateCustomer).Methods("PUT")
	r.HandleFunc("/customers/{id}", deleteCustomer).Methods("DELETE")
	
	fmt.Println("Server is running on port 3000...")
	http.ListenAndServe(":3000", r)
}
