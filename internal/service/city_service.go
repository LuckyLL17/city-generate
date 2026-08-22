package service

import (
	"errors"
	"fmt"

	"city-generator/internal/model"
	"city-generator/internal/repository"
)

// CityService 城市业务：生成、定制、集合探索
type CityService struct {
	repo            *repository.CityRepo
	generator       *Generator
	generationInput struct {
		name  string
		style string
		seed  int64
	}
}

func NewCityService(repo *repository.CityRepo, gen *Generator) *CityService {
	return &CityService{repo: repo, generator: gen}
}

// Generate 生成新城市并落库
func (s *CityService) Generate(userID uint, name, style string, seed int64) (*model.City, error) {
	if name == "" || style == "" {
		return nil, errors.New("城市名与风格不可为空")
	}
	s.generationInput.name = name
	s.generationInput.style = style
	s.generationInput.seed = seed
	c, err := s.generator.Generate(
		s.generationInput.name,
		s.generationInput.style,
		s.generationInput.seed,
		nil,
	)
	if err != nil {
		return nil, err
	}
	c.UserID = userID
	if err := s.repo.Create(c); err != nil {
		return nil, err
	}
	return s.repo.FindByID(c.ID)
}

// List 分页查询城市列表
func (s *CityService) List(userID uint, page, size int, style, keyword string) ([]model.City, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 10
	}
	return s.repo.List(userID, page, size, style, keyword)
}

// Get 取城市详情
func (s *CityService) Get(userID, id uint) (*model.City, error) {
	return s.repo.FindByIDAndOwner(id, userID)
}

// Update 编辑城市：以 map 形式覆盖任意字段
func (s *CityService) Update(userID, id uint, updates map[string]string) (*model.City, error) {
	c, err := s.repo.FindByIDAndOwner(id, userID)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{
		"name": true, "motto": true, "founded_year": true, "population": true, "area": true,
		"terrain": true, "climate": true, "rivers": true, "aliases": true, "resources": true,
		"districts": true, "landmarks": true, "residents": true, "economy": true, "transport": true,
		"social_classes": true, "current_conflicts": true, "history": true, "atmosphere": true,
		"tags": true,
	}
	for k, v := range updates {
		if !allowed[k] {
			continue
		}
		if field, ok := mapAPIToField(k); ok {
			c.SetField(field, v)
		}
	}
	if v, ok := updates["name"]; ok && v != "" {
		c.Name = v
	}
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return s.repo.FindByID(c.ID)
}

// Delete 删除城市
func (s *CityService) Delete(userID, id uint) error {
	return s.repo.Delete(id, userID)
}

// RegenerateModule 重新生成单个模块；被锁定字段不受影响
func (s *CityService) RegenerateModule(userID, id uint, module string) (*model.City, error) {
	c, err := s.repo.FindByIDAndOwner(id, userID)
	if err != nil {
		return nil, err
	}
	if !isLockable(module) {
		return nil, fmt.Errorf("模块 %s 不支持重生成", module)
	}
	if isLocked(c, module) {
		return nil, fmt.Errorf("模块 %s 已锁定，请先解锁", module)
	}
	if err := s.generator.RegenerateModule(c, module); err != nil {
		return nil, err
	}
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return s.repo.FindByID(c.ID)
}

// SetLockFields 设置锁定字段集合
func (s *CityService) SetLockFields(userID, id uint, fields []string) (*model.City, error) {
	c, err := s.repo.FindByIDAndOwner(id, userID)
	if err != nil {
		return nil, err
	}
	clean := []string{}
	for _, f := range fields {
		if isLockable(f) {
			clean = append(clean, f)
		}
	}
	c.LockedFields = toJSON(clean)
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return s.repo.FindByID(c.ID)
}

// Random 随机浏览一个城市
func (s *CityService) Random(userID uint) (*model.City, error) {
	return s.repo.Random(userID)
}

// Compare 对比多个城市
func (s *CityService) Compare(userID uint, ids []uint) ([]model.City, error) {
	if len(ids) < 2 {
		return nil, errors.New("对比至少需要两个城市")
	}
	if len(ids) > 5 {
		ids = ids[:5]
	}
	return s.repo.FindMany(userID, ids)
}

// AddCustomModule 添加自定义模块（重要人物、著名事件等）
func (s *CityService) AddCustomModule(userID, cityID uint, name, typ, content string) (*model.CityDetail, error) {
	if _, err := s.repo.FindByIDAndOwner(cityID, userID); err != nil {
		return nil, err
	}
	d := &model.CityDetail{
		CityID: cityID, ModuleName: name, ModuleType: typ, Content: content,
	}
	if err := s.repo.AddDetail(d); err != nil {
		return nil, err
	}
	return d, nil
}

// UpdateCustomModule 更新自定义模块
func (s *CityService) UpdateCustomModule(userID, cityID, detailID uint, name, content string) error {
	if _, err := s.repo.FindByIDAndOwner(cityID, userID); err != nil {
		return err
	}
	d := &model.CityDetail{ID: detailID, CityID: cityID, ModuleName: name, Content: content}
	return s.repo.UpdateDetail(d)
}

// DeleteCustomModule 删除自定义模块
func (s *CityService) DeleteCustomModule(userID, cityID, detailID uint) error {
	if _, err := s.repo.FindByIDAndOwner(cityID, userID); err != nil {
		return err
	}
	return s.repo.DeleteDetail(detailID, cityID)
}

// AddNote 追加灵感备注到 CustomNotes
func (s *CityService) AddNote(userID, id uint, title, body string) (*model.City, error) {
	c, err := s.repo.FindByIDAndOwner(id, userID)
	if err != nil {
		return nil, err
	}
	notes := decodeNotes(c.CustomNotes)
	notes = append(notes, model.Note{Title: title, Body: body})
	c.CustomNotes = toJSON(notes)
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return s.repo.FindByID(c.ID)
}

// SetTags 覆盖城市标签
func (s *CityService) SetTags(userID, id uint, tags []string) (*model.City, error) {
	c, err := s.repo.FindByIDAndOwner(id, userID)
	if err != nil {
		return nil, err
	}
	c.Tags = toJSON(tags)
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return s.repo.FindByID(c.ID)
}
