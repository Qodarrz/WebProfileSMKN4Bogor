package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/helpers"
	mw "github.com/muhammadridwansurya/api-go/middlewares"
	service "github.com/muhammadridwansurya/api-go/service"
)

type RolesController struct {
	rolesService service.RolesServiceInterface
}

func InitRolesController(e *echo.Echo, s service.RolesServiceInterface, m mw.Middlewares) {
	ctrl := &RolesController{rolesService: s}

	r := e.Group("/api/roles", m.JWT)
	r.GET("", ctrl.GetRoles)
	r.GET("/:role_id", ctrl.GetRoleByID)
	r.POST("", ctrl.CreateRole)
	r.PUT("/:role_id", ctrl.UpdateRole)
	r.DELETE("/:role_id", ctrl.DeleteRole)
}

func (c *RolesController) GetRoles(ctx echo.Context) error {
	data, err := c.rolesService.GetDaftarRoles(ctx.Request().Context())
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "data ditemukan", data))
}

func (c *RolesController) GetRoleByID(ctx echo.Context) error {
	id := ctx.Param("role_id")
	if id == "" {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "ID tidak valid"))
	}
	data, err := c.rolesService.GetRoleByID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "data ditemukan", data))
}

func (c *RolesController) CreateRole(ctx echo.Context) error {
	req := new(dto.RoleRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		if vErr, ok := err.(*helpers.ValidationError); ok {
			return ctx.JSON(http.StatusBadRequest, helpers.ErrorResponseRequest(false, vErr.Message, vErr.Errors))
		}
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.rolesService.CreateRole(ctx.Request().Context(), req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusCreated, helpers.SuccessResponseWithData(true, "berhasil membuat data", data))
}

func (c *RolesController) UpdateRole(ctx echo.Context) error {
	id := ctx.Param("role_id")
	if id == "" {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "ID tidak valid"))
	}
	req := new(dto.RoleRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		if vErr, ok := err.(*helpers.ValidationError); ok {
			return ctx.JSON(http.StatusBadRequest, helpers.ErrorResponseRequest(false, vErr.Message, vErr.Errors))
		}
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.rolesService.UpdateRole(ctx.Request().Context(), id, req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "berhasil mengubah data", data))
}

func (c *RolesController) DeleteRole(ctx echo.Context) error {
	id := ctx.Param("role_id")
	if id == "" {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "ID tidak valid"))
	}
	data, err := c.rolesService.DeleteRole(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "berhasil menghapus data", data))
}
