/*
The project represents the backend of a customer relationship management (CRM) web application. As users interact with the app via some user interface, your server will support all of the functionalities:

Getting a list of all customers
Getting data for a single customer
Adding a customer
Updating a customer's information
Removing a customer

1. Create a representation of a Customer as a collection of typed fields.
2. Store your customer data (including "seed" data) in a data structure that allows for CRUD operations. You'll want to be able to add new Customer entries to this data structure, as well as read from it, update data within it, and delete any items from it.
3. Define the server endpoints as well as the logical HTTP methods associated with them. For example, a user making a GET request the /customers route would probably expect a list of customers to be returned. On the other hand, POST to the same route would have different expectations. Think about how you could implement a router.
4. Assign handlers for each such request (e.g., a dedicated handler for GET /customers)
5. Build each handler to handle incoming request bodies and return logical responses. Incoming data may need to be interpreted, parsed, and/or converted to different media. How would you accomplish that?
6. Ensure that each handler performs the necessary operations on the data structure you choose to represent your database.

Getting a single customer through a /customers/{id} path
Getting all customers through a the /customers path
Creating a customer through a /customers path
Updating a customer through a /customers/{id} path
Deleting a customer through a /customers/{id} path

The application leverages the encoding/json package to return JSON values (i.e., not text, etc.) to the user.

The home route is a client API endpoint, and includes a brief overview of the API (e.g., available endpoints). Note: This is the only route that does not return a JSON response. (Serve static HTML at the home ("/") route)

The "database" data structure is non-empty. That is, prior to any CRUD operations performed by the user (e.g., adding a customer), the database includes at least three existing (i.e., "hard-coded") customers.

Customers in the database have unique ID values (i.e., no two customers have the same ID value).

If the user queries for a customer that doesn't exist (i.e., when getting a customer, updating a customer, or deleting a customer), the server response includes:

*/

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Customer struct {
	ID int `json:"id"`
	Name string `json:"name"` // Full name of the customer
	Role string `json:"role"` // Role of the customer in the company
	Email string `json:"email"` // Email of the customer
	Phone string `json:"phone"` // Phone number of the customer
	Contacted bool `json:"contacted"` // Indicates if the customer has been contacted
}

var customers = []Customer{
	{ID: 1, Name: "John Doe", Role: "CEO", Email: "john.doe@example.com", Phone: "123-456-7890", Contacted: true},
	{ID: 2, Name: "Jane Smith", Role: "CTO", Email: "jane.smith@example.com", Phone: "123-456-7890", Contacted: false},
	{ID: 3, Name: "Jim Beam", Role: "CFO", Email: "jim.beam@example.com", Phone: "123-456-7890", Contacted: false},
}

// getNextID returns the next available ID for a new customer
func getNextID() int {
	maxID := 0
	for _, customer := range customers {
		if customer.ID > maxID {
			maxID = customer.ID
		}
	}
	return maxID + 1
}

// getCustomers returns all customers as a JSON array
func getCustomers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customers)
}

// getCustomer returns a single customer as a JSON object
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

// createCustomer creates a new customer and adds it to the customers slice
func createCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var newCustomer Customer
	json.NewDecoder(r.Body).Decode(&newCustomer)
	
	newCustomer.ID = getNextID()
	
	customers = append(customers, newCustomer)
	json.NewEncoder(w).Encode(customers)
	w.WriteHeader(http.StatusCreated)
}

// updateCustomer updates an existing customer in the customers slice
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

// deleteCustomer deletes a customer from the customers slice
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
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})
	r.HandleFunc("/customers", getCustomers).Methods("GET")
	r.HandleFunc("/customers/{id}", getCustomer).Methods("GET")
	r.HandleFunc("/customers", createCustomer).Methods("POST")
	r.HandleFunc("/customers/{id}", updateCustomer).Methods("PUT")
	r.HandleFunc("/customers/{id}", deleteCustomer).Methods("DELETE")
	fmt.Println("Server is running on port 3000...")
	http.ListenAndServe(":3000", r)
}





