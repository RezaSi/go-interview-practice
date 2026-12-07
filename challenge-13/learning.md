# Learning Materials for SQL Database Operations with Go

## SQL Databases in Go

Go provides excellent support for SQL databases through the standard `database/sql` package. This challenge focuses on implementing CRUD operations with SQLite, but the concepts apply to other SQL databases like MySQL, PostgreSQL, etc.

### The database/sql Package

The `database/sql` package provides a generic interface around SQL (or SQL-like) databases. It:

- Manages connection pools 
- Handles transactions
- Provides prepared statements
- Offers drivers for various databases

```go
import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3" // Note the underscore import
)
```

The underscore import (`_`) is used to import a package solely for its side effects (in this case, registering a database driver).

### Opening a Database Connection

```go
db, err := sql.Open("sqlite3", "path/to/database.db")
if err != nil {
    return nil, err
}

// Test the connection
if err = db.Ping(); err != nil {
    return nil, err
}

return db, nil
```

The `sql.Open()` function doesn't actually establish a connection to the database initially. It's only when you call methods like `Ping()` or execute a query that a connection is established.

### Executing Simple Queries

You can execute simple SQL statements that don't return rows using `db.Exec()`:

```go
result, err := db.Exec(
    "CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY, name TEXT, price REAL, quantity INTEGER, category TEXT)"
)
if err != nil {
    return err
}
```

For `INSERT` operations, you can retrieve the last inserted ID:

```go
result, err := db.Exec(
    "INSERT INTO products (name, price, quantity, category) VALUES (?, ?, ?, ?)",
    product.Name, product.Price, product.Quantity, product.Category
)
if err != nil {
    return err
}

// Get the ID of the inserted row
id, err := result.LastInsertId()
if err != nil {
    return err
}
product.ID = id
```

### Querying for Data

To query and retrieve data, use `db.Query()` or `db.QueryRow()`:

```go
// For multiple rows
rows, err := db.Query("SELECT id, name, price, quantity, category FROM products WHERE category = ?", category)
if err != nil {
    return nil, err
}
defer rows.Close() // Always close rows when done

var products []*Product
for rows.Next() {
    p := &Product{}
    err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Quantity, &p.Category)
    if err != nil {
        return nil, err
    }
    products = append(products, p)
}

// Check for errors from iterating over rows
if err = rows.Err(); err != nil {
    return nil, err
}

return products, nil
```

For a single row, use `QueryRow()`:

```go
row := db.QueryRow("SELECT id, name, price, quantity, category FROM products WHERE id = ?", id)

p := &Product{}
err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Quantity, &p.Category)
if err != nil {
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("product with ID %d not found", id)
    }
    return nil, err
}

return p, nil
```

### Prepared Statements

For queries that will be executed multiple times, you can use prepared statements to improve performance:

```go
stmt, err := db.Prepare("UPDATE products SET quantity = ? WHERE id = ?")
if err != nil {
    return err
}
defer stmt.Close()

for id, quantity := range updates {
    _, err := stmt.Exec(quantity, id)
    if err != nil {
        return err
    }
}
```

### Transactions

Transactions ensure that a group of operations either all succeed or all fail together:

```go
// Begin a transaction
tx, err := db.Begin()
if err != nil {
    return err
}
defer func() {
    if err != nil {
        tx.Rollback() // Rollback on error
    }
}()

stmt, err := tx.Prepare("UPDATE products SET quantity = ? WHERE id = ?")
if err != nil {
    return err
}
defer stmt.Close()

for id, quantity := range updates {
    result, err := stmt.Exec(quantity, id)
    if err != nil {
        return err
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return err
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("product with ID %d not found", id)
    }
}

// Commit the transaction
return tx.Commit()
```

### Parameter Binding and SQL Injection Prevention

Always use parameter binding instead of string concatenation to prevent SQL injection:

