package store

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gormBackend[T any] struct {
	db     *gorm.DB
	column string
}

// Gorm keeps records in the table of the model T, whose column is its primary
// key and holds the key given to Save. It creates or updates the table.
func Gorm[T any](db *gorm.DB, column string) (Backend[T], error) {
	if err := db.AutoMigrate(new(T)); err != nil {
		return nil, err
	}
	return gormBackend[T]{db, column}, nil
}

func (g gormBackend[T]) Get(key string) (v T, found bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var rows []T
	err = g.db.WithContext(ctx).Where(clause.Eq{Column: g.column, Value: key}).Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return v, false, err
	}
	return rows[0], true, nil
}

func (g gormBackend[T]) Put(_ string, v T) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return g.db.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&v).Error
}
