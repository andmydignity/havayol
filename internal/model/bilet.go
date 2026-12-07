package model

import "time"

type Bilet struct {
	ID       int
	YolcuID  int
	YolcuAd  string
	UcusID   int
	Guzergah string
	Kalkis   time.Time
	KoltukNo string
	Sinif    string
	Fiyat    float64
	Yontem   string
}
