package resolver

import (
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
)

func graphLoginScreenImage(image db.LoginScreenImage) *model.LoginScreenImage {
	return &model.LoginScreenImage{
		ID:        graphID(image.ID),
		ImageURL:  image.ImageUrl,
		AltText:   image.AltText,
		IsActive: image.IsActive,
		CreatedAt: image.CreatedAt,
	}
}
