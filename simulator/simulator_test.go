package simulator

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/EnAccess/OpenPAYGO-go/token"
)

const (
	sampleKey          = "bc41ec9530f6dac86b1a29ab82edc5fb"
	sampleStartingCode = 516959010
)

type clock struct{ t time.Time }

func newClock() *clock                { return &clock{time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)} }
func (c *clock) now() time.Time       { return c.t }
func (c *clock) wait(d time.Duration) { c.t = c.t.Add(d) }

func mustParseKey(t *testing.T, s string) token.Key {
	t.Helper()
	k, err := token.ParseKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

type scenarioHeader struct {
	TestDescription string `json:"test_description"`
	TestParameters  struct {
		StartingCount int `json:"starting_count"`
	} `json:"test_parameters"`
	TokenParameters struct {
		StartingCode       uint32 `json:"starting_code"`
		Key                string `json:"key"`
		RestrictedDigitSet bool   `json:"restricted_digit_set"`
		ExtendedToken      bool   `json:"extended_token"`
		TimeDivider        int    `json:"time_divider"`
	} `json:"token_parameters"`
}

type scenarioLine struct {
	Description           string   `json:"description"`
	Token                 string   `json:"token"`
	ExpectedResult        string   `json:"expected_result"`
	MaxRuntimeSeconds     float64  `json:"max_runtime_seconds"`
	WaitHours             *float64 `json:"wait_hours"`
	ExpectedCount         int      `json:"expected_count"`
	ExpectedDaysRemaining *float64 `json:"expected_days_remaining"`
}

func result(err error) string {
	switch {
	case err == nil:
		return "ACCEPTED"
	case errors.Is(err, token.ErrAlreadyUsed):
		return "ALREADY_USED"
	case errors.Is(err, token.ErrInvalid):
		return "INVALID"
	}
	return err.Error()
}

// Each test_scenario_*.json file is an array: a header, then the lines to apply in
// order. See token/testdata/README.md for the format.
func TestScenarios(t *testing.T) {
	files, err := filepath.Glob("../token/testdata/test_scenario_*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no scenario files")
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var rows []json.RawMessage
			if err := json.Unmarshal(data, &rows); err != nil {
				t.Fatal(err)
			}
			var header scenarioHeader
			if err := json.Unmarshal(rows[0], &header); err != nil {
				t.Fatal(err)
			}
			tp := header.TokenParameters
			c := newClock()
			d := &Device{
				Config: token.Config{
					Key:                mustParseKey(t, tp.Key),
					StartingCode:       tp.StartingCode,
					RestrictedDigitSet: tp.RestrictedDigitSet,
					ValueDivider:       tp.TimeDivider,
				},
				Count: header.TestParameters.StartingCount,
				Now:   c.now,
			}
			for i, row := range rows[1:] {
				var line scenarioLine
				if err := json.Unmarshal(row, &line); err != nil {
					t.Fatal(err)
				}
				msg := func(format string, args ...any) {
					t.Errorf("line %d (%s): "+format, append([]any{i + 2, line.Description}, args...)...)
				}
				if line.WaitHours != nil {
					c.wait(time.Duration(*line.WaitHours * float64(time.Hour)))
				} else {
					start := time.Now()
					_, err := d.Enter(line.Token)
					runtime := time.Since(start)
					if got := result(err); got != line.ExpectedResult {
						msg("got %s, want %s", got, line.ExpectedResult)
					}
					if line.MaxRuntimeSeconds > 0 && runtime.Seconds() > line.MaxRuntimeSeconds {
						msg("took %v, want at most %vs", runtime, line.MaxRuntimeSeconds)
					}
				}
				if d.Count != line.ExpectedCount {
					msg("count %d, want %d", d.Count, line.ExpectedCount)
				}
				wantDays := math.Inf(1)
				if line.ExpectedDaysRemaining != nil {
					wantDays = *line.ExpectedDaysRemaining
				}
				if got := d.DaysRemaining(); got != wantDays {
					msg("%v days remaining, want %v", got, wantDays)
				}
			}
		})
	}
}

// sim is a server and a device sharing a config and a clock.
type sim struct {
	t      *testing.T
	clock  *clock
	server *Server
	device *Device
}

func (s *sim) issue(typ token.Type, days float64) string {
	s.t.Helper()
	tok, err := s.server.Issue(typ, days)
	if err != nil {
		s.t.Fatal(err)
	}
	return tok.Code
}

func (s *sim) enter(code string, want error) {
	s.t.Helper()
	if _, err := s.device.Enter(code); !errors.Is(err, want) {
		s.t.Fatalf("Enter(%s) at count %d: %v, want %v", code, s.device.Count, err, want)
	}
}

func (s *sim) want(count int, days float64) {
	s.t.Helper()
	d := s.device
	if d.Count != count || d.DaysRemaining() != days || d.Active() != (days > 0) {
		s.t.Fatalf("count %d, %v days, active %v; want count %d, %v days", d.Count, d.DaysRemaining(), d.Active(), count, days)
	}
}

