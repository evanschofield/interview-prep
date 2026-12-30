package main

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	poolSize = 2
	// poolIdle is how long an unused language keeps its warm containers.
	poolIdle      = 10 * time.Minute
	dockerTimeout = 30 * time.Second
	firstUID      = 20_000
	uidCount      = 40_000
)

var errClosed = errors.New("the manager is shutting down")

// container is a started container whose runner waits for its only request.
type container struct {
	id  string
	uid int
	// cpus are the CPUs that it is pinned to while user code runs.
	cpus   []int
	stream *stream
}

// pool keeps started containers for recently used images. A container leaves the pool once and never returns.
type pool struct {
	docker   *docker
	instance string

	mu      sync.Mutex
	runtime string
	closed  bool
	idle    map[string][]*container
	filling map[string]int
	used    map[string]time.Time
	uids    map[int]bool
	live    map[string]bool
	// cpus are the CPUs that containers can use. It is empty when Docker can't pin containers.
	cpus []int
	// pinned counts the running containers on each CPU.
	pinned map[int]int
	work   sync.WaitGroup
}

func newPool(d *docker, instance string) *pool {
	return &pool{
		docker: d, instance: instance, idle: map[string][]*container{}, filling: map[string]int{},
		used: map[string]time.Time{}, uids: map[int]bool{}, live: map[string]bool{}, pinned: map[int]int{},
	}
}

func (p *pool) setRuntime(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.runtime = name
}

// take returns a warm container if there is one, or else creates one. The caller must discard it.
func (p *pool) take(ctx context.Context, l language) (c *container, warm bool, err error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, false, errClosed
	}
	p.used[l.image] = time.Now()
	if list := p.idle[l.image]; len(list) > 0 {
		c, p.idle[l.image] = list[0], list[1:]
	}
	p.refill(l)
	p.mu.Unlock()
	if c != nil {
		return c, true, nil
	}
	c, err = p.create(ctx, l)
	return c, false, err
}

// refill starts containers in the background until the pool is full. The caller holds the lock.
func (p *pool) refill(l language) {
	for len(p.idle[l.image])+p.filling[l.image] < poolSize {
		p.filling[l.image]++
		p.work.Add(1)
		go func() {
			defer p.work.Done()
			ctx, cancel := context.WithTimeout(context.Background(), dockerTimeout)
			defer cancel()
			c, err := p.create(ctx, l)
			p.mu.Lock()
			p.filling[l.image]--
			keep := err == nil && !p.closed
			if keep {
				p.idle[l.image] = append(p.idle[l.image], c)
			}
			p.mu.Unlock()
			if err != nil {
				slog.Warn("could not warm a container", "image", l.image, "error", err)
			} else if !keep {
				p.discard(c)
			}
		}()
	}
}

func (p *pool) create(ctx context.Context, l language) (*container, error) {
	p.mu.Lock()
	uid := firstUID + rand.IntN(uidCount) //nolint:gosec // It only has to be unique, not secret.
	for p.uids[uid] {
		uid = firstUID + (uid-firstUID+1)%uidCount
	}
	p.uids[uid] = true
	runtime := p.runtime
	p.mu.Unlock()

	c := &container{uid: uid}
	var err error
	if c.id, err = p.docker.create(ctx, newContainerConfig(l, p.instance, runtime, uid)); err != nil {
		p.release(c)
		return nil, err
	}
	p.mu.Lock()
	p.live[c.id] = true
	p.mu.Unlock()
	if c.stream, err = p.docker.attach(ctx, c.id); err == nil {
		err = p.docker.start(ctx, c.id)
	}
	if err != nil {
		p.discard(c)
		return nil, err
	}
	return c, nil
}

func (p *pool) release(c *container) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.uids, c.uid)
	delete(p.live, c.id)
	for _, cpu := range c.cpus {
		p.pinned[cpu]--
	}
	c.cpus = nil
}

// pin reserves the least used CPUs for a container until its release, and returns them in Docker's format.
func (p *pool) pin(c *container) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	cpus := slices.Clone(p.cpus)
	slices.SortStableFunc(cpus, func(a, b int) int { return p.pinned[a] - p.pinned[b] })
	c.cpus = cpus[:min(containerCPUs, len(cpus))]
	names := make([]string, len(c.cpus))
	for i, cpu := range c.cpus {
		p.pinned[cpu]++
		names[i] = strconv.Itoa(cpu)
	}
	return strings.Join(names, ",")
}

// discard kills and removes a container. It ignores the request's context, because it must happen in any case.
func (p *pool) discard(c *container) {
	if c.stream != nil {
		_ = c.stream.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), dockerTimeout)
	defer cancel()
	if err := p.docker.remove(ctx, c.id); err != nil {
		slog.Error("could not remove a container; the next cleanup tries again", "error", err)
	}
	p.release(c)
}

// leftovers returns this instance's containers that the pool doesn't know, such as those of a crashed manager.
func (p *pool) leftovers(ctx context.Context) ([]string, error) {
	ids, err := p.docker.list(ctx, label+"="+p.instance)
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.DeleteFunc(ids, func(id string) bool { return p.live[id] }), err
}

// sweep removes all leftovers. It is only safe while the pool isn't creating containers.
func (p *pool) sweep(ctx context.Context) error {
	ids, err := p.leftovers(ctx)
	errs := []error{err}
	for _, id := range ids {
		errs = append(errs, p.docker.remove(ctx, id))
	}
	return errors.Join(errs...)
}

// maintain drops warm containers of languages that are no longer in use, and sweeps for leftovers.
func (p *pool) maintain(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	var suspects []string
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		var old []*container
		p.mu.Lock()
		for image, used := range p.used {
			if time.Since(used) > poolIdle {
				old = append(old, p.idle[image]...)
				delete(p.idle, image)
				delete(p.used, image)
			}
		}
		p.mu.Unlock()
		for _, c := range old {
			p.discard(c)
		}
		// A container is unknown for a moment while it is being created, so only one that stays unknown is a leftover.
		ids, err := p.leftovers(ctx)
		for _, id := range ids {
			if slices.Contains(suspects, id) {
				err = errors.Join(err, p.docker.remove(ctx, id))
			}
		}
		suspects = ids
		if err != nil {
			slog.Warn("could not remove leftover containers", "error", err)
		}
	}
}

// close removes every container and makes take fail from now on.
func (p *pool) close() {
	p.mu.Lock()
	p.closed = true
	var idle []*container
	for _, list := range p.idle {
		idle = append(idle, list...)
	}
	p.idle = map[string][]*container{}
	p.mu.Unlock()
	var wait sync.WaitGroup
	for _, c := range idle {
		wait.Go(func() { p.discard(c) })
	}
	wait.Wait()
	p.work.Wait()
	ctx, cancel := context.WithTimeout(context.Background(), dockerTimeout)
	defer cancel()
	if err := p.sweep(ctx); err != nil {
		slog.Error("could not remove all containers", "error", err)
	}
}
