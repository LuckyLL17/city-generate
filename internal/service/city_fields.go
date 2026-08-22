package service

import (
	"encoding/json"

	"city-generator/internal/model"
)

func mapAPIToField(api string) (string, bool) {
	m := map[string]string{
		"motto": "Motto", "founded_year": "FoundedYear", "population": "Population",
		"area": "Area", "terrain": "Terrain", "climate": "Climate", "rivers": "Rivers",
		"aliases": "Aliases", "resources": "Resources", "districts": "Districts",
		"landmarks": "Landmarks", "residents": "Residents", "economy": "Economy",
		"transport": "Transport", "social_classes": "SocialClasses",
		"current_conflicts": "CurrentConflicts", "history": "History",
		"atmosphere": "Atmosphere", "tags": "Tags",
	}
	f, ok := m[api]
	return f, ok
}

func lockLabel(module string) string {
	labels := map[string]string{
		"overview": "Overview", "history": "History", "geography": "Geography",
		"districts": "Districts", "landmarks": "Landmarks", "residents": "Residents",
		"economy": "Economy", "transport": "Transport", "social_classes": "SocialClasses",
		"current_conflicts": "CurrentConflicts", "atmosphere": "Atmosphere",
	}
	if label, ok := labels[module]; ok {
		return label
	}
	return module
}

func decodeNotes(s string) []model.Note {
	if s == "" {
		return nil
	}
	var out []model.Note
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
