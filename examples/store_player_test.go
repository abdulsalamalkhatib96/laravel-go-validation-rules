package examples

import (
	"context"
	"testing"

	"go.laravel.com/validation"
)

func TestStorePlayer(t *testing.T) {
	f := StorePlayer{Name: "عبد السلام", Country: "AE", Phone: "+971501234567", IBAN: "BE68539007547034"}
	if errs, err := validation.Validate(context.Background(), &f); err != nil || len(errs) != 0 {
		t.Fatalf("valid form: %v %v", errs, err)
	}
	f.Phone = "+966501234567"
	f.Name = "123"
	if errs, err := validation.Validate(context.Background(), &f); err != nil || len(errs) != 2 {
		t.Fatalf("invalid form: %v %v", errs, err)
	}
}
