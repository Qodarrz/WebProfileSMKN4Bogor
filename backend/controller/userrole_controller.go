package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/helpers"
	mw "github.com/muhammadridwansurya/api-go/middlewares"
	service "github.com/muhammadridwansurya/api-go/service"
)

type UserRoleController struct {
	userRoleService service.UserRoleServiceInterface
}

func InitUserRoleController(e *echo.Echo, s service.UserRoleServiceInterface, m mw.Middlewares) {
	ctrl := &UserRoleController{userRoleService: s}

	r := e.Group("/api/userroles", m.JWT)
	r.Use(m.AccessMiddlewareFromHeader) // semua route di group ini pakai middleware dinamis
	r.GET("", ctrl.GetUserRoles)
	r.GET("/:user_role_id", ctrl.GetUserRoleByID)
	r.POST("", ctrl.CreateUserRole)
	r.PUT("/:user_role_id", ctrl.UpdateUserRole)
	r.DELETE("/:user_role_id", ctrl.DeleteUserRole)

}

func (c *UserRoleController) GetUserRoles(ctx echo.Context) error {
	data, err := c.userRoleService.GetDaftarUserRoles(ctx.Request().Context())
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "data ditemukan", data))
}

func (c *UserRoleController) GetUserRoleByID(ctx echo.Context) error {
	id := ctx.Param("user_role_id")
	if id == "" {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "ID tidak valid"))
	}
	data, err := c.userRoleService.GetUserRoleByID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "data ditemukan", data))
}

func (c *UserRoleController) CreateUserRole(ctx echo.Context) error {
	req := new(dto.UserRoleRequest)

	// Bind & debug sebelum validasi
	if err := ctx.Bind(req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "Gagal bind: "+err.Error()))
	}
	// DEBUG: lihat isi struct setelah bind
	ctx.Logger().Infof("DEBUG setelah bind: %+v", req)

	if err := ctx.Validate(req); err != nil {
		// DEBUG: log error validasi
		ctx.Logger().Errorf("DEBUG error validasi: %v", err)
		if vErr, ok := err.(*helpers.ValidationError); ok {
			return ctx.JSON(http.StatusBadRequest, helpers.ErrorResponseRequest(false, vErr.Message, vErr.Errors))
		}
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}

	data, err := c.userRoleService.CreateUserRole(ctx.Request().Context(), req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusCreated, helpers.SuccessResponseWithData(true, "berhasil membuat data", data))
}

func (c *UserRoleController) UpdateUserRole(ctx echo.Context) error {
	id := ctx.Param("user_role_id")
	if id == "" {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "ID tidak valid"))
	}
	req := new(dto.UserRoleRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		if vErr, ok := err.(*helpers.ValidationError); ok {
			return ctx.JSON(http.StatusBadRequest, helpers.ErrorResponseRequest(false, vErr.Message, vErr.Errors))
		}
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}
	data, err := c.userRoleService.UpdateUserRole(ctx.Request().Context(), id, req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "berhasil mengubah data", data))
}

func (c *UserRoleController) DeleteUserRole(ctx echo.Context) error {
	id := ctx.Param("user_role_id")
	if id == "" {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "ID tidak valid"))
	}
	data, err := c.userRoleService.DeleteUserRole(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "berhasil menghapus data", data))
}
