package repository

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type supportTicketRepository struct {
	sql sqlExecutor
}

func NewSupportTicketRepository(sqlDB *sql.DB) service.SupportTicketRepository {
	return &supportTicketRepository{sql: sqlDB}
}

func (r *supportTicketRepository) Create(ctx context.Context, ticket *service.SupportTicket) error {
	query := `
INSERT INTO support_tickets (
  title,
  category,
  content,
  status,
  visibility,
  reporter_name,
  reporter_email,
  reporter_user_id,
  public_reply,
  updated_by
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
RETURNING id, created_at, updated_at`

	var id int64
	var createdAt, updatedAt sql.NullTime
	err := scanSingleRow(ctx, r.sql, query, []any{
		ticket.Title,
		ticket.Category,
		ticket.Content,
		ticket.Status,
		ticket.Visibility,
		ticket.ReporterName,
		ticket.ReporterEmail,
		supportTicketNullInt64(ticket.ReporterUserID),
		ticket.PublicReply,
		supportTicketNullInt64(ticket.UpdatedBy),
	}, &id, &createdAt, &updatedAt)
	if err != nil {
		return err
	}

	ticket.ID = id
	if createdAt.Valid {
		ticket.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		ticket.UpdatedAt = updatedAt.Time
	}
	return nil
}

func (r *supportTicketRepository) GetByID(ctx context.Context, id int64) (*service.SupportTicket, error) {
	query := `
SELECT
  id,
  title,
  category,
  content,
  status,
  visibility,
  reporter_name,
  reporter_email,
  reporter_user_id,
  public_reply,
  updated_by,
  created_at,
  updated_at
FROM support_tickets
WHERE id = $1`

	item, err := scanSupportTicket(ctx, r.sql, query, []any{id})
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrSupportTicketNotFound, nil)
	}
	return item, nil
}

func (r *supportTicketRepository) Update(ctx context.Context, ticket *service.SupportTicket) error {
	query := `
UPDATE support_tickets
SET
  title = $2,
  category = $3,
  content = $4,
  status = $5,
  visibility = $6,
  reporter_name = $7,
  reporter_email = $8,
  reporter_user_id = $9,
  public_reply = $10,
  updated_by = $11,
  updated_at = NOW()
WHERE id = $1
RETURNING updated_at`

	var updatedAt sql.NullTime
	err := scanSingleRow(ctx, r.sql, query, []any{
		ticket.ID,
		ticket.Title,
		ticket.Category,
		ticket.Content,
		ticket.Status,
		ticket.Visibility,
		ticket.ReporterName,
		ticket.ReporterEmail,
		supportTicketNullInt64(ticket.ReporterUserID),
		ticket.PublicReply,
		supportTicketNullInt64(ticket.UpdatedBy),
	}, &updatedAt)
	if err != nil {
		return translatePersistenceError(err, service.ErrSupportTicketNotFound, nil)
	}
	if updatedAt.Valid {
		ticket.UpdatedAt = updatedAt.Time
	}
	return nil
}

func (r *supportTicketRepository) ListPublic(ctx context.Context, params pagination.PaginationParams, filters service.SupportTicketListFilters) ([]service.SupportTicket, *pagination.PaginationResult, error) {
	where, args := buildSupportTicketWhere(filters, true)

	var total int64
	if err := scanSingleRow(ctx, r.sql, "SELECT COUNT(*) FROM support_tickets "+where, args, &total); err != nil {
		return nil, nil, err
	}

	argsWithPaging := append(append([]any{}, args...), params.Limit(), params.Offset())
	query := `
SELECT
  id,
  title,
  category,
  content,
  status,
  visibility,
  reporter_name,
  reporter_email,
  reporter_user_id,
  public_reply,
  updated_by,
  created_at,
  updated_at
FROM support_tickets
` + where + `
ORDER BY updated_at DESC, id DESC
LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)

	rows, err := r.sql.QueryContext(ctx, query, argsWithPaging...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items, err := scanSupportTicketRows(rows)
	if err != nil {
		return nil, nil, err
	}
	return items, paginationResultFromTotal(total, params), nil
}

func (r *supportTicketRepository) ListAdmin(ctx context.Context, params pagination.PaginationParams, filters service.SupportTicketListFilters) ([]service.SupportTicket, *pagination.PaginationResult, error) {
	where, args := buildSupportTicketWhere(filters, false)

	var total int64
	if err := scanSingleRow(ctx, r.sql, "SELECT COUNT(*) FROM support_tickets "+where, args, &total); err != nil {
		return nil, nil, err
	}

	argsWithPaging := append(append([]any{}, args...), params.Limit(), params.Offset())
	query := `
SELECT
  id,
  title,
  category,
  content,
  status,
  visibility,
  reporter_name,
  reporter_email,
  reporter_user_id,
  public_reply,
  updated_by,
  created_at,
  updated_at
FROM support_tickets
` + where + `
ORDER BY updated_at DESC, id DESC
LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)

	rows, err := r.sql.QueryContext(ctx, query, argsWithPaging...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items, err := scanSupportTicketRows(rows)
	if err != nil {
		return nil, nil, err
	}
	return items, paginationResultFromTotal(total, params), nil
}

