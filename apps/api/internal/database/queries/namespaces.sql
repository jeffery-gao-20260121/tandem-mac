-- name: Person :one
select email, name, namespace, active from people where email = $1;

-- name: Allowed :one
select exists (
    select 1
    from grants g, people v
    where v.email = sqlc.arg(viewer)::text and v.active
        and g.role >= sqlc.arg(role)::role
        and (g.prefix = '*' or g.prefix = sqlc.arg(namespace)::text or sqlc.arg(namespace)::text like g.prefix || '/%')
        and (g.principal = 'user:' || v.email
            or (g.principal like 'namespace:%'
                and (v.namespace = substr(g.principal, 11) or v.namespace like substr(g.principal, 11) || '/%')))
);

-- name: Bootstrap :exec
insert into grants (prefix, principal, role)
select '*', 'user:' || sqlc.arg(email)::text, 'admin'
where not exists (select 1 from grants);
