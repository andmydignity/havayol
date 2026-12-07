INSERT INTO ucak_model (ucak_model_id, model_adi, yolcu_kapasite, menzil) VALUES
    (1, 'Airbus A320', 180, 6100),
    (2, 'Boeing 737-800', 160, 5700),
    (3, 'Airbus A330', 290, 11750);

INSERT INTO ucak (ucak_id, ucak_model_id, uretim_yili, ucus_saati, bakim_durumu) VALUES
    (1, 1, 2016, 21500.5, 'Uygun'),
    (2, 2, 2014, 30210.0, 'Uygun'),
    (3, 3, 2019, 12040.5, 'Uygun'),
    (4, 1, 2009, 52000.0, 'Bakimda');

INSERT INTO havayolu (havayol_id, ad, kurulus_yil, ulke) VALUES
    (1, 'Anadolu Hava Yolları', 1933, 'Türkiye'),
    (2, 'Ege Hava Yolları', 2004, 'Türkiye'),
    (3, 'Kuzey Hava Yolları', 1998, 'Almanya');

INSERT INTO havalimani (havalimani_id, il, ulke, kod, ucak_kapasitesi, uluslararasi_mi) VALUES
    (1, 'İstanbul', 'Türkiye', 'IST', 200, TRUE),
    (2, 'Ankara', 'Türkiye', 'ESB', 80, FALSE),
    (3, 'İzmir', 'Türkiye', 'ADB', 90, TRUE),
    (4, 'Antalya', 'Türkiye', 'AYT', 110, TRUE),
    (5, 'Berlin', 'Almanya', 'BER', 150, TRUE),
    (6, 'Paris', 'Fransa', 'CDG', 220, TRUE);

INSERT INTO ucus (ucus_id, kalkis_havalimani, inis_havalimani, kalkis_tarih, inis_tarih, ucak_id, terminal_no, havayol_id) VALUES
    (1, 1, 2, date_trunc('day', now()) + INTERVAL '3 days 08 hours', date_trunc('day', now()) + INTERVAL '3 days 09 hours 15 minutes', 1, 'T1', 1),
    (2, 2, 3, date_trunc('day', now()) + INTERVAL '3 days 11 hours', date_trunc('day', now()) + INTERVAL '3 days 12 hours 20 minutes', 2, 'T2', 2),
    (3, 1, 5, date_trunc('day', now()) + INTERVAL '4 days 06 hours', date_trunc('day', now()) + INTERVAL '4 days 09 hours 10 minutes', 3, 'T3', 3),
    (4, 3, 4, date_trunc('day', now()) + INTERVAL '5 days 14 hours', date_trunc('day', now()) + INTERVAL '5 days 15 hours 5 minutes', 1, 'T1', 1),
    (5, 6, 1, date_trunc('day', now()) + INTERVAL '6 days 17 hours', date_trunc('day', now()) + INTERVAL '6 days 21 hours 15 minutes', 3, 'T2', 2);

INSERT INTO yolcu (yolcu_id, isim, soyisim, cinsiyet, kimlik_no, ulke, dogum_tarih) VALUES
    (1, 'Ahmet', 'Yılmaz', 'E', '10000000001', 'Türkiye', '1990-04-12'),
    (2, 'Ayşe', 'Demir', 'K', '10000000002', 'Türkiye', '1995-09-30'),
    (3, 'Mehmet', 'Kaya', 'E', '10000000003', 'Türkiye', '1985-01-22'),
    (4, 'Zeynep', 'Çelik', 'K', '10000000004', 'Türkiye', '2000-06-05'),
    (5, 'Hans', 'Müller', 'E', 'DE5550001', 'Almanya', '1978-11-17'),
    (6, 'Claire', 'Dupont', 'K', 'FR7770002', 'Fransa', '1992-03-09'),
    (7, 'Can', 'Aydın', 'E', '10000000007', 'Türkiye', '1998-12-01'),
    (8, 'Elif', 'Şahin', 'K', '10000000008', 'Türkiye', '1988-07-25');

INSERT INTO personel (personel_id, isim, soyisim, giris_tarihi, cinsiyet, dogum_tarih) VALUES
    (1, 'Kemal', 'Arslan', '2010-03-01', 'E', '1980-02-14'),
    (2, 'Selin', 'Koç', '2015-06-15', 'K', '1986-08-20'),
    (3, 'Burak', 'Öztürk', '2018-01-10', 'E', '1990-05-05'),
    (4, 'Deniz', 'Polat', '2019-09-01', 'K', '1993-10-11'),
    (5, 'Murat', 'Güneş', '2012-04-20', 'E', '1983-12-30'),
    (6, 'Gül', 'Yıldız', '2020-02-17', 'K', '1991-01-19'),
    (7, 'Oğuz', 'Tan', '2008-11-03', 'E', '1975-09-09');

INSERT INTO pilot (personel_id, ucus_saat, lisans_no, rutbe) VALUES
    (1, 9800, 'TR-ATPL-1001', 'Kaptan'),
    (2, 5200, 'TR-ATPL-1002', 'Yardımcı Pilot'),
    (7, 14500, 'TR-ATPL-1003', 'Kaptan');

INSERT INTO kabin_memur (personel_id, yabanci_diller, sertifika_no) VALUES
    (3, 'İngilizce, Almanca', 'KM-2001'),
    (4, 'İngilizce, Fransızca', 'KM-2002');

INSERT INTO teknisyen (personel_id, alan) VALUES
    (5, 'Motor'),
    (6, 'Aviyonik');

INSERT INTO bagaj (yolcu_id, ucus_id, agirlik, hacim) VALUES
    (1, 1, 18.5, 60.0),
    (2, 1, 12.0, 45.0),
    (5, 3, 23.0, 80.0);

SELECT bilet_al(1, 1, '1A', 'Kart');
SELECT bilet_al(2, 1, '10C', 'Nakit');
SELECT bilet_al(3, 2, '5B', 'Kart');
SELECT bilet_al(5, 3, '2A', 'Kart');
SELECT bilet_al(6, 5, '20D', 'Havale');

SELECT personel_ata(1, 1);
SELECT personel_ata(2, 1);
SELECT personel_ata(3, 1);
SELECT personel_ata(7, 3);
SELECT personel_ata(4, 3);
SELECT personel_ata(5, 2);

SELECT setval(pg_get_serial_sequence('ucak_model', 'ucak_model_id'), (SELECT MAX(ucak_model_id) FROM ucak_model));
SELECT setval(pg_get_serial_sequence('ucak', 'ucak_id'), (SELECT MAX(ucak_id) FROM ucak));
SELECT setval(pg_get_serial_sequence('havayolu', 'havayol_id'), (SELECT MAX(havayol_id) FROM havayolu));
SELECT setval(pg_get_serial_sequence('havalimani', 'havalimani_id'), (SELECT MAX(havalimani_id) FROM havalimani));
SELECT setval(pg_get_serial_sequence('ucus', 'ucus_id'), (SELECT MAX(ucus_id) FROM ucus));
SELECT setval(pg_get_serial_sequence('yolcu', 'yolcu_id'), (SELECT MAX(yolcu_id) FROM yolcu));
SELECT setval(pg_get_serial_sequence('personel', 'personel_id'), (SELECT MAX(personel_id) FROM personel));
