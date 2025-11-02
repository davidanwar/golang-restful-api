package main

import (
	"database/sql"
	"net/http"
	"programmerzamannow/belajar-golang-restful-api/app"
	"programmerzamannow/belajar-golang-restful-api/controller"
	"programmerzamannow/belajar-golang-restful-api/helper"
	"programmerzamannow/belajar-golang-restful-api/middleware"
	"programmerzamannow/belajar-golang-restful-api/repository"
	"programmerzamannow/belajar-golang-restful-api/service"

	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	"github.com/samber/do/v2"
)

func main() {

	injector := do.New()

	do.Provide(injector, func(i do.Injector) (*sql.DB, error) {
		return app.NewDB(), nil
	})

	do.Provide(injector, func(i do.Injector) (*validator.Validate, error) {
		return validator.New(), nil
	})

	do.Provide(injector, repository.NewCategoryRepository)
	do.Provide(injector, service.NewCategoryService)
	do.Provide(injector, controller.NewCategoryController)

	controller := do.MustInvoke[*controller.CategoryControllerImpl](injector)
	router := app.NewRouter(controller)

	server := http.Server{
		Addr:    "localhost:3000",
		Handler: middleware.NewAuthMiddleware(router),
	}

	err := server.ListenAndServe()
	helper.PanicIfError(err)
}
