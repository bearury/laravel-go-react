package todo

import (
	"app/models"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Todo struct {
	Name       string    `json:"name"`
	Complete   bool      `json:"complete"`
	CompleteAt time.Time `json:"complete_at"`
}

func (f *Todo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(350)),
	)
}

func Show(r *web.Request) *web.Response {
	todos, err := model.Query[models.Todo]().
		Latest("created_at").Get(r)

	if err != nil {
		return web.Fail(err)
	}

	slog.Info("Todo form: ", "Form", todos)

	return inertia.Render("Todos", inertia.Props{
		"todos": todos,
	})
}

func Store(r *web.Request) *web.Response {

	form, err := r.Validate[Todo]()

	if err != nil {
		return web.Fail(err)
	}

	slog.Info("Todo form: ", "Form", form)

	todo := models.Todo{ID: uuid.NewString(), Name: form.Name, Complete: false}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/todos")
}
