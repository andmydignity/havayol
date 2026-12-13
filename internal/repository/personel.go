package repository

import (
	"context"
	"fmt"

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
    WHEN pl.personel_id IS NOT NULL THEN 'Pilot'
    WHEN km.personel_id IS NOT NULL THEN 'Kabin memuru'
    WHEN tk.personel_id IS NOT NULL THEN 'Teknisyen'
    ELSE 'Diğer'
END`

func (r *PersonelRepo) Listele(ctx context.Context) ([]model.Personel, error) {
	return r.Ara(ctx, "")
}

func (r *PersonelRepo) Ara(ctx context.Context, q string) ([]model.Personel, error) {
	return listeCek(ctx, r.db, `
SELECT p.personel_id, p.isim, p.soyisim, p.giris_tarihi, p.cinsiyet, p.dogum_tarih,
       `+turIfadesi+`,
       COALESCE(pl.ucus_saat, 0), COALESCE(pl.lisans_no, ''), COALESCE(pl.rutbe, ''),
       COALESCE(km.yabanci_diller, ''), COALESCE(km.sertifika_no, ''),
       COALESCE(tk.alan, '')
FROM personel p
LEFT JOIN pilot pl ON pl.personel_id = p.personel_id
LEFT JOIN kabin_memur km ON km.personel_id = p.personel_id
LEFT JOIN teknisyen tk ON tk.personel_id = p.personel_id
WHERE $1::text = ''
   OR p.isim ILIKE '%' || $1::text || '%'
   OR p.soyisim ILIKE '%' || $1::text || '%'
   OR `+turIfadesi+` ILIKE '%' || $1::text || '%'
   OR p.personel_id::text = $1::text
ORDER BY p.personel_id`,
		func(s pgx.Rows, p *model.Personel) error {
			return s.Scan(&p.ID, &p.Isim, &p.Soyisim, &p.GirisTarihi, &p.Cinsiyet, &p.DogumTarih,
				&p.Tur, &p.UcusSaat, &p.LisansNo, &p.Rutbe, &p.YabanciDiller, &p.SertifikaNo, &p.Alan)
		}, q)
}

func altTurEkle(ctx context.Context, tx pgx.Tx, p model.Personel) error {
	switch p.Tur {
	case "Pilot":
		_, err := tx.Exec(ctx, `
INSERT INTO pilot (personel_id, ucus_saat, lisans_no, rutbe)
VALUES ($1, $2, $3, $4)`, p.ID, p.UcusSaat, p.LisansNo, p.Rutbe)
		return err
	case "Kabin memuru":
		_, err := tx.Exec(ctx, `
INSERT INTO kabin_memur (personel_id, yabanci_diller, sertifika_no)
VALUES ($1, NULLIF($2, ''), $3)`, p.ID, p.YabanciDiller, p.SertifikaNo)
		return err
	case "Teknisyen":
		_, err := tx.Exec(ctx, `
INSERT INTO teknisyen (personel_id, alan)
VALUES ($1, $2)`, p.ID, p.Alan)
		return err
	default:
		return fmt.Errorf("Geçersiz personel türü")
	}
}

func (r *PersonelRepo) Ekle(ctx context.Context, p model.Personel) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	if err := tx.QueryRow(ctx, `
INSERT INTO personel (isim, soyisim, giris_tarihi, cinsiyet, dogum_tarih)
VALUES ($1, $2, $3, $4, $5)
RETURNING personel_id`,
		p.Isim, p.Soyisim, p.GirisTarihi, p.Cinsiyet, p.DogumTarih).Scan(&p.ID); err != nil {
		return 0, err
	}

	if err := altTurEkle(ctx, tx, p); err != nil {
		return 0, err
	}
	return p.ID, tx.Commit(ctx)
}

func (r *PersonelRepo) Guncelle(ctx context.Context, p model.Personel) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
UPDATE personel
SET isim = $1, soyisim = $2, giris_tarihi = $3, cinsiyet = $4, dogum_tarih = $5
WHERE personel_id = $6`,
		p.Isim, p.Soyisim, p.GirisTarihi, p.Cinsiyet, p.DogumTarih, p.ID); err != nil {
		return err
	}

	for _, t := range []string{"pilot", "kabin_memur", "teknisyen"} {
		if _, err := tx.Exec(ctx, "DELETE FROM "+t+" WHERE personel_id = $1", p.ID); err != nil {
			return err
		}
	}

	if err := altTurEkle(ctx, tx, p); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PersonelRepo) Sil(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM personel WHERE personel_id = $1`, id)
	return err
}

func (r *PersonelRepo) PersonelAta(ctx context.Context, personelID, ucusID int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `SELECT personel_ata($1, $2)`, personelID, ucusID).Scan(&id)
	return id, err
}

func (r *PersonelRepo) GorevListele(ctx context.Context) ([]model.Gorev, error) {
	return listeCek(ctx, r.db, `
SELECT g.gorev_id, p.personel_id, p.isim || ' ' || p.soyisim,
       CASE
           WHEN EXISTS (SELECT 1 FROM pilot WHERE personel_id = p.personel_id) THEN 'Pilot'
           WHEN EXISTS (SELECT 1 FROM kabin_memur WHERE personel_id = p.personel_id) THEN 'Kabin memuru'
           WHEN EXISTS (SELECT 1 FROM teknisyen WHERE personel_id = p.personel_id) THEN 'Teknisyen'
           ELSE 'Diğer'
       END,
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
