package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/model"
)

type UcusRepo struct {
	db *pgxpool.Pool
}

func NewUcusRepo(db *pgxpool.Pool) *UcusRepo {
	return &UcusRepo{db: db}
}

const ucusSorgusu = `
SELECT u.ucus_id, u.kalkis_havalimani, u.inis_havalimani, ka.kod, ia.kod,
       u.kalkis_tarih, u.inis_tarih, u.ucak_id, COALESCE(u.terminal_no, ''),
       u.havayol_id, h.ad, d.toplam, d.dolu, d.bos
FROM ucus u
JOIN havalimani ka ON ka.havalimani_id = u.kalkis_havalimani
JOIN havalimani ia ON ia.havalimani_id = u.inis_havalimani
JOIN havayolu h ON h.havayol_id = u.havayol_id
CROSS JOIN LATERAL ucus_doluluk(u.ucus_id) d
`

func (r *UcusRepo) Listele(ctx context.Context) ([]model.Ucus, error) {
	return r.Ara(ctx, "")
}

func (r *UcusRepo) Ara(ctx context.Context, q string) ([]model.Ucus, error) {
	satirlar, err := r.db.Query(ctx, ucusSorgusu+`
WHERE $1::text = ''
   OR ka.kod ILIKE '%' || $1::text || '%'
   OR ia.kod ILIKE '%' || $1::text || '%'
   OR ka.il ILIKE '%' || $1::text || '%'
   OR ia.il ILIKE '%' || $1::text || '%'
   OR h.ad ILIKE '%' || $1::text || '%'
   OR u.ucus_id::text = $1::text
ORDER BY u.kalkis_tarih, u.ucus_id`, q)
	if err != nil {
		return nil, err
	}
	defer satirlar.Close()

	var liste []model.Ucus
	for satirlar.Next() {
		var u model.Ucus
		err := satirlar.Scan(&u.ID, &u.KalkisHavalimani, &u.InisHavalimani, &u.KalkisKod, &u.InisKod,
			&u.KalkisTarih, &u.InisTarih, &u.UcakID, &u.TerminalNo,
			&u.HavayoluID, &u.HavayoluAd, &u.Toplam, &u.Dolu, &u.Bos)
		if err != nil {
			return nil, err
		}
		liste = append(liste, u)
	}
	return liste, satirlar.Err()
}

func (r *UcusRepo) Ekle(ctx context.Context, u model.Ucus) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `
INSERT INTO ucus (kalkis_havalimani, inis_havalimani, kalkis_tarih, inis_tarih, ucak_id, terminal_no, havayol_id)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)
RETURNING ucus_id`,
		u.KalkisHavalimani, u.InisHavalimani, u.KalkisTarih, u.InisTarih, u.UcakID, u.TerminalNo, u.HavayoluID).Scan(&id)
	return id, err
}

func (r *UcusRepo) Guncelle(ctx context.Context, u model.Ucus) error {
	_, err := r.db.Exec(ctx, `
UPDATE ucus
SET kalkis_havalimani = $1, inis_havalimani = $2, kalkis_tarih = $3, inis_tarih = $4,
    ucak_id = $5, terminal_no = NULLIF($6, ''), havayol_id = $7
WHERE ucus_id = $8`,
		u.KalkisHavalimani, u.InisHavalimani, u.KalkisTarih, u.InisTarih, u.UcakID, u.TerminalNo, u.HavayoluID, u.ID)
	return err
}

func (r *UcusRepo) Sil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM ucus WHERE ucus_id = $1`, id)
	return err
}

func (r *UcusRepo) Havalimanlari(ctx context.Context) ([]model.Havalimani, error) {
	return listeCek(ctx, r.db, `SELECT havalimani_id, il, kod FROM havalimani ORDER BY havalimani_id`,
		func(s pgx.Rows, h *model.Havalimani) error { return s.Scan(&h.ID, &h.Il, &h.Kod) })
}

func (r *UcusRepo) Ucaklar(ctx context.Context) ([]model.Ucak, error) {
	return listeCek(ctx, r.db, `
SELECT a.ucak_id, m.model_adi, a.bakim_durumu
FROM ucak a JOIN ucak_model m ON m.ucak_model_id = a.ucak_model_id
ORDER BY a.ucak_id`,
		func(s pgx.Rows, a *model.Ucak) error { return s.Scan(&a.ID, &a.ModelAdi, &a.Durum) })
}

func (r *UcusRepo) Havayollari(ctx context.Context) ([]model.Havayolu, error) {
	return listeCek(ctx, r.db, `SELECT havayol_id, ad FROM havayolu ORDER BY havayol_id`,
		func(s pgx.Rows, h *model.Havayolu) error { return s.Scan(&h.ID, &h.Ad) })
}

func listeCek[T any](ctx context.Context, db *pgxpool.Pool, sorgu string, oku func(pgx.Rows, *T) error, args ...any) ([]T, error) {
	satirlar, err := db.Query(ctx, sorgu, args...)
	if err != nil {
		return nil, err
	}
	defer satirlar.Close()

	var liste []T
	for satirlar.Next() {
		var oge T
		if err := oku(satirlar, &oge); err != nil {
			return nil, err
		}
		liste = append(liste, oge)
	}
	return liste, satirlar.Err()
}
