package app

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"

	_ "image/gif" // decoders for uploads
	_ "image/png"

	"golang.org/x/image/draw"

	"hearth/internal/domain"
	"hearth/internal/store"
)

// Photo sizes: the stored photo's longest side, and the thumbnail's.
const (
	photoMax  = 2400
	thumbMax  = 480
	maxUpload = 20 << 20
)

// ErrBadPhoto means an upload wasn't a photo Hearth can read.
var ErrBadPhoto = domain.Invalid("photo", "that isn't a JPEG, PNG or GIF photo")

// AddPhoto stores a photo: re-encoded as JPEG no bigger than photoMax (which also drops what the
// camera wrote into the file, such as where it was taken), plus a thumbnail. The web app sends
// photos already turned the right way up.
func (a *App) AddPhoto(ctx context.Context, who domain.Actor, r io.Reader) (store.Photo, error) {
	if who.PersonID == 0 {
		return store.Photo{}, ErrNoPerson
	}
	data, err := io.ReadAll(io.LimitReader(r, maxUpload+1))
	if err != nil {
		return store.Photo{}, err
	}
	if len(data) > maxUpload {
		return store.Photo{}, domain.Invalid("photo", "photos must be under 20 MB")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return store.Photo{}, ErrBadPhoto
	}
	full := shrink(img, photoMax)
	thumb := shrink(full, thumbMax)
	if err := os.MkdirAll(a.path("photos"), 0o700); err != nil {
		return store.Photo{}, err
	}
	var ph store.Photo
	err = a.write(ctx, who, func(tx *store.Tx) error {
		b := full.Bounds()
		id, err := tx.AddPhoto(b.Dx(), b.Dy())
		if err != nil {
			return err
		}
		ph = store.Photo{ID: id, Width: b.Dx(), Height: b.Dy()}
		if err := writeJPEG(a.photoPath(id, false), full, 85); err != nil {
			return err
		}
		return writeJPEG(a.photoPath(id, true), thumb, 80)
	})
	return ph, err
}

// PhotoPath is the file for a stored photo (or its thumbnail), after checking the photo exists.
func (a *App) PhotoPath(ctx context.Context, id domain.ID, thumb bool) (string, error) {
	err := a.read(ctx, func(tx *store.Tx) error {
		_, err := tx.GetPhoto(id)
		return err
	})
	if err != nil {
		return "", err
	}
	return a.photoPath(id, thumb), nil
}

func (a *App) photoPath(id domain.ID, thumb bool) string {
	if thumb {
		return a.path("photos", fmt.Sprintf("%d-thumb.jpg", id))
	}
	return a.path("photos", fmt.Sprintf("%d.jpg", id))
}

// shrink scales img so its longest side is at most max (smaller images are left alone).
func shrink(img image.Image, max int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		return img
	}
	if w >= h {
		h, w = h*max/w, max
	} else {
		w, h = w*max/h, max
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

func writeJPEG(path string, img image.Image, quality int) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: quality}); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
