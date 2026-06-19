// Atlas configuration for BindX schema migrations.
env "local" {
  src = "pkg/db/schema.sql"
  exclude = [
    "_migrations",
  ]

  migration {
    dir    = "file://pkg/db/migrate/migrations"
    format = golang-migrate
  }

  diff {
    skip {
      drop_table  = true
      drop_column = true
    }
  }
}
