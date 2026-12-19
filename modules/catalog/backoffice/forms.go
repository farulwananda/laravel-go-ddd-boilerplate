package backoffice

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/modules/catalog/domain"
	"app/shared/rules"
)

type categoryForm struct {
	Name string `json:"name"`
}

func (f *categoryForm) Rules() validation.Rules {
	return validation.For(f, rules.Field(&f.Name, "nama", rules.Required, rules.MaxLength(255)))
}

type productForm struct {
	CategoryID  string                     `json:"category_id"`
	Name        string                     `json:"name"`
	Description *string                    `json:"description"`
	Price       int64                      `json:"price"`
	Stock       int                        `json:"stock"`
	IsActive    validation.Sometimes[bool] `json:"is_active"`
}

func (f *productForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.CategoryID, "kategori", rules.Required,
			model.Exists[domain.Category]("public_id").Message(rules.MessageExists)),
		rules.Field(&f.Name, "nama", rules.Required, rules.MaxLength(255)),
		rules.Field(&f.Description, "deskripsi"),
		rules.Field(&f.Price, "harga", rules.Required, rules.Min[int64](1)),
		rules.Field(&f.Stock, "stok", rules.Required, rules.Min(0)),
		rules.Field(&f.IsActive, "status aktif"),
	)
}
