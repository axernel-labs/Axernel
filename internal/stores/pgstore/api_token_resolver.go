package pgstore

import (
	"context"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type APITokenResolverSpec struct {
	SessionFactory db.SessionFactory
}

type apiTokenResolver struct {
	sessionFactory db.SessionFactory
}

func NewAPITokenResolver(spec APITokenResolverSpec) auth.APITokenResolver {
	return &apiTokenResolver{
		sessionFactory: spec.SessionFactory,
	}
}

func (r *apiTokenResolver) ActiveAPIToken(
	ctx context.Context, secretHash string, now time.Time,
) (*auth.ActiveAPIToken, error) {
	database := r.sessionFactory.New(ctx)
	var token models.APIToken
	err := database.Preload("ProjectScopes").
		Where("secret_hash = ? AND revoked_at IS NULL", secretHash).
		Where("expires_at IS NULL OR expires_at > ?", now).
		First(&token).Error
	if err != nil {
		return nil, translateDatabaseError("get active api token", err)
	}
	return &auth.ActiveAPIToken{
		ID:                 token.ID,
		OrgID:              token.OrgID,
		OwnerUserID:        token.OwnerUserID,
		ProjectIDs:         token.ScopedProjectIDs(),
		ProjectGrants:      token.ProjectGrants,
		OrganisationGrants: token.OrganisationGrants,
	}, nil
}
