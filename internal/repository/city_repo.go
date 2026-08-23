package repository

import (
	"errors"

	"city-generator/internal/model"

	"gorm.io/gorm"
)

// ErrCityNotFound 城市不存在
var ErrCityNotFound = errors.New("城市不存在")

// ErrForbidden 无权操作他人城市
var ErrForbidden = errors.New("无权操作该城市")

// ErrDetailNotFound 自定义模块不存在或不归属指定城市
var ErrDetailNotFound = errors.New("模块不存在")

// CityRepo 城市数据访问
type CityRepo struct {
	db *gorm.DB
}

func NewCityRepo(db *gorm.DB) *CityRepo { return &CityRepo{db: db} }

// Create 新建城市
func (r *CityRepo) Create(city *model.City) error {
	return r.db.Create(city).Error
}

// FindByID 取单个城市（含自定义模块）
func (r *CityRepo) FindByID(id uint) (*model.City, error) {
	var c model.City
	if err := r.db.Preload("Details").First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCityNotFound
		}
		return nil, err
	}
	return &c, nil
}

// FindByIDAndOwner 取城市并校验归属
func (r *CityRepo) FindByIDAndOwner(id, userID uint) (*model.City, error) {
	c, err := r.FindByID(id)
	if err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, ErrForbidden
	}
	return c, nil
}

// Update 保存城市（部分字段更新）
func (r *CityRepo) Update(city *model.City) error {
	return r.db.Save(city).Error
}

// UpdateField 更新单个 JSON 文本字段（重生成时使用）
func (r *CityRepo) UpdateField(id uint, field, value string) error {
	return r.db.Model(&model.City{}).
		Where("id = ?", id).
		Update(field, value).Error
}

// Delete 删除城市（自定义模块随级联删除）
func (r *CityRepo) Delete(id, userID uint) error {
	if _, err := r.FindByIDAndOwner(id, userID); err != nil {
		return err
	}
	return r.db.Delete(&model.City{}, id).Error
}

// List 按用户分页查询，支持风格/关键字过滤
func (r *CityRepo) List(userID uint, page, size int, style, keyword string) ([]model.City, int64, error) {
	q := r.db.Model(&model.City{}).Where("user_id = ?", userID)
	if style != "" {
		q = q.Where("style = ?", style)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR aliases LIKE ?", like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.City
	if err := q.Order("updated_at DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// Random 随机取一个用户的城市
func (r *CityRepo) Random(userID uint) (*model.City, error) {
	var c model.City
	if err := r.db.Preload("Details").Where("user_id = ?", userID).
		Order("RANDOM()").First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCityNotFound
		}
		return nil, err
	}
	return &c, nil
}

// FindMany 取多个城市用于对比
func (r *CityRepo) FindMany(userID uint, ids []uint) ([]model.City, error) {
	var list []model.City
	if err := r.db.Preload("Details").
		Where("user_id = ? AND id IN ?", userID, ids).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// AddDetail 添加自定义模块
func (r *CityRepo) AddDetail(d *model.CityDetail) error {
	return r.db.Create(d).Error
}

// UpdateDetail 更新自定义模块（仅模块名与内容）。
// 以 id 与 city_id 复合定位记录：模块不存在或不归属该城市均返回
// ErrDetailNotFound，确保失败在数据访问层即被捕获。
func (r *CityRepo) UpdateDetail(d *model.CityDetail) error {
	result := r.db.Model(&model.CityDetail{}).
		Where("id = ? AND city_id = ?", d.ID, d.CityID).
		Updates(map[string]any{
			"module_name": d.ModuleName,
			"content":     d.Content,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrDetailNotFound
	}
	return nil
}

// DeleteDetail 删除自定义模块
func (r *CityRepo) DeleteDetail(id, cityID uint) error {
	return r.db.Where("id = ? AND city_id = ?", id, cityID).
		Delete(&model.CityDetail{}).Error
}
