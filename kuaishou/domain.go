package kuaishou

import (
	"context"
	"os"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the Kuaishou kit driver.
type Domain struct{}

// Info describes the scheme, hostnames, and the binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme:  "kuaishou",
		Aliases: []string{"ks"},
		Hosts:   []string{Host, "kuaishou.com"},
		Identity: kit.Identity{
			Binary: "ks",
			Short:  "Read public Kuaishou (快手) short-video data",
			Long: `ks reads public Kuaishou (快手) short-video data over plain HTTPS,
shapes it into clean records, and prints output that pipes into the rest of
your tools. No API key required for trending and video detail.

Quick start:
  ks trending                    top 20 trending videos
  ks trending -n 50              top 50 trending videos
  ks search "旅行" -n 10         search videos
  ks video <id>                  full video metadata
  ks trending -o json            JSON output

Set KS_COOKIE or --cookie for search (may require a browser session).`,
			Site: Host,
			Repo: "https://github.com/tamnd/kuaishou-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "trending",
		Group:   "videos",
		Summary: "List trending short videos",
		Args:    nil,
	}, trendingOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "videos",
		Summary: "Search videos by keyword",
		Args:    []kit.Arg{{Name: "query", Help: "search keyword"}},
	}, searchOp)

	kit.Handle(app, kit.OpMeta{
		Name:     "video",
		Group:    "videos",
		Single:   true,
		Resolver: true,
		URIType:  "video",
		Summary:  "Fetch a single video by ID",
		Args:     []kit.Arg{{Name: "id", Help: "video/photo ID"}},
	}, videoOp)
}

// newClient builds a Client from the kit Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	// Cookie from env var
	if cookie := os.Getenv("KS_COOKIE"); cookie != "" {
		c.Cookie = cookie
	}
	return NewClient(c), nil
}

// --- input structs ---

type trendingInput struct {
	Limit  int     `kit:"flag,inherit" help:"max videos to return" default:"20"`
	Cookie string  `kit:"flag" help:"browser cookie (overrides KS_COOKIE env)"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query  string  `kit:"arg" help:"search keyword"`
	Limit  int     `kit:"flag,inherit" help:"max results" default:"20"`
	Cookie string  `kit:"flag" help:"browser cookie (overrides KS_COOKIE env)"`
	Client *Client `kit:"inject"`
}

type videoInput struct {
	ID     string  `kit:"arg" help:"video/photo ID"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func trendingOp(ctx context.Context, in trendingInput, emit func(Video) error) error {
	if in.Cookie != "" {
		in.Client.cfg.Cookie = in.Cookie
	}
	videos, err := in.Client.Trending(ctx, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, v := range videos {
		if err := emit(v); err != nil {
			return err
		}
	}
	return nil
}

func searchOp(ctx context.Context, in searchInput, emit func(Video) error) error {
	if in.Cookie != "" {
		in.Client.cfg.Cookie = in.Cookie
	}
	if in.Query == "" {
		return errs.Usage("ks search: query argument is required")
	}
	videos, err := in.Client.Search(ctx, in.Query, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, v := range videos {
		if err := emit(v); err != nil {
			return err
		}
	}
	return nil
}

func videoOp(ctx context.Context, in videoInput, emit func(*Video) error) error {
	id := cleanVideoID(in.ID)
	if id == "" {
		return errs.Usage("ks video: video ID is required")
	}
	v, err := in.Client.VideoDetail(ctx, id)
	if err != nil {
		return mapErr(err)
	}
	return emit(v)
}

// Classify turns any accepted input into the canonical (uriType, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("kuaishou: empty input")
	}
	// Full URL like https://www.kuaishou.com/video/<id>
	if strings.Contains(input, "/video/") {
		parts := strings.Split(input, "/video/")
		if len(parts) == 2 {
			id = strings.Trim(parts[1], "/")
			if id != "" {
				return "video", id, nil
			}
		}
	}
	// Bare video ID (hex-like alphanumeric, 12-20 chars)
	if looksLikeVideoID(input) {
		return "video", input, nil
	}
	return "", "", errs.Usage("kuaishou: unrecognized reference: %q", input)
}

// Locate returns the canonical URL for a (uriType, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "video":
		return VideoURLPrefix + id, nil
	default:
		return "", errs.Usage("kuaishou has no resource type %q", uriType)
	}
}

// mapErr converts library errors into kit error kinds.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if err == ErrNotFound {
		return errs.NotFound("%s", err.Error())
	}
	if err == ErrRateLimited {
		return errs.RateLimited("%s", err.Error())
	}
	return err
}

// cleanVideoID strips URL prefixes from a video reference.
func cleanVideoID(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "/video/") {
		parts := strings.Split(s, "/video/")
		if len(parts) >= 2 {
			return strings.Trim(parts[len(parts)-1], "/")
		}
	}
	return s
}

// looksLikeVideoID returns true when s looks like a bare Kuaishou photo ID.
// Kuaishou video IDs are typically 14-20 lowercase alphanumeric characters.
func looksLikeVideoID(s string) bool {
	if len(s) < 10 || len(s) > 32 {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_') {
			return false
		}
	}
	return true
}
