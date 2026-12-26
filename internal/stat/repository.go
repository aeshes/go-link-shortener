package stat

import (
	"go/adv-demo/pkg/db"
	"time"

	"gorm.io/datatypes"
)

type StatRepository struct {
	*db.Db
}

func NewStatRepository(db *db.Db) *StatRepository {
	return &StatRepository{
		Db: db,
	}
}

func (repository *StatRepository) AddClick(linkId uint) {
	var stat Stat
	repository.DB.Find(&stat, "link_id = ? and date = ?", linkId, datatypes.Date(time.Now()))
	if stat.ID == 0 {
		repository.DB.Create(&Stat{
			LinkId: linkId,
			Clicks: 1,
			Date:   datatypes.Date(time.Now()),
		})
	} else {
		stat.Clicks += 1
		repository.DB.Save(&stat)
	}
}

func (repository *StatRepository) GetStats(by string, from, to time.Time) []GetStatResponse {
	var stats []GetStatResponse
	var query string

	switch by {
	case GroupByDay:
		query = "to_char(date, 'YYYY-MM-DD') as period, sum(clicks)"
	case GroupByMonth:
		query = "to_char(date, 'YYYY-MM') as period, sum(clicks)"
	}

	repository.DB.Table("stats").
		Select(query).
		Where("date between ? and ?", from, to).
		Group("period").
		Order("period").
		Scan(&stats)

	return stats
}
