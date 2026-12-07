package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"havayolu/internal/model"
)

type yolcuEkrani struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Yolcu
	imlec    int
	arama    textinput.Model
	aramada  bool
	sorgu    string
	silOnay  bool
	formda   bool
	f        form
	duzenle  bool
	id       int
	msg      mesaj
}

func yeniYolcu(s *Servisler) *yolcuEkrani {
	a := textinput.New()
	a.Prompt = "Ara: "
	a.CharLimit = 40
	return &yolcuEkrani{
		s:     s,
		arama: a,
		f: yeniForm(
			"İsim",
			"Soyisim",
			"Cinsiyet (E/K)",
			"Kimlik / pasaport no",
			"Ülke",
			"Doğum tarihi",
		),
	}
}

func (m *yolcuEkrani) Ac(veri any) {
	m.sorgu = ""
	m.aramada = false
	m.silOnay = false
	m.formda = false
	m.msg = mesaj{}
	m.yukle()
}

func (m *yolcuEkrani) yukle() {
	liste, err := m.s.Yolcu.Ara(context.Background(), m.sorgu)
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func (m *yolcuEkrani) formAc(y *model.Yolcu) {
	m.f.temizle()
	m.msg = mesaj{}
	m.formda = true
	m.duzenle = y != nil
	m.id = 0
	if y != nil {
		m.id = y.ID
		m.f.ayarla(0, y.Isim)
		m.f.ayarla(1, y.Soyisim)
		m.f.ayarla(2, y.Cinsiyet)
		m.f.ayarla(3, y.KimlikNo)
		m.f.ayarla(4, y.Ulke)
		m.f.ayarla(5, y.DogumTarih.Format(tarihBicim))
	}
}

func (m *yolcuEkrani) kaydet() {
	var y model.Yolcu
	y.ID = m.id
	y.Isim = m.f.deger(0)
	y.Soyisim = m.f.deger(1)
	y.Cinsiyet = strings.ToUpper(m.f.deger(2))
	y.KimlikNo = m.f.deger(3)
	y.Ulke = m.f.deger(4)
	if y.Isim == "" || y.Soyisim == "" || y.KimlikNo == "" || y.Ulke == "" {
		m.msg = mesaj{metin: "Tüm alanlar doldurulmalı", hata: true}
		return
	}
	if y.Cinsiyet != "E" && y.Cinsiyet != "K" {
		m.msg = mesaj{metin: "Cinsiyet E veya K olmalı", hata: true}
		return
	}
	t, err := tarihOku(m.f.deger(5), "Doğum tarihi")
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	y.DogumTarih = t
	ctx := context.Background()
	if m.duzenle {
		err = m.s.Yolcu.Guncelle(ctx, y)
	} else {
		_, err = m.s.Yolcu.Ekle(ctx, y)
	}
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.formda = false
	if m.duzenle {
		m.msg = basariMesaji("Yolcu güncellendi")
	} else {
		m.msg = basariMesaji("Yolcu eklendi")
	}
	m.yukle()
}

func (m *yolcuEkrani) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
		if m.formda {
			if k.String() == "esc" {
				m.formda = false
				m.msg = mesaj{}
				return nil
			}
			gonder, isledi := m.f.tus(k)
			if gonder {
				m.kaydet()
				return nil
			}
			if isledi {
				return nil
			}
			return m.f.guncelle(msg)
		}
		if m.aramada {
			switch k.String() {
			case "enter":
				m.sorgu = strings.TrimSpace(m.arama.Value())
				m.aramada = false
				m.imlec = 0
				m.msg = mesaj{}
				m.yukle()
				return nil
			case "esc":
				m.aramada = false
				return nil
			}
			var cmd tea.Cmd
			m.arama, cmd = m.arama.Update(msg)
			return cmd
		}
		if m.silOnay {
			if k.String() == "y" && m.imlec < len(m.satirlar) {
				if err := m.s.Yolcu.Sil(context.Background(), m.satirlar[m.imlec].ID); err != nil {
					m.msg = hataMesaji(err)
				} else {
					m.msg = basariMesaji("Yolcu silindi")
					m.yukle()
				}
			}
			m.silOnay = false
			return nil
		}
		switch k.String() {
		case "esc", "q":
			return git(ekranMenu, nil)
		case "n":
			m.formAc(nil)
		case "e", "enter":
			if m.imlec < len(m.satirlar) {
				y := m.satirlar[m.imlec]
				m.formAc(&y)
			}
		case "d":
			if m.imlec < len(m.satirlar) {
				m.silOnay = true
				m.msg = mesaj{}
			}
		case "/":
			m.arama.SetValue(m.sorgu)
			m.arama.Focus()
			m.aramada = true
		case "r":
			m.sorgu = ""
			m.msg = mesaj{}
			m.yukle()
		default:
			m.imlec = yukariAsagi(k, m.imlec, len(m.satirlar))
		}
	}
	return nil
}

func (m *yolcuEkrani) formGorunum() string {
	baslik := "Yolcu ekle"
	if m.duzenle {
		baslik = fmt.Sprintf("Yolcu güncelle (no %d)", m.id)
	}
	var b strings.Builder
	b.WriteString(stilBaslik.Render(baslik))
	b.WriteString("\n\n")
	b.WriteString(m.f.gorunum())
	b.WriteString("\n")
	if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n\n")
	}
	b.WriteString(stilSoluk.Render("Tarih biçimi: YYYY-AA-GG   tab: sonraki alan   enter: kaydet   esc: iptal"))
	return b.String()
}

func (m *yolcuEkrani) View() string {
	if m.formda {
		return m.formGorunum()
	}
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Yolcular"))
	b.WriteString("\n\n")
	if m.aramada {
		b.WriteString(m.arama.View())
		b.WriteString("\n\n")
	} else if m.sorgu != "" {
		b.WriteString(stilSoluk.Render("Filtre: " + m.sorgu))
		b.WriteString("\n\n")
	}
	rows := make([][]string, len(m.satirlar))
	for i, y := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(y.ID),
			y.Isim + " " + y.Soyisim,
			y.Cinsiyet,
			y.KimlikNo,
			y.Ulke,
			y.DogumTarih.Format(tarihBicim),
			strconv.Itoa(y.Mil),
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Ad Soyad", "C", "Kimlik", "Ülke", "Doğum", "Mil"},
		[]int{4, 22, 2, 14, 12, 10, 7},
		rows, m.imlec, m.satirSayisi(12)))
	b.WriteString("\n")
	if m.silOnay && m.imlec < len(m.satirlar) {
		b.WriteString(stilHata.Render(fmt.Sprintf("Yolcu %d ve biletleri silinsin mi? (y/n)", m.satirlar[m.imlec].ID)))
		b.WriteString("\n")
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("n: yeni   e: düzenle   d: sil   /: ara   r: yenile   esc: menü"))
	return b.String()
}
