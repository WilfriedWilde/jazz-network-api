package mailer

import (
	"context"
	"errors"
	"fmt"
	"jazz-network-api/model"
	"log"
	"math/rand/v2"
	"sync/atomic"
	"time"
)

type FakeSender struct {
	Delay           time.Duration
	TempRateFailure float64
	PermRateFailure float64
	counter         atomic.Int64
}

func (s *FakeSender) Send(ctx context.Context, m model.Message) (string, error) {
	select {
	case <-time.After(s.Delay):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	r := rand.Float64()

	switch {
	case r < s.PermRateFailure:
		return "", model.PermanentError{Err: errors.New("fake: mailbox does not exist")}
	case r < s.PermRateFailure+s.TempRateFailure:
		return "", model.TemporaryError{Err: errors.New("fake: try again later")}
	}

	id := fmt.Sprintf("fake-%d", s.counter.Add(1))
	log.Printf("fake send to %s: %q (%s)", m.To, m.Subject, id)

	return id, nil
}
