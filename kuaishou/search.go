package kuaishou

import "context"

const searchQuery = `query visionSearchPhoto($keyword: String, $start: Int, $count: Int) {
  visionSearchPhoto(keyword: $keyword, start: $start, count: $count) {
    result
    feeds {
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
    pcursor
  }
}`

const searchPageSize = 20

// Search returns up to limit videos matching keyword.
// When keyword is empty the API returns a recommendation feed.
// Without a browser cookie the API may return result != 1 for keyword search;
// in that case ErrRateLimited is returned.
func (c *Client) Search(ctx context.Context, keyword string, limit int) ([]Video, error) {
	if limit <= 0 {
		limit = 20
	}

	var (
		out   []Video
		start = 0
	)

	for len(out) < limit {
		count := searchPageSize
		if remain := limit - len(out); remain < count {
			count = remain
		}

		var resp searchResp
		if err := c.post(ctx, gqlRequest{
			OperationName: "visionSearchPhoto",
			Variables: map[string]any{
				"keyword": keyword,
				"start":   start,
				"count":   count,
			},
			Query: searchQuery,
		}, &resp); err != nil {
			return out, err
		}

		sr := resp.Data.VisionSearchPhoto
		if sr.Result != 1 {
			if len(out) == 0 {
				return nil, ErrRateLimited
			}
			break
		}
		if len(sr.Feeds) == 0 {
			break
		}

		for _, f := range sr.Feeds {
			if f.Photo == nil {
				continue
			}
			out = append(out, f.Photo.toVideo())
		}
		start += len(sr.Feeds)

		if len(sr.Feeds) < count {
			break // no more results
		}
	}

	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
