package domain

import "testing"

func TestMenuItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		item    MenuItem
		wantErr error
	}{
		// Valid items
		{"valid breakfast", MenuItem{Day: Monday, Meal: Breakfast, Name: "Pancakes", Type: Veg}, nil},
		{"valid lunch", MenuItem{Day: Tuesday, Meal: Lunch, Name: "Paneer", Type: Veg}, nil},
		{"valid dinner", MenuItem{Day: Friday, Meal: Dinner, Name: "Chicken", Type: NonVeg}, nil},
		
		// Invalid items
		{"bad day", MenuItem{Day: "funday", Meal: Lunch, Name: "Pizza", Type: Veg}, ErrInvalidDay},
		{"bad meal", MenuItem{Day: Monday, Meal: "midnight_snack", Name: "Pizza", Type: Veg}, ErrInvaildMeal}, // New test
		{"empty name", MenuItem{Day: Monday, Meal: Lunch, Name: "", Type: Veg}, ErrInvalidName},
		{"bad type", MenuItem{Day: Monday, Meal: Lunch, Name: "Paneer", Type: "meat"}, ErrInvalidType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.item.Validate()
			if got != tt.wantErr {
				t.Fatalf("want %v, got %v", tt.wantErr, got)
			}
		})
	}
}