package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/model"
)

type YolcuRepo struct {
	db *pgxpool.Pool
}

func NewYolcuRepo(db *pgxpool.Pool) *YolcuRepo {
	return &YolcuRepo{db: db}
}

func (r *YolcuRepo) Listele(ctx context.Context) ([]model.Yolcu, error) {
	return r.Ara(ctx, "")
}

func (r *YolcuRepo) Ara(ctx context.Context, q string) ([]model.Yolcu, error) {
	return listeCek(ctx, r.db, `
SELECT yolcu_id, isim, soyisim, cinsiyet, kimlik_no, ulke, mil_miktari, dogum_tarih
FROM yolcu
WHERE $1::text = ''
   OR isim ILIKE '%' || $1::text || '%'
   OR soyisim ILIKE '%' || $1::text || '%'
   OR kimlik_no ILIKE '%' || $1::text || '%'
   OR ulke ILIKE '%' || $1::text || '%'
   OR yolcu_id::text = $1::text
ORDER BY yolcu_id`,
		func(s pgx.Rows, y *model.Yolcu) error {
			return s.Scan(&y.ID, &y.Isim, &y.Soyisim, &y.Cinsiyet, &y.KimlikNo, &y.Ulke, &y.Mil, &y.DogumTarih)
		}, q)
}

func (r *YolcuRepo) Ekle(ctx context.Context, y model.Yolcu) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `
INSERT INTO yolcu (isim, soyisim, cinsiyet, kimlik_no, ulke, dogum_tarih)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING yolcu_id`,
		y.Isim, y.Soyisim, y.Cinsiyet, y.KimlikNo, y.Ulke, y.DogumTarih).Scan(&id)
	return id, err
}

func (r *YolcuRepo) Guncelle(ctx context.Context, y model.Yolcu) error {
	_, err := r.db.Exec(ctx, `
UPDATE yolcu
SET isim = $1, soyisim = $2, cinsiyet = $3, kimlik_no = $4, ulke = $5, dogum_tarih = $6
WHERE yolcu_id = $7`,
		y.Isim, y.Soyisim, y.Cinsiyet, y.KimlikNo, y.Ulke, y.DogumTarih, y.ID)
	return err
}

func (r *YolcuRepo) Sil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM yolcu WHERE yolcu_id = $1`, id)
	return err
}
