package delivery

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"canteen-menu/internal/httpx"
)

func (h *MenuHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// Limit file size to 5MB
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)

	// Parse the file (the frontend must use the key "image")
	file, handler, err := r.FormFile("image")
	if err != nil {
		httpx.WriteJSON(w, 400, map[string]string{"error": "File too large or invalid"})
		return
	}
	defer file.Close()

	// Create a unique name (e.g., 1701981234.jpg)
	ext := filepath.Ext(handler.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().Unix(), ext)

	// Create the uploads directory if it doesn't exist
	os.MkdirAll("./uploads", os.ModePerm)

	// Save the file to disk
	dst, err := os.Create(filepath.Join("./uploads", filename))
	if err != nil {
		httpx.WriteJSON(w, 500, map[string]string{"error": "Failed to save file"})
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	// Return the URL to the frontend
	imageURL := "/uploads/" + filename
	httpx.WriteJSON(w, 200, map[string]string{"image_url": imageURL})
}