package migrations

import (
	"context"

	"go.laravel.com/db"
)

// removeLegacyGallerySVG deletes the original SVG placeholder artwork. The
// content seeder now stores real reunion photographs at the same gallery keys.
func removeLegacyGallerySVG(ctx context.Context) error {
	_, err := db.Table("cms_media").
		Where("path", "LIKE", "/media/seed/%.svg").
		Delete(ctx)

	return err
}
