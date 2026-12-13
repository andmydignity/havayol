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

type havayoluEkrani struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Havayolu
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

func yeniHavayolu(s *Servisler) *havayoluEkrani {
	a := textinput.New()
	a.Prompt = "Ara: "
	a.CharLimit = 40
	return &havayoluEkrani{
		s:     s,
		arama: a,
		f:     yeniForm("Ad", "Kuruluş yılı", "Ülke"),
	}
}

func (m *havayoluEkrani) Ac(veri any) {
	m.sorgu = ""
	m.aramada = false
	m.silOnay = false
	m.formda = false
	m.msg = mesaj{}
	m.yukle()
}

func (m *havayoluEkrani) yukle() {
	liste, err := m.s.Havayolu.Ara(context.Background(), m.sorgu)
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func (m *havayoluEkrani) formAc(h *model.Havayolu) {
	m.f.temizle()
	m.msg = mesaj{}
	m.formda = true
	m.duzenle = h != nil
	m.id = 0
	if h != nil {
		m.id = h.ID
		m.f.ayarla(0, h.Ad)
		m.f.ayarla(1, strconv.Itoa(h.KurulusYil))
		m.f.ayarla(2, h.Ulke)
	}
}

func (m *havayoluEkrani) kaydet() {
	var h model.Havayolu
	var err error
	h.ID = m.id
	h.Ad = m.f.deger(0)
	h.Ulke = m.f.deger(2)
	if h.Ad == "" || h.Ulke == "" {
		m.msg = mesaj{metin: "Ad ve ülke boş olamaz", hata: true}
		return
	}
	if h.KurulusYil, err = tamsayi(m.f.deger(1), "Kuruluş yılı"); err != nil {
		m.msg = mesaj{metin: err.Error(), hata: true}
		return
	}
	ctx := context.Background()
	if m.duzenle {
		err = m.s.Havayolu.Guncelle(ctx, h)
	} else {
		_, err = m.s.Havayolu.Ekle(ctx, h)
	}
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.formda = false
	if m.duzenle {
		m.msg = basariMesaji("Havayolu güncellendi")
	} else {
		m.msg = basariMesaji("Havayolu eklendi")
	}
	m.yukle()
}

func (m *havayoluEkrani) Update(msg tea.Msg) tea.Cmd {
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
				if err := m.s.Havayolu.Sil(context.Background(), m.satirlar[m.imlec].ID); err != nil {
					m.msg = hataMesaji(err)
				} else {
					m.msg = basariMesaji("Havayolu silindi")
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
				h := m.satirlar[m.imlec]
				m.formAc(&h)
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

func (m *havayoluEkrani) formGorunum() string {
	baslik := "Havayolu ekle"
	if m.duzenle {
		baslik = fmt.Sprintf("Havayolu güncelle (no %d)", m.id)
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
	b.WriteString(stilSoluk.Render("tab: sonraki alan   enter: kaydet   esc: iptal"))
	return b.String()
}

func (m *havayoluEkrani) View() string {
	if m.formda {
		return m.formGorunum()
	}
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Havayolları"))
	b.WriteString("\n\n")
	if m.aramada {
		b.WriteString(m.arama.View())
		b.WriteString("\n\n")
	} else if m.sorgu != "" {
		b.WriteString(stilSoluk.Render("Filtre: " + m.sorgu))
		b.WriteString("\n\n")
	}
	rows := make([][]string, len(m.satirlar))
	for i, h := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(h.ID),
			h.Ad,
			strconv.Itoa(h.KurulusYil),
			h.Ulke,
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Ad", "Kuruluş", "Ülke"},
		[]int{4, 28, 8, 16},
		rows, m.imlec, m.satirSayisi(12)))
	b.WriteString("\n")
	if m.silOnay && m.imlec < len(m.satirlar) {
		b.WriteString(stilHata.Render(fmt.Sprintf("Havayolu %d silinsin mi? (y/n)", m.satirlar[m.imlec].ID)))
		b.WriteString("\n")
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("n: yeni   e: düzenle   d: sil   /: ara   r: yenile   esc: menü"))
	return b.String()
}
