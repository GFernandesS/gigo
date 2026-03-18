package repositories

import (
	"log/slog"

	"github.com/GFernandesS/gigo/internal/api"
	"github.com/GFernandesS/gigo/internal/database"
)

func ListTemplates() (map[string]struct{}, error) {
	templates, err := database.ListTemplates()

	if err == nil && len(templates) > 0 {
		return templates, nil
	}

	slog.Info("Cannot list templates from database. Using API fallback.")

	templates, err = api.ListTemplates()

	if err != nil {
		return nil, err
	}

	return templates, nil
}
