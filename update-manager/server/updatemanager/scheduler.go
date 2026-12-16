package updatemanager

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"time"

	"github.com/lucaspopp0/hass-update-manager/update-manager/autoinstall"
	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
)

const (
	// schedulerTick is half the smallest cadence (1m), so a check is never more
	// than half a minute late.
	schedulerTick = 30 * time.Second

	// entityCacheTTL bounds how long the entity list is reused between ticks;
	// listing is a GET of every state in Home Assistant.
	entityCacheTTL = 5 * time.Minute

	// maxChunk is the most entities sent in one update_entity call, and one
	// chunk is sent per tick.
	maxChunk = 20

	startupJitter = 30 * time.Second

	minUnavailableBackoff = 30 * time.Second
	maxUnavailableBackoff = 5 * time.Minute

	maxEntityRetry = time.Hour
)

// Clock abstracts time so the scheduler can be tested without sleeping.
type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// NewClock returns a Clock backed by the system clock.
func NewClock() Clock { return realClock{} }

// Scheduler asks Home Assistant to re-check each update entity when its
// refresh cadence says it is due. See docs/update-check-scheduler.md.
type Scheduler interface {
	// Run ticks until ctx is cancelled. It never returns on transient errors.
	Run(ctx context.Context) error

	// Tick evaluates every known entity once and checks those that are due.
	Tick(ctx context.Context) error

	// Notify wakes Run so config changes apply immediately.
	Notify()
}

type SchedulerConfig struct {
	HomeAssistant homeassistant.API
	Store         store.Store
	Clock         Clock
}

type scheduler struct {
	SchedulerConfig

	notify chan struct{}

	// jitter returns a value in [0, 1).
	jitter func() float64

	entityIDs   []string
	lastListing []homeassistant.UpdateEntity
	cachedAt    time.Time

	unavailableCount int
	backoffUntil     time.Time
}

func NewScheduler(cfg SchedulerConfig) Scheduler {
	if cfg.Clock == nil {
		cfg.Clock = NewClock()
	}

	return &scheduler{
		SchedulerConfig: cfg,
		notify:          make(chan struct{}, 1),
		jitter:          rand.Float64,
	}
}

func (s *scheduler) Notify() {
	select {
	case s.notify <- struct{}{}:
	default:
	}
}

func (s *scheduler) Run(ctx context.Context) error {
	// Spread startup so a restart of the add-on and Home Assistant together
	// does not stampede.
	if !s.wait(ctx, time.Duration(s.jitter()*float64(startupJitter)), false) {
		return ctx.Err()
	}

	for {
		if err := s.Tick(ctx); err != nil && ctx.Err() == nil {
			fmt.Printf("update check scheduler: %v\n", err)
		}

		if !s.wait(ctx, schedulerTick, true) {
			return ctx.Err()
		}
	}
}

// wait blocks for d, or until ctx ends, or (if wake) until Notify. It reports
// false if ctx ended.
func (s *scheduler) wait(ctx context.Context, d time.Duration, wake bool) bool {
	var notify <-chan struct{}
	if wake {
		notify = s.notify
	}

	select {
	case <-ctx.Done():
		return false
	case <-s.Clock.After(d):
	case <-notify:
	}

	return true
}

func (s *scheduler) Tick(ctx context.Context) error {
	now := s.Clock.Now()
	if now.Before(s.backoffUntil) {
		return nil
	}

	configs, err := s.Store.ListUpdateConfigs(ctx)
	if err != nil {
		return fmt.Errorf("list update configs: %w", err)
	}

	defaultCadence, err := s.Store.GetDefaultRefreshCadence(ctx)
	if err != nil {
		return fmt.Errorf("get default cadence: %w", err)
	}

	checks, err := s.Store.ListUpdateChecks(ctx)
	if err != nil {
		return fmt.Errorf("list update checks: %w", err)
	}

	if s.entityIDs == nil || now.Sub(s.cachedAt) >= entityCacheTTL {
		if err := s.refreshEntities(ctx); err != nil {
			return err
		}
	}

	plan := duePlan{
		now:            now,
		defaultCadence: defaultCadence,
		cadences:       map[string]string{},
		checks:         map[string]store.UpdateCheck{},
	}
	for _, c := range configs {
		// A config may only override the soak or install style, not the cadence.
		if c.RefreshCadence != "" {
			plan.cadences[c.EntityID] = c.RefreshCadence
		}
	}
	for _, c := range checks {
		plan.checks[c.EntityID] = c
	}

	due := plan.due(s.entityIDs)
	if len(due) == 0 {
		return nil
	}

	// Something is due: take a fresh listing so in-progress installs are seen
	// and entities removed from Home Assistant are dropped.
	if s.cachedAt.Before(now) {
		if err := s.refreshEntities(ctx); err != nil {
			return err
		}
	}

	inProgress := s.inProgress()

	chunk := []string{}
	for _, id := range plan.due(s.entityIDs) {
		if inProgress[id] {
			continue
		}

		chunk = append(chunk, id)
		if len(chunk) == maxChunk {
			break
		}
	}

	if len(chunk) == 0 {
		return nil
	}

	return s.check(ctx, now, chunk, plan.checks)
}

