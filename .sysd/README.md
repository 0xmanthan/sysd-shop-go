# .sysd

You don't need to open this folder: it runs your shop.

It holds the Docker setup (compose.yml, Dockerfile), the database schema, the pretend outside services
(mocks/), the graphs (ops/) and each incident's load test, data and starting code (incidents/).
The `sysd` CLI reads it. Test output goes to .sysd/out/ (not committed).
