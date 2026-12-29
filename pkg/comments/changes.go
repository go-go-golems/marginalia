package comments

import (
	"context"
	"database/sql"
	"strconv"
)

// Changes tells whether anybody, also another program, has changed the file. SQLite
// counts that for each connection, so this keeps one of its own.
type Changes struct{ c *sql.Conn }

func (s *Store) Changes(ctx context.Context) (*Changes, error) {
	c, err := s.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &Changes{c}, nil
}

func (c *Changes) Stamp(ctx context.Context) (string, error) {
	var n int64
	err := c.c.QueryRowContext(ctx, "PRAGMA data_version").Scan(&n)
	return strconv.FormatInt(n, 10), err
}

func (c *Changes) Close() error { return c.c.Close() }
