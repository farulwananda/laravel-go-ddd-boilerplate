package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/database/factories"
	"app/modules/catalog/domain"
)

// catalog seeds a small demo catalog.
func catalog(ctx context.Context) error {
	type item struct {
		name  string
		price int64
	}
	catalog := []struct {
		category string
		products []item
	}{
		{"Kopi", []item{{"Kopi Gayo 250g", 85000}, {"Kopi Toraja 250g", 90000}, {"Kopi Kintamani 250g", 80000}}},
		{"Teh", []item{{"Teh Hijau Premium", 45000}, {"Teh Melati", 25000}}},
		{"Camilan", []item{{"Keripik Singkong Balado", 18000}, {"Kacang Mete Panggang", 65000}}},
	}

	for _, group := range catalog {
		category := domain.Category{Name: group.category}
		if err := model.Create(ctx, &category); err != nil {
			return err
		}
		for _, product := range group.products {
			_, err := factories.Product.For(category).Create(ctx, func(p *domain.Product) {
				p.Name, p.Price = product.name, product.price
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}
