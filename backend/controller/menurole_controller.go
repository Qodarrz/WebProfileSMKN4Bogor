package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	dto "github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/helpers"
	"github.com/muhammadridwansurya/api-go/middlewares"
	service "github.com/muhammadridwansurya/api-go/service"
)

type MenuRoleController struct {
	svc service.MenuRoleServiceInterface
}

func InitMenuRoleController(e *echo.Echo, svc service.MenuRoleServiceInterface, mw middlewares.Middlewares) {
	ctrl := &MenuRoleController{svc: svc}

	api := e.Group("/api/menu-role", mw.JWT) // pasang middleware
	api.POST("", ctrl.Create)
	api.GET("", ctrl.FindAll)
	api.GET("/:id", ctrl.FindByID)
	api.PUT("/:id", ctrl.Update)
	api.DELETE("/:id", ctrl.Delete)
}

func (c *MenuRoleController) Create(ctx echo.Context) error {
	req := new(dto.CreateMenuRoleRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.svc.Create(ctx.Request().Context(), req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu role dibuat", data))
}

func (c *MenuRoleController) Update(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	req := new(dto.UpdateMenuRoleRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.svc.Update(ctx.Request().Context(), id, req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu role diupdate", data))
}

func (c *MenuRoleController) FindByID(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	data, err := c.svc.FindByID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu role ditemukan", data))
}

func (c *MenuRoleController) FindAll(ctx echo.Context) error {
	list, err := c.svc.FindAll(ctx.Request().Context())
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "daftar menu role", list))
}

func (c *MenuRoleController) Delete(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err := c.svc.Delete(ctx.Request().Context(), id); err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "menu role dihapus", nil))
}
