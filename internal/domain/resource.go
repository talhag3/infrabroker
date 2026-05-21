package domain

import "context"

type Resource struct {
	ID            string
	InstanceID    string
	ServiceID     string
	PlanID        string
	Spec          map[string]interface{}
	Status        string
	GeneratedCfg  string
	LastOperation string
}

// ResourceRepository is the interface that the infra layer MUST implement.
type ResourceRepository interface {
	Create(ctx context.Context, r *Resource) error
	GetByInstanceID(ctx context.Context, instanceID string) (*Resource, error)
	UpdateStatus(ctx context.Context, instanceID, status, opDesc string) error
}
