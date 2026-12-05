//go:build myedit_fault

package fault

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type rule struct {
	Point   string
	When    string
	Action  string
	Nth     int
	Count   int
	Value   uint32
	Ready   string
	Release string
	MaxWait uint32
}

type visit struct {
	point string
	when  string
	limit string
}

type Injector struct {
	rules []rule
	trace *os.File
	start time.Time
	mu    sync.Mutex
	seen  map[visit]int
}

func Open() (*Injector, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return openAt(filepath.Dir(exe))
}

func openAt(dir string) (*Injector, error) {
	i := &Injector{start: time.Now(), seen: make(map[visit]int)}
	data, err := os.ReadFile(filepath.Join(dir, "myedit-fault.json"))
	if err == nil {
		if err := json.Unmarshal(data, &i.rules); err != nil {
			return nil, err
		}
		if i.rules == nil {
			return nil, errors.New("fault plan must be a JSON array")
		}
		for index := range i.rules {
			if !i.rules[index].valid() {
				return nil, fmt.Errorf("invalid fault plan rule %d", index+1)
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	name := fmt.Sprintf("myedit-trace-%d.txt", os.Getpid())
	i.trace, err = os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	return i, nil
}

func (r *rule) valid() bool {
	if r.When == "" {
		r.When = "before"
	}
	if r.Nth == 0 {
		r.Nth = 1
	}
	if r.Count == 0 {
		r.Count = 1
	}
	if r.Point == "" || (r.When != "before" && r.When != "after") || r.Nth < 1 || r.Count < 1 {
		return false
	}
	switch r.Action {
	case "fail", "lockwait", "checklimit":
		return r.Value > 0
	case "pause":
		return r.Ready != "" && r.Release != ""
	case "kill", "panic":
		return true
	default:
		return false
	}
}

func (i *Injector) match(v visit) (rule, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.seen[v]++
	n := i.seen[v]
	for _, r := range i.rules {
		switch r.Action {
		case "lockwait", "checklimit":
			if r.Action != v.limit {
				continue
			}
		default:
			if v.limit != "" {
				continue
			}
		}
		if v.point == r.Point && v.when == r.When && n >= r.Nth && n-r.Nth < r.Count {
			fmt.Fprintf(i.trace, "%d %s %s %d %s 0x%x\n", time.Since(i.start).Nanoseconds(), v.point, v.when, n, r.Action, r.Value)
			return r, true
		}
	}
	fmt.Fprintf(i.trace, "%d %s %s %d - 0\n", time.Since(i.start).Nanoseconds(), v.point, v.when, n)
	return rule{}, false
}

func (i *Injector) Hit(point, when string) error {
	r, ok := i.match(visit{point: point, when: when})
	if !ok {
		return nil
	}
	switch r.Action {
	case "fail":
		return syscall.Errno(r.Value)
	case "kill":
		kill()
	case "panic":
		panic("injected panic at " + point)
	case "pause":
		i.pause(r)
	}
	return nil
}

func (i *Injector) Limit(point, action string, fallback time.Duration) time.Duration {
	if r, ok := i.match(visit{point: point, when: "before", limit: action}); ok {
		return time.Duration(r.Value) * time.Millisecond
	}
	return fallback
}

func (i *Injector) Failure(stage int, code string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	fmt.Fprintf(i.trace, "%d failure %d %s\n", time.Since(i.start).Nanoseconds(), stage, code)
}

func (i *Injector) Close() { i.trace.Close() }

func (i *Injector) pause(r rule) {
	if err := os.WriteFile(r.Ready, nil, 0600); err != nil {
		panic(err)
	}
	maxWait := time.Duration(r.MaxWait) * time.Millisecond
	if maxWait == 0 {
		maxWait = 10 * time.Second
	}
	deadline := time.Now().Add(maxWait)
	for {
		if _, err := os.Stat(r.Release); err == nil {
			return
		} else if !errors.Is(err, fs.ErrNotExist) {
			panic(err)
		}
		if time.Now().After(deadline) {
			i.mu.Lock()
			fmt.Fprintf(i.trace, "%d %s pause-timeout\n", time.Since(i.start).Nanoseconds(), r.Point)
			i.mu.Unlock()
			kill()
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func kill() {
	process, err := os.FindProcess(os.Getpid())
	if err == nil {
		err = process.Kill()
	}
	if err != nil {
		panic(err)
	}
	select {}
}
