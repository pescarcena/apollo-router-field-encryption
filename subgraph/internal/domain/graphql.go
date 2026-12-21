package domain

import (
	"regexp"
)

// GraphQLRequest represents an incoming GraphQL HTTP payload
type GraphQLRequest struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName,omitempty"`
	Variables     map[string]interface{} `json:"variables,omitempty"`
}

// GraphQLResponse represents a standard GraphQL JSON response
type GraphQLResponse struct {
	Data   interface{}    `json:"data,omitempty"`
	Errors []GraphQLError `json:"errors,omitempty"`
}

// GraphQLError represents an error element in a GraphQL response
type GraphQLError struct {
	Message string `json:"message"`
}

// Security & Header Constants
const (
	HeaderEncryptedSessionKey = "X-Encrypted-Session-Key"
	HeaderAppCode             = "APP-CODE"
	HeaderAuthorization       = "Authorization"
	HeaderContentType         = "Content-Type"
)

var fieldRegex = regexp.MustCompile(`\b([a-zA-Z_][a-zA-Z0-9_]*)\b`)

// ParseRequestedFields extracts top-level and nested field names from a GraphQL query string
func ParseRequestedFields(query string) map[string]bool {
	fields := make(map[string]bool)
	keywords := map[string]bool{
		"query": true, "mutation": true, "users": true, "user": true,
		"accounts": true, "account": true, "accountsByOwner": true,
		"limit": true, "offset": true, "id": false, "ownerId": true,
		"_service": true, "sdl": true,
	}

	matches := fieldRegex.FindAllString(query, -1)
	for _, m := range matches {
		if skip, isKeyword := keywords[m]; isKeyword && skip {
			continue
		}
		fields[m] = true
	}
	return fields
}

// FilterUserFields returns a map containing only the fields explicitly requested in the query
func FilterUserFields(u User, requested map[string]bool) map[string]interface{} {
	m := make(map[string]interface{})
	if requested["id"] {
		m["id"] = u.ID
	}
	if requested["name"] {
		m["name"] = u.Name
	}
	if requested["email"] {
		m["email"] = u.Email
	}
	if requested["ssn"] {
		m["ssn"] = u.SSN
	}
	if requested["phone"] {
		m["phone"] = u.Phone
	}
	if requested["address"] {
		m["address"] = u.Address
	}
	if requested["salary"] {
		m["salary"] = u.Salary
	}
	if requested["department"] && u.Department != "" {
		m["department"] = u.Department
	}
	return m
}

// FilterAccountFields returns a map containing only the account fields explicitly requested
func FilterAccountFields(a Account, requested map[string]bool) map[string]interface{} {
	m := make(map[string]interface{})
	if requested["id"] {
		m["id"] = a.ID
	}
	if requested["accountNumber"] {
		m["accountNumber"] = a.AccountNumber
	}
	if requested["balance"] {
		m["balance"] = a.Balance
	}
	if requested["currency"] {
		m["currency"] = a.Currency
	}
	if requested["accountType"] {
		m["accountType"] = a.AccountType
	}
	if requested["ownerId"] {
		m["ownerId"] = a.OwnerID
	}
	if requested["status"] {
		m["status"] = a.Status
	}
	return m
}
