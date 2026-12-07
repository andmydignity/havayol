CREATE OR REPLACE FUNCTION fiyat_hesapla(p_ucus_id INT, p_sinif VARCHAR)
RETURNS NUMERIC AS $$
DECLARE
    v_saat   NUMERIC;
    v_carpan NUMERIC;
BEGIN
    SELECT EXTRACT(EPOCH FROM (inis_tarih - kalkis_tarih)) / 3600
    INTO v_saat
    FROM ucus
    WHERE ucus_id = p_ucus_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Uçuş bulunamadı';
    END IF;

    v_carpan := CASE WHEN p_sinif = 'Business' THEN 2.5 ELSE 1 END;

    RETURN ROUND(GREATEST(v_saat, 1) * 600 * v_carpan, 2);
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION ucus_doluluk(p_ucus_id INT)
RETURNS TABLE (toplam INT, dolu INT, bos INT) AS $$
BEGIN
    RETURN QUERY
    SELECT COUNT(k.koltuk_id)::INT,
           COUNT(b.bilet_id)::INT,
           (COUNT(k.koltuk_id) - COUNT(b.bilet_id))::INT
    FROM koltuk k
    LEFT JOIN ucus_bileti b ON b.koltuk_id = k.koltuk_id
    WHERE k.ucus_id = p_ucus_id;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION bilet_al(
    p_yolcu_id  INT,
    p_ucus_id   INT,
    p_koltuk_no VARCHAR,
    p_yontem    VARCHAR
) RETURNS INT AS $$
DECLARE
    v_kalkis    TIMESTAMP;
    v_koltuk_id INT;
    v_sinif     VARCHAR;
    v_bilet_id  INT;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM yolcu WHERE yolcu_id = p_yolcu_id) THEN
        RAISE EXCEPTION 'Yolcu bulunamadı';
    END IF;

    SELECT kalkis_tarih INTO v_kalkis FROM ucus WHERE ucus_id = p_ucus_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Uçuş bulunamadı';
    END IF;

    IF v_kalkis <= now() THEN
        RAISE EXCEPTION 'Kalkış zamanı geçmiş uçuş için bilet alınamaz';
    END IF;

    SELECT koltuk_id, sinif
    INTO v_koltuk_id, v_sinif
    FROM koltuk
    WHERE ucus_id = p_ucus_id AND koltuk_no = UPPER(p_koltuk_no)
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Koltuk bulunamadı';
    END IF;

    IF EXISTS (SELECT 1 FROM ucus_bileti WHERE koltuk_id = v_koltuk_id) THEN
        RAISE EXCEPTION 'Koltuk dolu';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM ucus_bileti b
        JOIN koltuk k ON k.koltuk_id = b.koltuk_id
        WHERE b.yolcu_id = p_yolcu_id AND k.ucus_id = p_ucus_id
    ) THEN
        RAISE EXCEPTION 'Yolcunun bu uçuşta zaten bileti var';
    END IF;

    INSERT INTO ucus_bileti (koltuk_id, yolcu_id)
    VALUES (v_koltuk_id, p_yolcu_id)
    RETURNING bilet_id INTO v_bilet_id;

    INSERT INTO odeme (bilet_id, yontem, fiyat)
    VALUES (v_bilet_id, p_yontem, fiyat_hesapla(p_ucus_id, v_sinif));

    RETURN v_bilet_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION personel_ata(p_personel_id INT, p_ucus_id INT)
RETURNS INT AS $$
DECLARE
    v_pilot_sayisi INT;
    v_gorev_id     INT;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM personel WHERE personel_id = p_personel_id) THEN
        RAISE EXCEPTION 'Personel bulunamadı';
    END IF;

    IF NOT EXISTS (SELECT 1 FROM ucus WHERE ucus_id = p_ucus_id) THEN
        RAISE EXCEPTION 'Uçuş bulunamadı';
    END IF;

    IF EXISTS (
        SELECT 1 FROM sefer_gorevi
        WHERE personel_id = p_personel_id AND ucus_id = p_ucus_id
    ) THEN
        RAISE EXCEPTION 'Personel bu uçuşa zaten atanmış';
    END IF;

    IF EXISTS (SELECT 1 FROM pilot WHERE personel_id = p_personel_id) THEN
        SELECT COUNT(*) INTO v_pilot_sayisi
        FROM sefer_gorevi g
        JOIN pilot p ON p.personel_id = g.personel_id
        WHERE g.ucus_id = p_ucus_id;

        IF v_pilot_sayisi >= 2 THEN
            RAISE EXCEPTION 'Bir uçuşa en fazla 2 pilot atanabilir';
        END IF;
    END IF;

    INSERT INTO sefer_gorevi (personel_id, ucus_id)
    VALUES (p_personel_id, p_ucus_id)
    RETURNING gorev_id INTO v_gorev_id;

    RETURN v_gorev_id;
END;
$$ LANGUAGE plpgsql;