func (r *supportTicketRepository) CreateUpdate(ctx context.Context, update *service.SupportTicketUpdate) error {
	query := `
INSERT INTO support_ticket_updates (
  ticket_id,
  kind,
  visibility,
  content,
  status_from,
  status_to,
  created_by
) VALUES ($1,$2,$3,$4,$5,$6,$7)
RETURNING id, created_at`

	var createdAt time.Time
	err := scanSingleRow(ctx, r.sql, query, []any{
		update.TicketID,
		update.Kind,
		update.Visibility,
		update.Content,
		supportTicketNullString(update.StatusFrom),
		supportTicketNullString(update.StatusTo),
		supportTicketNullInt64(update.CreatedBy),
	}, &update.ID, &createdAt)
	if err != nil {
		return err
	}
	update.CreatedAt = createdAt
	return nil
}

func (r *supportTicketRepository) ListUpdates(ctx context.Context, ticketID int64, visibility string) ([]service.SupportTicketUpdate, error) {
	query := `
SELECT id, ticket_id, kind, visibility, content, status_from, status_to, created_by, created_at
FROM support_ticket_updates
WHERE ticket_id = $1`
	args := []any{ticketID}
	if visibility != "" {
		args = append(args, visibility)
		query += " AND visibility = $" + itoa(len(args))
	}
	query += " ORDER BY created_at ASC, id ASC"

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.SupportTicketUpdate, 0)
	for rows.Next() {
		var item service.SupportTicketUpdate
		var statusFrom sql.NullString
		var statusTo sql.NullString
		var createdBy sql.NullInt64
		if err := rows.Scan(
			&item.ID,
			&item.TicketID,
			&item.Kind,
			&item.Visibility,
			&item.Content,
			&statusFrom,
			&statusTo,
			&createdBy,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		if statusFrom.Valid {
			v := statusFrom.String
			item.StatusFrom = &v
		}
		if statusTo.Valid {
			v := statusTo.String
			item.StatusTo = &v
		}
		if createdBy.Valid {
			v := createdBy.Int64
			item.CreatedBy = &v
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *supportTicketRepository) CreateRewardIssue(ctx context.Context, issue *service.SupportTicketRewardIssue) error {
	query := `
INSERT INTO support_ticket_reward_issues (
  ticket_id,
  redeem_code_id,
  group_id,
  validity_days,
  issued_by,
  recipient_user_id,
  recipient_email,
  note
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
RETURNING id, created_at`

	var createdAt time.Time
	err := scanSingleRow(ctx, r.sql, query, []any{
		issue.TicketID,
		issue.RedeemCodeID,
		issue.GroupID,
		issue.ValidityDays,
		issue.IssuedBy,
		supportTicketNullInt64(issue.RecipientUserID),
		issue.RecipientEmail,
		issue.Note,
	}, &issue.ID, &createdAt)
	if err != nil {
		return err
	}
	issue.CreatedAt = createdAt
	return nil
}

func (r *supportTicketRepository) ListRewardIssues(ctx context.Context, ticketID int64) ([]service.SupportTicketRewardIssue, error) {
	query := `
SELECT id, ticket_id, redeem_code_id, group_id, validity_days, issued_by, recipient_user_id, recipient_email, note, created_at
FROM support_ticket_reward_issues
WHERE ticket_id = $1
ORDER BY created_at DESC, id DESC`

	rows, err := r.sql.QueryContext(ctx, query, ticketID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.SupportTicketRewardIssue, 0)
	for rows.Next() {
		var item service.SupportTicketRewardIssue
		var recipientUserID sql.NullInt64
		if err := rows.Scan(
			&item.ID,
			&item.TicketID,
			&item.RedeemCodeID,
			&item.GroupID,
			&item.ValidityDays,
			&item.IssuedBy,
			&recipientUserID,
			&item.RecipientEmail,
			&item.Note,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		if recipientUserID.Valid {
			v := recipientUserID.Int64
			item.RecipientUserID = &v
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *supportTicketRepository) CreateComment(ctx context.Context, comment *service.SupportTicketComment) error {
	query := `
INSERT INTO support_ticket_comments (
  ticket_id,
  author_user_id,
  author_name,
  author_email,
  content,
  solution_status,
  marked_by_user_id,
  marked_at,
  reviewed_by,
  reviewed_at,
  review_note
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
RETURNING id, created_at, updated_at`

	err := scanSingleRow(ctx, r.sql, query, []any{
		comment.TicketID,
		comment.AuthorUserID,
		comment.AuthorName,
		comment.AuthorEmail,
		comment.Content,
		comment.SolutionStatus,
		supportTicketNullInt64(comment.MarkedByUserID),
		comment.MarkedAt,
		supportTicketNullInt64(comment.ReviewedBy),
		comment.ReviewedAt,
		comment.ReviewNote,
	}, &comment.ID, &comment.CreatedAt, &comment.UpdatedAt)
	return err
}

func (r *supportTicketRepository) GetCommentByID(ctx context.Context, ticketID, commentID int64) (*service.SupportTicketComment, error) {
	query := `
SELECT id, ticket_id, author_user_id, author_name, author_email, content, solution_status, marked_by_user_id, marked_at, reviewed_by, reviewed_at, review_note, created_at, updated_at
FROM support_ticket_comments
WHERE ticket_id = $1 AND id = $2`
	comment, err := scanSupportTicketComment(ctx, r.sql, query, []any{ticketID, commentID})
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrSupportTicketCommentNotFound, nil)
	}
	return comment, nil
}

func (r *supportTicketRepository) ListComments(ctx context.Context, ticketID int64) ([]service.SupportTicketComment, error) {
	query := `
SELECT id, ticket_id, author_user_id, author_name, author_email, content, solution_status, marked_by_user_id, marked_at, reviewed_by, reviewed_at, review_note, created_at, updated_at
FROM support_ticket_comments
WHERE ticket_id = $1
ORDER BY created_at ASC, id ASC`
	rows, err := r.sql.QueryContext(ctx, query, ticketID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanSupportTicketCommentRows(rows)
}

func (r *supportTicketRepository) ClearSelectedSolutions(ctx context.Context, ticketID int64) error {
	query := `
UPDATE support_ticket_comments
SET solution_status = $2, marked_by_user_id = NULL, marked_at = NULL, reviewed_by = NULL, reviewed_at = NULL, review_note = '', updated_at = NOW()
WHERE ticket_id = $1 AND solution_status IN ($3,$4,$5)`
	_, err := r.sql.ExecContext(ctx, query,
		ticketID,
		service.SupportTicketCommentSolutionStatusNone,
		service.SupportTicketCommentSolutionStatusPendingReview,
		service.SupportTicketCommentSolutionStatusApproved,
		service.SupportTicketCommentSolutionStatusRejected,
	)
	return err
}

func (r *supportTicketRepository) UpdateCommentSolutionReview(ctx context.Context, comment *service.SupportTicketComment) error {
	query := `
UPDATE support_ticket_comments
SET content = $3,
    solution_status = $4,
    marked_by_user_id = $5,
    marked_at = $6,
    reviewed_by = $7,
    reviewed_at = $8,
    review_note = $9,
    updated_at = NOW()
WHERE ticket_id = $1 AND id = $2
RETURNING updated_at`
	err := scanSingleRow(ctx, r.sql, query, []any{
		comment.TicketID,
		comment.ID,
		comment.Content,
		comment.SolutionStatus,
		supportTicketNullInt64(comment.MarkedByUserID),
		comment.MarkedAt,
		supportTicketNullInt64(comment.ReviewedBy),
		comment.ReviewedAt,
		comment.ReviewNote,
	}, &comment.UpdatedAt)
	if err != nil {
		return translatePersistenceError(err, service.ErrSupportTicketCommentNotFound, nil)
	}
	return nil
}

func (r *supportTicketRepository) GetSelectedComment(ctx context.Context, ticketID int64) (*service.SupportTicketComment, error) {
	query := `
SELECT id, ticket_id, author_user_id, author_name, author_email, content, solution_status, marked_by_user_id, marked_at, reviewed_by, reviewed_at, review_note, created_at, updated_at
FROM support_ticket_comments
WHERE ticket_id = $1 AND solution_status IN ($2,$3)
ORDER BY CASE WHEN solution_status = $2 THEN 0 ELSE 1 END, marked_at DESC NULLS LAST, id DESC
LIMIT 1`
	comment, err := scanSupportTicketComment(ctx, r.sql, query, []any{
		ticketID,
		service.SupportTicketCommentSolutionStatusPendingReview,
		service.SupportTicketCommentSolutionStatusApproved,
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return comment, nil
}

func buildSupportTicketWhere(filters service.SupportTicketListFilters, publicOnly bool) (string, []any) {
	clauses := make([]string, 0, 5)
	args := make([]any, 0, 5)

	if publicOnly {
		args = append(args, service.SupportTicketVisibilityPublic)
		clauses = append(clauses, "visibility = $"+itoa(len(args)))
	}
	if filters.Status != "" {
		args = append(args, filters.Status)
		clauses = append(clauses, "status = $"+itoa(len(args)))
	}
	if filters.Category != "" {
		args = append(args, filters.Category)
		clauses = append(clauses, "category = $"+itoa(len(args)))
	}
	if !publicOnly && filters.Visibility != "" {
		args = append(args, filters.Visibility)
		clauses = append(clauses, "visibility = $"+itoa(len(args)))
	}
	if filters.ReporterUserID != nil && *filters.ReporterUserID > 0 {
		args = append(args, *filters.ReporterUserID)
		clauses = append(clauses, "reporter_user_id = $"+itoa(len(args)))
	}
	if filters.Search != "" {
		pattern := "%" + strings.ToLower(filters.Search) + "%"
		args = append(args, pattern)
		n := itoa(len(args))
		clauses = append(clauses, "(LOWER(title) LIKE "+n+" OR LOWER(content) LIKE "+n+" OR LOWER(public_reply) LIKE "+n+" OR LOWER(reporter_name) LIKE "+n+" OR LOWER(reporter_email) LIKE "+n+")")
	}

	if len(clauses) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

func scanSupportTicket(ctx context.Context, q sqlQueryer, query string, args []any) (*service.SupportTicket, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items, err := scanSupportTicketRows(rows)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, sql.ErrNoRows
	}
	return &items[0], nil
}

func scanSupportTicketRows(rows *sql.Rows) ([]service.SupportTicket, error) {
	out := make([]service.SupportTicket, 0)
	for rows.Next() {
		item, err := scanSupportTicketRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func scanSupportTicketRow(rows *sql.Rows) (service.SupportTicket, error) {
	var item service.SupportTicket
	var reporterUserID sql.NullInt64
	var updatedBy sql.NullInt64

	err := rows.Scan(
		&item.ID,
		&item.Title,
		&item.Category,
		&item.Content,
		&item.Status,
		&item.Visibility,
		&item.ReporterName,
		&item.ReporterEmail,
		&reporterUserID,
		&item.PublicReply,
		&updatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return service.SupportTicket{}, err
	}
	if reporterUserID.Valid {
		v := reporterUserID.Int64
		item.ReporterUserID = &v
	}
	if updatedBy.Valid {
		v := updatedBy.Int64
		item.UpdatedBy = &v
	}
	return item, nil
}

func scanSupportTicketComment(ctx context.Context, q sqlQueryer, query string, args []any) (*service.SupportTicketComment, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items, err := scanSupportTicketCommentRows(rows)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, sql.ErrNoRows
	}
	return &items[0], nil
}

func scanSupportTicketCommentRows(rows *sql.Rows) ([]service.SupportTicketComment, error) {
	out := make([]service.SupportTicketComment, 0)
	for rows.Next() {
		var item service.SupportTicketComment
		var markedBy sql.NullInt64
		var markedAt sql.NullTime
		var reviewedBy sql.NullInt64
		var reviewedAt sql.NullTime
		if err := rows.Scan(
			&item.ID,
			&item.TicketID,
			&item.AuthorUserID,
			&item.AuthorName,
			&item.AuthorEmail,
			&item.Content,
			&item.SolutionStatus,
			&markedBy,
			&markedAt,
			&reviewedBy,
			&reviewedAt,
			&item.ReviewNote,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if markedBy.Valid {
			v := markedBy.Int64
			item.MarkedByUserID = &v
		}
		if markedAt.Valid {
			v := markedAt.Time
			item.MarkedAt = &v
		}
		if reviewedBy.Valid {
			v := reviewedBy.Int64
			item.ReviewedBy = &v
		}
		if reviewedAt.Valid {
			v := reviewedAt.Time
			item.ReviewedAt = &v
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func supportTicketNullInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func supportTicketNullString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
