-- name: Activity :many
select s.member, m.email, m.timezone, array_agg(distinct (t.started at time zone m.timezone)::date)::date[] as days
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
join members m on m.id = s.member
where t.organization = sqlc.arg(organization)::uuid and t.started >= sqlc.arg(since)::timestamptz and m.status = 'active'
    and exists (select 1 from tokens k where k.member = m.id and k.revoked is null)
group by s.member, m.email, m.timezone;

-- name: SaveSilence :exec
insert into silences (organization, member) values ($1, $2)
on conflict (organization, member) do nothing;

-- name: ClearSilences :exec
delete from silences
where organization = sqlc.arg(organization)::uuid and not (member = any(sqlc.arg(members)::uuid[]));

-- name: Silences :many
select x.member, m.email, m.name, m.unit, u.path, x.detected, max(t.started)::timestamptz as seen
from silences x
join members m on m.id = x.member
left join units u on u.id = m.unit
join sessions s on s.organization = x.organization and s.member = x.member
join turns t on t.organization = s.organization and t.session = s.id
where x.organization = sqlc.arg(organization)::uuid and m.status = 'active'
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or x.member = any(sqlc.arg(members)::uuid[]))
group by x.member, m.email, m.name, m.unit, u.path, x.detected
order by x.detected desc, m.name;
