-- name: Activity :many
select s.email, m.timezone, array_agg(distinct (t.started at time zone m.timezone)::date)::date[] as days
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
join members m on m.organization = s.organization and m.email = s.email
where t.organization = sqlc.arg(organization)::uuid and t.started >= sqlc.arg(since)::timestamptz and m.status = 'active'
    and exists (select 1 from tokens k where k.organization = m.organization and k.email = m.email and k.revoked is null)
group by s.email, m.timezone;

-- name: SaveSilence :exec
insert into silences (organization, email) values ($1, $2)
on conflict (organization, email) do nothing;

-- name: ClearSilences :exec
delete from silences
where organization = sqlc.arg(organization)::uuid and not (email = any(sqlc.arg(emails)::text[]));

-- name: Silences :many
select x.email, m.name, m.unit, u.path, x.detected, max(t.started)::timestamptz as seen
from silences x
join members m on m.organization = x.organization and m.email = x.email
left join units u on u.id = m.unit
join sessions s on s.organization = x.organization and s.email = x.email
join turns t on t.organization = s.organization and t.session = s.id
where x.organization = sqlc.arg(organization)::uuid and m.status = 'active'
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or x.email = any(sqlc.arg(emails)::text[]))
group by x.email, m.name, m.unit, u.path, x.detected
order by x.detected desc, m.name;
