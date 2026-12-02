package mocking

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

const write = "write"
const sleep = "sleep"

type SpyCountDownOper struct {
	Calls []string
}

// Implements Sleeper
func (s *SpyCountDownOper) Sleep() {
	s.Calls = append(s.Calls, sleep)
}

// Implements io.Writer
func (s *SpyCountDownOper) Write(p []byte) (n int, err error) {
	s.Calls = append(s.Calls, write)
	return
}

type SpyTime struct {
	sleepDuration time.Duration
}

func (s *SpyTime) setSleepDuration(duration time.Duration) {
	s.sleepDuration = duration
}

func TestCountdown(t *testing.T) {

	t.Run("sleep before every print", func(t *testing.T) {
		spy := &SpyCountDownOper{}
		Countdown(spy, spy)
		want := []string{
			write,
			sleep,
			write,
			sleep,
			write,
			sleep,
			write,
		}

		if !reflect.DeepEqual(want, spy.Calls) {
			t.Errorf("wanted calls %v got %v", want, spy.Calls)
		}
	})

	t.Run("should print what expected", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		spy := &SpyCountDownOper{}
		Countdown(buffer, spy)
		got := buffer.String()
		want := "3\n2\n1\nGo!"

		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
		if len(spy.Calls) != 3 {
			t.Errorf("not enough calls to sleeper, want 3 got %d", len(spy.Calls))
		}
	})

	t.Run("test custom sleet time", func(t *testing.T) {
		sleep := 1 * time.Second
		spy := &SpyTime{}
		sleeper := &CustomSleeper{sleep, spy.setSleepDuration}
		sleeper.Sleep()
		if spy.sleepDuration != sleep {
			t.Errorf("should have slept for %v but slept for %v", sleep, spy.sleepDuration)
		}
	})

}
