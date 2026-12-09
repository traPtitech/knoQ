package router

import (
	"net/http"

	"github.com/gofrs/uuid"
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/knoQ/domain/filters"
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
	draftEventID, err := getPathDraftEventID(c)
	if err != nil {
		return notFound(err)
	}

	var req presentation.DraftEventReqUpdate
	if err := c.Bind(&req); err != nil {
		return badRequest(err, message(err.Error()))
	}
	params := presentation.ConvDraftEventReqUpdateTodomainWriteDraftEventParams(req)

	reqID := c.Get(userIDKey).(uuid.UUID)
	event, err := h.Service.UpdateDraftEvent(c.Request().Context(), reqID, draftEventID, params)
	if err != nil {
		return judgeErrorResponse(err)
	}

	return c.JSON(http.StatusCreated, presentation.ConvDomainDraftEventToDraftEventSchedulingResults(*event))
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
	userID, err := getRequestUserID(c)
	if err != nil {
		return notFound(err)
	}

	values := c.QueryParams()

	relationExpr := getUserRelationFilter(values, userID)

	durationExpr, err := getDurationFilter(values)
	if err != nil {
		return judgeErrorResponse(err)
	}

	reqID := c.Get(userIDKey).(uuid.UUID)
	combinedExpr := filters.AddAnd(relationExpr, durationExpr)

	draftEvents, err := h.Service.GetDraftEvents(c.Request().Context(), reqID, combinedExpr)
	if err != nil {
		return judgeErrorResponse(err)
	}
	draftEventsRes := presentation.ConvDomainDraftEventsToDraftEventsResElems(draftEvents)
	return c.JSON(http.StatusOK, draftEventsRes)
}

func (h *Handlers) HandleGetDraftEventsByUserID(c echo.Context) error {
	return nil
}
