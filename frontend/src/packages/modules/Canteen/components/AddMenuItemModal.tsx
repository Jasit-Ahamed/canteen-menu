import { useState, useRef } from "react";
import type { FormEvent, DragEvent, ClipboardEvent } from "react";
import axios from "axios";

import { ImagePlus, X } from "lucide-react";

import Button from "../../../components/Button";
import Input from "../../../components/Input";
import Modal from "../../../components/Modal";

import { createMenuItem } from "../services/menu.service";
import type { Day, FoodType, MealCategory } from "../types/menu.types";

interface AddMenuItemModalProps {
  isOpen: boolean;
  onClose: () => void;
  onCreated: () => void;
}

const DAYS: Day[] = [
  "monday", "tuesday", "wednesday", "thursday",
  "friday", "saturday", "sunday",
];

const AddMenuItemModal = ({
  isOpen,
  onClose,
  onCreated,
}: AddMenuItemModalProps) => {
  const [name, setName] = useState("");
  const [imageData, setImageData] = useState("");
  const [dragOver, setDragOver] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const loadFile = (file: File) => {
    if (!file.type.startsWith("image/")) return;
    const reader = new FileReader();
    reader.onload = (e) => setImageData(e.target?.result as string);
    reader.readAsDataURL(file);
  };

  const handlePaste = (e: ClipboardEvent<HTMLDivElement>) => {
    const file = Array.from(e.clipboardData.items)
      .find((item) => item.type.startsWith("image/"))
      ?.getAsFile();
    if (file) loadFile(file);
  };

  const handleDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file) loadFile(file);
  };
  const [day, setDay] = useState<Day>(
    DAYS[(new Date().getDay() + 6) % 7]
  );
  const [type, setType] = useState<FoodType>("veg");
  const [mealCategory, setMealCategory] = useState<MealCategory>("lunch");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (!name.trim()) {
      setError("Please enter a food item name.");
      return;
    }

    try {
      setSaving(true);
      setError("");

      const image_url = imageData;

      await createMenuItem({
        name: name.trim(),
        day,
        type,
        meal: mealCategory,
        image_url,
      });

      setName("");
      setImageData("");
      setType("veg");
      setMealCategory("lunch");

      onCreated();
      onClose();
    } catch (err: unknown) {
      console.error("ADD MENU ITEM ERROR:", err);

      if (axios.isAxiosError(err)) {
        setError(
          err.response?.data?.message ||
          err.response?.data?.error ||
          err.message ||
          "Unable to add menu item."
        );
      } else if (err instanceof Error) {
        setError(err.message);
      } else {
        setError("Something went wrong while adding the menu item.");
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Add Menu Item">
      <form className="menu-form" onSubmit={handleSubmit}>

        <Input
          id="food-name"
          label="Food Item Name"
          placeholder="e.g. Paneer Butter Masala"
          value={name}
          onChange={(event) => setName(event.target.value)}
          maxLength={80}
          required
        />

        <div className="form-row">
          <div className="form-group">
            <label htmlFor="menu-day">Day</label>
            <select
              id="menu-day"
              value={day}
              onChange={(event) => setDay(event.target.value as Day)}
            >
              {DAYS.map((item) => (
                <option key={item} value={item}>
                  {item.charAt(0).toUpperCase() + item.slice(1)}
                </option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="food-type">Food Type</label>
            <select
              id="food-type"
              value={type}
              onChange={(event) => setType(event.target.value as FoodType)}
            >
              <option value="veg">Vegetarian</option>
              <option value="non-veg">Non-Vegetarian</option>
            </select>
          </div>
        </div>

        <div className="form-group">
          <label htmlFor="meal-category">Meal Category</label>
          <select
            id="meal-category"
            value={mealCategory}
            onChange={(event) => setMealCategory(event.target.value as MealCategory)}
          >
            <option value="breakfast">🌅 Breakfast</option>
            <option value="lunch">☀️ Lunch</option>
            <option value="dinner">🌙 Dinner</option>
          </select>
        </div>

        <div className="form-group">
          <label>Food Image</label>
          <div
            className={`image-drop-zone${dragOver ? " drag-over" : ""}${imageData ? " has-image" : ""}`}
            tabIndex={0}
            onPaste={handlePaste}
            onDrop={handleDrop}
            onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
            onDragLeave={() => setDragOver(false)}
            onClick={() => !imageData && fileInputRef.current?.click()}
          >
            {imageData ? (
              <>
                <img src={imageData} alt="Food preview" />
                <button
                  type="button"
                  className="image-drop-remove"
                  onClick={(e) => { e.stopPropagation(); setImageData(""); }}
                  aria-label="Remove image"
                >
                  <X size={14} />
                </button>
              </>
            ) : (
              <div className="image-drop-placeholder">
                <div className="image-drop-icon">
                  <ImagePlus size={26} />
                </div>
                <p className="image-drop-title">Drop image here or click to browse</p>
                <p className="image-drop-hint">Supports PNG, JPG, WEBP · or paste with Ctrl+V</p>
              </div>
            )}
          </div>
          <input
            ref={fileInputRef}
            type="file"
            accept="image/*"
            style={{ display: "none" }}
            onChange={(e) => { const f = e.target.files?.[0]; if (f) loadFile(f); }}
          />
        </div>

        {error && <p className="form-error">{error}</p>}

        <div className="form-actions">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? "Saving..." : "Add Item"}
          </Button>
        </div>

      </form>
    </Modal>
  );
};

export default AddMenuItemModal;
