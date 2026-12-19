package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "auth", Run: auth, WithoutEvents: true},
}