```go
// DON'T DO THIS - vulnerable to SQL injection
query := fmt.Sprintf("SELECT * FROM products WHERE category = '%s'", category)

// DO THIS - uses parameter binding
rows, err := db.Query("SELECT * FROM products WHERE category = ?", category)
```

Different database drivers use different placeholder styles:

- SQLite, MySQL: `?`
- PostgreSQL: `$1`, `$2`, etc.
- Oracle: `:name`

### Working with NULL Values

SQL databases can contain NULL values. Go provides special types in the `database/sql` package to handle these:

```go
import (
    "database/sql"
)

type Product struct {
    ID       int64
    Name     string
    Price    float64
    Quantity int
    Category sql.NullString // Can be NULL
}

// When scanning
var category sql.NullString
err := row.Scan(&id, &name, &price, &quantity, &category)

// When using
if category.Valid {
    fmt.Println(category.String)
} else {
    fmt.Println("Category is NULL")
}
```

### Error Handling

There are several error types to check for:

```go
if err == sql.ErrNoRows {
    // No rows returned (not necessarily an error)
    return nil, fmt.Errorf("product not found")
}

// Check for unique constraint violation
if strings.Contains(err.Error(), "UNIQUE constraint failed") {
    return nil, fmt.Errorf("product with that name already exists")
}
```

### Connection Pooling

The `database/sql` package automatically handles connection pooling. You can control pool behavior:

```go
db.SetMaxOpenConns(25)  // Maximum number of open connections
db.SetMaxIdleConns(25)  // Maximum number of idle connections
db.SetConnMaxLifetime(5 * time.Minute) // Maximum amount of time a connection may be reused
```

### Best Practices

1. Always close resources like rows and statements
2. Use transactions for operations that must succeed as a group
3. Never concatenate strings to build SQL queries
4. Check for specific errors like sql.ErrNoRows
5. Keep database connections open for the lifetime of your application
6. Consider using ORMs or query builders for complex applications 

## Next Step: Run Your Code on PostgreSQL

The tests use SQLite so they run anywhere without a database server, but production Go services more often use PostgreSQL. Once your solution passes, follow the steps below to run a copy of it on PostgreSQL. Keep your submission on SQLite, since that's what the tests run.

You need a PostgreSQL database to connect to. If you don't have one, [Neon](https://neon.com) gives you a hosted one on its free plan, with no credit card and nothing to install. The steps use Neon; with any other PostgreSQL, only the connection string is different.

### 1. Create a database on Neon

