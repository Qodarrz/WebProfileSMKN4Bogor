package middlewares

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/muhammadridwansurya/api-go/helpers"
	"golang.org/x/time/rate"
)

type Middlewares struct {
	KeyApi echo.MiddlewareFunc
	JWT    echo.MiddlewareFunc
	DB     *sql.DB
}

func InitRateLimiterConfig() middleware.RateLimiterConfig {
	return middleware.RateLimiterConfig{
		Skipper: middleware.DefaultSkipper,
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Limit(10),
				Burst:     30,
				ExpiresIn: 3 * time.Minute,
			},
		),
		IdentifierExtractor: func(ctx echo.Context) (string, error) {
			return ctx.RealIP(), nil
		},
		ErrorHandler: func(ctx echo.Context, err error) error {
			return ctx.JSON(http.StatusForbidden, helpers.BasicResponse(
				false,
				"forbidden",
			))
		},
		DenyHandler: func(ctx echo.Context, identifier string, err error) error {
			return ctx.JSON(http.StatusTooManyRequests, helpers.BasicResponse(
				false,
				"terlalu banyak request",
			))
		},
	}
}

func AuthKeyMiddleware(apiKey string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("X-API-Key")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(
					false,
					"X-API-Key header missing",
				))
			}

			if authHeader != apiKey {
				return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(
					false,
					"Invalid API Key",
				))
			}

			return next(c)
		}
	}
}

func InitMiddlewares(db *sql.DB) *Middlewares {
	return &Middlewares{
		JWT: initJWTMiddleware(),
		DB:  db,
	}
}

func initJWTMiddleware() echo.MiddlewareFunc {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET environment variable not set")
	}

	return echojwt.WithConfig(echojwt.Config{
		SigningKey:  []byte(secret),
		TokenLookup: "header:Authorization",

		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return &helpers.JWTClaims{}
		},

		ErrorHandler: func(c echo.Context, err error) error {
			authHeader := c.Request().Header.Get("Authorization")
			_ = authHeader

			errorMsg := "Token error"
			switch {
			case errors.Is(err, jwt.ErrTokenMalformed):
				errorMsg = "Token format invalid"
			case errors.Is(err, jwt.ErrTokenExpired):
				errorMsg = "Token expired"
			case errors.Is(err, jwt.ErrTokenNotValidYet):
				errorMsg = "Token not yet valid"
			default:
				errorMsg = fmt.Sprintf("Token error: %v", err)
			}

			return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(
				false,
				errorMsg,
			))
		},

		ParseTokenFunc: func(c echo.Context, auth string) (interface{}, error) {
			if !strings.HasPrefix(auth, "Bearer ") {
				return nil, fmt.Errorf("missing Bearer prefix")
			}

			tokenStr := strings.TrimSpace(auth[len("Bearer "):])
			parts := strings.Split(tokenStr, ".")
			if len(parts) != 3 {
				return nil, jwt.ErrTokenMalformed
			}

			return jwt.ParseWithClaims(tokenStr, &helpers.JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(secret), nil
			})
		},
	})
}

func (m *Middlewares) RoleMiddleware(allowedRoles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := helpers.GetUserClaims(c)
			if claims == nil {
				return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(
					false,
					"invalid or missing token",
				))
			}

			var roleName string
			query := `
                SELECT ul.user_level_name
                FROM user_role ur
                JOIN user_level ul ON ul.id = ur.user_level_id
                WHERE ur.user_id = $1
                LIMIT 1
            `
			err := m.DB.QueryRow(query, claims.UserID).Scan(&roleName)
			if err != nil {
				if err == sql.ErrNoRows {
					return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "role not found for user"))
				}
				fmt.Printf("DB error: %v\n", err)
				return c.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, "database error"))
			}

			if roleName == "Super Administrator" {
				return next(c)
			}

			for _, allowed := range allowedRoles {
				if roleName == allowed {
					return next(c)
				}
			}

			return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "access denied: insufficient privileges"))
		}
	}
}

func (m *Middlewares) AccessMiddlewareFromHeader(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		claims := helpers.GetUserClaims(c)
		if claims == nil {
			return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(false, "invalid or missing token"))
		}

		menuCode := c.Request().Header.Get("X-Menu-Code")
		if menuCode == "" {
			return c.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "X-Menu-Code header is required"))
		}

		var action string
		switch c.Request().Method {
		case http.MethodGet:
			action = "view"
		case http.MethodPost:
			action = "create"
		case http.MethodPut, http.MethodPatch:
			action = "update"
		case http.MethodDelete:
			action = "delete"
		default:
			return c.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "unsupported method"))
		}

		return m.AccessMiddleware(action)(next)(c)
	}
}

