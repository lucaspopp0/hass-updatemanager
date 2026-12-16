package updatemanager

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lucaspopp0/hass-update-manager/update-manager/autoinstall"
	"github.com/lucaspopp0/hass-update-manager/update-manager/homeassistant"
	"github.com/lucaspopp0/hass-update-manager/update-manager/store"
	"golang.org/x/sync/errgroup"
)

type Manager interface {
	// Run checks for updates every minute until ctx ends and installs the
	// eligible ones during the maintenance window. Transient errors are
	// logged, never returned.
	Run(ctx context.Context) error
	CheckForUpdates() ([]homeassistant.UpdateEntity, error)

	// ListUpdates returns every update entity, including those with no update
	// available.
	ListUpdates() ([]homeassistant.UpdateEntity, error)

	// ListUpdateStatuses returns every update entity with its automatic
	// installation state.
	ListUpdateStatuses(ctx context.Context) ([]autoinstall.UpdateStatus, error)

	// InstallNow starts installing one update right away, ignoring hold, soak
	// and the maintenance window. It returns once Home Assistant accepted the
	// request, not when the install finishes.
	InstallNow(ctx context.Context, entityID string) error
}

var (
	// ErrUpdateNotFound means no update entity has the given ID.
	ErrUpdateNotFound = errors.New("update entity not found")

	// ErrNoUpdateAvailable means the entity has nothing to install.
	ErrNoUpdateAvailable = errors.New("no update available")

	// ErrInstallInProgress means the entity is already installing.
	ErrInstallInProgress = errors.New("update already in progress")
)

type Config struct {
	HomeAssistant homeassistant.API
	Store         store.Store
	Clock         Clock
}

const (
	pollInterval = time.Minute

	// installRetryDelay is the wait after a failed install before trying again
	// inside the maintenance window.
	installRetryDelay = 15 * time.Minute

	// restartSettleDelay gives Home Assistant time to go down after a restart
	// request before polling again.
	restartSettleDelay = 5 * time.Minute
)

type manager struct {
	Config

	// A tracker for the number of available updates
	availableUpdates int

	retryInstallAt time.Time
}

func NewManager(cfg Config) Manager {
	if cfg.Clock == nil {
		cfg.Clock = NewClock()
	}

	return &manager{
		Config: cfg,

		availableUpdates: -1,
	}
}

func (m *manager) Run(ctx context.Context) error {
	for {
		delay := pollInterval
		if m.tick(ctx) {
			delay = restartSettleDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.Clock.After(delay):
		}
	}
}

// tick runs one pass and reports whether it installed updates and restarted
// Home Assistant.
func (m *manager) tick(ctx context.Context) bool {
	statuses, err := m.ListUpdateStatuses(ctx)
	if err != nil {
		fmt.Printf("update manager: %v\n", err)
		return false
	}

	available := 0
	windowed := []homeassistant.UpdateEntity{}
	immediate := []homeassistant.UpdateEntity{}

	for _, s := range statuses {
		if s.Gate == autoinstall.GateNone {
			continue
		}

		available++

		if s.Gate == autoinstall.GateEligible && !s.Attributes.InProgress {
			if s.InstallStyle == store.InstallImmediate {
				immediate = append(immediate, s.UpdateEntity)
			} else {
				windowed = append(windowed, s.UpdateEntity)
			}
		}
	}

	if available != m.availableUpdates {
		err = m.HomeAssistant.PostState(
			homeassistant.EntityState[map[string]any]{
				EntityID: "sensor.updatemanager_available_updates",
				State:    fmt.Sprintf("%d", available),
				Attributes: map[string]any{
					"unit_of_measurement": "updates",
					"friendly_name":       "Available Updates",
				},
			},
		)
		if err != nil {
			fmt.Printf("update manager: post sensor: %v\n", err)
		} else {
			m.availableUpdates = available
		}
	}

	if len(windowed)+len(immediate) == 0 || m.Clock.Now().Before(m.retryInstallAt) {
		return false
	}

	// Immediate updates install whenever they are eligible; the rest wait for
	// the maintenance window.
	eligible := immediate

	if len(windowed) > 0 {
		window, err := m.Store.GetMaintenanceWindow(ctx)
		if err != nil {
			fmt.Printf("update manager: get maintenance window: %v\n", err)
			return false
		}

		if withinWindow(m.Clock.Now(), window) {
			eligible = append(eligible, windowed...)
		}
	}

	if len(eligible) == 0 {
		return false
	}

	fmt.Printf("%v updates eligible. Installing now...\n", len(eligible))

	if err := m.installUpdates(eligible); err != nil {
		fmt.Printf("update manager: install: %v\n", err)
		m.retryInstallAt = m.Clock.Now().Add(installRetryDelay)
		return false
	}

	fmt.Println("Restarting...")

	if err := m.HomeAssistant.Restart(); err != nil {
		fmt.Printf("update manager: restart: %v\n", err)
		return false
	}

	return true
}

func (m *manager) ListUpdates() ([]homeassistant.UpdateEntity, error) {
	return m.HomeAssistant.ListUpdates()
}

