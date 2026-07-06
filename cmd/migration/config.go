package main

import "urlshortener/pkg/databases/postgres"

type Config struct {
	Postgres *postgres.Config `required:"true"`
}
