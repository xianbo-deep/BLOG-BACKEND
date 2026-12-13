package model

import "time"

type DailySiteStat struct {
	Date time.Time `gorm:"column:date;primaryKey;not null"`
	UV   int64     `gorm:"column:uv;not null;type:int"`
	PV   int64     `gorm:"column:pv;not null;type:int"`
}

/* 指定表名 */
func (d DailySiteStat) TableName() string {
	return "daily_site_stats"
}
