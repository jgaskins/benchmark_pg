package main

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	ID        pgtype.UUID
	Name      string
	CreatedAt time.Time
}

func getCPUTime() time.Duration {
	var rusage syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &rusage)
	user := time.Duration(rusage.Utime.Nano())
	sys := time.Duration(rusage.Stime.Nano())
	return user + sys
}

func main() {
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	sql := `
		SELECT
			uuidv7() AS id,
			'Test User' AS name,
			now() AS created_at
		FROM generate_series(1, 1000000) users
	`

	startCPU := getCPUTime()

	rows, err := conn.Query(ctx, sql)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.CreatedAt)
		if err != nil {
			panic(err)
		}
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}

	elapsed := getCPUTime() - startCPU
	fmt.Printf("%v\n", elapsed.Seconds())
}
