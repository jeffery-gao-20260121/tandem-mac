-- name: Settings :many
select node_type, node_id, key, value from settings where organization = $1;

-- name: SetSetting :exec
insert into settings (organization, node_type, node_id, key, value) values ($1, $2, $3, $4, $5)
on conflict (organization, node_type, node_id, key) do update set value = excluded.value;

-- name: ResetSetting :one
delete from settings
where organization = sqlc.arg(organization) and node_type = sqlc.arg(node_type) and node_id is not distinct from sqlc.narg(node_id)::bigint
    and key = sqlc.arg(key)
returning value;

-- name: DeleteNodeSettings :execrows
delete from settings where organization = $1 and node_type = $2 and node_id = $3;
