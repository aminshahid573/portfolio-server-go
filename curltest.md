# API curl smoke tests

The examples below assume:
- The server runs locally at `http://localhost:8080`
- Default admin credentials from `config/local.yaml` (`admin` / `supersecretpassword`)
- Responses follow the standard envelope: `{ "data": ..., "meta": ..., "error": "" }`

`jq` invocations target `.data` or `.meta` to keep the output tidy.

## Health check

```bash
curl -s http://localhost:8080/health
```

## Public post APIs

List posts with pagination (and skip the total count for a lighter query):

```bash
curl -s "http://localhost:8080/api/posts?limit=5&offset=0&include_total=false" \
  | jq '{data: .data.posts, meta: .meta}'
```

Fetch a single post by slug:

```bash
curl -s http://localhost:8080/api/posts/my-first-post | jq '.data'
```

## Admin post management (Basic Auth)

Create a post:

```bash
curl -s -X POST http://localhost:8080/api/admin/posts \
  -u admin:supersecretpassword \
  -H "Content-Type: application/json" \
  -d '{
        "slug": "my-first-post",
        "title": "My First Post",
        "excerpt": "Short summary",
        "date": "2024-01-15",
        "tags": ["go", "backend"],
        "content": "Hello world!"
      }' | jq '.data'
```

Update a post (replace `1` with the target post ID):

```bash
curl -s -X PUT http://localhost:8080/api/admin/posts/1 \
  -u admin:supersecretpassword \
  -H "Content-Type: application/json" \
  -d '{
        "title": "My First Post (edited)",
        "tags": ["go", "backend", "update"]
      }' | jq '.data'
```

Delete a post (replace `1` with the target post ID):

```bash
curl -s -X DELETE http://localhost:8080/api/admin/posts/1 \
  -u admin:supersecretpassword | jq '.data'
```

