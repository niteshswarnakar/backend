package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type OpenAPIHandler struct {
	spec []byte
}

func NewOpenAPIHandler(spec []byte) *OpenAPIHandler {
	return &OpenAPIHandler{spec: spec}
}

func (h *OpenAPIHandler) GetOpenAPI(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return c.Blob(http.StatusOK, echo.MIMEApplicationJSON, h.spec)
}
