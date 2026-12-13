package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jackc/pgx/v5/pgxpool"

	"havayolu/internal/repository"
)

type ekranID int

const (
	ekranMenu ekranID = iota
	ekranUcusListe
	ekranUcusForm
	ekranYolcu
	ekranBiletForm
	ekranBiletListe
	ekranPersonelAta
	ekranGorevListe
	ekranBagaj
	ekranPersonel
	ekranHavayolu
)

type gitMsg struct {
	hedef ekranID
	veri  any
}

type Servisler struct {
	Ucus     *repository.UcusRepo
	Yolcu    *repository.YolcuRepo
	Bilet    *repository.BiletRepo
	Personel *repository.PersonelRepo
	Bagaj    *repository.BagajRepo
	Havayolu *repository.HavayoluRepo
}

type ekran interface {
	Ac(veri any)
	Update(msg tea.Msg) tea.Cmd
	View() string
}

type uygulama struct {
	ekranlar map[ekranID]ekran
	aktif    ekranID
}

func Yeni(db *pgxpool.Pool) tea.Model {
	s := &Servisler{
		Ucus:     repository.NewUcusRepo(db),
		Yolcu:    repository.NewYolcuRepo(db),
		Bilet:    repository.NewBiletRepo(db),
		Personel: repository.NewPersonelRepo(db),
		Bagaj:    repository.NewBagajRepo(db),
		Havayolu: repository.NewHavayoluRepo(db),
	}
	return &uygulama{
		aktif: ekranMenu,
		ekranlar: map[ekranID]ekran{
			ekranMenu:        yeniMenu(),
			ekranUcusListe:   yeniUcusListe(s),
			ekranUcusForm:    yeniUcusForm(s),
			ekranYolcu:       yeniYolcu(s),
			ekranBiletForm:   yeniBiletForm(s),
			ekranBiletListe:  yeniBiletListe(s),
			ekranPersonelAta: yeniPersonelAta(s),
			ekranGorevListe:  yeniGorevListe(s),
			ekranBagaj:       yeniBagaj(s),
			ekranPersonel:    yeniPersonel(s),
			ekranHavayolu:    yeniHavayolu(s),
		},
	}
}

func (u *uygulama) Init() tea.Cmd {
	return nil
}

func (u *uygulama) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		for _, e := range u.ekranlar {
			e.Update(m)
		}
		return u, nil
	case tea.KeyMsg:
		if m.String() == "ctrl+c" {
			return u, tea.Quit
		}
	case gitMsg:
		u.aktif = m.hedef
		u.ekranlar[u.aktif].Ac(m.veri)
		return u, nil
	}
	return u, u.ekranlar[u.aktif].Update(msg)
}

func (u *uygulama) View() string {
	return stilKenar.Render(u.ekranlar[u.aktif].View())
}
