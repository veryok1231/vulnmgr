package db

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/vulnmgr/vulnmgr/internal/config"
	"github.com/vulnmgr/vulnmgr/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.AppConfig) error {
	gormLogger := logger.New(
		log.New(os.Stdout, "[gorm] ", log.LstdFlags),
		logger.Config{
			LogLevel: logger.Warn,
			Colorful: false,
		},
	)

	var dialector gorm.Dialector
	switch cfg.Database.Driver {
	case "sqlite":
		dialector = sqlite.Open(cfg.Database.SQLitePath)
	default: // mysql
		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.Database.User,
			cfg.Database.Password,
			cfg.Database.Host,
			cfg.Database.Port,
			cfg.Database.Name,
		)
		dialector = mysql.Open(dsn)
	}

	gdb, err := gorm.Open(dialector, &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	// 自动迁移
	if err := gdb.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.Asset{},
		&model.Component{},
		&model.Vulnerability{},
		&model.Attachment{},
		&model.AuditLog{},
	); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	DB = gdb

	// 确保上传目录
	if err := os.MkdirAll(filepath.Join(cfg.Upload.Dir, "images"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(cfg.Upload.Dir, "files"), 0o755); err != nil {
		return err
	}

	return nil
}
