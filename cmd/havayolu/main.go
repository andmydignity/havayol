package main

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"

	"havayolu/internal/database"
	"havayolu/internal/tui"
)

func main() {
	godotenv.Load()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL tanımlı değil")
		os.Exit(1)
	}

	havuz, err := database.Baglan(context.Background(), url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Veritabanına bağlanılamadı:", err)
		os.Exit(1)
	}
	defer havuz.Close()

	if _, err := tea.NewProgram(tui.Yeni(havuz), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
