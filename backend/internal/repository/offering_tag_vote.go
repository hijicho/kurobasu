package repository

import (
	"errors"
	"time"

	"github.com/hageruto/kurobasu/config"
	"github.com/hageruto/kurobasu/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrNoVoterIdentity is returned when a tag vote has neither a user id nor
// a voter key, so there'd be no way to keep it to one vote per person.
var ErrNoVoterIdentity = errors.New("voter identity required")

type OfferingTagVoteRepository struct{}

// CountByOffering returns how many people attached each tag to the offering,
// keyed by tag key. Tags nobody picked are absent from the map.
func (r *OfferingTagVoteRepository) CountByOffering(offeringID int64) (map[string]int, error) {
	var rows []struct {
		TagKey string
		Count  int
	}
	if err := config.DB.
		Model(&models.OfferingTagVote{}).
		Select("tag_key, COUNT(*) AS count").
		Where("offering_id = ?", offeringID).
		Group("tag_key").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.TagKey] = row.Count
	}
	return counts, nil
}

// tagVoteCallerScope narrows a query to the caller's own votes (by userID when
// logged in, otherwise by voterKey).
func tagVoteCallerScope(db *gorm.DB, offeringID int64, userID *int64, voterKey string) *gorm.DB {
	if userID != nil {
		return db.Where("offering_id = ? AND user_id = ?", offeringID, *userID)
	}
	return db.Where("offering_id = ? AND voter_key = ?", offeringID, voterKey)
}

// GetMyTags returns the tag keys the caller has attached to the offering.
// Returns an empty slice when the caller can't be identified.
func (r *OfferingTagVoteRepository) GetMyTags(offeringID int64, userID *int64, voterKey string) ([]string, error) {
	keys := []string{}
	if userID == nil && voterKey == "" {
		return keys, nil
	}
	if err := tagVoteCallerScope(config.DB.Model(&models.OfferingTagVote{}), offeringID, userID, voterKey).
		Order("offering_tag_vote_id").
		Pluck("tag_key", &keys).Error; err != nil {
		return nil, err
	}
	return keys, nil
}

// ReplaceMyTags sets the caller's tags on the offering to exactly tagKeys,
// removing any they had before. An empty tagKeys clears all their votes.
// Inserts use ON CONFLICT DO NOTHING against the partial unique indexes, so
// two concurrent requests from the same caller can't create duplicate votes.
func (r *OfferingTagVoteRepository) ReplaceMyTags(offeringID int64, userID *int64, voterKey string, tagKeys []string) error {
	if userID == nil && voterKey == "" {
		return ErrNoVoterIdentity
	}

	return config.DB.Transaction(func(tx *gorm.DB) error {
		var offering models.Offering
		if err := tx.Select("offering_id").First(&offering, offeringID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOfferingNotFound
			}
			return err
		}

		if err := tagVoteCallerScope(tx, offeringID, userID, voterKey).Delete(&models.OfferingTagVote{}).Error; err != nil {
			return err
		}

		now := time.Now()
		for _, key := range tagKeys {
			vote := models.OfferingTagVote{
				OfferingID: offeringID,
				TagKey:     key,
				CreatedAt:  now,
			}
			if userID != nil {
				vote.UserID = userID
			} else {
				vote.VoterKey = voterKey
			}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&vote).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
