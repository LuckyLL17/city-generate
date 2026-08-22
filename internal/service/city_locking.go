package service

import (
	"encoding/json"

	"city-generator/internal/model"
)

func isLockable(module string) bool {
	switch module {
	case "overview", "history", "geography", "districts", "landmarks",
		"residents", "economy", "transport", "social_classes",
		"current_conflicts", "atmosphere":
		return true
	}
	switch module {
	case "Overview", "History", "Geography", "Districts", "Landmarks",
		"Residents", "Economy", "Transport", "SocialClasses",
		"CurrentConflicts", "Atmosphere":
		return true
	}
	return false
}

func isLocked(c *model.City, module string) bool {
	var locked []string
	if c.LockedFields == "" {
		return false
	}
	_ = json.Unmarshal([]byte(c.LockedFields), &locked)
	for _, f := range locked {
		if f == module {
			return true
		}
	}
	return false
}
