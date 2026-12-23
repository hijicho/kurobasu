package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/hageruto/kurobasu/internal/dto"
	"github.com/hageruto/kurobasu/internal/middleware"
	"github.com/hageruto/kurobasu/internal/repository"
	"github.com/hageruto/kurobasu/internal/tags"
)

// OfferingTags - GET / PUT /api/v1/offerings/{id}/tags
//
// GET: 全タグの件数（多い順）と、呼び出し元自身が付けたタグを返す。
// PUT: 呼び出し元自身のタグを、送られた tag_keys でまるごと置き換える
// （空配列なら自分のタグをすべて外す）。おすすめ度と同じく、未ログインでも
// 投票でき、ログイン中は user_id、未ログインは X-Voter-Key で1人1票に絞る。
func OfferingTags(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getOfferingTags(w, r)
	case http.MethodPut:
		updateOfferingTags(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func getOfferingTags(w http.ResponseWriter, r *http.Request) {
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

func updateOfferingTags(w http.ResponseWriter, r *http.Request) {
	offeringID := extractID(r, "id")

	var req dto.UpdateOfferingTagsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// 定義済みのタグだけを受け付け、同じタグの重複は1つにまとめる
	seen := make(map[string]struct{}, len(req.TagKeys))
	tagKeys := make([]string, 0, len(req.TagKeys))
	for _, key := range req.TagKeys {
		if !tags.IsValid(key) {
			errorResponse(w, http.StatusBadRequest, "unknown tag: "+key)
			return
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		tagKeys = append(tagKeys, key)
	}

	var userID *int64
	if user, ok := middleware.CurrentUser(r); ok {
		userID = &user.UserID
	}

	var voterKey string
	if userID == nil {
		if !allowTagSubmission(clientIP(r)) {
			errorResponse(w, http.StatusTooManyRequests, "タグの投稿が多すぎます。しばらくしてから再度お試しください。")
			return
		}
		voterKey = voterKeyFromRequest(w, r)
	}

	tagRepo := &repository.OfferingTagVoteRepository{}
	if err := tagRepo.ReplaceMyTags(offeringID, userID, voterKey, tagKeys); err != nil {
		if errors.Is(err, repository.ErrOfferingNotFound) {
			errorResponse(w, http.StatusNotFound, "Offering not found")
			return
		}
		errorResponse(w, http.StatusInternalServerError, "Failed to save tags")
		return
	}

	response, err := offeringTagsResponse(offeringID, userID, voterKey)
	if err != nil {
		errorResponse(w, http.StatusInternalServerError, "Failed to fetch tags")
		return
	}
	successResponse(w, response)
}

// offeringTagsResponse builds the response for both GET and PUT: every tag in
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

// Per-IP limit for anonymous tag submissions. Same window and maximum as the
// rating limit (rating_guard.go), but counted separately so tagging doesn't
// use up a visitor's rating allowance or vice versa.
var (
	tagRateLimitMu sync.Mutex
	tagRateLimit   = map[string]*rateLimitEntry{}
)

// allowTagSubmission reports whether another anonymous tag submission from
// this IP is allowed right now, recording the attempt either way.
func allowTagSubmission(ip string) bool {
	tagRateLimitMu.Lock()
	defer tagRateLimitMu.Unlock()

	now := time.Now()
	entry, ok := tagRateLimit[ip]
	if !ok || now.Sub(entry.windowFrom) > ratingRateLimitWindow {
		tagRateLimit[ip] = &rateLimitEntry{count: 1, windowFrom: now}
		return true
	}
	if entry.count >= ratingRateLimitMax {
		return false
	}
	entry.count++

	// Opportunistic cleanup so the map doesn't grow unbounded.
	if len(tagRateLimit) > 1000 {
		for key, e := range tagRateLimit {
			if now.Sub(e.windowFrom) > ratingRateLimitWindow {
				delete(tagRateLimit, key)
			}
		}
	}
	return true
}
