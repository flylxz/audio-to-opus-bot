package bot

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type PendingJob struct {
	ID        string
	ChatID    int64
	URL       string
	CreatedAt time.Time
}

type PendingStore struct {
	mu      sync.Mutex
	jobs    map[string]*PendingJob
	ttl     time.Duration
	stopCh  chan struct{}
	stopped bool
}

func NewPendingStore(ttl time.Duration) *PendingStore {
	store := &PendingStore{
		jobs:   make(map[string]*PendingJob),
		ttl:    ttl,
		stopCh: make(chan struct{}),
	}
	go store.cleanupLoop()
	return store
}

func (s *PendingStore) Save(chatID int64, rawURL string) (*PendingJob, error) {
	id, err := newJobID()
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	job := &PendingJob{
		ID:        id,
		ChatID:    chatID,
		URL:       rawURL,
		CreatedAt: time.Now(),
	}
	s.jobs[job.ID] = job
	return job, nil
}

func (s *PendingStore) Get(jobID string) (*PendingJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, ok := s.jobs[jobID]
	if !ok {
		return nil, false
	}
	if time.Since(job.CreatedAt) > s.ttl {
		delete(s.jobs, jobID)
		return nil, false
	}
	return job, true
}

func (s *PendingStore) Delete(jobID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.jobs, jobID)
}

func (s *PendingStore) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	s.stopped = true
	close(s.stopCh)
}

func (s *PendingStore) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.removeExpired()
		case <-s.stopCh:
			return
		}
	}
}

func (s *PendingStore) removeExpired() {
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	for id, job := range s.jobs {
		if now.Sub(job.CreatedAt) > s.ttl {
			delete(s.jobs, id)
		}
	}
}

func newJobID() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
