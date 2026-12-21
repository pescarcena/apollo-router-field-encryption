package domain

import (
	"reflect"
	"testing"
)

func TestParseRequestedFields(t *testing.T) {
	query := `query { users(limit: 5, offset: 0) { id name email ssn salary } }`
	fields := ParseRequestedFields(query)

	expected := []string{"id", "name", "email", "ssn", "salary"}
	for _, f := range expected {
		if !fields[f] {
			t.Errorf("expected field '%s' to be parsed as requested", f)
		}
	}
}

func TestFilterUserFields(t *testing.T) {
	u := User{
		ID:         "1",
		Name:       "Valeria Ortega",
		Email:      "vortega@demobank.example",
		SSN:        "PE-10000128",
		Phone:      "+51 987654321",
		Address:    "Calle Las Begonias 415",
		Salary:     "5000 PEN",
		Department: "Operaciones",
	}

	requested := map[string]bool{
		"id":    true,
		"name":  true,
		"email": true,
	}

	filtered := FilterUserFields(u, requested)

	expected := map[string]interface{}{
		"id":    "1",
		"name":  "Valeria Ortega",
		"email": "vortega@demobank.example",
	}

	if !reflect.DeepEqual(filtered, expected) {
		t.Errorf("expected %v, got %v", expected, filtered)
	}

	if _, exists := filtered["salary"]; exists {
		t.Errorf("expected salary to be excluded, but was present")
	}
}