Sign up at [console.neon.tech](https://console.neon.tech/signup) and create a project in the region closest to you. The project comes with a database called `neondb`.

Click **Connect** in the Neon console and copy the connection string. It looks like this:

```text
postgresql://user:password@ep-cool-darkness-a1b2c3d4-pooler.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require
```

The `-pooler` in the host name means you connect through Neon's connection pooler, which is what **Connect** gives you by default. The code below works with it unchanged.

### 2. Put the connection string in an environment variable

The connection string contains your database password, so keep it out of your code and out of git. Set it in the terminal you'll run your program from, with your own string:

```bash
export DATABASE_URL='postgresql://user:password@ep-cool-darkness-a1b2c3d4-pooler.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require'
```

Keep the single quotes: the string contains `&`, which the shell would otherwise take as the end of the command. In PowerShell, write `$env:DATABASE_URL = '...'` instead. If the string ever ends up somewhere public, reset the password in the Neon console.

### 3. Connect from Go

Make a module for the PostgreSQL version and add the `stdlib` package of [pgx](https://github.com/jackc/pgx), the part of pgx that works with `database/sql`. The current pgx needs Go 1.25 or newer.

```bash
mkdir products-pg && cd products-pg
go mod init products-pg
go get github.com/jackc/pgx/v5/stdlib
```

Check the connection with this `main.go`:

```go
package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"

    _ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
)

func main() {
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        log.Fatal("DATABASE_URL is not set")
    }

    db, err := sql.Open("pgx", databaseURL)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    var version string
    if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
        log.Fatal(err)
    }
    fmt.Println(version)
}
```

`go run .` prints the server's version, which starts with `PostgreSQL`.

### 4. Move your ProductStore over

Copy your solution into the module as `store.go`. Delete its `main` function, since `main.go` has one, and its import of `github.com/mattn/go-sqlite3`. Because pgx works with `database/sql`, the rest of your code stays as it is, apart from these changes.

**`InitDB`** opens the database with pgx and creates the table with PostgreSQL's types. `INTEGER PRIMARY KEY` doesn't fill itself in on PostgreSQL, so `id` becomes an identity column. `price` becomes `DOUBLE PRECISION`: PostgreSQL's `REAL` has single precision, so 19.99 would come back as 19.989999771118164.

```go
// InitDB connects to PostgreSQL and creates the products table.
func InitDB(databaseURL string) (*sql.DB, error) {
    db, err := sql.Open("pgx", databaseURL)
    if err != nil {
        return nil, err
    }

    _, err = db.Exec(`CREATE TABLE IF NOT EXISTS products (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        name TEXT,
        price DOUBLE PRECISION,
        quantity INTEGER,
        category TEXT
    )`)
    if err != nil {
        db.Close()
        return nil, err
    }
    return db, nil
}
```

**`CreateProduct`** can't use `result.LastInsertId()`, which PostgreSQL drivers don't support. Ask for the new row's ID with `RETURNING` instead:

```go
err := ps.db.QueryRow(
    "INSERT INTO products (name, price, quantity, category) VALUES ($1, $2, $3, $4) RETURNING id",
    product.Name, product.Price, product.Quantity, product.Category,
).Scan(&product.ID)
```

**Placeholders** are `$1`, `$2` and so on in every query, instead of `?`.

**Duplicate keys**, if you add a `UNIQUE` constraint, come back as a `*pgconn.PgError` with `Code` `"23505"`, not as the text `UNIQUE constraint failed`. `pgconn` is the package `github.com/jackc/pgx/v5/pgconn`:

```go
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) && pgErr.Code == "23505" {
    return fmt.Errorf("a product named %q already exists", product.Name)
}
```

Then replace `main.go` with a program that uses your store:

```go
package main

import (
    "fmt"
    "log"
    "os"

    _ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
)

func main() {
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        log.Fatal("DATABASE_URL is not set")
    }

    db, err := InitDB(databaseURL)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    store := NewProductStore(db)
    keyboard := &Product{Name: "Keyboard", Price: 49.99, Quantity: 10, Category: "electronics"}
    if err := store.CreateProduct(keyboard); err != nil {
        log.Fatal(err)
    }

    products, err := store.ListProducts("electronics")
    if err != nil {
        log.Fatal(err)
    }
    for _, p := range products {
        fmt.Println(p.ID, p.Name, p.Price, p.Quantity)
    }
}
```

Run it with `go run .`, then open **Postgres database** > **Tables** in the Neon console: the `products` table is there, with your rows. Each run adds another keyboard.

### If something goes wrong

- `sql: unknown driver "pgx" (forgotten import?)`: the program doesn't import `github.com/jackc/pgx/v5/stdlib`.
- `password authentication failed`: part of the connection string is missing, or the password was reset. Copy it again from **Connect**.
- `syntax error` from a query that worked on SQLite: a `?` placeholder is left in it.
- `LastInsertId is not supported by this driver`: use `RETURNING`, as in step 4.
- The first query after a break is slower: Neon pauses a database that has been idle for 5 minutes and starts it again on the next connection, within a few hundred milliseconds.

### Try changes on a branch

Before you try something you might want to undo, such as changing the table, create a branch on the **Branches** page of the Neon console. A branch starts as a copy of your database's data and schema, and **Connect** gives you its own connection string. Delete the branch when you're done; the database you started from doesn't change.

Neon's [Go guide](https://neon.com/docs/guides/go) goes on to pgx's own API, which you can use in place of `database/sql`.
