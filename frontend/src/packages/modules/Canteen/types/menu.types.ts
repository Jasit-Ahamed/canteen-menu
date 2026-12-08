
export type Day =
  | "monday"
  | "tuesday"
  | "wednesday"
  | "thursday"
  | "friday"
  | "saturday"
  | "sunday";

export type FoodType = "veg" | "non-veg";

export type MealCategory = "breakfast" | "lunch" | "dinner";

export interface MenuItem {
  id: number;
  day: Day;
  name: string;
  type: FoodType;
  meal: MealCategory;
  image_url?: string;
}

export interface MenuPayload {
  day: Day;
  name: string;
  type: FoodType;
  meal: MealCategory;
  image_url?: string;
}

export interface MenuResponse {
  items: MenuItem[];
}

export interface ApiError {
  error: string;
  message: string;
}
