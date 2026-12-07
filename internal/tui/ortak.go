package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"havayolu/internal/database"
)

const (
	zamanBicim = "2006-01-02 15:04"
	tarihBicim = "2006-01-02"
)

type ekranBoyut struct {
	w, h int
}

func (b *ekranBoyut) boyutAl(msg tea.WindowSizeMsg) {
	b.w, b.h = msg.Width, msg.Height
}

func (b ekranBoyut) satirSayisi(ayrilan int) int {
	n := b.h - ayrilan
	if n < 3 {
		return 3
	}
	return n
}

type mesaj struct {
	metin string
	hata  bool
}

func hataMesaji(err error) mesaj {
	return mesaj{metin: database.HataMetni(err), hata: true}
}

func basariMesaji(s string) mesaj {
	return mesaj{metin: s}
}

func (m mesaj) gorunum() string {
	if m.metin == "" {
		return ""
	}
	if m.hata {
		return stilHata.Render(m.metin)
	}
	return stilBasari.Render(m.metin)
}

type alan struct {
	etiket string
	girdi  textinput.Model
}

type form struct {
	alanlar []alan
	odak    int
}

func yeniForm(etiketler ...string) form {
	f := form{}
	for _, e := range etiketler {
		t := textinput.New()
		t.Prompt = ""
		t.CharLimit = 64
		t.Width = 30
		f.alanlar = append(f.alanlar, alan{etiket: e, girdi: t})
	}
	f.odakla(0)
	return f
}

func (f *form) odakla(i int) {
	f.odak = i
	for j := range f.alanlar {
		if j == i {
			f.alanlar[j].girdi.Focus()
		} else {
			f.alanlar[j].girdi.Blur()
		}
	}
}

func (f *form) sonraki() {
	f.odakla((f.odak + 1) % len(f.alanlar))
}

func (f *form) onceki() {
	f.odakla((f.odak - 1 + len(f.alanlar)) % len(f.alanlar))
}

func (f *form) deger(i int) string {
	return strings.TrimSpace(f.alanlar[i].girdi.Value())
}

func (f *form) ayarla(i int, v string) {
	f.alanlar[i].girdi.SetValue(v)
}

func (f *form) temizle() {
	for i := range f.alanlar {
		f.alanlar[i].girdi.SetValue("")
	}
	f.odakla(0)
}

func (f *form) tus(msg tea.KeyMsg) (gonder bool, isledi bool) {
	switch msg.String() {
	case "tab", "down":
		f.sonraki()
		return false, true
	case "shift+tab", "up":
		f.onceki()
		return false, true
	case "enter":
		if f.odak == len(f.alanlar)-1 {
			return true, true
		}
		f.sonraki()
		return false, true
	}
	return false, false
}

func (f *form) guncelle(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	f.alanlar[f.odak].girdi, cmd = f.alanlar[f.odak].girdi.Update(msg)
	return cmd
}

func (f form) gorunum() string {
	var b strings.Builder
	for _, a := range f.alanlar {
		b.WriteString(stilEtiket.Render(a.etiket))
		b.WriteString(a.girdi.View())
		b.WriteString("\n")
	}
	return b.String()
}

func tamsayi(s, ad string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s geçersiz", ad)
	}
	return n, nil
}

func zamanOku(s, ad string) (time.Time, error) {
	t, err := time.Parse(zamanBicim, s)
	if err != nil {
		return t, fmt.Errorf("%s geçersiz (YYYY-AA-GG SS:DD)", ad)
	}
	return t, nil
}

func tarihOku(s, ad string) (time.Time, error) {
	t, err := time.Parse(tarihBicim, s)
	if err != nil {
		return t, fmt.Errorf("%s geçersiz (YYYY-AA-GG)", ad)
	}
	return t, nil
}

func hucre(s string, w int) string {
	r := []rune(s)
	if len(r) > w {
		if w > 1 {
			r = append(r[:w-1], '.')
		} else {
			r = r[:w]
		}
	}
	return string(r) + strings.Repeat(" ", w-len(r))
}

func pencere(imlec, toplam, boy int) (int, int) {
	if toplam <= boy {
		return 0, toplam
	}
	bas := imlec - boy/2
	if bas < 0 {
		bas = 0
	}
	if bas+boy > toplam {
		bas = toplam - boy
	}
	return bas, bas + boy
}

func tablo(basliklar []string, genislik []int, satirlar [][]string, imlec, boy int) string {
	var b strings.Builder
	baslik := "  "
	for i, h := range basliklar {
		baslik += hucre(h, genislik[i]) + " "
	}
	b.WriteString(stilTabloBaslik.Render(baslik))
	b.WriteString("\n")
	if len(satirlar) == 0 {
		b.WriteString(stilSoluk.Render("  Kayıt yok"))
		b.WriteString("\n")
		return b.String()
	}
	bas, son := pencere(imlec, len(satirlar), boy)
	for i := bas; i < son; i++ {
		satir := "  "
		if i == imlec {
			satir = "> "
		}
		for j, c := range satirlar[i] {
			satir += hucre(c, genislik[j]) + " "
		}
		if i == imlec {
			satir = stilSecili.Render(satir)
		}
		b.WriteString(satir)
		b.WriteString("\n")
	}
	return b.String()
}

func yukariAsagi(msg tea.KeyMsg, imlec, toplam int) int {
	switch msg.String() {
	case "up", "k":
		if imlec > 0 {
			return imlec - 1
		}
	case "down", "j":
		if imlec < toplam-1 {
			return imlec + 1
		}
	case "home", "g":
		return 0
	case "end", "G":
		if toplam > 0 {
			return toplam - 1
		}
	}
	return imlec
}

func sar(parcalar []string, genislik int) string {
	if genislik < 20 {
		genislik = 20
	}
	return stilSoluk.Width(genislik).Render(strings.Join(parcalar, "   "))
}
