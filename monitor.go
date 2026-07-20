package main

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type ServiceState string

const (
	StateUp   ServiceState = "up"
	StateIdle ServiceState = "idle"
	StateDown ServiceState = "down"
)

type GlobalState string

const (
	GlobalUp       GlobalState = "up"
	GlobalDegraded GlobalState = "degraded"
	GlobalDown     GlobalState = "down"
)

type ServiceStatus struct {
	Name  string       `json:"name"`
	State ServiceState `json:"state"`
}

type Snapshot struct {
	GeneratedAt time.Time       `json:"generated_at"`
	Global      GlobalState     `json:"global"`
	Services    []ServiceStatus `json:"services"`
}

type Monitor struct {
	services []ServiceConfig
	client   *http.Client
	interval time.Duration
	snapshot atomic.Pointer[Snapshot]
}

func newMonitor(services []ServiceConfig, interval, pollTimeout time.Duration) *Monitor {
	return &Monitor{
		services: services,
		client:   &http.Client{Timeout: pollTimeout},
		interval: interval,
	}
}

func (m *Monitor) Run(ctx context.Context) {
	m.snapshot.Store(m.poll(ctx))

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.snapshot.Store(m.poll(ctx))
		}
	}
}

func (m *Monitor) Snapshot() *Snapshot {
	return m.snapshot.Load()
}

func (m *Monitor) poll(ctx context.Context) *Snapshot {
	statuses := make([]ServiceStatus, len(m.services))

	var wg sync.WaitGroup
	for index, service := range m.services {
		wg.Add(1)
		go func(index int, service ServiceConfig) {
			defer wg.Done()
			statuses[index] = ServiceStatus{
				Name:  service.Name,
				State: m.probe(ctx, service.URLHealth),
			}
		}(index, service)
	}
	wg.Wait()

	return &Snapshot{
		GeneratedAt: time.Now().UTC(),
		Global:      aggregate(statuses),
		Services:    statuses,
	}
}

func (m *Monitor) probe(ctx context.Context, url string) ServiceState {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return StateDown
	}

	response, err := m.client.Do(request)
	if err != nil {
		return StateDown
	}
	defer response.Body.Close()

	if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices {
		return StateUp
	}
	return StateDown
}

func aggregate(statuses []ServiceStatus) GlobalState {
	var up, down int
	for _, status := range statuses {
		switch status.State {
		case StateUp:
			up++
		case StateDown:
			down++
		}
	}

	switch {
	case up+down == 0:
		return GlobalUp
	case down == 0:
		return GlobalUp
	case up == 0:
		return GlobalDown
	default:
		return GlobalDegraded
	}
}
