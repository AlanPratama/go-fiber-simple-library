package requestutil

import (
	"go-fiber-library-app/pkg/conv"
	responseutil "go-fiber-library-app/pkg/response-util"

	"github.com/gofiber/fiber/v2"
)

func GetParamUint(ctx *fiber.Ctx, key, message string) (uint, error) {
	valueParam := ctx.Params(key)

	if valueParam == "" {
		return 0, responseutil.BuildResponse(ctx, fiber.StatusBadRequest, message, nil)
	}

	return conv.StringToUint(valueParam), nil
}

func CheckPaginationRequest(page, limit *int, sortBy, sortOrder *string) {
	if *page <= 0 {
		*page = 1
	}

	if *limit <= 0 {
		*limit = 10
	}

	if *sortBy == "" {
		*sortBy = "created_at"
	}

	if *sortOrder == "" {
		*sortOrder = "desc"
	}
}
