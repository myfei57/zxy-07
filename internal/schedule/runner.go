package schedule

import (
	"time"

	"docindex/internal/merge"
	"docindex/internal/query"
	"docindex/internal/rank"
	"docindex/internal/refresh"
	"docindex/internal/retention"
	"docindex/internal/store"
)

// Runner drives the periodic maintenance loop of the index.
type Runner struct {
	state   *store.State
	stop    chan struct{}
	done    chan struct{}
	options Options
}

// Options controls the maintenance cadence.
type Options struct {
	RefreshInterval  time.Duration
	MergeInterval    time.Duration
	RetentionAge     time.Duration
	RetentionEvery   time.Duration
}

// DefaultOptions returns the default maintenance cadence.
func DefaultOptions() Options {
	return Options{
		RefreshInterval: 2 * time.Second,
		MergeInterval:   10 * time.Second,
		RetentionAge:    30 * time.Minute,
		RetentionEvery:  30 * time.Second,
	}
}

// NewRunner creates a maintenance runner for the state.
func NewRunner(state *store.State, opts Options) *Runner {
	return &Runner{
		state:   state,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		options: opts,
	}
}

// Start launches the maintenance loop in a background goroutine.
func (r *Runner) Start() {
	go r.loop()
}

// Stop signals the loop to exit and waits for it.
func (r *Runner) Stop() {
	close(r.stop)
	<-r.done
}

func (r *Runner) loop() {
	defer close(r.done)
	refreshTick := time.NewTicker(r.options.RefreshInterval)
	mergeTick := time.NewTicker(r.options.MergeInterval)
	retentionTick := time.NewTicker(r.options.RetentionEvery)
	defer refreshTick.Stop()
	defer mergeTick.Stop()
	defer retentionTick.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-refreshTick.C:
			r.runRefresh()
		case <-mergeTick.C:
			r.runMerge()
		case <-retentionTick.C:
			r.runRetention()
		}
	}
}

func (r *Runner) runRefresh() {
	if _, err := refresh.Flush(r.state); err != nil {
		return
	}
	_ = refresh.CatchUp(r.state)
}

func (r *Runner) runMerge() {
	candidates := merge.PlanCandidates(r.state)
	if len(candidates) < 2 {
		return
	}
	if _, err := merge.Execute(r.state, candidates); err != nil {
		return
	}
	_ = rank.Refresh(r.state)
}

func (r *Runner) runRetention() {
	snap := query.Capture(r.state)
	_, _ = retention.Sweep(r.state, r.options.RetentionAge, []query.Snapshot{snap})
}
