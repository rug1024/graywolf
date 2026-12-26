package stationcache

import (
	"fmt"
	"strings"
)

// Origin IDs describe the actual receive path, not a radio technology inferred
// from callsigns. Network labels are explicitly assigned to channels by the UI.
func receptionID(via, direction string, gated bool, channel uint32) string {
	kind := "rf"
	if via == "is" || direction == "IS" {
		kind = "is"
	} else if gated {
		kind = "gated"
	}
	return fmt.Sprintf("%s:%d", kind, channel)
}

// Caller holds the parent lock. Children reuse normal fix reconciliation but
// have no origins, ticker, or independent lifecycle.
func (c *MemCache) origin(id string) *MemCache {
	if child := c.origins[id]; child != nil {
		return child
	}
	child := &MemCache{stations: make(map[string]*Station), maxAge: c.maxAge}
	c.origins[id] = child
	return child
}

const receptionKeyPrefix = "rx:"

// ReceptionHistoryEntries retains per-origin copies in a reserved history-key
// namespace. Existing SQLite station/position/weather schemas and compaction
// are reused. Hydrate separates these records before exposing the map roster.
func ReceptionHistoryEntries(entries []CacheEntry) []CacheEntry {
	out := make([]CacheEntry, 0, len(entries)*2)
	for _, entry := range entries {
		out = append(out, entry)
		if !entry.Killed {
			entry.Key = receptionKeyPrefix + receptionID(entry.Via, entry.Direction, entry.Gated, entry.Channel) + ":" + entry.Key
			out = append(out, entry)
		}
	}
	return out
}

func parseReceptionKey(key string) (origin, base string, ok bool) {
	if !strings.HasPrefix(key, receptionKeyPrefix) {
		return "", "", false
	}
	parts := strings.SplitN(strings.TrimPrefix(key, receptionKeyPrefix), ":", 3)
	if len(parts) != 3 || (!strings.HasPrefix(parts[2], "stn:") && !strings.HasPrefix(parts[2], "obj:")) {
		return "", "", false
	}
	return parts[0] + ":" + parts[1], parts[2], true
}
