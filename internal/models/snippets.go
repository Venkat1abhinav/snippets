package models

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

type Snippet struct {
	ID      int64     `json:"id" db:"id"`
	Title   string    `json:"title" db:"title" `
	Content string    `json:"content" db:"content" `
	Created time.Time `json:"created" db:"created"`
	Expires time.Time `json:"expires" db:"expires"`
}

type SnippetInterface interface {
	Insert(ctx context.Context, title, content string, expires int) (int64, error)
	Get(ctx context.Context, id int64) (*Snippet, error)
	Delete(ctx context.Context, id int64) error
	Update(ctx context.Context, title string, content string, expires int, id int64) error
	Latest(ctx context.Context, params string) ([]*Snippet, error)
	All(ctx context.Context) ([]*Snippet, error)
}

func NewSnippetDatabase(db *sqlx.DB) *SnippetModel {
	return &SnippetModel{
		DB: db,
	}
}

type SnippetModel struct {
	DB *sqlx.DB
}

func (s *SnippetModel) Insert(
	ctx context.Context,
	title string,
	content string,
	expires int,
) (int64, error) {
	query := `--sql
	INSERT into snippets (title, content, created ,expires) 
	VALUES (?, ?, CURRENT_TIMESTAMP, datetime('now', '+' || ? || ' days'))
	`

	result, err := s.DB.ExecContext(
		ctx,
		query,
		title,
		content,
		expires,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, err
}

func (s *SnippetModel) Get(
	ctx context.Context,
	id int64,
) (*Snippet, error) {
	query := `--sql
	SELECT id, title, content, created, expires 
	FROM snippets WHERE id = ?
	`

	var snippet Snippet

	err := s.DB.Get(&snippet, query, id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoRecord
	}
	if err != nil {
		return nil, err
	}

	return &snippet, err
}

func (s *SnippetModel) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `--sql
	DELETE from snippets WHERE id = ?
	`

	result := s.DB.MustExecContext(ctx, query, id)

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNoRecord
	}

	return nil
}

func (s *SnippetModel) Update(
	ctx context.Context,
	title string,
	content string,
	expires int,
	id int64,
) error {
	query := `--sql
	UPDATE snippets
	SET title = ?,
		content = ?,
		expires =  datetime('now', '+' || ? || ' days')
	WHERE id = ?
	`

	res, err := s.DB.ExecContext(ctx, query, title, content, expires, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNoRecord
	}

	return nil
}

func (s *SnippetModel) Latest(
	ctx context.Context,
	sort string,
) ([]*Snippet, error) {
	sortColumns := map[string]string{
		"title":   "title",
		"created": "created",
		"expires": "expires",
	}

	column, ok := sortColumns[sort]
	if !ok {
		column = "created"
	}

	stmt := `
        SELECT id, title, content, created, expires
        FROM snippets
        WHERE expires > CURRENT_TIMESTAMP
        ORDER BY ` + column + ` DESC
        LIMIT 10
    `

	var snippets []*Snippet

	err := s.DB.SelectContext(ctx, &snippets, stmt)
	if err != nil {
		return nil, err
	}

	return snippets, nil
}

func (s *SnippetModel) All(
	ctx context.Context,
) ([]*Snippet, error) {
	stmt := `--sql
	SELECT id, title, content, created, expires 
	FROM snippets ORDER BY created DESC
	`

	var snippet []*Snippet

	err := s.DB.SelectContext(ctx, &snippet, stmt)
	if err != nil {
		return nil, err
	}

	return snippet, nil
}

// <div class="snippet">
//     <div class="metadata">
//         <strong>{{.Title}}</strong>
//         <span>#{{.ID}}</span>
//     </div>

//     <pre>
//         <code>
//             {{.Content}}
//         </code>
//     </pre>
//     <div class="metadata">
//         <time>Created: {{.Created.Format "2 january 2006"}}</time>
//         <time>Expires {{.Expires.Format "2 january 2006"}}</time>
//     </div>
// </div> -->
// <!-- {{else}}
// <div>Nothing to see here</div>
// {{end}}
// {{end}}
