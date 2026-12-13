package model

import "time"

type Ucus struct {
	ID               int
	KalkisHavalimani int
	InisHavalimani   int
	KalkisKod        string
	InisKod          string
	KalkisTarih      time.Time
	InisTarih        time.Time
	UcakID           int
	TerminalNo       string
	HavayoluID       int
	HavayoluAd       string
	Toplam           int
	Dolu             int
	Bos              int
}

type Havalimani struct {
	ID  int
	Il  string
	Kod string
}

type Ucak struct {
	ID       int
	ModelAdi string
	Durum    string
}

type Havayolu struct {
	ID         int
	Ad         string
	KurulusYil int
	Ulke       string
}
