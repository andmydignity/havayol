package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"havayolu/internal/model"
)

var odemeYontemleri = map[string]string{
	"nakit":  "Nakit",
	"kart":   "Kart",
	"havale": "Havale",
}

type biletForm struct {
	ekranBoyut
	s       *Servisler
	f       form
	duzenle bool
	bilet   *model.Bilet
	msg     mesaj
	ucuslar []model.Ucus
	bos     []string
	bosUcus int
}

func yeniBiletForm(s *Servisler) *biletForm {
	return &biletForm{
		s: s,
		f: yeniForm("Yolcu no", "Uçuş no", "Koltuk no", "Ödeme (Nakit/Kart/Havale)"),
	}
}

func (m *biletForm) Ac(veri any) {
	m.msg = mesaj{}
	m.bos = nil
	m.bosUcus = 0
	m.duzenle = false
	m.bilet = nil

	if b, ok := veri.(*model.Bilet); ok && b != nil {
		m.duzenle = true
		m.bilet = b
		m.f = yeniForm("Koltuk no", "Ödeme (Nakit/Kart/Havale)")
		m.f.ayarla(0, b.KoltukNo)
		m.f.ayarla(1, b.Yontem)
		m.bosYukle()
		return
	}

	m.f = yeniForm("Yolcu no", "Uçuş no", "Koltuk no", "Ödeme (Nakit/Kart/Havale)")
	liste, err := m.s.Ucus.Listele(context.Background())
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.ucuslar = liste
}

func (m *biletForm) bosYukle() {
	var id int
	if m.duzenle && m.bilet != nil {
		id = m.bilet.UcusID
	} else {
		var err error
		id, err = strconv.Atoi(m.f.deger(1))
		if err != nil {
			m.bos = nil
			m.bosUcus = 0
			return
		}
	}
	if id == m.bosUcus {
		return
	}
	liste, err := m.s.Bilet.KoltukOzeti(context.Background(), id)
	if err != nil {
		m.bos = nil
		return
	}
	m.bos = liste
	m.bosUcus = id
}

func (m *biletForm) kaydet() tea.Cmd {
	if m.duzenle && m.bilet != nil {
		koltuk := strings.ToUpper(m.f.deger(0))
		if koltuk == "" {
			m.msg = mesaj{metin: "Koltuk no boş olamaz", hata: true}
			return nil
		}
		yontem, ok := odemeYontemleri[strings.ToLower(m.f.deger(1))]
		if !ok {
			m.msg = mesaj{metin: "Ödeme yöntemi geçersiz", hata: true}
			return nil
		}
		fiyat, err := m.s.Bilet.Guncelle(context.Background(), m.bilet.ID, m.bilet.UcusID, koltuk, yontem)
		if err != nil {
			m.msg = hataMesaji(err)
			return nil
		}
		return git(ekranBiletListe, fmt.Sprintf("Bilet güncellendi (no %d, tutar %.2f TL)", m.bilet.ID, fiyat))
	}

	yolcu, err := tamsayi(m.f.deger(0), "Yolcu no")
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return nil
	}
	ucus, err := tamsayi(m.f.deger(1), "Uçuş no")
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return nil
	}
	koltuk := strings.ToUpper(m.f.deger(2))
	if koltuk == "" {
		m.msg = mesaj{metin: "Koltuk no boş olamaz", hata: true}
		return nil
	}
	yontem, ok := odemeYontemleri[strings.ToLower(m.f.deger(3))]
	if !ok {
		m.msg = mesaj{metin: "Ödeme yöntemi geçersiz", hata: true}
		return nil
	}
	id, fiyat, err := m.s.Bilet.BiletAl(context.Background(), yolcu, ucus, koltuk, yontem)
	if err != nil {
		m.msg = hataMesaji(err)
		return nil
	}
	return git(ekranBiletListe, fmt.Sprintf("Bilet alındı (no %d, tutar %.2f TL)", id, fiyat))
}

func (m *biletForm) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
		if k.String() == "esc" {
			return git(ekranBiletListe, nil)
		}
		gonder, isledi := m.f.tus(k)
		if gonder {
			return m.kaydet()
		}
		if isledi {
			m.bosYukle()
			return nil
		}
	}
	cmd := m.f.guncelle(msg)
	m.bosYukle()
	return cmd
}

