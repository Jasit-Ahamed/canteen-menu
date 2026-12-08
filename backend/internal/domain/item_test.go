package domain

import "testing"

func TestMenuItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		item    MenuItem
		wantErr error
	}{
		// Valid items
		{
			name:    "valid single day",
			item:    MenuItem{Day: []Day{Monday}, Meal: Breakfast, Name: "Pancakes", Type: Veg},
			wantErr: nil,
		},
		{
			name:    "valid multiple days",
			item:    MenuItem{Day: []Day{Monday, Wednesday, Friday}, Meal: Lunch, Name: "Paneer", Type: Veg},
			wantErr: nil,
		},
		
		// Invalid items
		{
			name:    "empty days array",
			item:    MenuItem{Day: []Day{}, Meal: Lunch, Name: "Pizza", Type: Veg},
			wantErr: ErrInvalidDay, // Ensure your Validate() returns this for empty arrays
		},
		{
			name:    "contains invalid day",
			item:    MenuItem{Day: []Day{Monday, "funday"}, Meal: Lunch, Name: "Pizza", Type: Veg},
			wantErr: ErrInvalidDay,
		},
		{
			name:    "bad meal",
			item:    MenuItem{Day: []Day{Monday}, Meal: "midnight_snack", Name: "Pizza", Type: Veg},
			wantErr: ErrInvaildMeal, 
		},
		{
			name:    "empty name",
			item:    MenuItem{Day: []Day{Monday}, Meal: Lunch, Name: "", Type: Veg},
			wantErr: ErrInvalidName,
		},
		{
			name:    "bad type",
			item:    MenuItem{Day: []Day{Monday}, Meal: Lunch, Name: "Paneer", Type: "meat"},
			wantErr: ErrInvalidType,
		},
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