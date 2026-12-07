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

type ucusListe struct {
	ekranBoyut
	s        *Servisler
	satirlar []model.Ucus
	imlec    int
	arama    textinput.Model
	aramada  bool
	sorgu    string
	silOnay  bool
	msg      mesaj
}

func yeniUcusListe(s *Servisler) *ucusListe {
	a := textinput.New()
	a.Prompt = "Ara: "
	a.CharLimit = 40
	return &ucusListe{s: s, arama: a}
}

func (m *ucusListe) Ac(veri any) {
	m.sorgu = ""
	m.aramada = false
	m.silOnay = false
	m.msg = mesaj{}
	if t, ok := veri.(string); ok {
		m.msg = basariMesaji(t)
	}
	m.yukle()
}

func (m *ucusListe) yukle() {
	liste, err := m.s.Ucus.Ara(context.Background(), m.sorgu)
	if err != nil {
		m.msg = hataMesaji(err)
		return
	}
	m.satirlar = liste
	if m.imlec >= len(liste) {
		m.imlec = max(len(liste)-1, 0)
	}
}

func (m *ucusListe) secili() *model.Ucus {
	if m.imlec < len(m.satirlar) {
		u := m.satirlar[m.imlec]
		return &u
	}
	return nil
}

func git(hedef ekranID, veri any) tea.Cmd {
	return func() tea.Msg { return gitMsg{hedef: hedef, veri: veri} }
}

func (m *ucusListe) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
		return nil
	case tea.KeyMsg:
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
			if k.String() == "y" {
				if u := m.secili(); u != nil {
					if err := m.s.Ucus.Sil(context.Background(), u.ID); err != nil {
						m.msg = hataMesaji(err)
					} else {
						m.msg = basariMesaji("Uçuş silindi")
						m.yukle()
					}
				}
			}
			m.silOnay = false
			return nil
		}
		switch k.String() {
		case "esc", "q":
			return git(ekranMenu, nil)
		case "n":
			return git(ekranUcusForm, nil)
		case "e", "enter":
			if u := m.secili(); u != nil {
				return git(ekranUcusForm, u)
			}
		case "d":
			if m.secili() != nil {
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

func (m *ucusListe) View() string {
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Uçuşlar"))
	b.WriteString("\n\n")
	if m.aramada {
		b.WriteString(m.arama.View())
		b.WriteString("\n\n")
	} else if m.sorgu != "" {
		b.WriteString(stilSoluk.Render("Filtre: " + m.sorgu))
		b.WriteString("\n\n")
	}
	rows := make([][]string, len(m.satirlar))
	for i, u := range m.satirlar {
		rows[i] = []string{
			strconv.Itoa(u.ID),
			u.KalkisKod + "-" + u.InisKod,
			u.KalkisTarih.Format(zamanBicim),
			u.InisTarih.Format(zamanBicim),
			u.HavayoluAd,
			u.TerminalNo,
			fmt.Sprintf("%d/%d", u.Dolu, u.Toplam),
		}
	}
	b.WriteString(tablo(
		[]string{"No", "Güzergah", "Kalkış", "Varış", "Havayolu", "Terminal", "Dolu"},
		[]int{4, 9, 16, 16, 22, 8, 8},
		rows, m.imlec, m.satirSayisi(12)))
	b.WriteString("\n")
	if m.silOnay {
		if u := m.secili(); u != nil {
			b.WriteString(stilHata.Render(fmt.Sprintf("Uçuş %d ve bağlı kayıtlar silinsin mi? (y/n)", u.ID)))
			b.WriteString("\n")
		}
	} else if g := m.msg.gorunum(); g != "" {
		b.WriteString(g)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("n: yeni   e: düzenle   d: sil   /: ara   r: yenile   esc: menü"))
	return b.String()
}
