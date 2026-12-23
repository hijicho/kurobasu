package models

import "time"

// OfferingTagVote stores one tag one visitor attached to one offering.
// A visitor may pick several tags per offering, but each tag at most once:
// logged-in users are identified by UserID, anonymous visitors by VoterKey
// (the same opaque id used for OfferingRating — see
// internal/handlers/rating_guard.go). Partial unique indexes on
// (offering_id, user_id, tag_key) and (offering_id, voter_key, tag_key)
// enforce that at the DB level (see internal/migration).
//
// TagKey refers to tags.All in internal/tags; rows whose key is no longer in
// that list are kept but ignored when counting.
type OfferingTagVote struct {
	OfferingTagVoteID int64     `gorm:"primaryKey;column:offering_tag_vote_id" json:"offering_tag_vote_id"`
	OfferingID        int64     `gorm:"column:offering_id;not null;index" json:"offering_id"`
	UserID            *int64    `gorm:"column:user_id;index" json:"user_id,omitempty"`
	VoterKey          string    `gorm:"column:voter_key;type:varchar(64);index" json:"-"`
	TagKey            string    `gorm:"column:tag_key;type:varchar(40);not null" json:"tag_key"`
	CreatedAt         time.Time `gorm:"column:created_at;not null;default:current_timestamp" json:"created_at"`

	User     *User     `gorm:"foreignKey:UserID;references:UserID" json:"user,omitempty"`
	Offering *Offering `gorm:"foreignKey:OfferingID;references:OfferingID" json:"offering,omitempty"`
}

func (OfferingTagVote) TableName() string {
	return "offering_tag_votes"
}
