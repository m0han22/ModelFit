package scanner

import (
	"errors"
	"time"
)

// DefaultCacheTTL is the age under which hardware.json is reused without --refresh.
const DefaultCacheTTL = 24 * time.Hour

// ErrNoScanTimestamp is returned when neither ScannedAt nor GeneratedAt is parseable.
var ErrNoScanTimestamp = errors.New("hardware report has no scan timestamp")

// ScanTimestamp returns the cache freshness time (prefer ScannedAt, else GeneratedAt).
func ScanTimestamp(r *HardwareReport) (time.Time, error) {
	if r == nil {
		return time.Time{}, ErrNoScanTimestamp
	}
	for _, s := range []string{r.ScannedAt, r.GeneratedAt} {
		if s == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, s)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, ErrNoScanTimestamp
}

// CacheFreshEnough reports whether the cache is younger than ttl relative to now.
func CacheFreshEnough(r *HardwareReport, now time.Time, ttl time.Duration) bool {
	t, err := ScanTimestamp(r)
	if err != nil {
		return false
	}
	return now.Sub(t) < ttl && !now.Before(t)
}

// VRAMOverrideMatchesCache returns true if the CLI override (nil = unset) matches what is stored in the cache.
func VRAMOverrideMatchesCache(cached *HardwareReport, cli *float64) bool {
	if cached == nil {
		return false
	}
	switch {
	case cached.VRAMOverrideGiB == nil && cli == nil:
		return true
	case cached.VRAMOverrideGiB == nil || cli == nil:
		return false
	default:
		return *cached.VRAMOverrideGiB == *cli
	}
}
