// Package sse menyimpan kartu pending mode register dan menyebarkannya ke admin.
package sse

import (
	"sort"
	"sync"
	"time"
)

const pendingTTL = 10 * time.Minute

type Pending struct {
	UID    string    `json:"uid"`
	Device string    `json:"device_id"`
	At     time.Time `json:"at"`
}

type Event struct {
	Type string    `json:"type"`
	At   time.Time `json:"at"`
	Data any       `json:"data,omitempty"`
}

type Hub struct {
	mu      sync.Mutex
	subs    map[chan Pending]struct{}
	events  map[chan Event]struct{}
	pending map[string]Pending
}

func NewHub() *Hub {
	return &Hub{
		subs:    make(map[chan Pending]struct{}),
		events:  make(map[chan Event]struct{}),
		pending: make(map[string]Pending),
	}
}

func (h *Hub) Publish(uid, device string) Pending {
	p := Pending{UID: uid, Device: device, At: time.Now()}

	h.mu.Lock()
	h.pending[uid] = p
	targets := make([]chan Pending, 0, len(h.subs))
	for ch := range h.subs {
		targets = append(targets, ch)
	}
	h.mu.Unlock()

	for _, ch := range targets {
		select {
		case ch <- p:
		default: // subscriber lambat tidak boleh memblokir tap kartu
		}
	}
	h.PublishEvent("register", p)
	return p
}

// PublishEvent menyebarkan event dashboard (tap/register/device) tanpa blocking.
func (h *Hub) PublishEvent(eventType string, data any) {
	e := Event{Type: eventType, At: time.Now(), Data: data}

	h.mu.Lock()
	targets := make([]chan Event, 0, len(h.events))
	for ch := range h.events {
		targets = append(targets, ch)
	}
	h.mu.Unlock()

	for _, ch := range targets {
		select {
		case ch <- e:
		default:
		}
	}
}

func (h *Hub) SubscribeEvents() (<-chan Event, func()) {
	ch := make(chan Event, 16)
	h.mu.Lock()
	h.events[ch] = struct{}{}
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		delete(h.events, ch)
		h.mu.Unlock()
	}
}

func (h *Hub) Remove(uid string) {
	h.mu.Lock()
	delete(h.pending, uid)
	h.mu.Unlock()
}

func (h *Hub) Pending() []Pending {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()
	list := make([]Pending, 0, len(h.pending))
	for uid, p := range h.pending {
		if now.Sub(p.At) > pendingTTL {
			delete(h.pending, uid)
			continue
		}
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].At.After(list[j].At) })
	return list
}

func (h *Hub) Subscribe() (<-chan Pending, func()) {
	ch := make(chan Pending, 8)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()

	// Channel tidak ditutup: Publish bisa sedang mengirim setelah lock dilepas.
	// Menghapus subscriber cukup; channel akan di-GC setelah handler selesai.
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}
