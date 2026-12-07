DROP TABLE IF EXISTS sefer_gorevi, bagaj, odeme, ucus_bileti, koltuk, ucus,
    ucak, ucak_model, havayolu, havalimani, yolcu,
    pilot, kabin_memur, teknisyen, personel CASCADE;

CREATE TABLE ucak_model (
    ucak_model_id  SERIAL PRIMARY KEY,
    model_adi      VARCHAR(60) NOT NULL UNIQUE,
    yolcu_kapasite INT NOT NULL CHECK (yolcu_kapasite > 0),
    menzil         INT NOT NULL CHECK (menzil > 0)
);

CREATE TABLE ucak (
    ucak_id       SERIAL PRIMARY KEY,
    ucak_model_id INT NOT NULL REFERENCES ucak_model(ucak_model_id),
    uretim_yili   INT NOT NULL CHECK (uretim_yili BETWEEN 1990 AND 2026),
    ucus_saati    NUMERIC(10,1) NOT NULL DEFAULT 0 CHECK (ucus_saati >= 0),
    bakim_durumu  VARCHAR(10) NOT NULL DEFAULT 'Uygun'
                  CHECK (bakim_durumu IN ('Uygun', 'Bakimda'))
);

CREATE TABLE havayolu (
    havayol_id  SERIAL PRIMARY KEY,
    ad          VARCHAR(80) NOT NULL UNIQUE,
    kurulus_yil INT NOT NULL CHECK (kurulus_yil BETWEEN 1900 AND 2026),
    ulke        VARCHAR(60) NOT NULL
);

CREATE TABLE havalimani (
    havalimani_id    SERIAL PRIMARY KEY,
    il               VARCHAR(60) NOT NULL,
    ulke             VARCHAR(60) NOT NULL,
    kod              CHAR(3) NOT NULL UNIQUE,
    ucak_kapasitesi  INT NOT NULL CHECK (ucak_kapasitesi > 0),
    uluslararasi_mi  BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE ucus (
    ucus_id            SERIAL PRIMARY KEY,
    kalkis_havalimani  INT NOT NULL REFERENCES havalimani(havalimani_id),
    inis_havalimani    INT NOT NULL REFERENCES havalimani(havalimani_id),
    kalkis_tarih       TIMESTAMP NOT NULL,
    inis_tarih         TIMESTAMP NOT NULL,
    ucak_id            INT NOT NULL REFERENCES ucak(ucak_id),
    terminal_no        VARCHAR(10),
    havayol_id         INT NOT NULL REFERENCES havayolu(havayol_id)
);

CREATE TABLE koltuk (
    koltuk_id SERIAL PRIMARY KEY,
    koltuk_no VARCHAR(5) NOT NULL,
    sinif     VARCHAR(10) NOT NULL CHECK (sinif IN ('Ekonomi', 'Business')),
    ucus_id   INT NOT NULL REFERENCES ucus(ucus_id) ON DELETE CASCADE,
    UNIQUE (ucus_id, koltuk_no)
);

CREATE TABLE yolcu (
    yolcu_id    SERIAL PRIMARY KEY,
    isim        VARCHAR(50) NOT NULL,
    soyisim     VARCHAR(50) NOT NULL,
    cinsiyet    CHAR(1) NOT NULL CHECK (cinsiyet IN ('E', 'K')),
    kimlik_no   VARCHAR(20) NOT NULL UNIQUE,
    ulke        VARCHAR(60) NOT NULL,
    mil_miktari INT NOT NULL DEFAULT 0 CHECK (mil_miktari >= 0),
    dogum_tarih DATE NOT NULL CHECK (dogum_tarih <= CURRENT_DATE)
);

CREATE TABLE ucus_bileti (
    bilet_id  SERIAL PRIMARY KEY,
    koltuk_id INT NOT NULL UNIQUE REFERENCES koltuk(koltuk_id) ON DELETE CASCADE,
    yolcu_id  INT NOT NULL REFERENCES yolcu(yolcu_id) ON DELETE CASCADE,
    tarih     TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE odeme (
    odeme_id SERIAL PRIMARY KEY,
    bilet_id INT NOT NULL REFERENCES ucus_bileti(bilet_id) ON DELETE CASCADE,
    yontem   VARCHAR(10) NOT NULL CHECK (yontem IN ('Nakit', 'Kart', 'Havale')),
    tarih    TIMESTAMP NOT NULL DEFAULT now(),
    fiyat    NUMERIC(10,2) NOT NULL CHECK (fiyat >= 0)
);

CREATE TABLE bagaj (
    bagaj_id SERIAL PRIMARY KEY,
    yolcu_id INT NOT NULL REFERENCES yolcu(yolcu_id) ON DELETE CASCADE,
    ucus_id  INT NOT NULL REFERENCES ucus(ucus_id) ON DELETE CASCADE,
    agirlik  NUMERIC(5,1) NOT NULL CHECK (agirlik > 0),
    hacim    NUMERIC(6,1) NOT NULL CHECK (hacim > 0)
);

CREATE TABLE personel (
    personel_id  SERIAL PRIMARY KEY,
    isim         VARCHAR(50) NOT NULL,
    soyisim      VARCHAR(50) NOT NULL,
    giris_tarihi DATE NOT NULL,
    cinsiyet     CHAR(1) NOT NULL CHECK (cinsiyet IN ('E', 'K')),
    dogum_tarih  DATE NOT NULL
);

CREATE TABLE pilot (
    personel_id INT PRIMARY KEY REFERENCES personel(personel_id) ON DELETE CASCADE,
    ucus_saat   INT NOT NULL DEFAULT 0 CHECK (ucus_saat >= 0),
    lisans_no   VARCHAR(20) NOT NULL UNIQUE,
    rutbe       VARCHAR(30) NOT NULL
);

CREATE TABLE kabin_memur (
    personel_id    INT PRIMARY KEY REFERENCES personel(personel_id) ON DELETE CASCADE,
    yabanci_diller VARCHAR(100),
    sertifika_no   VARCHAR(20) NOT NULL UNIQUE
);

CREATE TABLE teknisyen (
    personel_id INT PRIMARY KEY REFERENCES personel(personel_id) ON DELETE CASCADE,
    alan        VARCHAR(60) NOT NULL
);

CREATE TABLE sefer_gorevi (
    gorev_id    SERIAL PRIMARY KEY,
    personel_id INT NOT NULL REFERENCES personel(personel_id) ON DELETE CASCADE,
    ucus_id     INT NOT NULL REFERENCES ucus(ucus_id) ON DELETE CASCADE,
    UNIQUE (personel_id, ucus_id)
);
