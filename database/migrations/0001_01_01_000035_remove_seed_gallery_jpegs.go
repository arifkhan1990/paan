package migrations

import (
	"context"

	"go.laravel.com/db"
)

// removeSeedGalleryJPEGs deletes the original JPEG placeholder artwork. The
// content seeder now stores chapter event photographs from /media/gallery.
func removeSeedGalleryJPEGs(ctx context.Context) error {
	_, err := db.Table("cms_media").
		Where("path", "LIKE", "/media/seed/%.jpg").
		Delete(ctx)

	return err
}
