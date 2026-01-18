package mapper

import "go-fiber-library-app/controller/response"

func ResponseRootPagination(data interface{}, page, limit, total int) response.RootPaginationResponse {
	return response.RootPaginationResponse{
		Data:       data,
		Pagination: response.CalculatePagination(page, limit, int(total)),
	}
}
