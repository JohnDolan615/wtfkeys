# Task: Kamal Deployment Configuration

**ID:** RAILS-015
**Phase:** 3 - Landing
**Priority:** High
**Estimated Complexity:** Medium

## Description

Configure Kamal for deployment to Hetzner VPS.

## Acceptance Criteria

- [ ] `config/deploy.yml` configured
- [ ] Docker registry authentication
- [ ] SSL/TLS via Let's Encrypt
- [ ] SQLite volume persistence
- [ ] Health check endpoint working

## Configuration

```yaml
# config/deploy.yml
service: wtfkey

image: johndolan615/wtfkey

servers:
  web:
    hosts:
      - YOUR_HETZNER_IP
    labels:
      traefik.http.routers.wtfkey.rule: Host(`wtfkey.com`)
      traefik.http.routers.wtfkey.entrypoints: websecure
      traefik.http.routers.wtfkey.tls.certresolver: letsencrypt

registry:
  username: johndolan615
  password:
    - KAMAL_REGISTRY_PASSWORD

builder:
  multiarch: false

env:
  clear:
    RAILS_ENV: production
    RAILS_LOG_TO_STDOUT: true
    RAILS_SERVE_STATIC_FILES: true
  secret:
    - RAILS_MASTER_KEY

volumes:
  - "wtfkey_storage:/rails/storage"

asset_path: /rails/public/assets

traefik:
  options:
    publish:
      - "443:443"
      - "80:80"
    volume:
      - "/letsencrypt:/letsencrypt"
  args:
    entryPoints.web.address: ":80"
    entryPoints.websecure.address: ":443"
    entryPoints.web.http.redirections.entryPoint.to: websecure
    entryPoints.web.http.redirections.entryPoint.scheme: https
    certificatesResolvers.letsencrypt.acme.email: "your@email.com"
    certificatesResolvers.letsencrypt.acme.storage: "/letsencrypt/acme.json"
    certificatesResolvers.letsencrypt.acme.httpchallenge: true
    certificatesResolvers.letsencrypt.acme.httpchallenge.entrypoint: web

healthcheck:
  path: /up
  port: 3000
```

## Secrets Setup

```bash
# Create .kamal/secrets (not committed to git)
cat > .kamal/secrets << EOF
KAMAL_REGISTRY_PASSWORD=your-dockerhub-token
RAILS_MASTER_KEY=$(cat config/master.key)
EOF
```

## Deployment Commands

```bash
# First time setup
kamal setup

# Deploy updates
kamal deploy

# View logs
kamal logs -f

# Rails console
kamal console

# Run migrations
kamal app exec "bin/rails db:migrate"

# Backup database
kamal app exec "sqlite3 storage/production.sqlite3 .dump" > backup.sql
```

## Files to Create/Modify

- `config/deploy.yml`
- `.kamal/secrets` (not committed)
- Update `.gitignore` to exclude `.kamal/secrets`

## Dependencies

- RAILS-001 (Rails Setup)

## Pre-deployment Checklist

- [ ] Hetzner VPS created
- [ ] SSH key added to server
- [ ] Docker installed on server
- [ ] Domain DNS pointing to server IP
- [ ] Docker Hub account with access token
