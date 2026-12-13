package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type menuOgesi struct {
	ad    string
	hedef ekranID
}

type menu struct {
	ekranBoyut
	ogeler []menuOgesi
	imlec  int
}

func yeniMenu() *menu {
	return &menu{
		ogeler: []menuOgesi{
			{"Uçuşlar", ekranUcusListe},
			{"Havayolları", ekranHavayolu},
			{"Yolcular", ekranYolcu},
			{"Biletler", ekranBiletListe},
			{"Personeller", ekranPersonel},
			{"Görevler", ekranGorevListe},
			{"Bagaj", ekranBagaj},
			{"Çıkış", -1},
		},
	}
}

func (m *menu) Ac(veri any) {}

func (m *menu) Update(msg tea.Msg) tea.Cmd {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.boyutAl(k)
	case tea.KeyMsg:
		switch k.String() {
		case "enter":
			hedef := m.ogeler[m.imlec].hedef
			if hedef < 0 {
				return tea.Quit
			}
			return func() tea.Msg { return gitMsg{hedef: hedef} }
		case "q":
			return tea.Quit
		default:
			m.imlec = yukariAsagi(k, m.imlec, len(m.ogeler))
		}
	}
	return nil
}

func (m *menu) View() string {
	var b strings.Builder
	b.WriteString(stilBaslik.Render("Havayolu Yönetimi"))
	b.WriteString("\n\n")
	for i, o := range m.ogeler {
		if i == m.imlec {
			b.WriteString(stilSecili.Render("> " + hucre(o.ad, 24)))
		} else {
			b.WriteString("  " + o.ad)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(stilSoluk.Render("yukarı/aşağı: seç   enter: aç   q: çıkış"))
	return b.String()
}
