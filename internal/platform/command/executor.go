package command

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalid = errors.New("invalid command")
var ErrConflict = errors.New("idempotency conflict")
var ErrUnavailable = errors.New("command unavailable")
var ErrOutcomeUnconfirmed = errors.New("command outcome unconfirmed")
var idPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var commandPattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,127}$`)
var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var keyIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
var fingerprintPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var etagPattern = regexp.MustCompile(`^"[A-Za-z0-9_-]{1,126}"$`)

type Scope struct{ FacilityID, ActorID, Command string }
type Result struct {
	Status int
	ETag   string
	Body   []byte
}
type Executor struct {
	db interface {
		BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
	}
	keys   map[string]cipher.AEAD
	active string
}

func NewExecutor(pool *pgxpool.Pool, keys map[string][]byte, activeKey string) (*Executor, error) {
	if pool == nil || len(keys) == 0 || len(keys) > 8 || !keyIDPattern.MatchString(activeKey) {
		return nil, ErrInvalid
	}
	e := &Executor{db: pool, keys: map[string]cipher.AEAD{}, active: activeKey}
	for id, key := range keys {
		if !keyIDPattern.MatchString(id) || len(key) != 32 {
			return nil, ErrInvalid
		}
		block, err := aes.NewCipher(append([]byte(nil), key...))
		if err != nil {
			return nil, ErrInvalid
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, ErrInvalid
		}
		e.keys[id] = aead
	}
	if e.keys[activeKey] == nil {
		return nil, ErrInvalid
	}
	return e, nil
}
func ValidReference(id string) bool {
	return idPattern.MatchString(id) && id != "00000000-0000-0000-0000-000000000000"
}
func ValidScope(s Scope) bool {
	return ValidReference(s.FacilityID) && ValidReference(s.ActorID) && commandPattern.MatchString(s.Command)
}
func ValidKey(key string) bool   { return keyPattern.MatchString(key) }
func ValidKind(kind string) bool { return commandPattern.MatchString(kind) }
func validResult(r Result) bool {
	return r.Status >= 200 && r.Status <= 299 && len(r.Body) <= 65536 && ((r.Status == 204 && len(r.Body) == 0) || (r.Status != 204 && json.Valid(r.Body))) && (r.ETag == "" || etagPattern.MatchString(r.ETag))
}
func receiptAAD(scope Scope, key, fingerprint, keyID string) []byte {
	raw, _ := json.Marshal([]string{"command-receipt-v1", scope.FacilityID, scope.ActorID, scope.Command, key, fingerprint, keyID})
	return raw
}
func (e *Executor) seal(scope Scope, key, fingerprint string, r Result) ([]byte, error) {
	plain, err := json.Marshal(r)
	if err != nil {
		return nil, ErrInvalid
	}
	aead := e.keys[e.active]
	nonce := make([]byte, aead.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, ErrUnavailable
	}
	return aead.Seal(nonce, nonce, plain, receiptAAD(scope, key, fingerprint, e.active)), nil
}
func (e *Executor) open(scope Scope, key, fingerprint, keyID string, sealed []byte) (Result, error) {
	aead := e.keys[keyID]
	if aead == nil || len(sealed) < aead.NonceSize()+aead.Overhead() {
		return Result{}, ErrUnavailable
	}
	plain, err := aead.Open(nil, sealed[:aead.NonceSize()], sealed[aead.NonceSize():], receiptAAD(scope, key, fingerprint, keyID))
	if err != nil {
		return Result{}, ErrUnavailable
	}
	var r Result
	if json.Unmarshal(plain, &r) != nil || !validResult(r) {
		return Result{}, ErrUnavailable
	}
	return r, nil
}

type infrastructureError struct{ cause error }

func (e *infrastructureError) Error() string { return "command storage unavailable" }
func (e *infrastructureError) Unwrap() error { return e.cause }
func storageError(err error) error           { return &infrastructureError{cause: err} }
func safeCallbackError(err error) error {
	var storage *infrastructureError
	var pgerr *pgconn.PgError
	if errors.As(err, &storage) || errors.As(err, &pgerr) {
		return ErrUnavailable
	}
	return err
}

// Execute requires server-derived scope and prior HTTP authentication/CSRF checks.
// authorize must read current grants/resource scope using tx, including on replay.
// action owns no commit, separate connection, or remote effect.
func (e *Executor) Execute(parent context.Context, scope Scope, key string, request Request, authorize func(context.Context, pgx.Tx) error, action func(context.Context, pgx.Tx) (Result, error)) (Result, error) {
	fingerprint := request.fingerprint
	if e == nil || !ValidScope(scope) || !ValidKey(key) || !fingerprintPattern.MatchString(fingerprint) || authorize == nil || action == nil {
		return Result{}, ErrInvalid
	}
	if e.db == nil || e.keys[e.active] == nil {
		return Result{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	for attempt := 0; attempt < 3; attempt++ {
		result, err, commitAttempted := e.attempt(ctx, scope, key, request, authorize, action)
		if err == nil {
			return result, nil
		}
		if retryable(err) && ctx.Err() == nil {
			if attempt < 2 {
				continue
			}
			return Result{}, ErrUnavailable
		}
		if commitAttempted {
			return e.reconcile(scope, key, request, authorize)
		}
		return Result{}, safeCallbackError(err)
	}
	return Result{}, ErrUnavailable
}
func retryable(err error) bool {
	var pgerr *pgconn.PgError
	return errors.As(err, &pgerr) && (pgerr.Code == "40001" || pgerr.Code == "40P01")
}
func (e *Executor) attempt(ctx context.Context, scope Scope, key string, request Request, authorize func(context.Context, pgx.Tx) error, action func(context.Context, pgx.Tx) (Result, error)) (Result, error, bool) {
	fingerprint := request.fingerprint
	tx, err := e.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return Result{}, storageError(err), false
	}
	defer cleanupRollback(tx)
	if err = authorize(ctx, tx); err != nil {
		return Result{}, err, false
	}
	tag, err := tx.Exec(ctx, `INSERT INTO commands.receipts(facility_id,actor_id,command,request_key,fingerprint,origin_if_match) VALUES($1::uuid,$2::uuid,$3,$4,$5,$6) ON CONFLICT DO NOTHING`, scope.FacilityID, scope.ActorID, scope.Command, key, fingerprint, request.originIfMatch)
	if err != nil {
		return Result{}, storageError(err), false
	}
	// Claim acquisition can wait for either commit or rollback; refresh authorization in both cases.
	if err = authorize(ctx, tx); err != nil {
		return Result{}, err, false
	}
	if tag.RowsAffected() == 0 {
		// Read Committed gives this SELECT a new snapshot after the conflicting claim commits.
		r, err := e.readReceipt(ctx, tx, scope, key, request)
		return r, err, false
	}
	result, err := action(ctx, tx)
	if err != nil {
		return Result{}, err, false
	}
	if !validResult(result) {
		return Result{}, ErrInvalid, false
	}
	sealed, err := e.seal(scope, key, fingerprint, result)
	if err != nil {
		return Result{}, err, false
	}
	tag, err = tx.Exec(ctx, `UPDATE commands.receipts SET key_id=$5,result=$6 WHERE facility_id=$1::uuid AND actor_id=$2::uuid AND command=$3 AND request_key=$4 AND result IS NULL`, scope.FacilityID, scope.ActorID, scope.Command, key, e.active, sealed)
	if err != nil {
		return Result{}, storageError(err), false
	}
	if tag.RowsAffected() != 1 {
		return Result{}, ErrUnavailable, false
	}
	if ctx.Err() != nil {
		return Result{}, ctx.Err(), false
	}
	if err = tx.Commit(ctx); err != nil {
		return Result{}, err, true
	}
	return result, nil, true
}
func cleanupRollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}
func (e *Executor) readReceipt(ctx context.Context, tx pgx.Tx, scope Scope, key string, request Request) (Result, error) {
	var saved, keyID string
	var sealed []byte
	err := tx.QueryRow(ctx, `SELECT fingerprint,key_id,result FROM commands.receipts WHERE facility_id=$1::uuid AND actor_id=$2::uuid AND command=$3 AND request_key=$4`, scope.FacilityID, scope.ActorID, scope.Command, key).Scan(&saved, &keyID, &sealed)
	if err != nil {
		return Result{}, storageError(err)
	}
	if saved != request.fingerprint {
		return Result{}, ErrConflict
	}
	return e.open(scope, key, request.fingerprint, keyID, sealed)
}
func (e *Executor) reconcile(scope Scope, key string, request Request, authorize func(context.Context, pgx.Tx) error) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	tx, err := e.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Result{}, ErrOutcomeUnconfirmed
	}
	defer cleanupRollback(tx)
	if err = authorize(ctx, tx); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(safeCallbackError(err), ErrUnavailable) {
			return Result{}, ErrOutcomeUnconfirmed
		}
		return Result{}, safeCallbackError(err)
	}
	result, err := e.readReceipt(ctx, tx, scope, key, request)
	if err != nil {
		return Result{}, ErrOutcomeUnconfirmed
	}
	return result, nil
}
