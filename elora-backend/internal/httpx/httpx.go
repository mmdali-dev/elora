package httpx

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

const MaxPage = 1_000_000

var errInvalidPagination = errors.New("invalid pagination")

type Meta struct {
	Page        int   `json:"page" example:"1"`
	Limit       int   `json:"limit" example:"20"`
	Total       int64 `json:"total" example:"42"`
	TotalPages  int   `json:"total_pages" example:"3"`
	HasNext     bool  `json:"has_next" example:"true"`
	HasPrevious bool  `json:"has_previous" example:"false"`
}

type DataResponse struct {
	Data any `json:"data"`
}

type PaginatedResponse struct {
	Data any `json:"data"`
	Meta any `json:"meta"`
}

type ErrorBody struct {
	Code    string            `json:"code" example:"VALIDATION_ERROR"`
	Message string            `json:"message" example:"Invalid request."`
	Fields  map[string]string `json:"fields,omitempty"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

func NewMeta(page, limit int, total int64) Meta {
	if limit <= 0 {
		limit = 1
	}
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return Meta{
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1 && total > 0,
	}
}

func ParsePagination(pageRaw, limitRaw string) (int, int, *Error) {
	page, err := parsePositive(pageRaw, 1)
	if err != nil {
		return 0, 0, Field("page", "Page must be an integer between 1 and 1000000.")
	}
	limit, err := parsePositive(limitRaw, 20)
	if err != nil || limit > 100 {
		return 0, 0, Field("limit", "Limit must be an integer between 1 and 100.")
	}
	return page, limit, nil
}

func parsePositive(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 || v > MaxPage {
		return 0, errInvalidPagination
	}
	return v, nil
}

func Offset(page, limit int) int64 {
	if page <= 1 {
		return 0
	}
	p := int64(page - 1)
	l := int64(limit)
	if p > math.MaxInt64/l {
		return math.MaxInt64
	}
	return p * l
}

func OK(c fiber.Ctx, data any) error {
	return c.Status(http.StatusOK).JSON(DataResponse{Data: data})
}

func Created(c fiber.Ctx, data any) error {
	return c.Status(http.StatusCreated).JSON(DataResponse{Data: data})
}

func Paginated(c fiber.Ctx, data any, meta any) error {
	return c.Status(http.StatusOK).JSON(PaginatedResponse{Data: data, Meta: meta})
}

func NoContent(c fiber.Ctx) error {
	return c.SendStatus(http.StatusNoContent)
}

func Fail(c fiber.Ctx, err error) error {
	e := As(err)
	body := ErrorResponse{Error: ErrorBody{Code: e.Code, Message: e.Message, Fields: e.Fields}}
	return c.Status(e.Status).JSON(body)
}
