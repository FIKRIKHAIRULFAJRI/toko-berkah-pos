package server

import (
	"bytes"
	"image/jpeg"
	"io"
	"net/http"
)

type productPhoto []byte

func readProductPhoto(r *catalogRequest) (any, error) {
	var photo productPhoto
	err := r.tx.QueryRow(r.Context(), `SELECT f.jpeg FROM pos.product_photos f JOIN pos.products p ON p.id=f.product_id
		WHERE p.id=$1 AND ($2 OR (p.is_active AND p.archived_at IS NULL))`, r.PathValue("product"), r.user.Role == "MANAGER").Scan((*[]byte)(&photo))
	return photo, err
}

func saveProductPhoto(r *catalogRequest) (any, error) {
	if r.Header.Get("Content-Type") != "image/jpeg" {
		return nil, invalid
	}
	raw, err := io.ReadAll(http.MaxBytesReader(r.w, r.Body, 1<<20))
	if err != nil {
		return nil, invalid
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 800 || cfg.Height > 800 {
		return nil, invalid
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, invalid
	}
	var clean bytes.Buffer
	if err := jpeg.Encode(&clean, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	if _, err := lockProduct(r); err != nil {
		return nil, err
	}
	_, err = r.tx.Exec(r.Context(), `INSERT INTO pos.product_photos(product_id,jpeg) VALUES($1,$2)
		ON CONFLICT(product_id) DO UPDATE SET jpeg=excluded.jpeg, revision=pos.product_photos.revision+1`,
		r.PathValue("product"), clean.Bytes())
	return fields{"id": r.PathValue("product")}, err
}
