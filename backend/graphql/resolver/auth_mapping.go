package resolver

import (
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func viewer(v service.Viewer) *model.Viewer {
	roles := v.Roles
	if roles == nil {
		roles = []string{}
	}
	return &model.Viewer{
		ID:          graphID(v.ID),
		Email:       v.Email,
		DisplayName: v.DisplayName,
		Roles:       roles,
	}
}

// authPayload maps a service TokenPair to the GraphQL AuthPayload.

func authPayload(pair service.TokenPair) *model.AuthPayload {
	return &model.AuthPayload{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int32(pair.ExpiresIn),
	}
}