func (m *Middlewares) AccessMiddleware(requiredAction string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := helpers.GetUserClaims(c)
			if claims == nil {
				return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(false, "invalid or missing token"))
			}

			menuCode := c.Request().Header.Get("X-Menu-Code")
			if menuCode == "" {
				return c.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "menu_code is required"))
			}

			var userLevelID string
			var roleName string
			query := `
   SELECT ul.id, ul.user_level_name
   FROM user_role ur
   JOIN user_level ul ON ul.id = ur.user_level_id
   WHERE ur.user_id = $1
   LIMIT 1
`
			err := m.DB.QueryRow(query, claims.UserID).Scan(&userLevelID, &roleName)

			if err != nil {
				log.Printf("DB error: %v", err)
				if err == sql.ErrNoRows {
					return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "role not found for user"))
				}
				return c.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, "database error"))
			}

			if roleName == "Super Administrator" {
				return next(c)
			}

			var roleView, roleCreate, roleUpdate, roleDelete bool
			queryMenu := `
                SELECT mr.role_view, mr.role_create, mr.role_update, mr.role_delete
                FROM menu_role mr
                JOIN menu m ON m.id = mr.menu_id
                WHERE mr.user_level_id = $1 AND m.menu_code = $2 AND mr.status = TRUE
                LIMIT 1
            `
			err = m.DB.QueryRow(queryMenu, userLevelID, menuCode).Scan(&roleView, &roleCreate, &roleUpdate, &roleDelete)
			if err != nil {
				if err == sql.ErrNoRows {
					return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "access denied: no permission for this menu"))
				}
				return c.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, "database error"))
			}

			var hasAccess bool
			switch requiredAction {
			case "view":
				hasAccess = roleView
			case "create":
				hasAccess = roleCreate
			case "update":
				hasAccess = roleUpdate
			case "delete":
				hasAccess = roleDelete
			default:
				return c.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "invalid action"))
			}

			if !hasAccess {
				return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "access denied: insufficient privileges"))
			}

			return next(c)
		}
	}
}

func (m *Middlewares) AccessMiddlewareByPath(requiredAction string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := helpers.GetUserClaims(c)
			if claims == nil {
				return c.JSON(http.StatusUnauthorized, helpers.BasicResponse(false, "invalid or missing token"))
			}

			reqPath := c.Request().URL.Path

			var userLevelID, roleName string
			query := `
				SELECT ul.id, ul.user_level_name
				FROM user_role ur
				JOIN user_level ul ON ul.id = ur.user_level_id
				WHERE ur.user_id = $1
				LIMIT 1
			`
			err := m.DB.QueryRow(query, claims.UserID).Scan(&userLevelID, &roleName)
			if err != nil {
				if err == sql.ErrNoRows {
					return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "role not found for user"))
				}
				return c.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, "database error"))
			}

			if roleName == "Super Administrator" {
				return next(c)
			}

			var roleView, roleCreate, roleUpdate, roleDelete bool
			queryMenu := `
				SELECT mr.role_view, mr.role_create, mr.role_update, mr.role_delete
				FROM menu_role mr
				JOIN menu m ON m.id = mr.menu_id
				WHERE mr.user_level_id = $1 AND m.menu_url = $2 AND mr.status = TRUE
				LIMIT 1
			`
			err = m.DB.QueryRow(queryMenu, userLevelID, reqPath).Scan(&roleView, &roleCreate, &roleUpdate, &roleDelete)
			if err != nil {
				if err == sql.ErrNoRows {
					return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "access denied: no permission for this path"))
				}
				return c.JSON(http.StatusInternalServerError, helpers.BasicResponse(false, "database error"))
			}

			var hasAccess bool
			switch requiredAction {
			case "view":
				hasAccess = roleView
			case "create":
				hasAccess = roleCreate
			case "update":
				hasAccess = roleUpdate
			case "delete":
				hasAccess = roleDelete
			default:
				return c.JSON(http.StatusBadRequest, helpers.BasicResponse(false, "invalid action"))
			}

			if !hasAccess {
				return c.JSON(http.StatusForbidden, helpers.BasicResponse(false, "access denied: insufficient privileges"))
			}

			return next(c)
		}
	}
}
