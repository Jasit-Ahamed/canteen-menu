import { useState, useRef, useEffect } from "react";
import type { FormEvent, DragEvent, ClipboardEvent } from "react";
import axios from "axios";
import { ImagePlus, X } from "lucide-react";

import Button from "../../../components/Button";
import Input from "../../../components/Input";
import Modal from "../../../components/Modal";

import { updateMenuItem } from "../services/menu.service";
import type { Day, FoodType, MealCategory, MenuItem } from "../types/menu.types";

interface EditMenuItemModalProps {
  isOpen: boolean;
  onClose: () => void;
  onUpdated: () => void;
  item: MenuItem | null;
}

const DAYS: Day[] = [
  "monday", "tuesday", "wednesday", "thursday",
  "friday", "saturday", "sunday",
];

const EditMenuItemModal = ({
  isOpen,
  onClose,
  onUpdated,
  item,
}: EditMenuItemModalProps) => {
  const [name, setName]               = useState("");
  const [day, setDay]                 = useState<Day>("monday");
  const [type, setType]               = useState<FoodType>("veg");
  const [meal, setMeal]               = useState<MealCategory>("lunch");
  const [imageData, setImageData]     = useState("");
  const [dragOver, setDragOver]       = useState(false);
  const [error, setError]             = useState("");
  const [saving, setSaving]           = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (item) {
      setName(item.name);
      setDay(item.day);
      setType(item.type);
      setMeal(item.meal ?? "lunch");
      setImageData(item.image_url ?? "");
      setError("");
    }
  }, [item?.id]);

  const resetAndClose = () => {
    setError("");
    onClose();
  };

  const loadFile = (file: File) => {
    if (!file.type.startsWith("image/")) return;
    const reader = new FileReader();
    reader.onload = (e) => setImageData(e.target?.result as string);
    reader.readAsDataURL(file);
    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  const handlePaste = (e: ClipboardEvent<HTMLDivElement>) => {
    const file = Array.from(e.clipboardData.items)
      .find((i) => i.type.startsWith("image/"))
      ?.getAsFile();
    if (file) loadFile(file);
  };

  const handleDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file) loadFile(file);
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (!item) return;

    if (!name.trim()) {
      setError("Please enter a food item name.");
      return;
    }

    try {
      setSaving(true);
      setError("");

      const image_url = imageData;

      await updateMenuItem(item.id, {
        name: name.trim(),
        day,
        type,
        meal,
        image_url,
      });

      onUpdated();
      onClose();
    } catch (err: unknown) {
      if (axios.isAxiosError(err)) {
        setError(
          err.response?.data?.message ||
          err.response?.data?.error   ||
          err.message                 ||
          "Unable to update menu item."
        );
      } else if (err instanceof Error) {
        setError(err.message);
      } else {
        setError("Something went wrong while updating the menu item.");
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={resetAndClose} title="Edit Menu Item">
      <form className="menu-form" onSubmit={handleSubmit}>

        <Input
          id="edit-food-name"
          label="Food Item Name"
          placeholder="e.g. Paneer Butter Masala"
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={80}
          required
        />

        <div className="form-row">
          <div className="form-group">
            <label htmlFor="edit-menu-day">Day</label>
            <select
              id="edit-menu-day"
              value={day}
              onChange={(e) => setDay(e.target.value as Day)}
            >
              {DAYS.map((d) => (
                <option key={d} value={d}>
                  {d.charAt(0).toUpperCase() + d.slice(1)}
                </option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="edit-food-type">Food Type</label>
            <select
              id="edit-food-type"
              value={type}
              onChange={(e) => setType(e.target.value as FoodType)}
            >
              <option value="veg">Vegetarian</option>
              <option value="non-veg">Non-Vegetarian</option>
            </select>
          </div>
        </div>

        <div className="form-group">
          <label htmlFor="edit-meal">Meal Category</label>
          <select
            id="edit-meal"
            value={meal}
            onChange={(e) => setMeal(e.target.value as MealCategory)}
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
          <Button type="button" variant="secondary" onClick={resetAndClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? "Saving..." : "Update Item"}
          </Button>
        </div>

      </form>
    </Modal>
  );
};

export default EditMenuItemModal;
