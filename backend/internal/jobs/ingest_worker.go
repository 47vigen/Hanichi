package jobs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/ingest"
)

const ingestTimeout = 20 * time.Minute

// IngestWorker reads a source and stores its documents and chunks.
type IngestWorker struct {
	river.WorkerDefaults[IngestArgs]

	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
	Crawler *ingest.Crawler
	PDF     ingest.PDFReader
	Uploads filestore.Store
	Log     *slog.Logger
}

func (w *IngestWorker) Timeout(*river.Job[IngestArgs]) time.Duration { return ingestTimeout }

// Work never returns an error for a source that simply cannot be read (a dead site, a scanned
// PDF): that is recorded on the source with a Persian message and the job completes. Only
// infrastructure failures (database) are returned, so River retries them.
func (w *IngestWorker) Work(ctx context.Context, job *river.Job[IngestArgs]) error {
	a := job.Args
	src, err := w.Queries.GetSourceForIngest(ctx, sqlc.GetSourceForIngestParams{ID: a.SourceID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // deleted while queued
	}
	if err != nil {
		return err
	}
	n, err := w.Queries.MarkSourceProcessing(ctx, sqlc.MarkSourceProcessingParams{ID: a.SourceID, UserID: a.UserID})
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}

	docs, err := w.extract(ctx, src, a)
	if err == nil {
		err = w.store(ctx, src, docs)
	}
	switch {
	case err == nil, errors.Is(err, errSourceGone):
		return nil
	case errors.Is(ctx.Err(), context.Canceled):
		// Shutdown: leave the source as it is; River runs the job again.
		return ctx.Err()
	case isInfra(err):
		if job.Attempt >= job.MaxAttempts {
			w.fail(a, src.Kind, err)
		}
		return err
	}
	w.fail(a, src.Kind, err)
	return nil
}

var errSourceGone = errors.New("source deleted during ingestion")

// infraError marks failures that are not the source's fault and are worth retrying.
type infraError struct{ error }

func (e infraError) Unwrap() error { return e.error }

func isInfra(err error) bool {
	var ie infraError
	return errors.As(err, &ie)
}

// fail records the Persian message on the source. The technical cause goes to the log
// without the URL or any content.
func (w *IngestWorker) fail(a IngestArgs, kind string, cause error) {
	w.Log.Warn("ingest failed", "source_id", a.SourceID, "kind", kind, "cause", safeCause(cause))
	msg := ingest.UserMessage(cause)
	if isInfra(cause) {
		msg = "پردازش این منبع ناموفق بود؛ بعداً دوباره تلاش کنید."
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := w.Queries.MarkSourceFailed(ctx, sqlc.MarkSourceFailedParams{
		ID: a.SourceID, UserID: a.UserID, Error: pgtype.Text{String: msg, Valid: true},
	}); err != nil {
		w.Log.Error("mark source failed", "source_id", a.SourceID, "err", err)
	}
}

// safeCause drops the request URL that net/http errors carry.
func safeCause(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Sprintf("%s: %v", ue.Op, ue.Err)
	}
	return err.Error()
}

func (w *IngestWorker) progress(a IngestArgs) func(string) {
	return func(line string) {
		// Progress is cosmetic: losing one update is fine.
		_ = w.Queries.SetSourceProgress(context.Background(), sqlc.SetSourceProgressParams{
			ID: a.SourceID, UserID: a.UserID, Progress: pgtype.Text{String: line, Valid: true},
		})
	}
}

// pageDoc is a document ready to store.
type pageDoc struct {
	ingest.Document
	root string // first element of the chunks' heading paths
}

