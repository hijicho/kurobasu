package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hageruto/kurobasu/internal/dto"
	"github.com/hageruto/kurobasu/internal/middleware"
	"github.com/hageruto/kurobasu/internal/repository"
	"github.com/hageruto/kurobasu/models"
)

func toUserReviewResponse(rev *models.UserReview) dto.UserReviewResponse {
	return dto.UserReviewResponse{
		ReviewID:   rev.UserReviewID,
		OfferingID: rev.OfferingID,
		Comment:    rev.Comment,
		Type:       string(rev.Type),
		Status:     string(rev.Status),
		CreatedAt:  rev.CreatedAt,
		UpdatedAt:  rev.UpdatedAt,
	}
}

// ListReviews - GET /api/v1/offerings/{id}/reviews
func ListReviews(w http.ResponseWriter, r *http.Request) {
	offeringID := extractID(r, "id")

	revRepo := &repository.ReviewRepository{}
	reviews, err := revRepo.GetReviewsByOffering(offeringID)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch reviews")
		return
	}

	var pros, cons, others, criteria, testBringIn []string
	for _, rev := range reviews {
		switch rev.Type {
		case models.UserReviewTypePros:
			pros = append(pros, rev.Comment)
		case models.UserReviewTypeCons:
			cons = append(cons, rev.Comment)
		case models.UserReviewTypeCriteria:
			criteria = append(criteria, splitReviewValues(rev.Comment)...)
		case models.UserReviewTypeTestBringIn:
			testBringIn = append(testBringIn, splitReviewValues(rev.Comment)...)
		default:
			others = append(others, rev.Comment)
		}
	}

	resp := dto.ListReviewsResponse{
		Pros:        dedupeStrings(pros),
		Cons:        dedupeStrings(cons),
		Others:      dedupeStrings(others),
		Criteria:    dedupeStrings(criteria),
		TestBringIn: dedupeStrings(testBringIn),
	}
	resp.Count = len(reviews)

	successResponse(w, resp)
}

// reviewValueSplitRe splits a multi-value 評価基準/テスト持ち込み answer
// (e.g. "期末テスト, 中間レポート、毎回の課題") into individual values.
var reviewValueSplitRe = regexp.MustCompile(`[、,]`)

// splitReviewValues splits and trims a comma-separated review comment,
// dropping empty tokens.
func splitReviewValues(comment string) []string {
	parts := reviewValueSplitRe.Split(comment, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// dedupeStrings removes duplicate values (after trimming) while preserving
// the order they first appear in, and never returns nil so callers get `[]`
// rather than `null` in the JSON response.
func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

var validReviewTypes = map[string]models.UserReviewType{
	"pros":          models.UserReviewTypePros,
	"cons":          models.UserReviewTypeCons,
	"others":        models.UserReviewTypeOthers,
	"criteria":      models.UserReviewTypeCriteria,
	"test_bring_in": models.UserReviewTypeTestBringIn,
}

// CreateReview - POST /api/v1/reviews
// 1回の投稿で口コミ1行と投稿者のおすすめ度（1〜5）をまとめて保存する。
// どちらか片方だけの投稿は受け付けない。
func CreateReview(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	reviewType, ok := validReviewTypes[strings.TrimSpace(req.Type)]
	if !ok {
		errorResponse(w, http.StatusBadRequest, "type must be one of: pros, cons, others")
		return
	}
	comment := strings.TrimSpace(req.Comment)
	if comment == "" {
		errorResponse(w, http.StatusBadRequest, "comment is required")
		return
	}
	if req.Score < 1 || req.Score > 5 {
		errorResponse(w, http.StatusBadRequest, "score must be between 1 and 5")
		return
	}

	var userID *int64
	if user, ok := middleware.CurrentUser(r); ok {
		userID = &user.UserID
	}

	var voterKey string
	if userID == nil {
		voterKey = voterKeyFromRequest(w, r)
		// 投稿数の制限は、評価の件数が増える「その授業への初回投稿」だけに
		// かける。2件目以降は自分の評価の上書きなので、口コミを続けて書く人を
		// 止めない。
		ratingRepo := &repository.OfferingRatingRepository{}
		if _, err := ratingRepo.GetMyRating(req.OfferingID, nil, voterKey); err != nil && !allowRatingSubmission(clientIP(r)) {
			errorResponse(w, http.StatusTooManyRequests, "評価の投稿が多すぎます。しばらくしてから再度お試しください。")
			return
		}
	}

	now := time.Now()
	review := &models.UserReview{
		UserID:     userID,
		OfferingID: req.OfferingID,
		Comment:    comment,
		Type:       reviewType,
		Status:     models.UserReviewStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	revRepo := &repository.ReviewRepository{}
	summary, err := revRepo.CreateReviewWithRating(review, voterKey, req.Score)
	if err != nil {
		if errors.Is(err, repository.ErrOfferingNotFound) {
			errorResponse(w, http.StatusNotFound, "Offering not found")
			return
		}
		errorResponse(w, http.StatusInternalServerError, "Failed to create review")
		return
	}

	rating := ratingResponseFromSummary(req.OfferingID, summary)
	rating.YourRating = &req.Score

	// Return minimal created info (no user details)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
		"review_id": review.UserReviewID,
		"type":      string(review.Type),
		"status":    string(models.UserReviewStatusPending),
		"rating":    rating,
	}})
}

// ListMyReviews - GET /api/v1/me/reviews
func ListMyReviews(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		errorResponse(w, http.StatusUnauthorized, "Authorization header required")
		return
	}

	revRepo := &repository.ReviewRepository{}
	reviews, err := revRepo.GetReviewsByUser(user.UserID)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch reviews")
		return
	}

	items := make([]dto.UserReviewResponse, len(reviews))
	for i := range reviews {
		items[i] = toUserReviewResponse(&reviews[i])
	}

	successResponse(w, dto.ListUserReviewsResponse{Reviews: items, Count: len(items)})
}

// GetMyReview - GET /api/v1/me/reviews/{id}
func GetMyReview(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		errorResponse(w, http.StatusUnauthorized, "Authorization header required")
		return
	}

	reviewID := extractID(r, "id")
	revRepo := &repository.ReviewRepository{}
	review, err := revRepo.GetReviewByIDForUser(user.UserID, reviewID)
	if err != nil {
		errorResponse(w, http.StatusNotFound, "Review not found")
		return
	}

	successResponse(w, toUserReviewResponse(review))
}

// GetReview - GET /api/v1/reviews/{id}
// GetReview endpoint removed; use ListReviews or other aggregated endpoints instead.
