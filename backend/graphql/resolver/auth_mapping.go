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

func graphUser(u service.UserView) *model.User {
	return &model.User{
		ID: graphID(u.ID), Email: u.Email, DisplayName: u.DisplayName,
		Phone: optionalString(u.Phone), Position: u.Position,
		HireDate: optionalString(u.HireDate), IsActive: u.IsActive,
		Role: u.Role, CreatedAt: u.CreatedAt,
	}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
