package kuaishou

import "time"

// timeUnix converts unix sec+nsec to an RFC3339 string (China timezone +08:00).
func timeUnix(sec, nsec int64) string {
	loc := time.FixedZone("CST", 8*3600)
	return time.Unix(sec, nsec).In(loc).Format(time.RFC3339)
}
