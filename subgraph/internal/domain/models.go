package domain

// User represents the customer domain entity
type User struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	SSN        string `json:"ssn"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	Salary     string `json:"salary"`
	Department string `json:"department,omitempty"`
}

// Account represents the financial account domain entity
type Account struct {
	ID            string  `json:"id"`
	AccountNumber string  `json:"accountNumber"`
	Balance       float64 `json:"balance"`
	Currency      string  `json:"currency"`
	AccountType   string  `json:"accountType"`
	OwnerID       string  `json:"ownerId"`
	Status        string  `json:"status"`
}
