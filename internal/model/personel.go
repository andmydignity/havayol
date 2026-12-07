package model

import "time"

type Personel struct {
	ID      int
	Isim    string
	Soyisim string
	Tur     string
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
