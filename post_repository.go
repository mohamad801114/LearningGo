package main

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"
)

var (
	ErrurDuplicatePostTitle = errors.New("duplicate post title")
	ErrurDuplicateVote      = errors.New("duplicate vote")
)

type Post struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	UserID       int       `json:"user_id"`
	UserName     string    `json:"user_name"`
	Created_At   time.Time `json:"create_at"`
	CommentCount int       `json:"comment_count"`
	VoteCount    int       `json:"vote_count"`
	TotalRecords int       `json:"total_records"`
}

type Comment struct {
	ID         int       `json:"id"`
	Body       string    `json:"body"`
	UserID     int       `json:"user_id"`
	PostID     int       `json:"post_id"`
	Created_At time.Time `json:"create_at"`
	UserName   string    `json:"user_name"`
}

type Filter struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	OrderBy  string `json:"order_by"`
	Query    string `json:"query"`
}

func (f *Filter) Validate() error {
	if f.PageSize <= 0 || f.PageSize > 100 {
		return errors.New("invalid page range : 1 to 100 max")
	}
	return nil
}

type Metadata struct {
	CurrentPage  int `json:"current_page"`
	PageSize     int `json:"page_size"`
	NextPage     int `json:"next_page"`
	PrevPage     int `json:"last_page"`
	TotalRecords int `json:"total_records"`
	FirstPage    int `json:"first_page"`
	LastPage     int `json:"last_page"`
}

func calculateMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords == 0 {
		return Metadata{}
	}
	metadata := Metadata{
		CurrentPage:  page,
		TotalRecords: totalRecords,
		PageSize:     pageSize,
		FirstPage:    1,
		LastPage:     int(math.Ceil(float64(totalRecords) / float64(pageSize))),
	}
	metadata.NextPage = metadata.CurrentPage + 1
	metadata.PrevPage = metadata.CurrentPage - 1
	if metadata.PrevPage <= metadata.FirstPage {
		metadata.PrevPage = 0
	}
	if metadata.CurrentPage >= metadata.NextPage {
		metadata.NextPage = 0
	}
	return metadata
}

type PostRepository interface {
	CreatePost(title, url string, userID int) (int, error)
	AddComment(postID, userID int, body string) (int, error)
	AddVote(postID, userID int) error
	GetAll(filter Filter) ([]Post, Metadata, error)
	GetById(postID int) (*Post, error)
	GetComments(postID int) ([]Comment, error)
	EditComment(postID, userID, commentID int, body string) error
	DeleteComment(postID, userID, commentID int) error
}

type SqlPostRepository struct {
	db *sql.DB
}

func NewSqlPostRepository(db *sql.DB) *SqlPostRepository {
	return &SqlPostRepository{db: db}
}

