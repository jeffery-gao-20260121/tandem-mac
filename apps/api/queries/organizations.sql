-- name: CreateOrganization :one
insert into organizations (name, external_id) values ($1, $2)
on conflict (external_id) do nothing
returning id, name, external_id, active;

-- name: Organization :one
select id, name, external_id, active from organizations where id = $1;

-- name: OrganizationByExternalID :one
select id, name, external_id, active from organizations where external_id = $1;

-- name: UpdateOrganization :one
update organizations
set name = coalesce(sqlc.narg(name), name), active = coalesce(sqlc.narg(active), active)
where id = sqlc.arg(id)
returning id, name, external_id, active;

-- name: Organizations :many
select o.id, o.name, o.external_id, o.active,
    (select count(*) from members m where m.organization = o.id and m.status = 'active') as members,
    l.started as seen
from organizations o
left join turns l on l.organization = o.id and (l.session, l.number) = (
    select t.session, t.number from turns t where t.organization = o.id order by t.started desc limit 1
)
order by o.name, o.id;

-- name: Admissions :many
select o.id, o.name, o.external_id, o.active
from members m
join organizations o on o.id = m.organization
where m.email = $1 and m.status = 'active' and o.active
order by o.name, o.id;
