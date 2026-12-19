package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/modules/catalog/domain"
)

var Category = factory.New(func(fake *factory.Faker) domain.Category {
	return domain.Category{Name: titleCase(fake.Unique().Word() + " " + fake.Word())}
})

var Product = factory.New(func(fake *factory.Faker) domain.Product {
	return domain.Product{
		Name:        titleCase(fake.Unique().Word() + " " + fake.Words(2)),
		Description: new(fake.Sentence()),
		Price:       int64(fake.Number(10, 500)) * 1000,
		Stock:       fake.Number(5, 50),
		IsActive:    true,
	}
}).For(Category)

func Inactive(_ *factory.Faker, product *domain.Product) {
	product.IsActive = false
}

func titleCase(words string) string {
	fields := strings.Fields(words)
	for i, field := range fields {
		fields[i] = strings.ToUpper(field[:1]) + field[1:]
	}

	return strings.Join(fields, " ")
}
