package domain

import "testing"

func TestMenuItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		item    MenuItem
		wantErr error
	}{
		{"valid veg", MenuItem{Day: Monday, Name: "Paneer", Type: Veg}, nil},
		{"valid non-veg", MenuItem{Day: Tuesday, Name: "Chicken", Type: NonVeg}, nil},
		{"bad day", MenuItem{Day: "funday", Name: "Paneer", Type: Veg}, ErrInvalidDay},
		{"empty name", MenuItem{Day: Monday, Name: "", Type: Veg}, ErrInvalidName},
		{"bad type", MenuItem{Day: Monday, Name: "Paneer", Type: "meat"}, ErrInvalidType},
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
