-- name: Member :one
select sqlc.embed(m), u.path
from members m
left join units u on u.id = m.unit
where m.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or m.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(email)::text is null or m.email = sqlc.narg(email)::text)
    and (sqlc.narg(external_id)::text is null or m.external_id = sqlc.narg(external_id)::text);

-- name: Members :many
select sqlc.embed(m), u.path, n.name as manager_name,
    array(
        select g.slug from memberships x join groups g on g.id = x."group"
        where x.organization = m.organization and x.member = m.id order by g.slug
    )::text[] as groups,
    coalesce((
        select jsonb_agg(jsonb_build_object('role', b.role, 'scope_type', b.scope_type, 'scope_id', b.scope_id, 'project', p.slug, 'source', b.source) order by b.id)
        from bindings b
        left join projects p on b.scope_type = 'project' and p.id = b.scope_id
        where b.organization = m.organization and b.principal_type = 'user' and b.principal_id = m.id::text
    ), '[]')::jsonb as bindings,
    count(*) over () as total
from members m
left join units u on u.id = m.unit
left join members n on n.id = m.manager
where m.organization = sqlc.arg(organization)::uuid
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or m.id = any(sqlc.arg(members)::uuid[]))
    and (sqlc.narg(status)::status is null or m.status = sqlc.narg(status)::status)
    and (sqlc.narg(source)::text is null or m.source = sqlc.narg(source)::text)
    and (sqlc.narg(id)::uuid is null or m.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(email)::text is null or m.email = lower(sqlc.narg(email)::text))
    and (sqlc.narg(external_id)::text is null or m.external_id = sqlc.narg(external_id)::text)
order by m.name, m.email
limit sqlc.narg(size)::bigint offset sqlc.arg(skip)::bigint;

-- name: SaveMember :one
insert into members (id, organization, email, name, unit, manager, timezone, account, status, source, external_id, attributes)
values (
    coalesce(nullif(sqlc.arg(id)::text, '')::uuid, gen_random_uuid()), sqlc.arg(organization), sqlc.arg(email), sqlc.arg(name), sqlc.narg(unit),
    sqlc.narg(manager), sqlc.arg(timezone), sqlc.arg(account), sqlc.arg(status), sqlc.arg(source), sqlc.narg(external_id), sqlc.arg(attributes)
)
on conflict (id) do update
set email = excluded.email, name = excluded.name, unit = excluded.unit, manager = excluded.manager, timezone = excluded.timezone, account = excluded.account,
    status = excluded.status, source = excluded.source, external_id = excluded.external_id, attributes = excluded.attributes
returning id;

-- name: Admitted :one
select m.email
from members m
join organizations o on o.id = m.organization
where m.organization = $1 and m.id = $2 and m.status = 'active' and o.active;

-- name: Reports :many
with recursive line (id, depth) as (
    select m.id, 1 from members m where m.organization = sqlc.arg(organization)::uuid and m.manager = sqlc.arg(member)::uuid
    union
    select m.id, l.depth + 1
    from members m
    join line l on m.manager = l.id
    where m.organization = sqlc.arg(organization)::uuid and l.depth < 20
)
select distinct id from line where id <> sqlc.arg(member)::uuid;

-- name: ChangeMemberSources :execrows
update members set source = sqlc.arg(target) where organization = sqlc.arg(organization) and source = sqlc.arg(current);

-- name: MemberPage :many
select sqlc.embed(m), u.path, n.name as manager_name,
    array(
        select g.slug from memberships x join groups g on g.id = x."group"
        where x.organization = m.organization and x.member = m.id order by g.slug
    )::text[] as groups,
    coalesce((
        select jsonb_agg(jsonb_build_object('role', b.role, 'scope_type', b.scope_type, 'scope_id', b.scope_id, 'project', p.slug, 'source', b.source) order by b.id)
        from bindings b
        left join projects p on b.scope_type = 'project' and p.id = b.scope_id
        where b.organization = m.organization and b.principal_type = 'user' and b.principal_id = m.id::text
    ), '[]')::jsonb as bindings
