package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/model"
)

type BiletRepo struct {
	db *pgxpool.Pool
}

func NewBiletRepo(db *pgxpool.Pool) *BiletRepo {
	return &BiletRepo{db: db}
}

func (r *BiletRepo) BiletAl(ctx context.Context, yolcuID, ucusID int, koltukNo, yontem string) (int, float64, error) {
	var biletID int
	if err := r.db.QueryRow(ctx, `SELECT bilet_al($1, $2, $3, $4)`, yolcuID, ucusID, koltukNo, yontem).Scan(&biletID); err != nil {
		return 0, 0, err
	}
	var fiyat float64
	err := r.db.QueryRow(ctx, `SELECT fiyat::float8 FROM odeme WHERE bilet_id = $1`, biletID).Scan(&fiyat)
	return biletID, fiyat, err
}

func (r *BiletRepo) Listele(ctx context.Context) ([]model.Bilet, error) {
	return listeCek(ctx, r.db, `
SELECT b.bilet_id, y.yolcu_id, y.isim || ' ' || y.soyisim, u.ucus_id,
       ka.kod || '-' || ia.kod, u.kalkis_tarih, k.koltuk_no, k.sinif,
       COALESCE(o.fiyat, 0)::float8, COALESCE(o.yontem, '')
FROM ucus_bileti b
JOIN yolcu y ON y.yolcu_id = b.yolcu_id
JOIN koltuk k ON k.koltuk_id = b.koltuk_id
JOIN ucus u ON u.ucus_id = k.ucus_id
JOIN havalimani ka ON ka.havalimani_id = u.kalkis_havalimani
JOIN havalimani ia ON ia.havalimani_id = u.inis_havalimani
LEFT JOIN odeme o ON o.bilet_id = b.bilet_id
ORDER BY b.bilet_id DESC`,
		func(s pgx.Rows, b *model.Bilet) error {
			return s.Scan(&b.ID, &b.YolcuID, &b.YolcuAd, &b.UcusID, &b.Guzergah, &b.Kalkis,
				&b.KoltukNo, &b.Sinif, &b.Fiyat, &b.Yontem)
		})
}

func (r *BiletRepo) Sil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM ucus_bileti WHERE bilet_id = $1`, id)
	return err
}

func (r *BiletRepo) Guncelle(ctx context.Context, biletID, ucusID int, koltukNo, yontem string) (float64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var koltukID int
	var sinif string
	err = tx.QueryRow(ctx, `
SELECT koltuk_id, sinif
FROM koltuk
WHERE ucus_id = $1 AND koltuk_no = UPPER($2)
FOR UPDATE`, ucusID, koltukNo).Scan(&koltukID, &sinif)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errors.New("Koltuk bulunamadı")
	}
	if err != nil {
		return 0, err
	}

	var dolu bool
	if err := tx.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM ucus_bileti WHERE koltuk_id = $1 AND bilet_id <> $2)`,
		koltukID, biletID).Scan(&dolu); err != nil {
		return 0, err
	}
	if dolu {
		return 0, errors.New("Koltuk dolu")
	}

	if _, err := tx.Exec(ctx, `
UPDATE ucus_bileti SET koltuk_id = $1 WHERE bilet_id = $2`,
		koltukID, biletID); err != nil {
		return 0, err
	}

	var fiyat float64
	if err := tx.QueryRow(ctx, `
UPDATE odeme
SET yontem = $1, fiyat = fiyat_hesapla($2, $3)
WHERE bilet_id = $4
RETURNING fiyat::float8`, yontem, ucusID, sinif, biletID).Scan(&fiyat); err != nil {
		return 0, err
	}

	return fiyat, tx.Commit(ctx)
}

func (r *BiletRepo) KoltukOzeti(ctx context.Context, ucusID int) ([]string, error) {
	return listeCek(ctx, r.db, `
SELECT k.sinif || ': ' ||
       (ARRAY_AGG(k.koltuk_no ORDER BY k.koltuk_id))[1] || '-' ||
       (ARRAY_AGG(k.koltuk_no ORDER BY k.koltuk_id DESC))[1] ||
       ' (' || COUNT(*) FILTER (WHERE b.bilet_id IS NULL) || ' boş)'
FROM koltuk k
LEFT JOIN ucus_bileti b ON b.koltuk_id = k.koltuk_id
WHERE k.ucus_id = $1
GROUP BY k.sinif
ORDER BY MIN(k.koltuk_id)`,
		func(s pgx.Rows, d *string) error { return s.Scan(d) }, ucusID)
}
