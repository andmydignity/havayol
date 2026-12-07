package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"havayolu/internal/model"
)

type ucusForm struct {
	ekranBoyut
	s        *Servisler
	f        form
	id       int
	duzenle  bool
	msg      mesaj
	referans []string
}

func yeniUcusForm(s *Servisler) *ucusForm {
	return &ucusForm{
		s: s,
		f: yeniForm(
			"Kalkış havalimanı no",
			"İniş havalimanı no",
			"Kalkış zamanı",
			"İniş zamanı",
			"Uçak no",
			"Terminal",
			"Havayolu no",
		),
	}
}

func (m *ucusForm) Ac(veri any) {
	m.f.temizle()
	m.msg = mesaj{}
	m.id = 0
	m.duzenle = false
	if u, ok := veri.(*model.Ucus); ok && u != nil {
		m.duzenle = true
		m.id = u.ID
		m.f.ayarla(0, strconv.Itoa(u.KalkisHavalimani))
		m.f.ayarla(1, strconv.Itoa(u.InisHavalimani))
		m.f.ayarla(2, u.KalkisTarih.Format(zamanBicim))
		m.f.ayarla(3, u.InisTarih.Format(zamanBicim))
		m.f.ayarla(4, strconv.Itoa(u.UcakID))
		m.f.ayarla(5, u.TerminalNo)
		m.f.ayarla(6, strconv.Itoa(u.HavayoluID))
	}
	m.referanslariYukle()
}

func (m *ucusForm) referanslariYukle() {
	m.referans = nil
	ctx := context.Background()
	if liste, err := m.s.Ucus.Havalimanlari(ctx); err == nil {
		var p []string
		for _, h := range liste {
			p = append(p, fmt.Sprintf("%d:%s(%s)", h.ID, h.Kod, h.Il))
		}
		m.referans = append(m.referans, "Havalimanları  "+strings.Join(p, "  "))
	}
	if liste, err := m.s.Ucus.Ucaklar(ctx); err == nil {
		var p []string
		for _, a := range liste {
			p = append(p, fmt.Sprintf("%d:%s(%s)", a.ID, a.ModelAdi, a.Durum))
		}
		m.referans = append(m.referans, "Uçaklar  "+strings.Join(p, "  "))
	}
	if liste, err := m.s.Ucus.Havayollari(ctx); err == nil {
		var p []string
		for _, h := range liste {
			p = append(p, fmt.Sprintf("%d:%s", h.ID, h.Ad))
		}
		m.referans = append(m.referans, "Havayolları  "+strings.Join(p, "  "))
	}
}

func (m *ucusForm) oku() (model.Ucus, error) {
	var u model.Ucus
	var err error
	if u.KalkisHavalimani, err = tamsayi(m.f.deger(0), "Kalkış havalimanı"); err != nil {
		return u, err
	}
	if u.InisHavalimani, err = tamsayi(m.f.deger(1), "İniş havalimanı"); err != nil {
		return u, err
	}
	if u.KalkisTarih, err = zamanOku(m.f.deger(2), "Kalkış zamanı"); err != nil {
		return u, err
	}
	if u.InisTarih, err = zamanOku(m.f.deger(3), "İniş zamanı"); err != nil {
		return u, err
	}
	if u.UcakID, err = tamsayi(m.f.deger(4), "Uçak no"); err != nil {
		return u, err
	}
	u.TerminalNo = m.f.deger(5)
	if u.HavayoluID, err = tamsayi(m.f.deger(6), "Havayolu no"); err != nil {
		return u, err
	}
	u.ID = m.id
	return u, nil
}

func (m *ucusForm) kaydet() tea.Cmd {
	u, err := m.oku()
	if err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return nil
	}
	ctx := context.Background()
	if m.duzenle {
		if err := m.s.Ucus.Guncelle(ctx, u); err != nil {
			m.msg = hataMesaji(err)
			return nil
		}
		return git(ekranUcusListe, "Uçuş güncellendi")
	}
	id, err := m.s.Ucus.Ekle(ctx, u)
	if err != nil {
		m.msg = hataMesaji(err)
		return nil
	}
	return git(ekranUcusListe, fmt.Sprintf("Uçuş eklendi (no %d)", id))
}

func (m *ucusForm) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
		if k.String() == "esc" {
			return git(ekranUcusListe, nil)
		}
		gonder, isledi := m.f.tus(k)
		if gonder {
			return m.kaydet()
		}
		if isledi {
			return nil
		}
	}
	return m.f.guncelle(msg)
}

func (m *ucusForm) View() string {
	baslik := "Uçuş ekle"
	if m.duzenle {
		baslik = fmt.Sprintf("Uçuş güncelle (no %d)", m.id)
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
	for _, r := range m.referans {
		b.WriteString(sar([]string{r}, m.w-6))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("Zaman biçimi: YYYY-AA-GG SS:DD   tab: sonraki alan   enter: kaydet   esc: iptal"))
	return b.String()
}
