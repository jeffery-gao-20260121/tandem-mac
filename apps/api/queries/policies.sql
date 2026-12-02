-- name: Policy :one
select value
from policies
where key = sqlc.arg(key)
    and (prefix = '*' or prefix = sqlc.arg(namespace)::text or sqlc.arg(namespace)::text like prefix || '/%')
order by prefix = '*', length(prefix) desc
limit 1;
