// Package db 全局数据库句柄（对应 Java 版 DynamicDataSource / DruidConfig 注入的 SqlSessionFactory）。
package db

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"ruoyi/config"
)

var gdb *gorm.DB

// Init 初始化数据库连接
func Init() {
	c := config.DbConfig().Master
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.Username, c.Password, c.Host, c.Port, c.Database)
	var logLevel gormlogger.Interface
	if c.LogMode {
		logLevel = gormlogger.Default.LogMode(gormlogger.Info)
	} else {
		logLevel = gormlogger.Default.LogMode(gormlogger.Silent)
	}
	d, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logLevel,
	})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}
	sqlDB, err := d.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)
	sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(c.ConnMaxLifetime) * time.Second)
	gdb = d
}

// DB 获取数据库连接
func DB() *gorm.DB { return gdb }