// typo changes the first digit of code to another valid digit.
func typo(code string) string {
	b := []byte(code)
	switch b[0] {
	case '4':
		b[0] = '1'
	case '9':
		b[0] = '0'
	default:
		b[0]++
	}
	return string(b)
}

func TestSimulatorScenarios(t *testing.T) {
	const day = 24 * time.Hour
	scenarios := []struct {
		name string
		// Extended tokens have no DisablePAYG or CounterSync values.
		standardOnly bool
		run          func(s *sim)
	}{
		{name: "add time in order", run: func(s *sim) {
			for range 3 {
				s.enter(s.issue(token.AddTime, 5), nil)
			}
			s.want(6, 15)
		}},
		{name: "older unused AddTime accepted, replay rejected", run: func(s *sim) {
			first := s.issue(token.AddTime, 1)
			s.enter(s.issue(token.AddTime, 2), nil)
			s.enter(first, nil)
			s.enter(first, token.ErrAlreadyUsed)
			s.want(4, 3)
		}},
		{name: "SetTime invalidates older AddTime", run: func(s *sim) {
			add := s.issue(token.AddTime, 10)
			set := s.issue(token.SetTime, 2)
			s.enter(set, nil)
			s.enter(add, token.ErrAlreadyUsed)
			s.enter(set, token.ErrAlreadyUsed)
			s.want(3, 2)
		}},
		{name: "too far ahead", run: func(s *sim) {
			for range 40 {
				s.issue(token.AddTime, 1)
			}
			s.enter(s.issue(token.AddTime, 1), token.ErrInvalid)
			s.want(0, 0)
		}},
		{name: "lost tokens, only the last entered", run: func(s *sim) {
			for range 10 {
				s.issue(token.AddTime, 1)
			}
			s.enter(s.issue(token.SetTime, 4), nil)
			s.want(21, 4)
		}},
		{name: "out of order", run: func(s *sim) {
			codes := []string{s.issue(token.AddTime, 1), s.issue(token.AddTime, 2), s.issue(token.AddTime, 4)}
			for _, i := range []int{2, 0, 1} {
				s.enter(codes[i], nil)
			}
			s.want(6, 7)
		}},
		{name: "typos change nothing", run: func(s *sim) {
			code := s.issue(token.AddTime, 3)
			for _, bad := range []string{typo(code), code[1:], code + "1", ""} {
				s.enter(bad, token.ErrInvalid)
			}
			s.want(0, 0)
			s.enter(code, nil)
			s.want(2, 3)
		}},
		{name: "time runs out", run: func(s *sim) {
			s.enter(s.issue(token.AddTime, 2), nil)
			s.clock.wait(36 * time.Hour)
			s.want(2, 0.5)
			s.clock.wait(3 * day)
			s.want(2, 0)
			s.enter(s.issue(token.AddTime, 1), nil)
			s.want(4, 1)
		}},
		{name: "used counts stay bounded", run: func(s *sim) {
			for range 300 {
				s.enter(s.issue(token.AddTime, 1), nil)
				if n := len(s.device.UsedCounts); n > 17 {
					s.t.Fatalf("%d used counts", n)
				}
			}
			s.want(600, 300)
		}},
		{name: "DisablePAYG, then AddTime and SetTime", standardOnly: true, run: func(s *sim) {
			add := s.issue(token.AddTime, 1)
			s.enter(s.issue(token.DisablePAYG, 0), nil)
			s.enter(add, token.ErrAlreadyUsed)
			s.clock.wait(100 * day)
			s.enter(s.issue(token.AddTime, 5), nil)
			s.want(4, math.Inf(1))
			s.enter(s.issue(token.SetTime, 5), nil)
			s.want(5, 5)
		}},
		{name: "CounterSync resyncs a device that fell behind", standardOnly: true, run: func(s *sim) {
			for range 40 {
				s.issue(token.AddTime, 1)
			}
			s.enter(s.issue(token.AddTime, 2), token.ErrInvalid)
			s.enter(s.issue(token.CounterSync, 0), nil)
			s.want(83, 0)
			s.enter(s.issue(token.AddTime, 2), nil)
			s.want(84, 2)
		}},
	}
	configs := map[string]token.Config{
		"standard":   {},
		"restricted": {RestrictedDigitSet: true},
		"extended":   {Extended: true},
	}
	for name, cfg := range configs {
		cfg.Key = mustParseKey(t, sampleKey)
		cfg.StartingCode = sampleStartingCode
		for _, sc := range scenarios {
			if sc.standardOnly && cfg.Extended {
				continue
			}
			t.Run(name+"/"+sc.name, func(t *testing.T) {
				c := newClock()
				sc.run(&sim{t: t, clock: c, server: &Server{Config: cfg}, device: &Device{Config: cfg, Now: c.now}})
			})
		}
	}
}
