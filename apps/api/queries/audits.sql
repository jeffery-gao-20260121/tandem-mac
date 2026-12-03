-- name: Record :exec
insert into audits (organization, actor, action, target_type, target_id, details) values ($1, $2, $3, $4, $5, $6);

-- name: Audits :many
select id, at, organization, actor, action, target_type, target_id, details, count(*) over () as total
from audits
where (not sqlc.arg(system)::boolean or action like 'system.%' or actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organization)::uuid is null or organization = sqlc.narg(organization)::uuid)
    and (sqlc.narg(actor)::text is null or actor = sqlc.narg(actor)::text)
    and (sqlc.narg(action)::text is null or action = sqlc.narg(action)::text or action like sqlc.narg(action)::text || '.%')
    and (sqlc.narg(target)::text is null or target_id = sqlc.narg(target)::text)
    and at >= sqlc.arg(since)::timestamptz
order by at desc, id desc
limit sqlc.arg(size)::bigint offset sqlc.arg(skip)::bigint;

-- name: PurgeAudits :execrows
delete from audits where at < sqlc.arg(before)::timestamptz;
