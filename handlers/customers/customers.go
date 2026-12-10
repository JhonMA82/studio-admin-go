
package customers

import (
	"database/sql"
	"errors"
	"strconv"

	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type form struct {
	Name    string `json:"name"`
	Email   string `json:"email" transform:"lowercase"`
	Company string `json:"company"`
	Status  string `json:"status"`
}

func (f *form) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Company, rule.Required, rule.Max(120)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "trial", "churned")),
	), nil
}

func Index(r *web.Request) *web.Response {
	records, err := model.Query[models.Customer]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if records == nil {
		records = []models.Customer{}
	}
	return inertia.Render("Reference/dashboard/customers", inertia.Props{"customers": records})
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, ok := positiveID(r)
	if !ok {
		return web.Abort(404)
	}
	return save(r, id)
}

func Destroy(r *web.Request) *web.Response {
	id, ok := positiveID(r)
	if !ok {
		return web.Abort(404)
	}
	customer, err := model.Query[models.Customer]().Find(r, id)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &customer); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Customer deleted.")
	return web.Back()
}

func save(r *web.Request, id int64) *web.Response {
	f, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	emailQuery := model.Query[models.Customer]().WhereEq("email", f.Email)
	if id > 0 {
		emailQuery = emailQuery.Where("id", "<>", id)
	}
	exists, err := emailQuery.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Fail(invalid("email", "A customer already uses this email."))
	}
	if id == 0 {
		customer := models.Customer{Name: f.Name, Email: f.Email, Company: f.Company, Status: f.Status}
		if err := model.Create(r, &customer); err != nil {
			return web.Fail(err)
		}
	} else {
		customer, err := model.Query[models.Customer]().Find(r, id)
		if errors.Is(err, sql.ErrNoRows) {
			return web.Abort(404)
		}
		if err != nil {
			return web.Fail(err)
		}
		customer.Name = f.Name
		customer.Email = f.Email
		customer.Company = f.Company
		customer.Status = f.Status
		if err := model.Save(r, &customer); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "status", "Customer saved.")
	return web.Back()
}

func positiveID(r *web.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func invalid(field, message string) error {
	var errs validation.Errors
	errs.Add(field, message)
	return &web.InputError{Fields: errs}
}
