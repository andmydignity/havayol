CREATE OR REPLACE FUNCTION trg_ucus_dogrula_fn()
RETURNS TRIGGER AS $$
DECLARE
    v_bakim VARCHAR;
BEGIN
    IF NEW.kalkis_havalimani = NEW.inis_havalimani THEN
        RAISE EXCEPTION 'Kalkış ve iniş havalimanı aynı olamaz';
    END IF;

    IF NEW.inis_tarih <= NEW.kalkis_tarih THEN
        RAISE EXCEPTION 'İniş zamanı kalkış zamanından sonra olmalı';
    END IF;

    SELECT bakim_durumu INTO v_bakim FROM ucak WHERE ucak_id = NEW.ucak_id;
    IF v_bakim = 'Bakimda' THEN
        RAISE EXCEPTION 'Uçak bakımda, uçuş planlanamaz';
    END IF;

    IF EXISTS (
        SELECT 1 FROM ucus
        WHERE ucak_id = NEW.ucak_id
          AND ucus_id IS DISTINCT FROM NEW.ucus_id
          AND kalkis_tarih < NEW.inis_tarih
          AND inis_tarih > NEW.kalkis_tarih
    ) THEN
        RAISE EXCEPTION 'Uçağın bu saatlerde başka uçuşu var';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_ucus_dogrula ON ucus;
CREATE TRIGGER trg_ucus_dogrula
BEFORE INSERT OR UPDATE ON ucus
FOR EACH ROW EXECUTE FUNCTION trg_ucus_dogrula_fn();

CREATE OR REPLACE FUNCTION trg_ucus_koltuk_olustur_fn()
RETURNS TRIGGER AS $$
DECLARE
    v_kapasite INT;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF OLD.ucak_id = NEW.ucak_id THEN
            RETURN NEW;
        END IF;
        IF EXISTS (
            SELECT 1
            FROM ucus_bileti b
            JOIN koltuk k ON k.koltuk_id = b.koltuk_id
            WHERE k.ucus_id = NEW.ucus_id
        ) THEN
            RAISE EXCEPTION 'Bilet kesilmiş uçuşun uçağı değiştirilemez';
        END IF;
        DELETE FROM koltuk WHERE ucus_id = NEW.ucus_id;
    END IF;

    SELECT m.yolcu_kapasite INTO v_kapasite
    FROM ucak a
    JOIN ucak_model m ON m.ucak_model_id = a.ucak_model_id
    WHERE a.ucak_id = NEW.ucak_id;

    INSERT INTO koltuk (koltuk_no, sinif, ucus_id)
    SELECT ((n - 1) / 6 + 1)::TEXT || CHR(65 + (n - 1) % 6),
           CASE WHEN n <= GREATEST(v_kapasite / 10, 1) THEN 'Business' ELSE 'Ekonomi' END,
           NEW.ucus_id
    FROM generate_series(1, v_kapasite) AS n;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_ucus_koltuk_olustur ON ucus;
CREATE TRIGGER trg_ucus_koltuk_olustur
AFTER INSERT OR UPDATE OF ucak_id ON ucus
FOR EACH ROW EXECUTE FUNCTION trg_ucus_koltuk_olustur_fn();

CREATE OR REPLACE FUNCTION trg_gorev_cakisma_fn()
RETURNS TRIGGER AS $$
DECLARE
    v_kalkis TIMESTAMP;
    v_inis   TIMESTAMP;
BEGIN
    SELECT kalkis_tarih, inis_tarih INTO v_kalkis, v_inis
    FROM ucus WHERE ucus_id = NEW.ucus_id;

    IF EXISTS (
        SELECT 1
        FROM sefer_gorevi g
        JOIN ucus u ON u.ucus_id = g.ucus_id
        WHERE g.personel_id = NEW.personel_id
          AND g.gorev_id IS DISTINCT FROM NEW.gorev_id
          AND u.ucus_id <> NEW.ucus_id
          AND u.kalkis_tarih < v_inis
          AND u.inis_tarih > v_kalkis
    ) THEN
        RAISE EXCEPTION 'Personelin bu saatlerde başka görevi var';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_gorev_cakisma ON sefer_gorevi;
CREATE TRIGGER trg_gorev_cakisma
BEFORE INSERT OR UPDATE ON sefer_gorevi
FOR EACH ROW EXECUTE FUNCTION trg_gorev_cakisma_fn();

CREATE OR REPLACE FUNCTION trg_odeme_mil_fn()
RETURNS TRIGGER AS $$
DECLARE
    v_fark INT;
BEGIN
    IF TG_OP = 'INSERT' THEN
        v_fark := FLOOR(NEW.fiyat / 10)::INT;
    ELSE
        v_fark := FLOOR(NEW.fiyat / 10)::INT - FLOOR(OLD.fiyat / 10)::INT;
    END IF;

    UPDATE yolcu
    SET mil_miktari = GREATEST(0, mil_miktari + v_fark)
    WHERE yolcu_id = (SELECT yolcu_id FROM ucus_bileti WHERE bilet_id = NEW.bilet_id);

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_odeme_mil ON odeme;
CREATE TRIGGER trg_odeme_mil
AFTER INSERT OR UPDATE OF fiyat ON odeme
FOR EACH ROW EXECUTE FUNCTION trg_odeme_mil_fn();
