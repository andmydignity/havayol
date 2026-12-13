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

var personelTurleri = map[string]string{
	"pilot":        "Pilot",
	"kabin":        "Kabin memuru",
	"kabin memuru": "Kabin memuru",
	"teknisyen":    "Teknisyen",
}

type personelEkrani struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Personel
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

func yeniPersonel(s *Servisler) *personelEkrani {
	a := textinput.New()
	a.Prompt = "Ara: "
	a.CharLimit = 40
	return &personelEkrani{
		s:     s,
		arama: a,
		f: yeniForm(
			"İsim",
			"Soyisim",
			"Giriş tarihi",
			"Cinsiyet (E/K)",
			"Doğum tarihi",
			"Tür (Pilot/Kabin/Teknisyen)",
			"Uçuş saat / Dil / Alan",
			"Lisans no / Sertifika no",
			"Rütbe (Pilot)",
		),
	}
}

func (m *personelEkrani) Ac(veri any) {
	m.sorgu = ""
	m.aramada = false
	m.silOnay = false
	m.formda = false
	m.msg = mesaj{}
	m.yukle()
}

func (m *personelEkrani) yukle() {
	liste, err := m.s.Personel.Ara(context.Background(), m.sorgu)
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func (m *personelEkrani) formAc(p *model.Personel) {
	m.f.temizle()
	m.msg = mesaj{}
	m.formda = true
	m.duzenle = p != nil
	m.id = 0
	if p != nil {
		m.id = p.ID
		m.f.ayarla(0, p.Isim)
		m.f.ayarla(1, p.Soyisim)
		m.f.ayarla(2, p.GirisTarihi.Format(tarihBicim))
		m.f.ayarla(3, p.Cinsiyet)
		m.f.ayarla(4, p.DogumTarih.Format(tarihBicim))
		m.f.ayarla(5, p.Tur)
		switch p.Tur {
		case "Pilot":
			m.f.ayarla(6, strconv.Itoa(p.UcusSaat))
			m.f.ayarla(7, p.LisansNo)
			m.f.ayarla(8, p.Rutbe)
		case "Kabin memuru":
			m.f.ayarla(6, p.YabanciDiller)
			m.f.ayarla(7, p.SertifikaNo)
		case "Teknisyen":
			m.f.ayarla(6, p.Alan)
		}
	}
}

func (m *personelEkrani) oku() (model.Personel, error) {
	var p model.Personel
	var err error
	p.ID = m.id
	p.Isim = m.f.deger(0)
	p.Soyisim = m.f.deger(1)
	if p.Isim == "" || p.Soyisim == "" {
		return p, fmt.Errorf("İsim ve soyisim boş olamaz")
	}
	if p.GirisTarihi, err = tarihOku(m.f.deger(2), "Giriş tarihi"); err != nil {
		return p, err
	}
	p.Cinsiyet = strings.ToUpper(m.f.deger(3))
	if p.Cinsiyet != "E" && p.Cinsiyet != "K" {
		return p, fmt.Errorf("Cinsiyet E veya K olmalı")
	}
	if p.DogumTarih, err = tarihOku(m.f.deger(4), "Doğum tarihi"); err != nil {
		return p, err
	}
	tur, ok := personelTurleri[strings.ToLower(m.f.deger(5))]
	if !ok {
		return p, fmt.Errorf("Tür Pilot, Kabin veya Teknisyen olmalı")
	}
	p.Tur = tur
	switch tur {
	case "Pilot":
		if p.UcusSaat, err = tamsayi(m.f.deger(6), "Uçuş saati"); err != nil {
			return p, err
		}
		p.LisansNo = m.f.deger(7)
		p.Rutbe = m.f.deger(8)
		if p.LisansNo == "" || p.Rutbe == "" {
			return p, fmt.Errorf("Lisans no ve rütbe boş olamaz")
		}
	case "Kabin memuru":
		p.YabanciDiller = m.f.deger(6)
		p.SertifikaNo = m.f.deger(7)
		if p.SertifikaNo == "" {
			return p, fmt.Errorf("Sertifika no boş olamaz")
		}
	case "Teknisyen":
		p.Alan = m.f.deger(6)
		if p.Alan == "" {
			return p, fmt.Errorf("Alan boş olamaz")
		}
	}
	return p, nil
}

func (m *personelEkrani) kaydet() {
	p, err := m.oku()
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	ctx := context.Background()
	if m.duzenle {
		err = m.s.Personel.Guncelle(ctx, p)
	} else {
		_, err = m.s.Personel.Ekle(ctx, p)
	}
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.formda = false
	if m.duzenle {
		m.msg = basariMesaji("Personel güncellendi")
	} else {
		m.msg = basariMesaji("Personel eklendi")
	}
	m.yukle()
}

func (m *personelEkrani) Update(msg tea.Msg) tea.Cmd {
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
			if (k.String() == "y" || k.String() == "e") && m.imlec < len(m.satirlar) {
				if err := m.s.Personel.Sil(context.Background(), m.satirlar[m.imlec].ID); err != nil {
					m.msg = hataMesaji(err)
				} else {
					m.msg = basariMesaji("Personel silindi")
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
				p := m.satirlar[m.imlec]
				m.formAc(&p)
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

func (m *personelEkrani) detay(p model.Personel) string {
	switch p.Tur {
	case "Pilot":
		return fmt.Sprintf("%s (%s, %d sa)", p.LisansNo, p.Rutbe, p.UcusSaat)
	case "Kabin memuru":
		return fmt.Sprintf("%s (%s)", p.SertifikaNo, p.YabanciDiller)
	case "Teknisyen":
		return p.Alan
	default:
		return ""
	}
}

func (m *personelEkrani) formGorunum() string {
	baslik := "Personel ekle"
	if m.duzenle {
		baslik = fmt.Sprintf("Personel güncelle (no %d)", m.id)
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

func (m *personelEkrani) View() string {
	if m.formda {
		return m.formGorunum()
	}
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Personeller"))
	b.WriteString("\n\n")
	if m.aramada {
		b.WriteString(m.arama.View())
		b.WriteString("\n\n")
	} else if m.sorgu != "" {
		b.WriteString(stilSoluk.Render("Filtre: " + m.sorgu))
		b.WriteString("\n\n")
	}
	rows := make([][]string, len(m.satirlar))
	for i, p := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(p.ID),
			p.Isim + " " + p.Soyisim,
			p.Cinsiyet,
			p.GirisTarihi.Format(tarihBicim),
			p.Tur,
			m.detay(p),
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Ad Soyad", "C", "Giriş", "Tür", "Detay"},
		[]int{4, 20, 2, 10, 13, 28},
		rows, m.imlec, m.satirSayisi(12)))
	b.WriteString("\n")
	if m.silOnay && m.imlec < len(m.satirlar) {
		b.WriteString(stilHata.Render(fmt.Sprintf("Personel %d ve görevleri silinsin mi? (y/n)", m.satirlar[m.imlec].ID)))
		b.WriteString("\n")
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("n: yeni   e: düzenle   d: sil   /: ara   r: yenile   esc: menü"))
	return b.String()
}
