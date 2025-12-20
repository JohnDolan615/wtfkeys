# Task: GitHub Actions - Auto Deploy

**ID:** REL-005
**Phase:** 4 - Release
**Priority:** Medium
**Estimated Complexity:** Medium

## Description

Create GitHub Actions workflow for automatic deployment to Hetzner via Kamal.

## Acceptance Criteria

- [ ] Deploy on push to main (after tests pass)
- [ ] Run database migrations
- [ ] Rollback on failure
- [ ] Slack/Discord notification (optional)

## Workflow

```yaml
# .github/workflows/deploy.yml
name: Deploy

on:
  push:
    branches: [main]
    paths:
      - 'Gemfile*'
      - 'app/**'
      - 'config/**'
      - 'db/**'
      - 'lib/**'
      - 'public/**'

  workflow_dispatch:

jobs:
  test:
    uses: ./.github/workflows/rails.yml

  deploy:
    name: Deploy
    runs-on: ubuntu-latest
    needs: [test]
    environment: production

    steps:
      - uses: actions/checkout@v4

      - name: Setup Ruby
        uses: ruby/setup-ruby@v1
        with:
          ruby-version: '3.4'
          bundler-cache: true

      - name: Setup SSH
        uses: webfactory/ssh-agent@v0.9.0
        with:
          ssh-private-key: ${{ secrets.SSH_PRIVATE_KEY }}

      - name: Add server to known_hosts
        run: |
          mkdir -p ~/.ssh
          ssh-keyscan -H ${{ secrets.SERVER_IP }} >> ~/.ssh/known_hosts

      - name: Deploy with Kamal
        run: kamal deploy
        env:
          KAMAL_REGISTRY_PASSWORD: ${{ secrets.KAMAL_REGISTRY_PASSWORD }}
          RAILS_MASTER_KEY: ${{ secrets.RAILS_MASTER_KEY }}

      - name: Run migrations
        run: kamal app exec "bin/rails db:migrate"
        env:
          KAMAL_REGISTRY_PASSWORD: ${{ secrets.KAMAL_REGISTRY_PASSWORD }}
          RAILS_MASTER_KEY: ${{ secrets.RAILS_MASTER_KEY }}
```

## Required Secrets

Add these to GitHub repository settings → Secrets:

| Secret | Description |
|--------|-------------|
| `SSH_PRIVATE_KEY` | SSH key for server access |
| `SERVER_IP` | Hetzner server IP |
| `KAMAL_REGISTRY_PASSWORD` | Docker Hub token |
| `RAILS_MASTER_KEY` | Rails master.key contents |

## Files to Create

- `.github/workflows/deploy.yml`

## Dependencies

- REL-004 (GitHub Actions - Rails)
- RAILS-015 (Kamal Setup)

## Notes

- Uses GitHub Environments for production approval (optional)
- SSH key must be added to server's authorized_keys
