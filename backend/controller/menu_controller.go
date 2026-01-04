package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	dto "github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/helpers"
	service "github.com/muhammadridwansurya/api-go/service"
)

type MenuController struct {
	svc service.MenuServiceInterface
}

func InitMenuController(e *echo.Echo, svc service.MenuServiceInterface) {
	ctrl := &MenuController{svc: svc}

	api := e.Group("/api/menu")
	api.POST("", ctrl.Create)
	api.GET("", ctrl.FindAll)
	api.GET("/:id", ctrl.FindByID)
	api.PUT("/:id", ctrl.Update)
	api.DELETE("/:id", ctrl.Delete)
}

func (c *MenuController) Create(ctx echo.Context) error {
	req := new(dto.CreateMenuRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.svc.Create(ctx.Request().Context(), req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu dibuat", data))
}

func (c *MenuController) Update(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	req := new(dto.UpdateMenuRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.svc.Update(ctx.Request().Context(), id, req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu diupdate", data))
}

func (c *MenuController) FindByID(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	data, err := c.svc.FindByID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu ditemukan", data))
}

func (c *MenuController) FindAll(ctx echo.Context) error {
	list, err := c.svc.FindAll(ctx.Request().Context())
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "daftar menu", list))
}

func (c *MenuController) Delete(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err := c.svc.Delete(ctx.Request().Context(), id); err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu dihapus", nil))
}
