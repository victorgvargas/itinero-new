# Docker Setup & Permissions

## Permission Denied Error

If you see: `permission denied while trying to connect to the docker API`

This means your user isn't in the docker group. Here's how to fix it:

### Option 1: Quick Fix (Recommended)

Run this command with sudo password ready:

```bash
sudo usermod -aG docker $USER && newgrp docker
```

Then verify:
```bash
docker ps
```

You should see a list of containers (even if empty).

### Option 2: Full Setup

If the quick fix doesn't work, run each step:

```bash
# Add docker group if it doesn't exist
sudo groupadd docker 2>/dev/null

# Add your user to docker group
sudo usermod -aG docker $USER

# Fix docker socket permissions
sudo chown root:docker /var/run/docker.sock
sudo chmod 660 /var/run/docker.sock

# Activate group changes
newgrp docker

# Verify
docker ps
```

### Option 3: Without sudo (if already in docker group)

If you're already in the docker group but still getting errors:

```bash
# Restart docker daemon
sudo systemctl restart docker

# Activate group changes
newgrp docker

# Try again
docker-compose up -d
```

## After Fixing Permissions

You should see output like:
```
CONTAINER ID   IMAGE     COMMAND   CREATED   STATUS    PORTS     NAMES
```

(Empty list is OK - just means no containers running yet)

Then you can start Itinero:

```bash
cd /home/victor/Documents/Projects/itinero-new
docker-compose up -d
```

## Verify Docker is Working

```bash
# Check Docker version
docker --version

# Check Docker Compose
docker-compose --version

# List containers
docker ps

# Run simple test
docker run hello-world
```

## If You Still Get Errors

Check:

1. **Is Docker running?**
   ```bash
   sudo systemctl status docker
   # Should show: active (running)
   ```

2. **Is docker-compose installed?**
   ```bash
   docker-compose --version
   ```

3. **Check your groups**
   ```bash
   groups $USER
   # Should include: docker
   ```

4. **Restart your terminal/session**
   - Log out and log back in
   - Or open a new terminal
   - Or run: `newgrp docker`

## Docker Desktop (macOS/Windows)

If using Docker Desktop:

1. Make sure Docker Desktop is running (check menu bar)
2. Try: `docker ps`
3. If still failing, restart Docker Desktop
4. Then try: `docker-compose up -d`

## Linux-Specific Notes

On Linux, you need:
- Docker installed: `sudo apt install docker.io`
- Docker Compose installed: `sudo apt install docker-compose`
- User in docker group (see above)

## Common Issues

### "Cannot connect to Docker daemon"
→ Docker isn't running. Start it:
```bash
sudo systemctl start docker
```

### "docker: not found"
→ Docker isn't installed:
```bash
sudo apt install docker.io docker-compose
```

### "permission denied" persists
→ Log out and back in, or:
```bash
newgrp docker
docker ps  # Should work now
```

---

Once `docker ps` works, you can run:

```bash
docker-compose up -d
```

Then access: http://localhost:3000
