package router

import (
	"net/http"

	"github.com/gofrs/uuid"
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/knoQ/router/presentation"
)

func (h *Handlers) HandlePostDraftEvent(c echo.Context) error {
	return nil
}

func (h *Handlers) HandleGetDraftEvent(c echo.Context) error {
	draftEventID, err := getPathDraftEventID(c)
	if err != nil {
		return notFound(err)
	}

	draftEvent, err := h.Service.GetDraftEvent(c.Request().Context(), draftEventID)
	if err != nil {
		return judgeErrorResponse(err)
	}
	return c.JSON(http.StatusOK, presentation.ConvdomainDraftEventToDraftEventRes(*draftEvent))
}

func (h *Handlers) HandleUpdateDraftEvent(c echo.Context) error {
	return nil
}

func (h *Handlers) HandleDeleteDraftEvent(c echo.Context) error {
	draftEventID, err := getPathDraftEventID(c)
	if err != nil {
		return notFound(err)
	}

	reqID := c.Get(userIDKey).(uuid.UUID)
	if err = h.Service.DeleteDraftEvent(c.Request().Context(), reqID, draftEventID); err != nil {
		return internalServerError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handlers) HandleGetDraftEventResults(c echo.Context) error {
	return nil
}

func (h *Handlers) HandleGetMeDraftEvents(c echo.Context) error {
	return nil
}

func (h *Handlers) HandleGetDraftEventsByUserID(c echo.Context) error {
	return nil
}