func (m *biletForm) View() string {
	var b strings.Builder
	if m.duzenle && m.bilet != nil {
		b.WriteString(stilBaslik.Render(fmt.Sprintf("Bilet güncelle (no %d)", m.bilet.ID)))
		b.WriteString("\n\n")
		b.WriteString(stilSoluk.Render(fmt.Sprintf("Yolcu: %s   Uçuş: %d (%s)", m.bilet.YolcuAd, m.bilet.UcusID, m.bilet.Guzergah)))
		b.WriteString("\n\n")
	} else {
		b.WriteString(stilBaslik.Render("Bilet satın al"))
		b.WriteString("\n\n")
	}
	b.WriteString(m.f.gorunum())
	b.WriteString("\n")
	if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n\n")
	}
	if !m.duzenle {
		var p []string
		for _, u := range m.ucuslar {
			p = append(p, fmt.Sprintf("%d:%s %s (boş %d)", u.ID, u.KalkisKod+"-"+u.InisKod, u.KalkisTarih.Format("02.01 15:04"), u.Bos))
		}
		b.WriteString(sar([]string{"Uçuşlar  " + strings.Join(p, "  ")}, m.w-6))
		b.WriteString("\n")
	}
	if len(m.bos) > 0 {
		b.WriteString(sar([]string{fmt.Sprintf("Uçuş %d koltuklar  %s", m.bosUcus, strings.Join(m.bos, "   "))}, m.w-6))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	if m.duzenle {
		b.WriteString(stilSoluk.Render("tab: sonraki alan   enter: kaydet   esc: biletler"))
	} else {
		b.WriteString(stilSoluk.Render("tab: sonraki alan   enter: satın al   esc: biletler"))
	}
	return b.String()
}

type biletListe struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Bilet
	imlec    int
	silOnay  bool
	msg      mesaj
}

func yeniBiletListe(s *Servisler) *biletListe {
	return &biletListe{s: s}
}

func (m *biletListe) Ac(veri any) {
	m.silOnay = false
	m.msg = mesaj{}
	if t, ok := veri.(string); ok {
		m.msg = basariMesaji(t)
	}
	m.yukle()
}

func (m *biletListe) yukle() {
	liste, err := m.s.Bilet.Listele(context.Background())
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func (m *biletListe) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
		if m.silOnay {
			if (k.String() == "y" || k.String() == "e") && m.imlec < len(m.satirlar) {
				if err := m.s.Bilet.Sil(context.Background(), m.satirlar[m.imlec].ID); err != nil {
					m.msg = hataMesaji(err)
				} else {
					m.msg = basariMesaji("Bilet iptal edildi")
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
			return git(ekranBiletForm, nil)
		case "e", "enter":
			if m.imlec < len(m.satirlar) {
				b := m.satirlar[m.imlec]
				return git(ekranBiletForm, &b)
			}
		case "d":
			if m.imlec < len(m.satirlar) {
				m.silOnay = true
				m.msg = mesaj{}
			}
		case "r":
			m.msg = mesaj{}
			m.yukle()
		default:
			m.imlec = yukariAsagi(k, m.imlec, len(m.satirlar))
		}
	}
	return nil
}

func (m *biletListe) View() string {
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Biletler"))
	b.WriteString("\n\n")
	rows := make([][]string, len(m.satirlar))
	for i, t := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(t.ID),
			t.YolcuAd,
			strconv.Itoa(t.UcusID),
			t.Guzergah,
			t.Kalkis.Format(zamanBicim),
			t.KoltukNo + " " + t.Sinif,
			fmt.Sprintf("%.2f", t.Fiyat),
			t.Yontem,
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Yolcu", "Uçuş", "Güzergah", "Kalkış", "Koltuk", "Tutar", "Ödeme"},
		[]int{4, 20, 5, 9, 16, 16, 9, 7},
		rows, m.imlec, m.satirSayisi(10)))
	b.WriteString("\n")
	if m.silOnay && m.imlec < len(m.satirlar) {
		b.WriteString(stilHata.Render(fmt.Sprintf("Bilet %d iptal edilsin mi? (y/n)", m.satirlar[m.imlec].ID)))
		b.WriteString("\n")
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("n: yeni   e: düzenle   d: iptal   r: yenile   esc: menü"))
	return b.String()
}