func (w *IngestWorker) extract(ctx context.Context, src sqlc.GetSourceForIngestRow, a IngestArgs) ([]pageDoc, error) {
	report := w.progress(a)
	switch src.Kind {
	case "url":
		u, err := ingest.ParseStartURL(src.Url.String)
		if err != nil {
			return nil, err
		}
		docs, err := w.Crawler.Crawl(ctx, u, src.Crawl, func(n int) {
			report(ingest.Digits(n) + " صفحه خوانده شد")
		})
		if err != nil {
			return nil, err
		}
		out := make([]pageDoc, len(docs))
		for i, d := range docs {
			out[i] = pageDoc{Document: d, root: d.Title}
		}
		return out, nil

	case "pdf":
		path, err := w.Uploads.Path(src.FilePath.String)
		if err != nil {
			return nil, ingest.ErrPDFBroken
		}
		docs, err := w.PDF.Read(ctx, path, func(done, total int) {
			report(ingest.Digits(done) + " صفحه از " + ingest.Digits(total) + " خوانده شد")
		})
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ingest.ErrPDFBroken
		}
		if err != nil {
			return nil, err
		}
		out := make([]pageDoc, len(docs))
		for i, d := range docs {
			out[i] = pageDoc{Document: d}
		}
		return out, nil

	case "text":
		d, err := ingest.TextDocument(src.Title, src.RawText.String)
		if err != nil {
			return nil, err
		}
		return []pageDoc{{Document: d}}, nil
	}
	return nil, fmt.Errorf("unknown source kind %q", src.Kind)
}

// store replaces the source's documents and chunks in one transaction.
func (w *IngestWorker) store(ctx context.Context, src sqlc.GetSourceForIngestRow, docs []pageDoc) error {
	tx, err := w.Pool.Begin(ctx)
	if err != nil {
		return infraError{err}
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	q := w.Queries.WithTx(tx)

	if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: src.ProjectID, UserID: src.UserID}); errors.Is(err, pgx.ErrNoRows) {
		return errSourceGone
	} else if err != nil {
		return infraError{err}
	}
	if _, err := q.LockSource(ctx, sqlc.LockSourceParams{ID: src.ID, UserID: src.UserID}); errors.Is(err, pgx.ErrNoRows) {
		return errSourceGone
	} else if err != nil {
		return infraError{err}
	}
	if err := q.DeleteSourceDocuments(ctx, sqlc.DeleteSourceDocumentsParams{SourceID: src.ID, UserID: src.UserID}); err != nil {
		return infraError{err}
	}
	for i, d := range docs {
		content := d.Markdown
		lang := ingest.Lang(content)
		docID, err := q.InsertDocument(ctx, sqlc.InsertDocumentParams{
			SourceID: src.ID, ProjectID: src.ProjectID, UserID: src.UserID,
			Title: d.Title, Url: textOrNull(d.URL), Position: int32(i), Content: content,
			CharCount: int32(utf8.RuneCountInString(content)), Lang: textOrNull(lang),
		})
		if err != nil {
			return infraError{err}
		}
		chunks := ingest.ChunkMarkdownWithOptions(content, d.Title, d.root, ingest.ChunkOptions{
			SplitOnAllHeadings: src.Role == "roadmap",
		})
		rows := make([]sqlc.InsertChunksParams, len(chunks))
		for j, c := range chunks {
			rows[j] = sqlc.InsertChunksParams{
				DocumentID: docID, ProjectID: src.ProjectID, UserID: src.UserID,
				Ord: int32(c.Ord), HeadingPath: c.HeadingPath, Content: c.Content,
			}
		}
		if _, err := q.InsertChunks(ctx, rows); err != nil {
			return infraError{err}
		}
	}
	if err := q.MarkSourceReady(ctx, sqlc.MarkSourceReadyParams{ID: src.ID, UserID: src.UserID}); err != nil {
		return infraError{err}
	}
	if err := q.TouchProject(ctx, sqlc.TouchProjectParams{ID: src.ProjectID, UserID: src.UserID}); err != nil {
		return infraError{err}
	}
	if err := tx.Commit(ctx); err != nil {
		return infraError{err}
	}
	return nil
}

func textOrNull(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
