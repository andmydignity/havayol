package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/model"
)

type HavayoluRepo struct {
	db *pgxpool.Pool
}

func NewHavayoluRepo(db *pgxpool.Pool) *HavayoluRepo {
	return &HavayoluRepo{db: db}
}

func (r *HavayoluRepo) Listele(ctx context.Context) ([]model.Havayolu, error) {
	return r.Ara(ctx, "")
}

func (r *HavayoluRepo) Ara(ctx context.Context, q string) ([]model.Havayolu, error) {
	return listeCek(ctx, r.db, `
SELECT havayol_id, ad, kurulus_yil, ulke
FROM havayolu
WHERE $1::text = ''
   OR ad ILIKE '%' || $1::text || '%'
   OR ulke ILIKE '%' || $1::text || '%'
   OR havayol_id::text = $1::text
ORDER BY havayol_id`,
		func(s pgx.Rows, h *model.Havayolu) error {
			return s.Scan(&h.ID, &h.Ad, &h.KurulusYil, &h.Ulke)
		}, q)
}

func (r *HavayoluRepo) Ekle(ctx context.Context, h model.Havayolu) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `
INSERT INTO havayolu (ad, kurulus_yil, ulke)
VALUES ($1, $2, $3)
RETURNING havayol_id`,
		h.Ad, h.KurulusYil, h.Ulke).Scan(&id)
	return id, err
}

func (r *HavayoluRepo) Guncelle(ctx context.Context, h model.Havayolu) error {
	_, err := r.db.Exec(ctx, `
UPDATE havayolu
SET ad = $1, kurulus_yil = $2, ulke = $3
WHERE havayol_id = $4`,
		h.Ad, h.KurulusYil, h.Ulke, h.ID)
	return err
}

func (r *HavayoluRepo) Sil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM havayolu WHERE havayol_id = $1`, id)
	return err
}
