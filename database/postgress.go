package database

import (
	"context"
	"database/sql"
	"log"
	"servidor-proyecto/models"

	_ "github.com/lib/pq"
)

type PostgressRepository struct {
	db *sql.DB
}

func NewPostgressRepository(url string) (*PostgressRepository, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	return &PostgressRepository{db}, nil
}

func (repo *PostgressRepository) InsertUser(ctx context.Context, user *models.User) error {
	_, err := repo.db.ExecContext(ctx, "INSERT INTO users(id, email, contraseña) VALUES ($1, $2, $3)", user.Id, user.Email, user.Contraseña)
	if err != nil {
		return err
	}
	return nil
}

func (repo *PostgressRepository) GetUserById(ctx context.Context, id int64) (*models.User, error) {
	rows, err := repo.db.QueryContext(ctx, "SELECT id, email FROM users WHERE id = $1", id)
	if err != nil {
		log.Printf("Error en QueryContext: %v", err)
		return nil, err
	}

	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			log.Printf("Error al cerrar las filas: %v", closeErr)
		}
	}()

	var user models.User
	var found bool

	for rows.Next() {
		if err := rows.Scan(&user.Id, &user.Email); err != nil {
			return nil, err
		}
		found = true

	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if found {
		return &user, nil
	}
	return nil, sql.ErrNoRows
}

func (repo *PostgressRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	rows, err := repo.db.QueryContext(ctx, "SELECT id, email, contraseña FROM users WHERE email = $1", email)
	if err != nil {
		return nil, err
	}

	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			log.Println(closeErr)
		}
	}()

	var user models.User
	if rows.Next() {
		if err := rows.Scan(&user.Id, &user.Email, &user.Contraseña); err != nil {
			return nil, err
		}
		return &user, nil
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nil, sql.ErrNoRows
}

func (repo *PostgressRepository) InsertPost(ctx context.Context, post *models.Post) error {
	_, err := repo.db.ExecContext(ctx, "INSERT INTO posts(post_id, user_id, post_content) VALUES ($1, $2, $3)", post.PostId, post.UserId, post.PostContend)
	return err
}

func (repo *PostgressRepository) GetPostById(ctx context.Context, id string) (*models.Post, error) {
	rows, err := repo.db.QueryContext(ctx, "SELECT post_id, user_id, post_content, creado_en FROM posts WHERE post_id = $1", id)
	if err != nil {
		log.Printf("Error en QueryContext: %v", err)
		return nil, err
	}
	if rows == nil {
		log.Println("Rows es nil después de QueryContext")
		return nil, sql.ErrNoRows
	}

	defer func() {
		err = rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()
	var post = models.Post{}
	for rows.Next() {
		if err = rows.Scan(&post.PostId, &post.UserId, &post.PostContend, &post.CreadoEn); err == nil {
			return &post, nil
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return &post, nil
}

func (repo *PostgressRepository) UpdatePost(ctx context.Context, post *models.Post) error {
	_, err := repo.db.ExecContext(ctx, "UPDATE posts SET post_content=$1 WHERE post_id = $2 AND user_id = $3", post.PostContend, post.PostId, post.UserId)
	return err
}

func (repo *PostgressRepository) DeletePost(ctx context.Context, id string, userId string) error {
	_, err := repo.db.ExecContext(ctx, "DELETE FROM posts WHERE post_id = $1 AND user_id = $2", id, userId)
	return err
}
func (repo *PostgressRepository) Close() error {
	return repo.db.Close()
}

func (repo *PostgressRepository) ListPost(ctx context.Context, page uint64) ([]*models.Post, error) {
	rows, err := repo.db.QueryContext(ctx, "SELECT user_id, post_id, post_content, creado_en FROM posts LIMIT $1 OFFSET $2", 2, page*2)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()
	var posts []*models.Post
	for rows.Next() {
		var post = models.Post{}
		if err = rows.Scan(&post.PostContend, &post.PostId, &post.PostContend, &post.CreadoEn); err == nil {
			posts = append(posts, &post)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}
