//go:build !myedit_fault

package fault

import "time"

type Injector struct{}

func Open() (*Injector, error)                                                     { return &Injector{}, nil }
func (*Injector) Hit(point, when string) error                                     { return nil }
func (*Injector) Limit(point, action string, fallback time.Duration) time.Duration { return fallback }
func (*Injector) Failure(stage int, code string)                                   {}
func (*Injector) Close()                                                           {}
