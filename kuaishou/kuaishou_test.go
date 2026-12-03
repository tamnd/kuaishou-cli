package kuaishou

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(url string) *Client {
	cfg := DefaultConfig()
	cfg.GraphQLURL = url
	cfg.Rate = 0 // no pacing in tests
	cfg.Retries = 0
	return NewClient(cfg)
}

func TestTrending(t *testing.T) {
	// hotRank returns two items; each resolves via visionVideoDetail.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req gqlRequest
		_ = json.NewDecoder(r.Body).Decode(&req)

		switch req.OperationName {
		case "visionHotRank":
			json.NewEncoder(w).Encode(hotRankResp{
				Data: struct {
					VisionHotRank struct {
						Result  int           `json:"result"`
						Items   []hotRankItem `json:"items"`
						PCursor string        `json:"pcursor"`
					} `json:"visionHotRank"`
				}{
					VisionHotRank: struct {
						Result  int           `json:"result"`
						Items   []hotRankItem `json:"items"`
						PCursor string        `json:"pcursor"`
					}{
						Result: 1,
						Items: []hotRankItem{
							{RankCaption: "第1名", PhotoIDs: []string{"abc123"}},
							{RankCaption: "第2名", PhotoIDs: []string{"def456"}},
						},
						PCursor: "",
					},
				},
			})
		case "visionVideoDetail":
			photoID := ""
			if v, ok := req.Variables["photoId"]; ok {
				photoID, _ = v.(string)
			}
			json.NewEncoder(w).Encode(videoDetailResp{
				Data: struct {
					VisionVideoDetail struct {
						Result int       `json:"result"`
						Photo  *gqlPhoto `json:"photo"`
					} `json:"visionVideoDetail"`
				}{
					VisionVideoDetail: struct {
						Result int       `json:"result"`
						Photo  *gqlPhoto `json:"photo"`
					}{
						Result: 1,
						Photo: &gqlPhoto{
							ID:           photoID,
							Caption:      "Test video " + photoID,
							LikeCount:    1000,
							ViewCount:    50000,
							CommentCount: 200,
							Duration:     30,
							CoverURL:     "https://example.com/cover.jpg",
							Timestamp:    1700000000000,
							Author: gqlAuthor{
								ID:             "author1",
								Name:           "Test Author",
								FollowersCount: 9999,
							},
						},
					},
				},
			})
		}
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	videos, err := c.Trending(context.Background(), 10)
	if err != nil {
		t.Fatalf("Trending: %v", err)
	}
	if len(videos) != 2 {
		t.Fatalf("Trending: got %d videos, want 2", len(videos))
	}
	if videos[0].ID != "abc123" {
		t.Errorf("videos[0].ID = %q, want abc123", videos[0].ID)
	}
	if videos[0].Rank != 1 {
		t.Errorf("videos[0].Rank = %d, want 1", videos[0].Rank)
	}
	if videos[0].Likes != 1000 {
		t.Errorf("videos[0].Likes = %d, want 1000", videos[0].Likes)
	}
	if videos[0].URL != VideoURLPrefix+"abc123" {
		t.Errorf("videos[0].URL = %q", videos[0].URL)
	}
}

func TestSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(searchResp{
			Data: struct {
				VisionSearchPhoto struct {
					Result  int    `json:"result"`
					Feeds   []feed `json:"feeds"`
					PCursor string `json:"pcursor"`
				} `json:"visionSearchPhoto"`
			}{
				VisionSearchPhoto: struct {
					Result  int    `json:"result"`
					Feeds   []feed `json:"feeds"`
					PCursor string `json:"pcursor"`
				}{
					Result: 1,
					Feeds: []feed{
						{Photo: &gqlPhoto{
							ID:      "vid001",
							Caption: "旅行视频",
							Author:  gqlAuthor{ID: "a1", Name: "旅行者", FollowersCount: 5000},
						}},
					},
					PCursor: "",
				},
			},
		})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	videos, err := c.Search(context.Background(), "旅行", 5)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(videos) == 0 {
		t.Fatal("Search: got 0 videos")
	}
	if videos[0].Caption != "旅行视频" {
		t.Errorf("Caption = %q", videos[0].Caption)
	}
	if videos[0].AuthorName != "旅行者" {
		t.Errorf("AuthorName = %q", videos[0].AuthorName)
	}
}

func TestVideoDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(videoDetailResp{
			Data: struct {
				VisionVideoDetail struct {
					Result int       `json:"result"`
					Photo  *gqlPhoto `json:"photo"`
				} `json:"visionVideoDetail"`
			}{
				VisionVideoDetail: struct {
					Result int       `json:"result"`
					Photo  *gqlPhoto `json:"photo"`
				}{
					Result: 1,
					Photo: &gqlPhoto{
						ID:           "xyz789",
						Caption:      "猫咪日常",
						LikeCount:    2345,
						ViewCount:    100000,
						CommentCount: 500,
						Duration:     60,
						CoverURL:     "https://example.com/cat.jpg",
						Timestamp:    1718000000000,
						Author: gqlAuthor{
							ID:             "catowner",
							Name:           "猫咪博主",
							FollowersCount: 12345,
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	v, err := c.VideoDetail(context.Background(), "xyz789")
	if err != nil {
		t.Fatalf("VideoDetail: %v", err)
	}
	if v.ID != "xyz789" {
		t.Errorf("ID = %q", v.ID)
	}
	if v.Duration != 60 {
		t.Errorf("Duration = %d", v.Duration)
	}
	if v.AuthorFollowers != 12345 {
		t.Errorf("AuthorFollowers = %d", v.AuthorFollowers)
	}
	if v.URL != VideoURLPrefix+"xyz789" {
		t.Errorf("URL = %q", v.URL)
	}
	if v.CreatedAt == "" {
		t.Error("CreatedAt should be set")
	}
}

func TestVideoDetailNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(videoDetailResp{
			Data: struct {
				VisionVideoDetail struct {
					Result int       `json:"result"`
					Photo  *gqlPhoto `json:"photo"`
				} `json:"visionVideoDetail"`
			}{
				VisionVideoDetail: struct {
					Result int       `json:"result"`
					Photo  *gqlPhoto `json:"photo"`
				}{
					Result: 0,
					Photo:  nil,
				},
			},
		})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.VideoDetail(context.Background(), "notexist")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.GraphQLURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 0
	c := NewClient(cfg)

	_, err := c.Search(context.Background(), "test", 5)
	if err == nil {
		t.Fatal("expected error from 429")
	}
}

func TestSearchRateLimitedByResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(searchResp{
			Data: struct {
				VisionSearchPhoto struct {
					Result  int    `json:"result"`
					Feeds   []feed `json:"feeds"`
					PCursor string `json:"pcursor"`
				} `json:"visionSearchPhoto"`
			}{
				VisionSearchPhoto: struct {
					Result  int    `json:"result"`
					Feeds   []feed `json:"feeds"`
					PCursor string `json:"pcursor"`
				}{
					Result: 2, // not 1 = login required / blocked
					Feeds:  nil,
				},
			},
		})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.Search(context.Background(), "test", 5)
	if err != ErrRateLimited {
		t.Errorf("expected ErrRateLimited, got %v", err)
	}
}
