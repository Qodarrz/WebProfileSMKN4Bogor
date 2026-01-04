package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/helpers"
	"github.com/muhammadridwansurya/api-go/service"
)

type ContentBlogController struct {
	contentBlogService service.ContentBlogService
}

func InitContentBlogController(e *echo.Echo, svc service.ContentBlogService) {
	ctrl := &ContentBlogController{contentBlogService: svc}

	group := e.Group("/api/content-blogs")
	group.POST("", ctrl.Create)
	group.GET("", ctrl.FindAll)
	group.GET("/:id", ctrl.FindByID)
	group.PUT("/:id", ctrl.Update)
	group.DELETE("/:id", ctrl.Delete)
}

func (c *ContentBlogController) Create(ctx echo.Context) error {
	req := new(dto.CreateContentBlogRequest)
	if err := helpers.BindAndValidate(ctx, req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}

	blog, err := c.contentBlogService.Create(ctx.Request().Context(), req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}

	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "content blog created", blog))
}

func (c *ContentBlogController) Update(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	req := new(dto.UpdateContentBlogRequest)
	if err := ctx.Bind(req); err != nil {
		return ctx.JSON(http.StatusBadRequest, helpers.BasicResponse(false, err.Error()))
	}

	blog, err := c.contentBlogService.Update(ctx.Request().Context(), id, req)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}

	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "content blog updated", blog))
}

func (c *ContentBlogController) FindByID(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	blog, err := c.contentBlogService.FindByID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "content blog found", blog))
}

func (c *ContentBlogController) FindAll(ctx echo.Context) error {
	blogs, err := c.contentBlogService.FindAll(ctx.Request().Context())
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "content blogs list", blogs))
}

func (c *ContentBlogController) Delete(ctx echo.Context) error {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err := c.contentBlogService.Delete(ctx.Request().Context(), id); err != nil {
		return ctx.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, err.Error()))
	}
	return ctx.JSON(http.StatusOK, helpers.SuccessResponseWithData(true, "content blog deleted", nil))
}
