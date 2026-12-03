package kuaishou

import (
	"context"
	"fmt"
)

const trendingQuery = `query visionHotRank($pcursor: String) {
  visionHotRank(pcursor: $pcursor) {
    result
    items {
      rankCaption
      photoIds
    }
    pcursor
  }
}`

// Trending returns up to limit trending videos from the Kuaishou hot-rank feed.
// It pages through the visionHotRank GraphQL query and resolves each photo ID
// via visionVideoDetail. If the API returns result != 1 without a cookie the
// client gets ErrRateLimited.
func (c *Client) Trending(ctx context.Context, limit int) ([]Video, error) {
	if limit <= 0 {
		limit = 20
	}

	var (
		out     []Video
		pcursor string
		rank    = 1
	)

	for len(out) < limit {
		vars := map[string]any{}
		if pcursor != "" {
			vars["pcursor"] = pcursor
		}
		var resp hotRankResp
		if err := c.post(ctx, gqlRequest{
			OperationName: "visionHotRank",
			Variables:     vars,
			Query:         trendingQuery,
		}, &resp); err != nil {
			return out, err
		}

		hr := resp.Data.VisionHotRank
		if hr.Result != 1 {
			if len(out) == 0 {
				return nil, ErrRateLimited
			}
			break
		}
		if len(hr.Items) == 0 {
			break
		}

		for _, item := range hr.Items {
			if len(out) >= limit {
				break
			}
			if len(item.PhotoIDs) == 0 {
				continue
			}
			photoID := item.PhotoIDs[0]
			v, err := c.VideoDetail(ctx, photoID)
			if err != nil {
				// skip individual failures rather than aborting the whole list
				continue
			}
			v.Rank = rank
			rank++
			out = append(out, *v)
		}

		pcursor = hr.PCursor
		if pcursor == "" || pcursor == "no_more" {
			break
		}
	}

	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// TrendingFromFeed returns trending videos by fetching the recommendation feed
// directly when visionHotRank is unavailable. This uses visionSearchPhoto with
// an empty keyword as a fallback.
func (c *Client) TrendingFromFeed(ctx context.Context, limit int) ([]Video, error) {
	return c.Search(ctx, "", limit)
}

const videoDetailQuery = `query visionVideoDetail($photoId: String) {
  visionVideoDetail(photoId: $photoId) {
    result
    photo {
      id
      caption
      likeCount
      viewCount
      commentCount
      duration
      coverUrl
      timestamp
      author {
        id
        name
        followersCount
      }
    }
  }
}`

// VideoDetail fetches full metadata for a single video by its photo ID.
func (c *Client) VideoDetail(ctx context.Context, photoID string) (*Video, error) {
	if photoID == "" {
		return nil, fmt.Errorf("kuaishou: empty photo ID")
	}
	var resp videoDetailResp
	if err := c.post(ctx, gqlRequest{
		OperationName: "visionVideoDetail",
		Variables:     map[string]any{"photoId": photoID},
		Query:         videoDetailQuery,
	}, &resp); err != nil {
		return nil, err
	}

	vd := resp.Data.VisionVideoDetail
	if vd.Result != 1 || vd.Photo == nil {
		return nil, ErrNotFound
	}
	v := vd.Photo.toVideo()
	return &v, nil
}
