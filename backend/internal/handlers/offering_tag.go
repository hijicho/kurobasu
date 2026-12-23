package handlers

import (
	"net/http"

	"github.com/hageruto/kurobasu/internal/dto"
	"github.com/hageruto/kurobasu/internal/middleware"
	"github.com/hageruto/kurobasu/internal/repository"
	"github.com/hageruto/kurobasu/internal/tags"
)

// GetOfferingTags - GET /api/v1/offerings/{id}/tags
//
// 全タグの件数と、呼び出し元自身が付けたタグを返す。タグの投稿は、口コミと
// おすすめ度に添える任意項目として CreateReview（POST /api/v1/reviews）で行う。
func GetOfferingTags(w http.ResponseWriter, r *http.Request) {
	offeringID := extractID(r, "id")

	var userID *int64
	if user, ok := middleware.CurrentUser(r); ok {
		userID = &user.UserID
	}
	// 取得では新しい匿名IDを発行しない（発行したばかりのIDに投票があるはずがない）
	voterKey := ""
	if userID == nil {
		voterKey = voterKeyIfPresent(r)
	}

	response, err := offeringTagsResponse(offeringID, userID, voterKey)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch tags")
		return
	}
	successResponse(w, response)
}

// normalizeTagKeys は重複を1つにまとめる。未定義のタグがあればその key を
// unknown で返す。
func normalizeTagKeys(keys []string) (tagKeys []string, unknown string) {
	seen := make(map[string]struct{}, len(keys))
	tagKeys = make([]string, 0, len(keys))
	for _, key := range keys {
		if !tags.IsValid(key) {
			return nil, key
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		tagKeys = append(tagKeys, key)
	}
	return tagKeys, ""
}

// offeringTagsResponse builds the response for a tag lookup: every tag in
// tags.All with its count, in tags.All order, plus the caller's own tags.
// Zero-count tags are included so the input form can list every choice in a
// stable order; the results display sorts by count and hides zero-count tags.
func offeringTagsResponse(offeringID int64, userID *int64, voterKey string) (dto.OfferingTagsResponse, error) {
	tagRepo := &repository.OfferingTagVoteRepository{}

	counts, err := tagRepo.CountByOffering(offeringID)
	if err != nil {
		return dto.OfferingTagsResponse{}, err
	}

	items := make([]dto.OfferingTagCount, 0, len(tags.All))
	for _, t := range tags.All {
		items = append(items, dto.OfferingTagCount{Key: t.Key, Label: t.Label, Count: counts[t.Key]})
	}

	myKeys, err := tagRepo.GetMyTags(offeringID, userID, voterKey)
	if err != nil {
		return dto.OfferingTagsResponse{}, err
	}
	// 一覧から削除されたタグは「自分のタグ」にも含めない
	yourTags := make([]string, 0, len(myKeys))
	for _, key := range myKeys {
		if tags.IsValid(key) {
			yourTags = append(yourTags, key)
		}
	}

	return dto.OfferingTagsResponse{
		OfferingID: offeringID,
		Tags:       items,
		YourTags:   yourTags,
	}, nil
}
