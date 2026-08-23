package model

import (
	"time"

	"gorm.io/gorm"
)

// City 城市主表，所有生成模块以 JSON 文本存储，便于灵活演化
type City struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	UserID    uint           `gorm:"index" json:"user_id"`
	Name      string         `gorm:"size:64;not null" json:"name"`
	Style     string         `gorm:"size:32;index" json:"style"`
	Seed      int64          `json:"seed"`

	Aliases     string `gorm:"type:text" json:"aliases"`
	Motto       string `gorm:"size:256" json:"motto"`
	FoundedYear string `gorm:"size:128" json:"founded_year"`
	Population  string `gorm:"size:64" json:"population"`
	Area        string `gorm:"size:64" json:"area"`

	Terrain   string `gorm:"size:256" json:"terrain"`
	Climate   string `gorm:"size:256" json:"climate"`
	Rivers    string `gorm:"size:256" json:"rivers"`
	Resources string `gorm:"type:text" json:"resources"`

	Districts string `gorm:"type:text" json:"districts"`
	Landmarks string `gorm:"type:text" json:"landmarks"`

	Residents string `gorm:"type:text" json:"residents"`
	Economy   string `gorm:"type:text" json:"economy"`
	Transport string `gorm:"type:text" json:"transport"`

	SocialClasses    string `gorm:"type:text" json:"social_classes"`
	CurrentConflicts string `gorm:"type:text" json:"current_conflicts"`
	History          string `gorm:"type:text" json:"history"`
	Atmosphere       string `gorm:"type:text" json:"atmosphere"`

	LockedFields string `gorm:"type:text" json:"locked_fields"`
	CustomNotes  string `gorm:"type:text" json:"custom_notes"`
	Tags         string `gorm:"type:text" json:"tags"`

	Details []CityDetail `gorm:"foreignKey:CityID" json:"details,omitempty"`
}

func (City) TableName() string { return "cities" }

// SetField 通过字段名写入字符串值（编辑字段时使用）
func (c *City) SetField(field, value string) {
	switch field {
	case "Aliases":
		c.Aliases = value
	case "History":
		c.History = value
	case "Terrain":
		c.Terrain = value
	case "Districts":
		c.Districts = value
	case "Landmarks":
		c.Landmarks = value
	case "Residents":
		c.Residents = value
	case "Economy":
		c.Economy = value
	case "Transport":
		c.Transport = value
	case "SocialClasses":
		c.SocialClasses = value
	case "CurrentConflicts":
		c.CurrentConflicts = value
	case "Atmosphere":
		c.Atmosphere = value
	case "Resources":
		c.Resources = value
	case "LockedFields":
		c.LockedFields = value
	case "CustomNotes":
		c.CustomNotes = value
	case "Tags":
		c.Tags = value
	}
}
