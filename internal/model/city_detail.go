package model

import (
	"time"

	"gorm.io/gorm"
)

// CityDetail 自定义模块：用户可追加"重要人物""著名事件"等任意扩展模块
type CityDetail struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CityID     uint           `gorm:"index" json:"city_id"`
	ModuleName string         `gorm:"size:64;not null" json:"module_name"`
	ModuleType string         `gorm:"size:32" json:"module_type"`
	Content    string         `gorm:"type:text" json:"content"`
}

func (CityDetail) TableName() string { return "city_details" }

// District 行政区划条目
type District struct {
	Name     string `json:"name"`
	Function string `json:"function"`
}

// Landmark 地标条目
type Landmark struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	District    string `json:"district"`
	CityWide    bool   `json:"city_wide"`
}

// HistoryEvent 历史事件，Consequence 指向其因果后续
type HistoryEvent struct {
	Year        string `json:"year"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Consequence string `json:"consequence"`
}

// Residents 居民特征集合
type Residents struct {
	Ethnicity   []string `json:"ethnicity"`
	Language    string   `json:"language"`
	Religion    string   `json:"religion"`
	Personality []string `json:"personality"`
}

// Economy 经济产业集合
type Economy struct {
	PillarIndustries  []string `json:"pillar_industries"`
	SpecialtyProducts []string `json:"specialty_products"`
	TradePartners     []string `json:"trade_partners"`
}

// Transport 交通网络
type Transport struct {
	External []string `json:"external"`
	Internal []string `json:"internal"`
}

// SocialClass 社会阶层
type SocialClass struct {
	Name       string `json:"name"`
	Proportion string `json:"proportion"`
	Status     string `json:"status"`
}

// Conflict 当前冲突
type Conflict struct {
	Category  string `json:"category"`
	Title     string `json:"title"`
	Desc      string `json:"description"`
	Intensity string `json:"intensity"`
}

// Atmosphere 城市氛围
type Atmosphere struct {
	Color string `json:"color"`
	Smell string `json:"smell"`
	Sound string `json:"sound"`
}

// Note 用户自定义备注
type Note struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
