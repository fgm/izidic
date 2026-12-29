package izidic

import (
	"sort"
	"sync"
)

// Recorder is a Container that tracks direct dependencies of service definitions.
// Create one with NewRecorder and register services through it.
type Recorder struct {
	Container
	mu    sync.Mutex
	edges map[string]map[string]struct{}
}

// NewRecorder creates a recording container. Recording is opt-in so containers
// created with New incur no extra work.
func NewRecorder() *Recorder {
	return &Recorder{Container: New(), edges: make(map[string]map[string]struct{})}
}

// Register passes the definition a container scoped to the service being built.
func (r *Recorder) Register(name string, fn Service) {
	r.Container.Register(name, func(Container) (any, error) {
		return fn(&recordingScope{Recorder: r, name: name})
	})
}

// Edges returns a snapshot keyed by the name of each service that made lookups.
// Each list contains sorted, unique "service:<name>" and "param:<name>" targets.
// This includes failed lookups and cache hits, but only on paths actually run.
func (r *Recorder) Edges() map[string][]string {
	r.mu.Lock()
	defer r.mu.Unlock()

	edges := make(map[string][]string, len(r.edges))
	for name, targets := range r.edges {
		deps := make([]string, 0, len(targets))
		for target := range targets {
			deps = append(deps, target)
		}
		sort.Strings(deps)
		edges[name] = deps
	}
	return edges
}

type recordingScope struct {
	*Recorder
	name string
}

func (s *recordingScope) record(target string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.edges[s.name] == nil {
		s.edges[s.name] = make(map[string]struct{})
	}
	s.edges[s.name][target] = struct{}{}
}

func (s *recordingScope) Param(name string) (any, error) {
	s.record("param:" + name)
	return s.Container.Param(name)
}

func (s *recordingScope) MustParam(name string) any {
	s.record("param:" + name)
	return s.Container.MustParam(name)
}

func (s *recordingScope) Service(name string) (any, error) {
	s.record("service:" + name)
	return s.Container.Service(name)
}

func (s *recordingScope) MustService(name string) any {
	s.record("service:" + name)
	return s.Container.MustService(name)
}
