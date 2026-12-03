-- name: Lock :one
select pg_try_advisory_lock(sqlc.arg(key)::bigint);

-- name: Unlock :one
select pg_advisory_unlock(sqlc.arg(key)::bigint);
