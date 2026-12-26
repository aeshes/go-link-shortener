package link

import (
	"go/adv-demo/pkg/db"

	"gorm.io/gorm/clause"
)

type LinkRepository struct {
	Database *db.Db
}

func NewLinkRepository(database *db.Db) *LinkRepository {
	return &LinkRepository{
		Database: database,
	}
}

func (repository *LinkRepository) Create(link *Link) (*Link, error) {
	result := repository.Database.DB.Create(link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}

func (repository *LinkRepository) GetByHash(hash string) (*Link, error) {
	var link Link
	result := repository.Database.DB.First(&link, "hash = ?", hash)
	if result.Error != nil {
		return nil, result.Error
	}
	return &link, nil
}

func (repository *LinkRepository) Update(link *Link) (*Link, error) {
	result := repository.Database.DB.Clauses(clause.Returning{}).Updates(link)
	if result.Error != nil {
		return nil, result.Error
	}
	return link, nil
}

func (repository *LinkRepository) Delete(id uint) error {
	result := repository.Database.DB.Delete(&Link{}, id)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (repository *LinkRepository) GetById(id uint) (*Link, error) {
	var link Link
	result := repository.Database.DB.First(&link, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &link, nil
}

func (repository *LinkRepository) GetLinks(limit, offset int) []Link {
	var links []Link

	repository.Database.Table("links").
		Where("deleted_at is null").
		Order("id asc").
		Limit(limit).
		Offset(offset).
		Scan(&links)

	return links
}

func (repository *LinkRepository) Count() int64 {
	var count int64

	repository.Database.Table("links").
		Where("deleted_at is null").
		Count(&count)

	return count
}