func (m *manager) ListUpdateStatuses(ctx context.Context) ([]autoinstall.UpdateStatus, error) {
	updates, err := m.HomeAssistant.ListUpdates()
	if err != nil {
		return nil, err
	}

	configs, err := m.Store.ListUpdateConfigs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list update configs: %w", err)
	}

	defaultMinAge, err := m.Store.GetDefaultMinAge(ctx)
	if err != nil {
		return nil, fmt.Errorf("get default min age: %w", err)
	}

	sightings, err := m.Store.ListVersionSightings(ctx)
	if err != nil {
		return nil, fmt.Errorf("list version sightings: %w", err)
	}

	defaultInstallStyle, err := m.Store.GetDefaultInstallStyle(ctx)
	if err != nil {
		return nil, fmt.Errorf("get default install style: %w", err)
	}

	window, err := m.Store.GetMaintenanceWindow(ctx)
	if err != nil {
		return nil, fmt.Errorf("get maintenance window: %w", err)
	}

	now := m.Clock.Now()
	statuses := autoinstall.Evaluate(now, updates, configs, defaultMinAge, defaultInstallStyle, sightings)

	for i := range statuses {
		st := &statuses[i]

		// Immediate updates install as soon as they are eligible, so the
		// window does not delay them.
		next := func(t time.Time) *time.Time {
			if st.InstallStyle != store.InstallImmediate {
				t = NextInstallTime(t, window)
			}

			return &t
		}

		switch {
		case st.Gate == autoinstall.GateEligible:
			st.ScheduledAt = next(now)
		case st.Gate == autoinstall.GateWaiting && st.EligibleAt != nil:
			st.ScheduledAt = next(*st.EligibleAt)
		}
	}

	return statuses, nil
}

func (m *manager) InstallNow(ctx context.Context, entityID string) error {
	updates, err := m.HomeAssistant.ListUpdates()
	if err != nil {
		return err
	}

	for _, u := range updates {
		if u.EntityID != entityID {
			continue
		}

		if !u.UpdateAvailable() {
			return ErrNoUpdateAvailable
		}

		if u.Attributes.InProgress {
			return ErrInstallInProgress
		}

		return m.HomeAssistant.InstallUpdates([]string{entityID})
	}

	return ErrUpdateNotFound
}

func (m *manager) CheckForUpdates() ([]homeassistant.UpdateEntity, error) {
	updates, err := m.HomeAssistant.ListUpdates()
	if err != nil {
		return nil, err
	}

	canUpdate := []homeassistant.UpdateEntity{}

	for _, update := range updates {
		if update.UpdateAvailable() {
			canUpdate = append(canUpdate, update)
		}
	}

	return canUpdate, nil
}

// withinWindow reports whether t is inside the maintenance window of its day.
func withinWindow(t time.Time, w store.MaintenanceWindow) bool {
	offset := time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute

	return w.Start <= offset && offset <= w.Start+w.Duration
}

// NextInstallTime is the earliest moment at or after t that falls inside the
// maintenance window: t itself if it is inside, otherwise the next window start.
func NextInstallTime(t time.Time, w store.MaintenanceWindow) time.Time {
	if withinWindow(t, w) {
		return t
	}

	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	start := day.Add(w.Start)

	if t.After(start) {
		start = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location()).Add(w.Start)
	}

	return start
}

func (m *manager) installUpdates(updates []homeassistant.UpdateEntity) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	group, _ := errgroup.WithContext(ctx)

	entityIDs := make([]string, len(updates))
	for i, update := range updates {
		entityIDs[i] = update.EntityID

		group.Go(func() error {
			return m.waitForUpdate(ctx, update.EntityID)
		})
	}

	err := m.HomeAssistant.InstallUpdates(entityIDs)
	if err != nil {
		return err
	}

	err = group.Wait()
	if err != nil {
		return err
	}

	return nil
}

func (m *manager) waitForUpdate(ctx context.Context, entityID string) error {
	err := m.waitForUpdateStart(ctx, entityID)
	if err != nil {
		return err
	}

	fmt.Printf("update %q started\n", entityID)

	err = m.waitForUpdateFinish(ctx, entityID)
	if err != nil {
		return err
	}

	fmt.Printf("update %q finished\n", entityID)
	return nil
}

func (m *manager) waitForUpdateStart(ctx context.Context, entityID string) error {
	// Poll every 200ms for the update to begin
	ticker := time.NewTicker(200 * time.Millisecond)

	// Timeout if the update has not begun after 15s
	timeout := time.NewTimer(15 * time.Second)
	defer timeout.Stop()

	started := false
	for !started {
		select {

		case <-ctx.Done():
			return context.Canceled

		case <-timeout.C:
			return fmt.Errorf("timed out waiting for update to begin")

		case <-ticker.C:

		}

		update, err := m.HomeAssistant.GetUpdate(entityID)
		if err != nil {
			return err
		}

		if update.Attributes.InProgress {
			started = true
		}
	}

	return nil
}

func (m *manager) waitForUpdateFinish(ctx context.Context, entityID string) error {
	// Poll every second for the update to complete
	ticker := time.NewTicker(time.Second)

	// Timeout if the update has not finished after 5 minutes
	timeout := time.NewTimer(5 * time.Minute)
	defer timeout.Stop()

	finished := false
	for !finished {
		select {

		case <-ctx.Done():
			return context.Canceled

		case <-timeout.C:
			return fmt.Errorf("timed out waiting for update to begin")

		case <-ticker.C:

		}

		update, err := m.HomeAssistant.GetUpdate(entityID)
		if err != nil {
			return err
		}

		if !update.Attributes.InProgress {
			finished = true
		}
	}

	return nil
}
