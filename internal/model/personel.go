package model

import "time"

type Personel struct {
	ID            int
	Isim          string
	Soyisim       string
	GirisTarihi   time.Time
	Cinsiyet      string
	DogumTarih    time.Time
	Tur           string
	UcusSaat      int
	LisansNo      string
	Rutbe         string
	YabanciDiller string
	SertifikaNo   string
	Alan          string
}

type Gorev struct {
	ID         int
	PersonelID int
	PersonelAd string
	Tur        string
	UcusID     int
	Guzergah   string
	Kalkis     time.Time
}