// refreshEntities re-lists update entities and caches their IDs.
func (s *scheduler) refreshEntities(ctx context.Context) error {
	updates, err := s.HomeAssistant.ListUpdates()
	if err != nil {
		return s.hassError(fmt.Errorf("list updates: %w", err))
	}

	s.markAvailable()

	s.entityIDs = make([]string, len(updates))
	for i, u := range updates {
		s.entityIDs[i] = u.EntityID
	}

	s.cachedAt = s.Clock.Now()
	s.lastListing = updates

	s.recordSightings(ctx, updates)

	return nil
}

// recordSightings stores the first time each pending version was seen, which
// the soak gate depends on. A failure only delays installs, so it is logged.
func (s *scheduler) recordSightings(ctx context.Context, updates []homeassistant.UpdateEntity) {
	sightings := []store.VersionSighting{}

	for _, u := range updates {
		v := u.Attributes.LatestVersion
		if v == "" || v == u.Attributes.InstalledVersion {
			continue
		}

		sightings = append(sightings, store.VersionSighting{EntityID: u.EntityID, Version: v})
	}

	if err := s.Store.RecordVersionSightings(ctx, s.Clock.Now(), sightings); err != nil {
		fmt.Printf("update check scheduler: record version sightings: %v\n", err)
	}
}

func (s *scheduler) inProgress() map[string]bool {
	m := map[string]bool{}
	for _, u := range s.lastListing {
		if u.Attributes.InProgress {
			m[u.EntityID] = true
		}
	}

	return m
}

// check sends one chunk to Home Assistant and records the outcome.
func (s *scheduler) check(ctx context.Context, now time.Time, chunk []string, prev map[string]store.UpdateCheck) error {
	err := s.HomeAssistant.CheckForUpdates(chunk)
	if err != nil && isUnavailable(err) {
		return s.hassError(err)
	}

	results := make([]store.UpdateCheck, 0, len(chunk))

	if err == nil {
		s.markAvailable()

		for _, id := range chunk {
			results = append(results, store.UpdateCheck{EntityID: id, LastCheckedAt: now})
		}
	} else {
		// A failed batch cannot be attributed (Home Assistant gathers the
		// per-entity updates), so retry each entity on its own once.
		for _, id := range chunk {
			err := s.HomeAssistant.CheckForUpdates([]string{id})
			if err != nil && isUnavailable(err) {
				return s.hassError(err)
			}

			r := store.UpdateCheck{EntityID: id, LastCheckedAt: now}
			if err != nil {
				r.LastError = err.Error()
				r.FailureCount = prev[id].FailureCount + 1
			}

			results = append(results, r)
		}

		s.markAvailable()
	}

	if err := s.Store.RecordUpdateChecks(ctx, results); err != nil {
		return fmt.Errorf("record update checks: %w", err)
	}

	return nil
}

// hassError notes that Home Assistant looks unavailable and backs off with
// jitter, returning err unchanged for the caller.
func (s *scheduler) hassError(err error) error {
	d := minUnavailableBackoff << min(s.unavailableCount, 4)
	if d > maxUnavailableBackoff {
		d = maxUnavailableBackoff
	}

	d = time.Duration(float64(d) * (0.8 + 0.4*s.jitter()))

	s.unavailableCount++
	s.backoffUntil = s.Clock.Now().Add(d)

	return err
}

func (s *scheduler) markAvailable() {
	s.unavailableCount = 0
	s.backoffUntil = time.Time{}
}

// isUnavailable reports whether err means Home Assistant could not be reached
// or is not ready, as opposed to an error about one entity.
func isUnavailable(err error) bool {
	var httpErr *homeassistant.HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.StatusCode {
		case 401, 502, 503, 504:
			return true
		}

		return false
	}

	return true
}

// duePlan computes which entities are due.
type duePlan struct {
	now            time.Time
	defaultCadence string
	cadences       map[string]string
	checks         map[string]store.UpdateCheck
}

func (p duePlan) cadence(entityID string) time.Duration {
	c, ok := p.cadences[entityID]
	if !ok {
		c = p.defaultCadence
	}

	d, err := ParseCadence(c)
	if err != nil {
		d, _ = ParseCadence(store.DefaultRefreshCadence)
	}

	return d
}

// dueAt returns when the entity is next due; the zero time means immediately.
func (p duePlan) dueAt(entityID string) time.Time {
	check, ok := p.checks[entityID]
	if !ok {
		return time.Time{}
	}

	wait := p.cadence(entityID)
	if check.FailureCount > 0 {
		wait = min(wait, retryDelay(check.FailureCount))
	}

	return check.LastCheckedAt.Add(wait)
}

// due returns the due entity IDs, most overdue first.
func (p duePlan) due(entityIDs []string) []string {
	due := []string{}
	for _, id := range entityIDs {
		if !p.now.Before(p.dueAt(id)) {
			due = append(due, id)
		}
	}

	sort.SliceStable(due, func(i, j int) bool {
		return p.dueAt(due[i]).Before(p.dueAt(due[j]))
	})

	return due
}

// retryDelay is the wait before retrying an entity after n consecutive
// failures: 1m, 2m, 4m, ... capped at an hour.
func retryDelay(n int) time.Duration {
	return min(time.Minute<<min(n-1, 6), maxEntityRetry)
}

// ParseCadence parses values like "15m", "6h" and "2d".
func ParseCadence(c string) (time.Duration, error) {
	d, err := autoinstall.ParseDuration(c)
	if err != nil {
		return 0, fmt.Errorf("invalid cadence %q", c)
	}

	return d, nil
}
