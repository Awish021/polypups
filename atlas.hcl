project "polypups" {
	env "local" {
		url = env("DATABASE_URL")
	}

  migration "local" {
    dir = "migrations"
  }
}
