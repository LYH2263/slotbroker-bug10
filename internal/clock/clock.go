package clock

import "time"

type Clock interface {
	Now() time.Time
	NewTicker(d time.Duration) Ticker
}

type Ticker interface {
	C() <-chan time.Time
	Stop()
}

type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }

func (System) NewTicker(d time.Duration) Ticker {
	return realTicker{t: time.NewTicker(d)}
}

type realTicker struct{ t *time.Ticker }

func (r realTicker) C() <-chan time.Time { return r.t.C }
func (r realTicker) Stop()               { r.t.Stop() }

type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T }

func (f Fixed) NewTicker(d time.Duration) Ticker {
	return noopTicker{}
}

type noopTicker struct{}

func (noopTicker) C() <-chan time.Time { return make(chan time.Time) }
func (noopTicker) Stop()               {}
