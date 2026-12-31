package configstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/chrissnell/graywolf/pkg/aprs"
	"gorm.io/gorm"
)

// Additive singleton; creating/updating it never rewrites older settings.
type ReceiveFiltersConfig struct {
	ID             uint `gorm:"primaryKey"`
	FilterDAPNET   bool
	IgnoreStations bool
	Callsigns      string
}

type receiveFilterState struct {
	mu     sync.Mutex
	policy aprs.ReceivePolicy
}

var receiveCallPattern = regexp.MustCompile(`^[A-Z0-9]{1,6}(-[0-9]{1,2})?$`)

func NormalizeReceiveFilters(c aprs.ReceiveFilterConfig) (aprs.ReceiveFilterConfig, error) {
	if len(c.Callsigns) > 256 {
		return c, errors.New("at most 256 callsigns are allowed")
	}
	out := make([]string, 0, len(c.Callsigns))
	seen := make(map[string]bool)
	for _, raw := range c.Callsigns {
		call := strings.ToUpper(strings.TrimSpace(raw))
		if !receiveCallPattern.MatchString(call) {
			return c, fmt.Errorf("invalid callsign %q", raw)
		}
		base, ssid, hasSSID := strings.Cut(call, "-")
		if hasSSID {
			n, err := strconv.Atoi(ssid)
			if err != nil || n > 15 {
				return c, fmt.Errorf("invalid SSID in %q", raw)
			}
			call = fmt.Sprintf("%s-%d", base, n)
		}
		if !seen[call] {
			out = append(out, call)
			seen[call] = true
		}
	}
	c.Callsigns = out
	return c, nil
}

func (s *Store) GetReceiveFilters(ctx context.Context) (aprs.ReceiveFilterConfig, error) {
	var row ReceiveFiltersConfig
	err := s.db.WithContext(ctx).First(&row, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return aprs.ReceiveFilterConfig{FilterDAPNET: true, Callsigns: []string{}}, nil
	}
	if err != nil {
		return aprs.ReceiveFilterConfig{}, err
	}
	c := aprs.ReceiveFilterConfig{FilterDAPNET: row.FilterDAPNET, IgnoreStations: row.IgnoreStations, Callsigns: []string{}}
	if row.Callsigns != "" {
		if err := json.Unmarshal([]byte(row.Callsigns), &c.Callsigns); err != nil {
			return c, err
		}
	}
	return NormalizeReceiveFilters(c)
}

func (s *Store) UpsertReceiveFilters(ctx context.Context, c aprs.ReceiveFilterConfig) error {
	c, err := NormalizeReceiveFilters(c)
	if err != nil {
		return err
	}
	s.receiveFilters.mu.Lock()
	defer s.receiveFilters.mu.Unlock()
	raw, err := json.Marshal(c.Callsigns)
	if err != nil {
		return err
	}
	err = s.db.WithContext(ctx).Save(&ReceiveFiltersConfig{ID: 1, FilterDAPNET: c.FilterDAPNET, IgnoreStations: c.IgnoreStations, Callsigns: string(raw)}).Error
	if err == nil {
		s.receiveFilters.policy.Replace(c)
	}
	return err
}

func (s *Store) ReceivePolicy() *aprs.ReceivePolicy {
	if s == nil {
		return nil
	}
	return &s.receiveFilters.policy
}
