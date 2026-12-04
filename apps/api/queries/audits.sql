-- name: Record :exec
insert into audits (organization, actor, action, target_type, target_id, details) values ($1, $2, $3, $4, $5, $6);

-- name: Audits :many
select x.id, x.at, x.organization, x.actor, x.action, x.target_type, x.target_id, x.details,
    a.name as actor_name, a.email as actor_email, p.name as member_name, p.email as member_email
from audits x
left join members a on x.actor like 'user:%' and a.id::text = substr(x.actor, 6)
left join members p on p.id::text = x.details ->> 'member'
where (not sqlc.arg(system)::boolean or x.action like 'system.%' or x.actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organizations)::uuid[] is null or x.organization = any(sqlc.narg(organizations)::uuid[]))
    and (sqlc.narg(actors)::text[] is null or x.actor = any(sqlc.narg(actors)::text[]))
    and (sqlc.narg(actions)::text[] is null or exists (select 1 from unnest(sqlc.narg(actions)::text[]) as wanted where x.action = wanted or x.action like wanted || '.%'))
    and (sqlc.narg(types)::text[] is null or x.target_type = any(sqlc.narg(types)::text[]))
    and (sqlc.narg(targets)::text[] is null or x.target_id = any(sqlc.narg(targets)::text[]))
    and (sqlc.narg(pattern)::text is null or x.actor ilike sqlc.narg(pattern)::text or x.action ilike sqlc.narg(pattern)::text or x.target_id ilike sqlc.narg(pattern)::text
        or a.name ilike sqlc.narg(pattern)::text or a.email ilike sqlc.narg(pattern)::text)
    and x.at >= sqlc.arg(since)::timestamptz
order by
    case when sqlc.arg(sort)::text = 'at' then x.at end asc,
    case when sqlc.arg(sort)::text = '-at' then x.at end desc,
    case when sqlc.arg(sort)::text = 'actor' then x.actor end asc,
    case when sqlc.arg(sort)::text = '-actor' then x.actor end desc,
    case when sqlc.arg(sort)::text = 'action' then x.action end asc,
    case when sqlc.arg(sort)::text = '-action' then x.action end desc,
    x.id desc
limit sqlc.arg(size)::bigint offset sqlc.arg(skip)::bigint;

-- name: CountAudits :one
select count(*)
from audits x
left join members a on x.actor like 'user:%' and a.id::text = substr(x.actor, 6)
where (not sqlc.arg(system)::boolean or x.action like 'system.%' or x.actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organizations)::uuid[] is null or x.organization = any(sqlc.narg(organizations)::uuid[]))
    and (sqlc.narg(actors)::text[] is null or x.actor = any(sqlc.narg(actors)::text[]))
    and (sqlc.narg(actions)::text[] is null or exists (select 1 from unnest(sqlc.narg(actions)::text[]) as wanted where x.action = wanted or x.action like wanted || '.%'))
    and (sqlc.narg(types)::text[] is null or x.target_type = any(sqlc.narg(types)::text[]))
    and (sqlc.narg(targets)::text[] is null or x.target_id = any(sqlc.narg(targets)::text[]))
    and (sqlc.narg(pattern)::text is null or x.actor ilike sqlc.narg(pattern)::text or x.action ilike sqlc.narg(pattern)::text or x.target_id ilike sqlc.narg(pattern)::text
        or a.name ilike sqlc.narg(pattern)::text or a.email ilike sqlc.narg(pattern)::text)
    and x.at >= sqlc.arg(since)::timestamptz;

-- name: AuditFacets :many
select 'target_type'::text as field, coalesce(x.target_type, '')::text as value, count(*) as count
from audits x
left join members a on x.actor like 'user:%' and a.id::text = substr(x.actor, 6)
where (not sqlc.arg(system)::boolean or x.action like 'system.%' or x.actor = sqlc.arg(administrator)::text)
    and (sqlc.narg(organizations)::uuid[] is null or x.organization = any(sqlc.narg(organizations)::uuid[]))
    and (sqlc.narg(actors)::text[] is null or x.actor = any(sqlc.narg(actors)::text[]))
    and (sqlc.narg(actions)::text[] is null or exists (select 1 from unnest(sqlc.narg(actions)::text[]) as wanted where x.action = wanted or x.action like wanted || '.%'))
    and (sqlc.narg(targets)::text[] is null or x.target_id = any(sqlc.narg(targets)::text[]))
    and (sqlc.narg(pattern)::text is null or x.actor ilike sqlc.narg(pattern)::text or x.action ilike sqlc.narg(pattern)::text or x.target_id ilike sqlc.narg(pattern)::text
        or a.name ilike sqlc.narg(pattern)::text or a.email ilike sqlc.narg(pattern)::text)
    and x.at >= sqlc.arg(since)::timestamptz
group by x.target_type;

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
