package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"havayolu/internal/model"
)

type bagajEkrani struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Bagaj
	imlec    int
	silOnay  bool
	formda   bool
	duzenle  bool
	id       int
	f        form
	msg      mesaj
}

func yeniBagaj(s *Servisler) *bagajEkrani {
	return &bagajEkrani{
		s: s,
		f: yeniForm("Yolcu no", "Uçuş no", "Ağırlık (kg)", "Hacim (dm3)"),
	}
}

func (m *bagajEkrani) Ac(veri any) {
	m.silOnay = false
	m.formda = false
	m.msg = mesaj{}
	m.yukle()
}

func (m *bagajEkrani) yukle() {
	liste, err := m.s.Bagaj.Listele(context.Background())
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func ondalik(s, ad string) (float64, error) {
	n, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s geçersiz", ad)
	}
	return n, nil
}

func (m *bagajEkrani) formAc(g *model.Bagaj) {
	m.f.temizle()
	m.msg = mesaj{}
	m.formda = true
	m.duzenle = g != nil
	m.id = 0
	if g != nil {
		m.id = g.ID
		m.f.ayarla(0, strconv.Itoa(g.YolcuID))
		m.f.ayarla(1, strconv.Itoa(g.UcusID))
		m.f.ayarla(2, fmt.Sprintf("%.1f", g.Agirlik))
		m.f.ayarla(3, fmt.Sprintf("%.1f", g.Hacim))
	}
}

func (m *bagajEkrani) kaydet() {
	var b model.Bagaj
	var err error
	b.ID = m.id
	if b.YolcuID, err = tamsayi(m.f.deger(0), "Yolcu no"); err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	if b.UcusID, err = tamsayi(m.f.deger(1), "Uçuş no"); err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	if b.Agirlik, err = ondalik(m.f.deger(2), "Ağırlık"); err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	if b.Hacim, err = ondalik(m.f.deger(3), "Hacim"); err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	ctx := context.Background()
	if m.duzenle {
		err = m.s.Bagaj.Guncelle(ctx, b)
	} else {
		_, err = m.s.Bagaj.Ekle(ctx, b)
	}
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.formda = false
	if m.duzenle {
		m.msg = basariMesaji("Bagaj güncellendi")
	} else {
		m.msg = basariMesaji("Bagaj eklendi")
	}
	m.yukle()
}

func (m *bagajEkrani) Update(msg tea.Msg) tea.Cmd {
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
		if m.silOnay {
			if (k.String() == "y" || k.String() == "e") && m.imlec < len(m.satirlar) {
				if err := m.s.Bagaj.Sil(context.Background(), m.satirlar[m.imlec].ID); err != nil {
					m.msg = hataMesaji(err)
				} else {
					m.msg = basariMesaji("Bagaj silindi")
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
				g := m.satirlar[m.imlec]
				m.formAc(&g)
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

func (m *bagajEkrani) View() string {
	var b strings.Builder
	if m.formda {
		baslik := "Bagaj ekle"
		if m.duzenle {
			baslik = fmt.Sprintf("Bagaj güncelle (no %d)", m.id)
		}
		b.WriteString(stilBaslik.Render(baslik))
		b.WriteString("\n\n")
		b.WriteString(m.f.gorunum())
		b.WriteString("\n")
		if g := m.msg.gorunum(); g != "" {
			b.WriteString(g)
			b.WriteString("\n\n")
		}
		b.WriteString(stilSoluk.Render("tab: sonraki alan   enter: kaydet   esc: iptal"))
		return b.String()
	}
	b.WriteString(stilBaslik.Render("Bagaj"))
	b.WriteString("\n\n")
	rows := make([][]string, len(m.satirlar))
	for i, g := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(g.ID),
			g.YolcuAd,
			strconv.Itoa(g.UcusID),
			g.Guzergah,
			fmt.Sprintf("%.1f", g.Agirlik),
			fmt.Sprintf("%.1f", g.Hacim),
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Yolcu", "Uçuş", "Güzergah", "Kg", "Hacim"},
		[]int{4, 22, 5, 9, 7, 7},
		rows, m.imlec, m.satirSayisi(10)))
	b.WriteString("\n")
	if m.silOnay && m.imlec < len(m.satirlar) {
		b.WriteString(stilHata.Render(fmt.Sprintf("Bagaj %d silinsin mi? (y/n)", m.satirlar[m.imlec].ID)))
		b.WriteString("\n")
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("n: yeni   e: düzenle   d: sil   r: yenile   esc: menü"))
	return b.String()
}
