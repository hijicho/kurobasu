package repository

import (
	"database/sql"
	"errors"
	"time"

	"github.com/hageruto/kurobasu/config"
	"github.com/hageruto/kurobasu/models"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// ReviewRepository handles review data access
type ReviewRepository struct{}

// AdminReviewRecord is the joined projection used by the moderation UI.
type AdminReviewRecord struct {
	ReviewID        int64
	UserID          *int64
	UserDisplayName sql.NullString
	OfferingID      int64
	SubjectTitle    string
	InstructorNames pq.StringArray `gorm:"type:text[]"`
	AcademicYear    int16
	Term            string
	Comment         string
	Type            string
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ErrOfferingNotFound is returned when the referenced offering does not exist
var ErrOfferingNotFound = errors.New("offering not found")

// GetReviewsByOffering returns all public reviews for an offering
func (r *ReviewRepository) GetReviewsByOffering(offeringID int64) ([]models.UserReview, error) {
	var reviews []models.UserReview
	err := config.DB.
		Where("offering_id = ? AND status = ?", offeringID, string(models.UserReviewStatusApproved)).
		Order("created_at DESC").
		Find(&reviews).Error
	return reviews, err
}

// ReviewSummary is the per-offering aggregate used on course listing cards:
// how many approved reviews exist and when the most recent one landed.
type ReviewSummary struct {
	Count           int
	LatestCreatedAt time.Time
}

// GetApprovedSummariesByOfferingIDs returns, per offering, the number of
// approved reviews (pros+cons+others rows combined) and the most recent
// review's created_at — used to show a review count on listing cards and to
// sort by "most recently reviewed" without a per-offering round trip.
func (r *ReviewRepository) GetApprovedSummariesByOfferingIDs(offeringIDs []int64) (map[int64]ReviewSummary, error) {
	result := make(map[int64]ReviewSummary, len(offeringIDs))
	if len(offeringIDs) == 0 {
		return result, nil
	}

	var rows []struct {
		OfferingID      int64
		Count           int
		LatestCreatedAt time.Time
	}
	if err := config.DB.
		Model(&models.UserReview{}).
		Select("offering_id, COUNT(*) AS count, MAX(created_at) AS latest_created_at").
		Where("offering_id IN ? AND status = ?", offeringIDs, string(models.UserReviewStatusApproved)).
		Group("offering_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.OfferingID] = ReviewSummary{Count: row.Count, LatestCreatedAt: row.LatestCreatedAt}
	}
	return result, nil
}

// GetReviewsByUser returns all reviews created by the given user.
func (r *ReviewRepository) GetReviewsByUser(userID int64) ([]models.UserReview, error) {
	var reviews []models.UserReview
	err := config.DB.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&reviews).Error
	return reviews, err
}

// GetReviewByID returns a single review by ID
func (r *ReviewRepository) GetReviewByID(reviewID int64) (*models.UserReview, error) {
	var review models.UserReview
	err := config.DB.Preload("Offering").First(&review, reviewID).Error
	return &review, err
}

// GetReviewByIDForUser returns a single review by ID for the given user.
func (r *ReviewRepository) GetReviewByIDForUser(userID, reviewID int64) (*models.UserReview, error) {
	var review models.UserReview
	err := config.DB.
		Where("user_id = ?", userID).
		First(&review, reviewID).Error
	return &review, err
}

// ListAdminReviews returns reviews with enough joined context for moderation.
func (r *ReviewRepository) ListAdminReviews(status string) ([]AdminReviewRecord, error) {
	var reviews []AdminReviewRecord
	query := r.adminReviewQuery().Order("user_reviews.created_at DESC")

	if status != "" {
		query = query.Where("user_reviews.status = ?", status)
	}

	err := query.Find(&reviews).Error
	return reviews, err
}

func (r *ReviewRepository) getAdminReviewRecord(reviewID int64) (*AdminReviewRecord, error) {
	var review AdminReviewRecord
	result := r.adminReviewQuery().
		Where("user_reviews.user_review_id = ?", reviewID).
		Limit(1).
		Find(&review)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &review, nil
}

func (r *ReviewRepository) adminReviewQuery() *gorm.DB {
	return config.DB.
		Table("user_reviews").
		Select(`
			user_reviews.user_review_id AS review_id,
			user_reviews.user_id,
			users.display_name AS user_display_name,
			user_reviews.offering_id,
			subjects.title AS subject_title,
			offerings.instructor_names,
			offerings.academic_year,
			offerings.term,
			user_reviews.comment,
			user_reviews.type,
			user_reviews.status,
			user_reviews.created_at,
			user_reviews.updated_at
		`).
		Joins("LEFT JOIN users ON users.user_id = user_reviews.user_id").
		Joins("LEFT JOIN offerings ON offerings.offering_id = user_reviews.offering_id").
		Joins("LEFT JOIN subjects ON subjects.subject_id = offerings.subject_id")
}

// UpdateReviewStatus changes a review's moderation status.
func (r *ReviewRepository) UpdateReviewStatus(reviewID int64, status models.UserReviewStatus) (*AdminReviewRecord, error) {
	var review models.UserReview
	if err := config.DB.First(&review, reviewID).Error; err != nil {
		return nil, err
	}

	review.Status = status
	if err := config.DB.Save(&review).Error; err != nil {
		return nil, err
	}

	return r.getAdminReviewRecord(reviewID)
}

// ApproveAllPending approves every pending review in one statement and
// returns how many rows were changed.
func (r *ReviewRepository) ApproveAllPending() (int64, error) {
	result := config.DB.Model(&models.UserReview{}).
		Where("status = ?", string(models.UserReviewStatusPending)).
		Update("status", string(models.UserReviewStatusApproved))
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

// DeleteReview physically removes a review row.
func (r *ReviewRepository) DeleteReview(reviewID int64) error {
	result := config.DB.Delete(&models.UserReview{}, reviewID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// BulkInsertReviews inserts review rows for a CSV bulk import, where rows
// can reference many different offerings that were already validated by the
// caller (matched against offerings it just loaded) — unlike CreateReviews,
// it skips the per-call offering-existence check, since doing that once per
// CSV row would mean one extra round trip per row on a several-hundred-row
// import.
func (r *ReviewRepository) BulkInsertReviews(reviews []*models.UserReview) error {
	if len(reviews) == 0 {
		return nil
	}
	return config.DB.Create(&reviews).Error
}

// Submission is everything one person posts from the course page at once.
type Submission struct {
	OfferingID int64
	UserID     *int64
	// VoterKey identifies anonymous submitters (see
	// OfferingRatingRepository.SaveRating).
	VoterKey string
	Score    int16
	Reviews  []*models.UserReview
	// TagKeys replaces the submitter's tags; nil leaves them untouched.
	TagKeys *[]string
}

// CreateSubmission saves the rating, reviews and tags in a single transaction,
// so none of them can be stored without the others.
func (r *ReviewRepository) CreateSubmission(sub Submission) (OfferingRatingSummary, error) {
	var summary OfferingRatingSummary
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// Also verifies that the offering exists, before the inserts below
		// could hit the FK constraint.
		var err error
		summary, err = saveRatingTx(tx, sub.OfferingID, sub.UserID, sub.VoterKey, sub.Score)
		if err != nil {
			return err
		}
		if err := tx.Create(&sub.Reviews).Error; err != nil {
			return err
		}
		if sub.TagKeys != nil {
			return replaceMyTagsTx(tx, sub.OfferingID, sub.UserID, sub.VoterKey, *sub.TagKeys)
		}
		return nil
	})
	return summary, err
}
