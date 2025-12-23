package services

import (
	"context"

	"rekapin/internal/models"
	"rekapin/internal/repository"
)

type AuditService struct {
	repo repository.Repository
}

func NewAuditService(repo repository.Repository) AuditService {
	return AuditService{repo: repo}
}

func (a AuditService) Record(ctx context.Context, workspaceID, actorID, action, entityID, meta string) error {
	log := models.AuditLog{
		WorkspaceID: workspaceID,
		ActorID:     actorID,
		Action:      action,
		EntityID:    entityID,
		Meta:        meta,
	}
	return a.repo.CreateAuditLog(ctx, log)
}
