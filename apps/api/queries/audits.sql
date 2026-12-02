-- name: Record :exec
insert into audits (actor, action, target, detail) values ($1, $2, $3, $4);
