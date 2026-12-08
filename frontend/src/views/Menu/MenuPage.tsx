
import { useEffect, useState } from "react";
import {
  Utensils,
  Plus,
  Pencil,
  Trash2,
  Leaf,
  Flame,
  CalendarDays,
} from "lucide-react";

import Button from "../../packages/components/Button";
import Card from "../../packages/components/Card";
import { PermissionGuard } from "../../packages/rbac";

import AddMenuItemModal from "../../packages/modules/Canteen/components/AddMenuItemModal";
import EditMenuItemModal from "../../packages/modules/Canteen/components/EditMenuItemModal";

import {
  getMenuItems,
  deleteMenuItem,
} from "../../packages/modules/Canteen/services/menu.service";

import type {
  MenuItem,
  Day,
  MealCategory,
} from "../../packages/modules/Canteen/types/menu.types";

const DAYS: { key: Day; label: string; short: string }[] = [
  { key: "monday",    label: "Monday",    short: "Mon" },
  { key: "tuesday",   label: "Tuesday",   short: "Tue" },
  { key: "wednesday", label: "Wednesday", short: "Wed" },
  { key: "thursday",  label: "Thursday",  short: "Thu" },
  { key: "friday",    label: "Friday",    short: "Fri" },
  { key: "saturday",  label: "Saturday",  short: "Sat" },
  { key: "sunday",    label: "Sunday",    short: "Sun" },
];

const MEAL_CATEGORIES: { key: MealCategory; label: string; emoji: string }[] = [
  { key: "breakfast", label: "Breakfast", emoji: "🌅" },
  { key: "lunch",     label: "Lunch",     emoji: "☀️" },
  { key: "dinner",    label: "Dinner",    emoji: "🌙" },
];

// Automatically identify today's day using the browser's local date
const getTodayDay = (): Day => {
  const keys: Day[] = [
    "sunday", "monday", "tuesday", "wednesday",
    "thursday", "friday", "saturday",
  ];
  return keys[new Date().getDay()];
};