from members m
left join units u on u.id = m.unit
left join members n on n.id = m.manager
where m.organization = sqlc.arg(organization)::uuid
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or m.id = any(sqlc.arg(members)::uuid[]))
    and (sqlc.narg(within)::text[] is null or u.path <@ sqlc.narg(within)::text[]::ltree[])
    and (not sqlc.arg(unassigned)::boolean or m.unit is null)
    and (sqlc.narg(statuses)::text[] is null or m.status::text = any(sqlc.narg(statuses)::text[]))
    and (sqlc.narg(sources)::text[] is null or m.source = any(sqlc.narg(sources)::text[]))
    and (sqlc.narg(accounts)::text[] is null or m.account::text = any(sqlc.narg(accounts)::text[]))
    and (sqlc.narg(emails)::text[] is null or m.email = any(sqlc.narg(emails)::text[]))
    and (sqlc.narg(externals)::text[] is null or m.external_id = any(sqlc.narg(externals)::text[]))
    and (sqlc.narg(pattern)::text is null or m.name ilike sqlc.narg(pattern)::text or m.email ilike sqlc.narg(pattern)::text)
order by
    case when sqlc.arg(sort)::text = 'name' then lower(m.name) end asc,
    case when sqlc.arg(sort)::text = '-name' then lower(m.name) end desc,
    case when sqlc.arg(sort)::text = 'email' then m.email end asc,
    case when sqlc.arg(sort)::text = '-email' then m.email end desc,
    case when sqlc.arg(sort)::text = 'unit' then u.path::text end asc nulls last,
    case when sqlc.arg(sort)::text = '-unit' then u.path::text end desc nulls last,
    case when sqlc.arg(sort)::text = 'status' then m.status::text end asc,
    case when sqlc.arg(sort)::text = '-status' then m.status::text end desc,
    case when sqlc.arg(sort)::text = 'account' then m.account::text end asc,
    case when sqlc.arg(sort)::text = '-account' then m.account::text end desc,
    case when sqlc.arg(sort)::text = 'source' then m.source end asc,
    case when sqlc.arg(sort)::text = '-source' then m.source end desc,
    m.email
limit sqlc.arg(size)::bigint offset sqlc.arg(skip)::bigint;

-- name: CountMembers :one
select count(*)
from members m
left join units u on u.id = m.unit
where m.organization = sqlc.arg(organization)::uuid
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or m.id = any(sqlc.arg(members)::uuid[]))
    and (sqlc.narg(within)::text[] is null or u.path <@ sqlc.narg(within)::text[]::ltree[])
    and (not sqlc.arg(unassigned)::boolean or m.unit is null)
    and (sqlc.narg(statuses)::text[] is null or m.status::text = any(sqlc.narg(statuses)::text[]))
    and (sqlc.narg(sources)::text[] is null or m.source = any(sqlc.narg(sources)::text[]))
    and (sqlc.narg(accounts)::text[] is null or m.account::text = any(sqlc.narg(accounts)::text[]))
    and (sqlc.narg(emails)::text[] is null or m.email = any(sqlc.narg(emails)::text[]))
    and (sqlc.narg(externals)::text[] is null or m.external_id = any(sqlc.narg(externals)::text[]))
    and (sqlc.narg(pattern)::text is null or m.name ilike sqlc.narg(pattern)::text or m.email ilike sqlc.narg(pattern)::text);

-- name: MemberFacets :many
with scoped as (
    select m.status::text as status, m.source, m.account::text as account
    from members m
    left join units u on u.id = m.unit
    where m.organization = sqlc.arg(organization)::uuid
        and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or m.id = any(sqlc.arg(members)::uuid[]))
        and (sqlc.narg(within)::text[] is null or u.path <@ sqlc.narg(within)::text[]::ltree[])
        and (not sqlc.arg(unassigned)::boolean or m.unit is null)
        and (sqlc.narg(emails)::text[] is null or m.email = any(sqlc.narg(emails)::text[]))
        and (sqlc.narg(externals)::text[] is null or m.external_id = any(sqlc.narg(externals)::text[]))
        and (sqlc.narg(pattern)::text is null or m.name ilike sqlc.narg(pattern)::text or m.email ilike sqlc.narg(pattern)::text)
)
select 'status'::text as field, status as value, count(*) as count from scoped
where (sqlc.narg(sources)::text[] is null or source = any(sqlc.narg(sources)::text[]))
    and (sqlc.narg(accounts)::text[] is null or account = any(sqlc.narg(accounts)::text[]))
group by status
union all
select 'source'::text, source, count(*) from scoped
where (sqlc.narg(statuses)::text[] is null or status = any(sqlc.narg(statuses)::text[]))
    and (sqlc.narg(accounts)::text[] is null or account = any(sqlc.narg(accounts)::text[]))
group by source
union all
select 'account'::text, account, count(*) from scoped
where (sqlc.narg(statuses)::text[] is null or status = any(sqlc.narg(statuses)::text[]))
    and (sqlc.narg(sources)::text[] is null or source = any(sqlc.narg(sources)::text[]))
group by account;
