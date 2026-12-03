package kuaishou

// Video holds all the public metadata for a single Kuaishou short video.
type Video struct {
	ID              string `json:"id"`
	Caption         string `json:"caption"`
	AuthorID        string `json:"author_id"`
	AuthorName      string `json:"author_name"`
	AuthorFollowers int64  `json:"author_followers"`
	Likes           int64  `json:"likes"`
	Views           int64  `json:"views"`
	Comments        int64  `json:"comments"`
	Duration        int    `json:"duration"` // seconds
	CoverURL        string `json:"cover_url"`
	URL             string `json:"url"`
	CreatedAt       string `json:"created_at,omitempty"` // RFC3339
	Rank            int    `json:"rank,omitempty"`
}

// --- GraphQL response wrappers ---

// gqlPhoto is the Photo object returned by Kuaishou GraphQL.
type gqlPhoto struct {
	ID          string    `json:"id"`
	Caption     string    `json:"caption"`
	LikeCount   int64     `json:"likeCount"`
	ViewCount   int64     `json:"viewCount"`
	CommentCount int64    `json:"commentCount"`
	Duration    int       `json:"duration"`
	CoverURL    string    `json:"coverUrl"`
	Timestamp   int64     `json:"timestamp"` // Unix ms
	Author      gqlAuthor `json:"author"`
}

// gqlAuthor is the Author sub-object within a photo.
type gqlAuthor struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	FollowersCount int64  `json:"followersCount"`
}

// toVideo converts a GraphQL photo to the public Video type.
func (p gqlPhoto) toVideo() Video {
	v := Video{
		ID:              p.ID,
		Caption:         p.Caption,
		AuthorID:        p.Author.ID,
		AuthorName:      p.Author.Name,
		AuthorFollowers: p.Author.FollowersCount,
		Likes:           p.LikeCount,
		Views:           p.ViewCount,
		Comments:        p.CommentCount,
		Duration:        p.Duration,
		CoverURL:        p.CoverURL,
		URL:             VideoURLPrefix + p.ID,
	}
	if p.Timestamp > 0 {
		t := int64ToTime(p.Timestamp)
		v.CreatedAt = t
	}
	return v
}

// int64ToTime converts a Unix millisecond timestamp to an RFC3339 string.
func int64ToTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	sec := ms / 1000
	nsec := (ms % 1000) * int64(1e6)
	return timeUnix(sec, nsec)
}

// --- visionHotRank ---

type hotRankResp struct {
	Data struct {
		VisionHotRank struct {
			Result  int           `json:"result"`
			Items   []hotRankItem `json:"items"`
			PCursor string        `json:"pcursor"`
		} `json:"visionHotRank"`
	} `json:"data"`
}

type hotRankItem struct {
	RankCaption string   `json:"rankCaption"`
	PhotoIDs    []string `json:"photoIds"`
}

// --- visionSearchPhoto ---

type searchResp struct {
	Data struct {
		VisionSearchPhoto struct {
			Result  int       `json:"result"`
			Feeds   []feed    `json:"feeds"`
			PCursor string    `json:"pcursor"`
		} `json:"visionSearchPhoto"`
	} `json:"data"`
}

type feed struct {
	Photo *gqlPhoto `json:"photo"`
}

// --- visionVideoDetail ---

type videoDetailResp struct {
	Data struct {
		VisionVideoDetail struct {
			Result int       `json:"result"`
			Photo  *gqlPhoto `json:"photo"`
		} `json:"visionVideoDetail"`
	} `json:"data"`
}