func (r *SqlPostRepository) CreatePost(title, url string, userID int) (int, error) {
	stmt, err := r.db.Prepare(`INSERT INTO posts (title, url, user_id) VALUES (? , ? , ?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	res, err := stmt.Exec(title, url, userID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed : post.title") {
			return 0, ErrurDuplicatePostTitle
		}
		return 0, err
	}
	postID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(postID), nil
}

func (r *SqlPostRepository) AddComment(postID, userID int, body string) (int, error) {
	stmt, err := r.db.Prepare(`INSERT INTO comments (post_id , user_id , body) VALUES (? , ? , ?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	res, err := stmt.Exec(postID, userID, body)
	if err != nil {
		return 0, err
	}
	commentID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(commentID), nil
}

func (r *SqlPostRepository) AddVote(postID, userID int) error {
	stmt, err := r.db.Prepare(`INSERT INTO votes (post_id, user_id) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(postID, userID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed:") ||
			strings.Contains(err.Error(), "PRIMARY KEY constraint failed") {
			return ErrurDuplicateVote
		}
	}
	return nil
}

func (r *SqlPostRepository) GetById(postID int) (*Post, error) {

	query := `
	SELECT p.id , p.title , p.url, p.user_id, p.created_at ,
	u.name as user_name ,
	COUNT(DISTINCT c.id) AS comment_count,
	COUNT(DISTINCT v.user_id) AS vote_count
	FROM posts p
	LEFT JOIN users u ON p.user_id = u.id
	LEFT JOIN comments c ON p.id = c.post_id
	LEFT JOIN votes v ON p.id = v.post_id
	WHERE p.id = ?
	GROUP BY p.id, p.title, p.url, p.user_id, p.created_at, u.name
`
	row := r.db.QueryRow(query, postID)
	var post Post
	err := row.Scan(&post.ID,
		&post.Title,
		&post.URL,
		&post.UserID,
		&post.Created_At,
		&post.UserName,
		&post.CommentCount,
		&post.VoteCount)
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *SqlPostRepository) GetAll(filter Filter) ([]Post, Metadata, error) {
	if err := filter.Validate(); err != nil {
		return nil, Metadata{}, err
	}
	baseQury := `
	SELECT
		COUNT(*) OVER() AS total_records,
		p.id , p.title , p.url, p.user_id, p.created_at ,
		u.name as user_name ,
        COUNT(DISTINCT c.id) AS comment_count,
		COUNT(DISTINCT v.user_id) AS vote_count
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN comments c ON p.id = c.post_id
		LEFT JOIN votes v ON p.id = v.post_id

`
	var args []interface{}
	argIndex := 1
	if filter.Query != "" {
		baseQury += "WHERE LOWER(p.title) LIKE ?"
		args = append(args, "%"+strings.ToLower(filter.Query)+"%")
		argIndex++
	}
	baseQury += "GROUP BY p.id, p.title, p.url, p.user_id, p.created_at, u.name"
	if filter.OrderBy == "popular" {
		baseQury += " ORDER BY vote_count DESC, p.created_at DESC"
	} else {
		baseQury += " ORDER BY p.created_at DESC"
	}
	limit := filter.PageSize
	offset := filter.PageSize * (filter.Page - 1)
	baseQury += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.Query(baseQury, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()
	var posts []Post
	var totalRecords int
	for rows.Next() {
		var post Post
		err := rows.Scan(&totalRecords, &post.ID, &post.Title, &post.URL, &post.UserID,
			&post.Created_At, &post.UserName, &post.CommentCount, &post.VoteCount)
		if err != nil {
			return nil, Metadata{}, err
		}
		post.TotalRecords = totalRecords
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}
	if len(posts) == 0 {
		return []Post{}, Metadata{}, err
	}
	metadata := calculateMetadata(totalRecords, filter.Page, filter.PageSize)
	return posts, metadata, nil
}

func (r *SqlPostRepository) GetComments(postID int) ([]Comment, error) {
	query := `
	SELECT c.id,c.body ,c.post_id, c.user_id, c.created_at , u.name as user_name
	FROM comments c
	LEFT JOIN users u ON c.user_id = u.id
	WHERE c.post_id = ?
	ORDER BY c.created_at ASC
`
	rows, err := r.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments []Comment
	for rows.Next() {
		var comment Comment
		err := rows.Scan(&comment.ID,
			&comment.Body,
			&comment.PostID,
			&comment.UserID,
			&comment.Created_At,
			&comment.UserName)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(comments) == 0 {
		return []Comment{}, nil
	}
	return comments, nil
}

func (r *SqlPostRepository) EditComment(postID, userID, commentID int, body string) error {
	res, err := r.db.Exec(
		`UPDATE comments SET body = ? WHERE id = ? AND post_id = ? AND user_id = ?`,
		body, commentID, postID, userID,
	)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows // کامنت وجود ندارد یا مال این کاربر نیست
	}
	return nil
}

func (r *SqlPostRepository) DeleteComment(postID, userID, commentID int) error {
	res, err := r.db.Exec(
		`DELETE FROM comments WHERE post_id = ? AND user_id = ? AND id = ?`,
		postID, userID, commentID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
