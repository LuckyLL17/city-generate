package main

import (
	"fmt"
	"os"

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
	// 设置 busy_timeout：并发写入时等待而非立即报 “database is locked”，
	// 配合事务内的读改写避免丢失更新。
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// 命中 SQLite 驱动的 _busy_timeout pragma（毫秒），5000ms 足以等过短暂写锁。
	_, _ = sqlDB.Exec("PRAGMA busy_timeout = 5000")
	if err := db.AutoMigrate(&model.User{}, &model.City{}, &model.CityDetail{}); err != nil {
		return nil, err
	}
	return db, nil
}