const MenuPage = () => {
  const [selectedDay, setSelectedDay] = useState<Day>(getTodayDay());
  const todayKey = getTodayDay();
  const [menuItems, setMenuItems] = useState<MenuItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  // Controls Add Menu Item modal
  const [isAddModalOpen, setIsAddModalOpen] = useState(false);

  // Controls Edit Menu Item modal
  const [editItem, setEditItem] = useState<MenuItem | null>(null);

  // Fetch menu for the selected day
  const fetchMenu = async () => {
    try {
      setLoading(true);
      setError("");

      const items = await getMenuItems(selectedDay);
      setMenuItems(Array.isArray(items) ? items : []);
    } catch {
      setError("Unable to load today's menu. Please check the backend.");
    } finally {
      setLoading(false);
    }
  };

  // Re-fetch whenever selected day changes
  useEffect(() => {
    fetchMenu();
  }, [selectedDay]);

  // Automatically advance to the real current day if the app stays open overnight
  useEffect(() => {
    const interval = window.setInterval(() => {
      const currentDay = getTodayDay();
      setSelectedDay((prev) => (prev !== currentDay ? currentDay : prev));
    }, 60000);

    return () => window.clearInterval(interval);
  }, []);

  // Delete menu item
  const handleDelete = async (id: number) => {
    const confirmed = window.confirm(
      "Are you sure you want to delete this item?"
    );

    if (!confirmed) return;

    try {
      await deleteMenuItem(id);
      await fetchMenu();
    } catch {
      setError("Unable to delete menu item.");
    }
  };

  // Calculate menu statistics
  const vegCount = menuItems.filter(
    (item) => item.type === "veg"
  ).length;

  const nonVegCount = menuItems.filter(
    (item) => item.type === "non-veg"
  ).length;

  const formattedDate = new Date().toLocaleDateString("en-IN", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  });

  return (
    <div className="menu-page">

      {/* Welcome Banner */}
      <section className="menu-hero">
        <div className="hero-content">
          <span className="hero-label">
            <Utensils size={15} />
            FRESH FROM OUR KITCHEN
          </span>

          <h1>
            Good food.
            <br />
            <span>Good mood.</span>
          </h1>

          <p>
            Discover what's cooking at your canteen.
            Fresh meals, made for you every day.
          </p>

          <div className="hero-date">
            <CalendarDays size={16} />
            {formattedDate}
          </div>
        </div>

        <div className="hero-decoration">
          <Utensils size={120} strokeWidth={0.8} />
        </div>
      </section>

      {/* Today's Menu Heading */}
      <section className="menu-section-heading">
        <div>
          <span className="section-eyebrow">
            YOUR DAILY FOOD EXPERIENCE
          </span>
          <h2>Today's Menu</h2>
          <p>Here's what's available at the canteen today.</p>
        </div>

        <PermissionGuard permission="menu:create">
          <Button onClick={() => setIsAddModalOpen(true)}>
            <Plus size={17} />
            Add Item
          </Button>
        </PermissionGuard>
      </section>

      {/* Menu Statistics */}
      <section className="menu-stats">
        <div className="stat-card">
          <div className="stat-icon total-icon">
            <Utensils size={21} />
          </div>
          <div>
            <span>Total Items</span>
            <strong>{menuItems.length}</strong>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon veg-icon">
            <Leaf size={21} />
          </div>
          <div>
            <span>Vegetarian</span>
            <strong>{vegCount}</strong>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon nonveg-icon">
            <Flame size={21} />
          </div>
          <div>
            <span>Non-Vegetarian</span>
            <strong>{nonVegCount}</strong>
          </div>
        </div>
      </section>

      {/* Day Selector */}
      <section className="day-selector-section">
        <div className="day-selector">
          {DAYS.map(({ key, label, short }) => (
            <button
              key={key}
              type="button"
              className={`day-tab${selectedDay === key ? " active" : ""}${todayKey === key ? " is-today" : ""}`}
              onClick={() => setSelectedDay(key)}
            >
              <span className="day-tab-short">{short}</span>
              <span className="day-tab-label">{label}</span>
              {todayKey === key && <span className="day-tab-dot" />}
            </button>
          ))}
        </div>
      </section>

      {/* Food Items grouped by Meal Category */}
      <section className="food-section">
        <div className="food-section-heading">
          <div>
            <h2>
              {selectedDay.charAt(0).toUpperCase() + selectedDay.slice(1)} Specials
            </h2>
            <p>{selectedDay === todayKey ? "Freshly prepared for today" : `Menu for ${selectedDay.charAt(0).toUpperCase() + selectedDay.slice(1)}`}</p>
          </div>
          <span className="item-count">
            {menuItems.length} Items
          </span>
        </div>

        {loading && (
          <div className="menu-message">
            <div className="loading-spinner" />
            <p>Preparing today's menu...</p>
          </div>
        )}

        {error && (
          <div className="menu-error">
            {error}
            <button type="button" onClick={fetchMenu}>
              Try Again
            </button>
          </div>
        )}

        {!loading && !error && (
          menuItems.length === 0 ? (
            <div className="empty-menu">
              <div className="empty-menu-icon"><Utensils size={35} /></div>
              <h3>No menu items yet</h3>
              <p>No food items have been added for this day.</p>
            </div>
          ) : (
            MEAL_CATEGORIES.map(({ key, label, emoji }) => {
              const items = menuItems.filter((i) => i.meal === key);
              if (items.length === 0) return null;
              return (
                <div key={key} className="meal-category-section">
                  <div className="meal-category-heading">
                    <span className="meal-category-emoji">{emoji}</span>
                    <div>
                      <h3>{label}</h3>
                      <span className="item-count">{items.length} {items.length === 1 ? "Item" : "Items"}</span>
                    </div>
                  </div>
                  <div className="menu-grid">
                    {items.map((item) => (
                      <Card key={item.id}>
                        <div className="food-card">
                          <div className="food-card-image">
                            {item.image_url ? (
                              <img
                                src={item.image_url}
                                alt={item.name}
                                onError={(e) => {
                                  (e.currentTarget.parentElement as HTMLElement).classList.add("no-image");
                                  e.currentTarget.style.display = "none";
                                }}
                              />
                            ) : (
                              <div className="food-card-image-placeholder">
                                <Utensils size={32} strokeWidth={1.2} />
                              </div>
                            )}
                          </div>
                          <div className="food-card-body">
                            <div className="food-card-top">
                              <span className={`food-badge ${item.type === "veg" ? "veg" : "non-veg"}`}>
                                {item.type === "veg" ? <Leaf size={11} /> : <Flame size={11} />}
                                {item.type === "veg" ? "Vegetarian" : "Non-Veg"}
                              </span>
                              <span className="food-day">{label.toUpperCase()}</span>
                            </div>
                            <div className="food-card-info">
                              <h3>{item.name}</h3>
                              <p>Freshly prepared for our canteen community.</p>
                            </div>
                            <div className="food-card-footer">
                              <span className="food-status">
                                <span />
                                Available
                              </span>
                              <PermissionGuard permission="menu:update">
                                <div className="menu-actions">
                                  <button
                                    type="button"
                                    aria-label="Edit item"
                                    data-tooltip="Edit"
                                    onClick={() => setEditItem(item)}
                                  >
                                    <Pencil size={15} />
                                  </button>
                                  <PermissionGuard permission="menu:delete">
                                    <button
                                      type="button"
                                      aria-label="Delete item"
                                      data-tooltip="Delete"
                                      onClick={() => handleDelete(item.id)}
                                    >
                                      <Trash2 size={15} />
                                    </button>
                                  </PermissionGuard>
                                </div>
                              </PermissionGuard>
                            </div>
                          </div>
                        </div>
                      </Card>
                    ))}
                  </div>
                </div>
              );
            })
          )
        )}
      </section>

      {/* Add Menu Item Modal */}
      <AddMenuItemModal
        isOpen={isAddModalOpen}
        onClose={() => setIsAddModalOpen(false)}
        onCreated={fetchMenu}
      />

      {/* Edit Menu Item Modal */}
      <EditMenuItemModal
        isOpen={editItem !== null}
        onClose={() => setEditItem(null)}
        onUpdated={fetchMenu}
        item={editItem}
      />

    </div>
  );
};

export default MenuPage;
