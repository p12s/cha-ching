package rest

import (
	"bytes"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Liveness
// @Summary     Live-health
// @Tags        Health
// @Description Check service live
// @ID          liveness
// @Accept      json
// @Produce     json
// @Success     200     {number} number
// @Failure     500     {object} map[string]string
// @Failure     default {object} map[string]string
// @Router      /health/liveness [get].
func (h *Handler) Liveness(c *gin.Context) {
	c.Status(http.StatusOK)
}

// Readiness
// @Summary     Ready-health
// @Tags        Health
// @Description Check service ready
// @ID          readiness
// @Accept      json
// @Produce     json
// @Success     200     {number} number
// @Failure     500     {object} map[string]string
// @Failure     default {object} map[string]string
// @Router      /health/readiness [get].
func (h *Handler) Readiness(c *gin.Context) {
	errs := h.ucPing.Pings()
	if errs != nil {
		var msg bytes.Buffer
		for _, v := range errs {
			msg.WriteString(v.Error())
		}
		newErrorResponse(c, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	c.Status(http.StatusOK)
}
