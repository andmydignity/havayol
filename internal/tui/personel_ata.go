package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"havayolu/internal/model"
)

type personelAta struct {
	ekranBoyut
	s        *Servisler
	f        form
	msg      mesaj
	personel []model.Personel
	ucuslar  []model.Ucus
}

func yeniPersonelAta(s *Servisler) *personelAta {
	return &personelAta{s: s, f: yeniForm("Personel no", "Uçuş no")}
}

func (m *personelAta) Ac(veri any) {
	m.f.temizle()
	m.msg = mesaj{}
	m.yukle()
}

func (m *personelAta) yukle() {
	ctx := context.Background()
	p, err := m.s.Personel.Listele(ctx)
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	u, err := m.s.Ucus.Listele(ctx)
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.personel = p
	m.ucuslar = u
}

func (m *personelAta) ata() tea.Cmd {
	p, err := tamsayi(m.f.deger(0), "Personel no")
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return nil
	}
	u, err := tamsayi(m.f.deger(1), "Uçuş no")
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return nil
	}
	id, err := m.s.Personel.PersonelAta(context.Background(), p, u)
	if err != nil {
		m.msg = hataMesaji(err)
		return nil
	}
	return git(ekranGorevListe, fmt.Sprintf("Görev oluşturuldu (no %d)", id))
}

func (m *personelAta) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
		if k.String() == "esc" {
			return git(ekranGorevListe, nil)
		}
		gonder, isledi := m.f.tus(k)
		if gonder {
			return m.ata()
		}
		if isledi {
			return nil
		}
	}
	return m.f.guncelle(msg)
}

func (m *personelAta) View() string {
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Personel ata"))
	b.WriteString("\n\n")
	b.WriteString(m.f.gorunum())
	b.WriteString("\n")
	if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n\n")
	}
	var p []string
	for _, x := range m.personel {
		p = append(p, fmt.Sprintf("%d:%s %s(%s)", x.ID, x.Isim, x.Soyisim, x.Tur))
	}
	b.WriteString(sar([]string{"Personel  " + strings.Join(p, "  ")}, m.w-6))
	b.WriteString("\n")
	var u []string
	for _, x := range m.ucuslar {
		u = append(u, fmt.Sprintf("%d:%s %s", x.ID, x.KalkisKod+"-"+x.InisKod, x.KalkisTarih.Format("02.01 15:04")))
	}
	b.WriteString(sar([]string{"Uçuşlar  " + strings.Join(u, "  ")}, m.w-6))
	b.WriteString("\n\n")
	b.WriteString(stilSoluk.Render("tab: sonraki alan   enter: ata   esc: görevler"))
	return b.String()
}

type gorevListe struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Gorev
	imlec    int
	silOnay  bool
	msg      mesaj
}

func yeniGorevListe(s *Servisler) *gorevListe {
	return &gorevListe{s: s}
}

func (m *gorevListe) Ac(veri any) {
	m.silOnay = false
	m.msg = mesaj{}
	if t, ok := veri.(string); ok {
		m.msg = basariMesaji(t)
	}
	m.yukle()
}

func (m *gorevListe) yukle() {
	liste, err := m.s.Personel.GorevListele(context.Background())
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func (m *gorevListe) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
		if m.silOnay {
			if (k.String() == "y" || k.String() == "e") && m.imlec < len(m.satirlar) {
				if err := m.s.Personel.GorevSil(context.Background(), m.satirlar[m.imlec].ID); err != nil {
					m.msg = hataMesaji(err)
				} else {
					m.msg = basariMesaji("Görev silindi")
					m.yukle()
				}
			}
			m.silOnay = false
			return nil
		}
		switch k.String() {
		case "esc", "q":
			return git(ekranMenu, nil)
		case "a", "n":
			return git(ekranPersonelAta, nil)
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

func (m *gorevListe) View() string {
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Görevler"))
	b.WriteString("\n\n")
	rows := make([][]string, len(m.satirlar))
	for i, g := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(g.ID),
			g.PersonelAd,
			g.Tur,
			strconv.Itoa(g.UcusID),
			g.Guzergah,
			g.Kalkis.Format(zamanBicim),
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Personel", "Tür", "Uçuş", "Güzergah", "Kalkış"},
		[]int{4, 20, 13, 5, 9, 16},
		rows, m.imlec, m.satirSayisi(10)))
	b.WriteString("\n")
	if m.silOnay && m.imlec < len(m.satirlar) {
		b.WriteString(stilHata.Render(fmt.Sprintf("Görev %d silinsin mi? (y/n)", m.satirlar[m.imlec].ID)))
		b.WriteString("\n")
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("a: ata   d: sil   r: yenile   esc: menü"))
	return b.String()
}
