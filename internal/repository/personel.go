package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/model"
)

type PersonelRepo struct {
	db *pgxpool.Pool
}

func NewPersonelRepo(db *pgxpool.Pool) *PersonelRepo {
	return &PersonelRepo{db: db}
}

const turIfadesi = `CASE
    WHEN EXISTS (SELECT 1 FROM pilot WHERE personel_id = p.personel_id) THEN 'Pilot'
    WHEN EXISTS (SELECT 1 FROM kabin_memur WHERE personel_id = p.personel_id) THEN 'Kabin memuru'
    WHEN EXISTS (SELECT 1 FROM teknisyen WHERE personel_id = p.personel_id) THEN 'Teknisyen'
    ELSE 'Diğer'
END`

func (r *PersonelRepo) Listele(ctx context.Context) ([]model.Personel, error) {
	return listeCek(ctx, r.db, `
SELECT p.personel_id, p.isim, p.soyisim, `+turIfadesi+`
FROM personel p
ORDER BY p.personel_id`,
		func(s pgx.Rows, p *model.Personel) error { return s.Scan(&p.ID, &p.Isim, &p.Soyisim, &p.Tur) })
}

func (r *PersonelRepo) PersonelAta(ctx context.Context, personelID, ucusID int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `SELECT personel_ata($1, $2)`, personelID, ucusID).Scan(&id)
	return id, err
}

func (r *PersonelRepo) GorevListele(ctx context.Context) ([]model.Gorev, error) {
	return listeCek(ctx, r.db, `
SELECT g.gorev_id, p.personel_id, p.isim || ' ' || p.soyisim, `+turIfadesi+`,
       u.ucus_id, ka.kod || '-' || ia.kod, u.kalkis_tarih
FROM sefer_gorevi g
JOIN personel p ON p.personel_id = g.personel_id
JOIN ucus u ON u.ucus_id = g.ucus_id
JOIN havalimani ka ON ka.havalimani_id = u.kalkis_havalimani
JOIN havalimani ia ON ia.havalimani_id = u.inis_havalimani
ORDER BY u.kalkis_tarih, g.gorev_id`,
		func(s pgx.Rows, g *model.Gorev) error {
			return s.Scan(&g.ID, &g.PersonelID, &g.PersonelAd, &g.Tur, &g.UcusID, &g.Guzergah, &g.Kalkis)
		})
}

func (r *PersonelRepo) GorevSil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sefer_gorevi WHERE gorev_id = $1`, id)
	return err
}
