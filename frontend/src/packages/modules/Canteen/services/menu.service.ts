import { api } from "../../../../api";

import type {
  MenuItem,
  MenuPayload,
  MenuResponse,
  Day,
  FoodType,
  MealCategory,
} from "../types/menu.types";

const normalizeMenuItem = (item: any): MenuItem => ({
  id:        Number(item.ID        ?? item.id),
  day:       (item.Day             ?? item.day)        as Day,
  name:      item.Name             ?? item.name        ?? "",
  type:      (item.Type            ?? item.type)       as FoodType,
  meal:      (item.Meal            ?? item.meal        ?? item.meal_category ?? "lunch") as MealCategory,
  image_url: item.ImageURL         ?? item.image_url   ?? "",
});

export const getMenuItems = async (
  day?: Day
): Promise<MenuItem[]> => {
  const response = await api.get<MenuResponse | MenuItem[]>("/api/menu/", {
    params: day ? { day } : {},
  });

  const data = response.data;
  const items = Array.isArray(data)
    ? data
    : (data as any)?.Items ?? (data as any)?.items ?? [];

  return items.map(normalizeMenuItem);
};

export const createMenuItem = async (
  payload: MenuPayload
): Promise<MenuItem> => {
  const response = await api.post("/api/menu/", payload);
  return normalizeMenuItem(response.data);
};

export const updateMenuItem = async (
  id: number,
  payload: MenuPayload
): Promise<MenuItem> => {
  const response = await api.put(`/api/menu/${id}`, payload);
  return normalizeMenuItem(response.data);
};

export const deleteMenuItem = async (id: number): Promise<void> => {
  if (!Number.isInteger(id) || id <= 0) {
    throw new Error("Invalid menu item ID");
  }

  await api.delete(`/api/menu/${id}`);
};
