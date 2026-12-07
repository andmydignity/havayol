package model

import "time"

type Yolcu struct {
	ID         int
	Isim       string
	Soyisim    string
	Cinsiyet   string
	KimlikNo   string
	Ulke       string
	Mil        int
	DogumTarih time.Time
}
