package models

import (
	"fmt"

	"gorm.io/gorm"
)

type Storage interface {
	Add(string, *Data) error
	GetById(string) (*Data, error)
	GetAll() []*Data
	Delete(string) error
}

type DBStorage struct {
	db *gorm.DB
}

func NewDBStorage(db *gorm.DB) *DBStorage {
	if err := db.AutoMigrate(&Data{}); err != nil {
		panic("failed to migrate")
	}
	return &DBStorage{
		db: db,
	}
}

var (
	ErrNotFound     = fmt.Errorf("item not found")
	ErrExists       = fmt.Errorf("item already exists")
	ErrEmptyValue   = fmt.Errorf("empty value")
	ErrUUIDNotFound = fmt.Errorf("uuid not found")
	ErrDeletion     = fmt.Errorf("deletion error")
)

type Data struct {
	ID    string `gorm:"primaryKey"`
	Value string `json:"value" binding:"required" gorm:"not null"`
}

func (d *DBStorage) Add(uuid string, data *Data) error {
	if uuid == "" || data == nil {
		return ErrEmptyValue
	}

	data.ID = uuid

	result := d.db.Create(data)
	if result.Error != nil {
		return ErrExists
	}
	return nil
}

func (d *DBStorage) GetById(uuid string) (*Data, error) {
	if uuid == "" {
		return nil, ErrEmptyValue
	}
	var data Data
	result := d.db.First(&data, "id = ?", uuid)

	if result.Error != nil {
		return nil, ErrNotFound
	}
	return &data, nil
}

func (s *DBStorage) GetAll() []*Data {
	var dataList []*Data

	s.db.Find(&dataList)

	return dataList
}

func (s *DBStorage) Delete(uuid string) error {
	if uuid == "" {
		return ErrEmptyValue
	}

	result := s.db.Delete(&Data{}, "id = ?", uuid)

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return result.Error
}
