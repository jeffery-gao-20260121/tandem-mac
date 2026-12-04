-- name: CreateLink :exec
insert into links (hash, organization, member, key, expires) values ($1, $2, $3, $4, $5);

-- name: RedeemLink :one
update links set used = now()
where hash = $1 and used is null and expires > now()
returning organization, member, key;

-- name: PurgeLinks :execrows
delete from links where expires < sqlc.arg(before)::timestamptz;
