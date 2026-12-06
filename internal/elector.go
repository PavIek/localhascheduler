package internal

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/pavIek/localleaderelection"
	"github.com/pavIek/localmongoleasestore"
	"go.mongodb.org/mongo-driver/mongo"
)

func NewElector(db *mongo.Database) (*Elector, error) {
	identity := os.Getenv("HOSTNAME")
	if identity == "" {
		identity = uuid.New().String()
	}
	s, err := localmongoleasestore.NewStore(localmongoleasestore.Args{
		LeaseCollection: db.Collection("leases"),
		LeaseKey:        "lease-key",
	})
	if err != nil {
		return nil, err
	}
	el, err := localleaderelection.NewElector(localleaderelection.ElectorConfig{
		LeaseDuration:   3 * time.Second,
		RetryPeriod:     300 * time.Millisecond,
		LeaseStore:      s,
		CandidateID:     identity,
		ReleaseOnCancel: true,
		OnStartedLeading: func(candidateIdentity string) {
			slog.Info("Started leading", "candidate", candidateIdentity)
		},
		OnStoppedLeading: func(candidateIndentity string) {
			slog.Info("Stopped leading", "candidate", candidateIndentity)
		},
	})
	if err != nil {
		return nil, err
	}
	return &Elector{elector: el}, nil
}

type Elector struct {
	elector *localleaderelection.Elector
}

func (el *Elector) Run(ctx context.Context) <-chan struct{} {
	return el.elector.Run(ctx)
}

func (el *Elector) IsLeader(ctx context.Context) error {
	if el.elector.IsLeader() {
		return nil
	}
	return errors.New("not a leader")
}
