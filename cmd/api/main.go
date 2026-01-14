package main

import (
	"fmt"
	"log"

	"backend-service/config"
	"backend-service/docs"
	"backend-service/internal/api/controllers"
	"backend-service/internal/application/usecase"
	"backend-service/internal/infrastructure/database"
	"backend-service/internal/infrastructure/repositories"
	"backend-service/pkg/utilities/logger"
	"backend-service/pkg/utilities/middlewares"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @contact.name				บริษัท มัลติ อินโนเวชั่น เอนยิเนียริ่ง จำกัด
// @contact.url				https://multiinno.com/
// @contact.email				akekapon.s@multiinno.com
//
// @title						Go
// @version					v1
// @description				Go API document
//
// @securityDefinitions.apikey X-API-Key
// @in                         header
// @name                       X-API-Key
func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	conf := config.GetAppconfig()
	logger := logger.GetLogger()

	docs.SwaggerInfo.BasePath = "/" + conf.Basepath

	e := echo.New()

	e.HTTPErrorHandler = middlewares.CustomHTTPErrorHandler(logger)
	e.Use(middlewares.RequestResponseLogger(logger))

	dbClient := database.ConnectDB(conf.Client)

	repo := repositories.New(dbClient)
	usecase := usecase.New(repo)

	if conf.Env == "sit" || conf.Env == "uat" {
		e.GET("/swagger/*", echoSwagger.WrapHandler)
	}

	// Add the logging middleware
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			logger.Info("Request path: ", req.URL.Path)
			return next(c)
		}
	})

	apiKey := conf.ApiKey
	e.Use(middlewares.APIKeyMiddleware(apiKey))
	controllers.InitController(e, usecase)

	// Log the routes
	for _, route := range e.Routes() {
		logger.Info(fmt.Sprintf("Method: %s, Path: %s", route.Method, route.Path))
	}

	e.Logger.Fatal(e.Start(":" + conf.Port))
}
