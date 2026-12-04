-- name: Totals :many
with picked as (
    select t.session, t.started, t.interrupted, t.subagents, s.email,
        width_bucket(t.started, sqlc.arg(bounds)::timestamptz[]) as bin
    from turns t
    join sessions s on s.organization = t.organization and s.id = t.session
    where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
        and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
        and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
        and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
),
counted as (
    select email, bin,
        count(*) as turns,
        count(distinct session) as sessions,
        count(distinct (started at time zone sqlc.arg(timezone)::text)::date) as days,
        count(*) filter (where interrupted) as interruptions,
        sum(subagents) as subagents
    from picked
    group by email, bin
),
spent as (
    select s.email, width_bucket(t.started, sqlc.arg(bounds)::timestamptz[]) as bin,
        sum(u.input) as input, sum(u.output) as output, sum(u.cache_read) as cache_read,
        sum(u.cache_write_5m + u.cache_write_1h) as cache_write, sum(u.cost) as cost
    from usage u
    join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
    join sessions s on s.organization = t.organization and s.id = t.session
    where u.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
        and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
        and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
        and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
    group by s.email, 2
)
select c.email, c.bin::integer as bin, c.turns, c.sessions, c.days,
    coalesce(u.input, 0)::bigint as input,
    coalesce(u.output, 0)::bigint as output,
    coalesce(u.cache_read, 0)::bigint as cache_read,
    coalesce(u.cache_write, 0)::bigint as cache_write,
    coalesce(u.cost, 0)::float8 as cost,
    c.interruptions,
    coalesce(c.subagents, 0)::bigint as subagents
from counted c
left join spent u on u.email = c.email and u.bin = c.bin
order by c.bin, c.email;

-- name: ProjectTotals :many
with picked as (
    select t.project, s.email,
        width_bucket(t.started, sqlc.arg(bounds)::timestamptz[]) as bin
    from turns t
    join sessions s on s.organization = t.organization and s.id = t.session
    where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
        and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
        and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
        and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
),
counted as (
    select project, bin, count(*) as turns, count(distinct email) as users
    from picked
    group by project, bin
),
spent as (
    select t.project, width_bucket(t.started, sqlc.arg(bounds)::timestamptz[]) as bin,
        sum(u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h) as tokens, sum(u.cost) as cost
    from usage u
    join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
    join sessions s on s.organization = t.organization and s.id = t.session
    where u.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
        and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
        and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
        and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
    group by t.project, 2
)
select c.project, c.bin::integer as bin, c.turns, c.users,
    coalesce(u.tokens, 0)::bigint as tokens,
    coalesce(u.cost, 0)::float8 as cost
from counted c
left join spent u on u.project is not distinct from c.project and u.bin = c.bin
order by c.bin, c.project;

-- name: Categories :many
select width_bucket(t.started, sqlc.arg(bounds)::timestamptz[])::integer as bin, c.category,
    count(*) as calls,
    count(*) filter (where not c.ok) as failures,
    count(c.duration) as timed,
    coalesce(percentile_cont(0.5) within group (order by c.duration), 0)::float8 as median,
    coalesce(percentile_cont(0.9) within group (order by c.duration), 0)::float8 as p90
from tools c
join turns t on t.organization = c.organization and t.session = c.session and t.number = c.turn
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
    and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
group by bin, c.category
order by bin, calls desc, c.category;

-- name: Models :many
select width_bucket(t.started, sqlc.arg(bounds)::timestamptz[])::integer as bin, u.model,
    sum(u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h)::bigint as tokens,
    coalesce(sum(u.cost), 0)::float8 as cost,
    count(u.cost) as priced
from usage u
join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
    and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
group by bin, u.model
order by bin, u.model;

-- name: Hours :many
select extract(isodow from t.started at time zone sqlc.arg(timezone)::text)::integer as weekday,
    extract(hour from t.started at time zone sqlc.arg(timezone)::text)::integer as hour,
    count(*) as turns
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz
group by weekday, hour;

-- name: Lengths :many
select count(*) as turns
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz
group by t.session;

-- name: Targets :many
select s.email, c.category, c.target, count(*) as calls
from tools c
join turns t on t.organization = c.organization and t.session = c.session and t.number = c.turn
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and c.category in ('skill', 'mcp') and c.target is not null
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz
group by s.email, c.category, c.target;

-- name: Folders :many
select s.email, coalesce(t.labels ->> 'folder', '')::text as folder, count(*) as turns
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz
group by s.email, folder
order by turns desc, folder;

