package domain

import "errors"

type Day string

const (
	Monday    Day = "monday"
	Tuesday   Day = "tuesday"
	Wednesday Day = "wednesday"
	Thursday  Day = "thursday"
	Friday    Day = "friday"
	Saturday  Day = "saturday"
	Sunday    Day = "sunday"
)

type Meal string
const (
	Breakfast Meal = "breakfast"
	Lunch     Meal = "lunch"
	Dinner    Meal = "dinner"
)

func (m Meal) Valid() bool {
	return m == Breakfast || m == Lunch || m == Dinner
}

type Type string

const (
	Veg    Type = "veg"
	NonVeg Type = "non-veg"
)

type MenuItem struct {
	ID   int64
	Day  []Day
	Meal  Meal
	Name string
	Type Type
	ImageURL string
}

func (d Day) Valid() bool {
	switch d {
	case Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, Sunday:
		return true
	}
	return false
}

func (t Type) Valid() bool { return t == Veg || t == NonVeg }

func (it MenuItem) Validate() error {
	if len(it.Day) == 0 {
		return errors.New("at least one day is required")
	}
	for _, d := range it.Day {
		if !d.Valid() {
			return ErrInvalidDay
		}
	}
	if !it.Meal.Valid() { // <-- NEW
		return ErrInvaildMeal
	}
	if it.Name == "" || len(it.Name) > 80 {
		return ErrInvalidName
	}
	if !it.Type.Valid() {
		return ErrInvalidType
	}

	return nil
}
