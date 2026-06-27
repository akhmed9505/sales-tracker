package render_handler

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

type HandlerRender interface {
	Home(w http.ResponseWriter)
}

type Handler struct {
	handlerRender HandlerRender
}

func NewHandler(handlerRender HandlerRender) *Handler {
	return &Handler{
		handlerRender: handlerRender,
	}
}

func (h *Handler) HomeHandler(c *ginext.Context) {
	h.handlerRender.Home(c.Writer)
}
