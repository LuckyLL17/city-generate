package main

import (
	"fmt"
	"os"
	"strings"

	"city-generator/api"
	"city-generator/config"
	"city-generator/internal/handler"
	"city-generator/internal/model"
	"city-generator/internal/repository"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}
	logger := newLogger(cfg.Log.Level)
	defer logger.Sync()
	zap.ReplaceGlobals(logger)

	db, err := initDB(cfg.Database.DSN)
	if err != nil {
		logger.Fatal("数据库初始化失败", zap.Error(err))
	}
	logger.Info("数据库已就绪", zap.String("dsn", cfg.Database.DSN))

	userRepo := repository.NewUserRepo(db)
	cityRepo := repository.NewCityRepo(db)

	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.ExpireHours, cfg.JWT.Issuer)
	genSvc := service.NewGenerator()
	citySvc := service.NewCityService(cityRepo, genSvc)
	expSvc := service.NewExportService()

	authH := handler.NewAuthHandler(authSvc)
	cityH := handler.NewCityHandler(citySvc)
	expH := handler.NewExportHandler(citySvc, expSvc)

	router := api.NewRouter(authSvc, authH, cityH, expH)
	engine := router.Setup(cfg.Server.Mode, cfg.Server.WebDir)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Info("服务启动", zap.String("addr", addr), zap.String("mode", gin.Mode()))
	if err := engine.Run(addr); err != nil {
		logger.Fatal("服务退出", zap.Error(err))
	}
}

func newLogger(level string) *zap.Logger {
	var lvl zap.AtomicLevel
	_ = lvl.UnmarshalText([]byte(level))
	cfg := zap.NewProductionConfig()
	cfg.Level = lvl
	cfg.Encoding = "console"
	l, _ := cfg.Build()
	return l
}

func initDB(dsn string) (*gorm.DB, error) {
	// _pragma 参数通过 DSN 配置 SQLite，保证并发写入不立刻触发 "database is locked"：
	// journal_mode=WAL 允许读写并发，busy_timeout 在拿不到锁时等待而非立即失败。
	// 同时将连接数限制为 1：SQLite 写锁是库级互斥的，多连接只会放大锁竞争。
	dsn = sqliteConstrain(dsn)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		return nil, err
	}
	return db, nil
}

// sqliteConstrain 为 DSN 追加并发友好的 PRAGMA；以 ? 或 & 分隔，幂等追加。
func sqliteConstrain(dsn string) string {
	pragmas := []string{
		"_pragma=journal_mode(WAL)",
		"_pragma=busy_timeout(5000)",
		"_pragma=foreign_keys(1)",
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	for _, p := range pragmas {
		dsn += sep + p
		sep = "&"
	}
	return dsn
}