-- name: Spans :many
select s.email, min(t.started)::timestamptz as first, max(t.started)::timestamptz as last
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and s.email = any(sqlc.arg(emails)::text[])
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
group by s.email;

-- name: Issued :many
select email, created, revoked
from tokens
where organization = sqlc.arg(organization)::uuid and email = any(sqlc.arg(emails)::text[]);

-- name: MemberSessions :many
select (t.started at time zone sqlc.arg(timezone)::text)::date as day, t.session, coalesce(s.labels ->> 'folder', '')::text as folder,
    min(t.started)::timestamptz as started,
    count(distinct t.number)::bigint as turns,
    coalesce(sum(u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h), 0)::bigint as tokens,
    coalesce(sum(u.cost), 0)::float8 as cost
from sessions s
join turns t on t.organization = s.organization and t.session = s.id
left join usage u on u.organization = t.organization and u.session = t.session and u.turn = t.number
where s.organization = sqlc.arg(organization)::uuid and s.email = sqlc.arg(email)::text
    and (not sqlc.arg(filtered)::boolean or t.project is not distinct from sqlc.narg(project)::bigint)
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz
group by day, t.session, folder
order by day desc, min(t.started) desc, t.session;

-- name: Roster :many
select m.email, m.name, m.unit, u.path, m.account, m.status,
    exists (
        select 1 from tokens k where k.organization = m.organization and k.email = m.email and k.revoked is null
    ) as bound,
    exists (
        select 1 from tokens k
        where k.organization = m.organization and k.email = m.email and k.revoked is null and k.seen >= sqlc.arg(fresh)::timestamptz
    ) as fresh,
    exists (select 1 from silences x where x.organization = m.organization and x.email = m.email) as silent
from members m
left join units u on u.id = m.unit
where m.organization = sqlc.arg(organization)::uuid
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or m.email = any(sqlc.arg(emails)::text[]))
order by m.name, m.email;

-- name: Participants :many
select distinct s.email
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
where t.organization = sqlc.arg(organization)::uuid and t.project = sqlc.arg(project)::bigint
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz;

-- name: Viewable :many
select m.email, m.name, m.unit, u.path
from members m
left join units u on u.id = m.unit
where m.organization = sqlc.arg(organization)::uuid
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or m.email = any(sqlc.arg(emails)::text[])
        or exists (
            select 1
            from turns t
            join sessions s on s.organization = t.organization and s.id = t.session
            join projects p on p.organization = t.organization and p.id = t.project
            left join units pu on pu.id = p.unit
            where s.organization = m.organization and s.email = m.email
                and (p.id = any(sqlc.arg(projects)::bigint[]) or pu.path <@ sqlc.arg(paths)::text[]::ltree[])
        ))
order by m.name, m.email;

-- name: Platform :one
select
    count(*) filter (where o.active) as active_organizations,
    count(*) as organizations,
    (select count(*) from members m join organizations x on x.id = m.organization where m.status = 'active' and x.active) as active_members,
    (select count(*) from members) as members,
    (select count(*) from members m join organizations x on x.id = m.organization
        where m.status = 'active' and x.active
            and exists (select 1 from tokens t where t.organization = m.organization and t.email = m.email and t.revoked is null)) as holders
from organizations o;

-- name: Consumption :many
with picked as (
    select t.organization, t.session, t.number, s.email,
        width_bucket(t.started, sqlc.arg(bounds)::timestamptz[]) as bin
    from turns t
    join sessions s on s.organization = t.organization and s.id = t.session
    where t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
        and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
),
spent as (
    select u.organization, u.session, u.turn,
        sum(u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h) as tokens, sum(u.cost) as cost
    from usage u
    join picked p on p.organization = u.organization and p.session = u.session and p.number = u.turn
    group by u.organization, u.session, u.turn
)
select p.organization, p.bin::integer as bin,
    count(*) as turns,
    count(distinct p.email) as users,
    coalesce(sum(x.tokens), 0)::bigint as tokens,
    coalesce(sum(x.cost), 0)::float8 as cost
from picked p
left join spent x on x.organization = p.organization and x.session = p.session and x.turn = p.number
group by p.organization, p.bin
order by p.organization, p.bin;

-- name: Mix :many
select u.model,
    count(*) as turns,
    sum(u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h)::bigint as tokens,
    coalesce(sum(u.cost), 0)::float8 as cost,
    count(*) filter (where u.cost is null and u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h > 0) as unpriced
from usage u
join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
where t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz
group by u.model
order by tokens desc, u.model;
