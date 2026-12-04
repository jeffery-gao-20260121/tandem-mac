-- name: Record :exec
insert into audits (organization, actor, action, target_type, target_id, details) values ($1, $2, $3, $4, $5, $6);

-- name: Audits :many
select id, at, organization, actor, action, target_type, target_id, details
from audits
where (not sqlc.arg(system)::boolean or action like 'system.%' or actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organizations)::uuid[] is null or organization = any(sqlc.narg(organizations)::uuid[]))
    and (sqlc.narg(actors)::text[] is null or actor = any(sqlc.narg(actors)::text[]))
    and (sqlc.narg(actions)::text[] is null or exists (select 1 from unnest(sqlc.narg(actions)::text[]) as wanted where action = wanted or action like wanted || '.%'))
    and (sqlc.narg(types)::text[] is null or target_type = any(sqlc.narg(types)::text[]))
    and (sqlc.narg(targets)::text[] is null or target_id = any(sqlc.narg(targets)::text[]))
    and (sqlc.narg(pattern)::text is null or actor ilike sqlc.narg(pattern)::text or action ilike sqlc.narg(pattern)::text or target_id ilike sqlc.narg(pattern)::text)
    and at >= sqlc.arg(since)::timestamptz
order by
    case when sqlc.arg(sort)::text = 'at' then at end asc,
    case when sqlc.arg(sort)::text = '-at' then at end desc,
    case when sqlc.arg(sort)::text = 'actor' then actor end asc,
    case when sqlc.arg(sort)::text = '-actor' then actor end desc,
    case when sqlc.arg(sort)::text = 'action' then action end asc,
    case when sqlc.arg(sort)::text = '-action' then action end desc,
    id desc
limit sqlc.arg(size)::bigint offset sqlc.arg(skip)::bigint;

-- name: CountAudits :one
select count(*)
from audits
where (not sqlc.arg(system)::boolean or action like 'system.%' or actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organizations)::uuid[] is null or organization = any(sqlc.narg(organizations)::uuid[]))
    and (sqlc.narg(actors)::text[] is null or actor = any(sqlc.narg(actors)::text[]))
    and (sqlc.narg(actions)::text[] is null or exists (select 1 from unnest(sqlc.narg(actions)::text[]) as wanted where action = wanted or action like wanted || '.%'))
    and (sqlc.narg(types)::text[] is null or target_type = any(sqlc.narg(types)::text[]))
    and (sqlc.narg(targets)::text[] is null or target_id = any(sqlc.narg(targets)::text[]))
    and (sqlc.narg(pattern)::text is null or actor ilike sqlc.narg(pattern)::text or action ilike sqlc.narg(pattern)::text or target_id ilike sqlc.narg(pattern)::text)
    and at >= sqlc.arg(since)::timestamptz;

-- name: AuditFacets :many
select 'target_type'::text as field, coalesce(target_type, '')::text as value, count(*) as count
from audits
where (not sqlc.arg(system)::boolean or action like 'system.%' or actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organizations)::uuid[] is null or organization = any(sqlc.narg(organizations)::uuid[]))
    and (sqlc.narg(actors)::text[] is null or actor = any(sqlc.narg(actors)::text[]))
    and (sqlc.narg(actions)::text[] is null or exists (select 1 from unnest(sqlc.narg(actions)::text[]) as wanted where action = wanted or action like wanted || '.%'))
    and (sqlc.narg(targets)::text[] is null or target_id = any(sqlc.narg(targets)::text[]))
    and (sqlc.narg(pattern)::text is null or actor ilike sqlc.narg(pattern)::text or action ilike sqlc.narg(pattern)::text or target_id ilike sqlc.narg(pattern)::text)
    and at >= sqlc.arg(since)::timestamptz
group by target_type;

-- name: PurgeAudits :execrows
delete from audits where at < sqlc.arg(before)::timestamptz;

-- name: Tallies :many
select width_bucket(at, sqlc.arg(bounds)::timestamptz[])::integer as bin, action, count(*) as count
from audits
where at >= (sqlc.arg(bounds)::timestamptz[])[1]
    and at < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
    and (not sqlc.arg(system)::boolean or action like 'system.%' or actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organization)::uuid is null or organization = sqlc.narg(organization)::uuid)
group by bin, action
order by bin, action;
