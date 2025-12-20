# Task: Hetzner Server Setup

**ID:** REL-008
**Phase:** 4 - Release
**Priority:** High
**Estimated Complexity:** Medium

## Description

Step-by-step guide for setting up Hetzner VPS for deployment.

## Prerequisites

- Hetzner Cloud account
- SSH key pair
- Domain (wtfkey.com)

## Steps

### 1. Create VPS

1. Go to [Hetzner Cloud Console](https://console.hetzner.cloud/)
2. Create new project "wtfkey"
3. Add your SSH public key in Settings → SSH Keys
4. Create server:
   - **Location:** Nuremberg or Falkenstein (Europe)
   - **Image:** Ubuntu 24.04
   - **Type:** CX22 (2 vCPU, 4GB RAM, €4.51/mo)
   - **SSH Key:** Select your key
   - **Name:** wtfkey-prod

### 2. DNS Configuration

In your domain registrar (Cloudflare, Namecheap, etc.):

```
Type: A
Name: @ (or blank for root domain)
Value: YOUR_HETZNER_IP
TTL: 300

Type: A
Name: www
Value: YOUR_HETZNER_IP
TTL: 300
```

Wait for DNS propagation (5-30 minutes).

### 3. Server Setup

```bash
# SSH into server
ssh root@YOUR_HETZNER_IP

# Update system
apt update && apt upgrade -y

# Install Docker
curl -fsSL https://get.docker.com | sh

# Verify Docker
docker --version
docker compose version

# Exit
exit
```

### 4. Local Kamal Setup

```bash
# Install Kamal (if not in Gemfile)
gem install kamal

# Create secrets file
mkdir -p .kamal
cat > .kamal/secrets << EOF
KAMAL_REGISTRY_PASSWORD=your-dockerhub-token
RAILS_MASTER_KEY=$(cat config/master.key)
EOF

# Add to .gitignore
echo ".kamal/secrets" >> .gitignore
```

### 5. First Deployment

```bash
# Initial setup (installs Docker, Traefik, deploys app)
kamal setup

# This will:
# - Push Docker image to registry
# - Pull image on server
# - Start Traefik for SSL
# - Start your app container
```

### 6. Verify Deployment

```bash
# Check status
kamal details

# View logs
kamal logs

# Test health endpoint
curl https://wtfkey.com/up

# Open in browser
open https://wtfkey.com
```

## Maintenance Commands

```bash
# Deploy updates
kamal deploy

# Rails console
kamal console

# Run migrations
kamal app exec "bin/rails db:migrate"

# Run seeds
kamal app exec "bin/rails db:seed"

# Backup database
kamal app exec "sqlite3 storage/production.sqlite3 .dump" > backup-$(date +%Y%m%d).sql

# Restart app
kamal app restart

# View all containers
kamal details
```

## Monitoring

### Uptime Check

Use free uptime monitoring:
- [UptimeRobot](https://uptimerobot.com/) - Free 50 monitors
- [Better Uptime](https://betterstack.com/better-uptime)

Monitor: `https://wtfkey.com/up`

### Server Metrics

Hetzner Cloud Console shows:
- CPU usage
- Network traffic
- Disk I/O

## Cost Summary

| Item | Cost |
|------|------|
| Hetzner CX22 | €4.51/mo |
| Domain (.com) | ~$12/year |
| **Total** | ~€5/mo |

## Files Reference

- `config/deploy.yml` - Kamal configuration
- `.kamal/secrets` - Deployment secrets (not committed)

## Dependencies

- RAILS-015 (Kamal Setup)
