package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/model"
)

type BagajRepo struct {
	db *pgxpool.Pool
}

func NewBagajRepo(db *pgxpool.Pool) *BagajRepo {
	return &BagajRepo{db: db}
}

func (r *BagajRepo) Listele(ctx context.Context) ([]model.Bagaj, error) {
	return listeCek(ctx, r.db, `
SELECT b.bagaj_id, y.yolcu_id, y.isim || ' ' || y.soyisim, u.ucus_id,
       ka.kod || '-' || ia.kod, b.agirlik::float8, b.hacim::float8
FROM bagaj b
JOIN yolcu y ON y.yolcu_id = b.yolcu_id
JOIN ucus u ON u.ucus_id = b.ucus_id
JOIN havalimani ka ON ka.havalimani_id = u.kalkis_havalimani
JOIN havalimani ia ON ia.havalimani_id = u.inis_havalimani
ORDER BY b.bagaj_id`,
		func(s pgx.Rows, b *model.Bagaj) error {
			return s.Scan(&b.ID, &b.YolcuID, &b.YolcuAd, &b.UcusID, &b.Guzergah, &b.Agirlik, &b.Hacim)
		})
}

func (r *BagajRepo) Ekle(ctx context.Context, b model.Bagaj) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `
INSERT INTO bagaj (yolcu_id, ucus_id, agirlik, hacim)
SELECT $1, $2, $3, $4
WHERE EXISTS (
    SELECT 1
    FROM ucus_bileti t
    JOIN koltuk k ON k.koltuk_id = t.koltuk_id
    WHERE t.yolcu_id = $1 AND k.ucus_id = $2
)
RETURNING bagaj_id`, b.YolcuID, b.UcusID, b.Agirlik, b.Hacim).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errors.New("Yolcunun bu uçuşta bileti yok")
	}
	return id, err
}

func (r *BagajRepo) Guncelle(ctx context.Context, b model.Bagaj) error {
	tag, err := r.db.Exec(ctx, `
UPDATE bagaj
SET yolcu_id = $1, ucus_id = $2, agirlik = $3, hacim = $4
WHERE bagaj_id = $5
  AND EXISTS (
      SELECT 1
      FROM ucus_bileti t
      JOIN koltuk k ON k.koltuk_id = t.koltuk_id
      WHERE t.yolcu_id = $1 AND k.ucus_id = $2
  )`, b.YolcuID, b.UcusID, b.Agirlik, b.Hacim, b.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("Yolcunun bu uçuşta bileti yok veya kayıt bulunamadı")
	}
	return nil
}

func (r *BagajRepo) Sil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM bagaj WHERE bagaj_id = $1`, id)
	return err
}
