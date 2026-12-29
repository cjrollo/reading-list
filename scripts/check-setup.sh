#!/bin/bash
# Checks that this computer has what the reading list app needs, and suggests
# the best fix for anything missing. It only looks: it never installs anything.
#
# Usage: ./scripts/check-setup.sh
# Exit status: 0 when everything required is ready, 1 when something is missing.
#
# Written for the bash 3.2 that ships with macOS, so it needs nothing installed.

set -u
cd "$(dirname "$0")/.." || exit 1

MIN_DISK_GB=10
problems=0
suggestions=0

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  GREEN=$'\033[32m'; RED=$'\033[31m'; YELLOW=$'\033[33m'; BOLD=$'\033[1m'; OFF=$'\033[0m'
else
  GREEN=''; RED=''; YELLOW=''; BOLD=''; OFF=''
fi

ok()      { printf '%s[ok]%s      %s\n' "$GREEN" "$OFF" "$1"; }
missing() { problems=$((problems + 1)); printf '%s[missing]%s %s\n' "$RED" "$OFF" "$1"; shift; fix "$@"; }
advise()  { suggestions=$((suggestions + 1)); printf '%s[optional]%s %s\n' "$YELLOW" "$OFF" "$1"; shift; fix "$@"; }
fix()     { local line; for line in "$@"; do printf '            %s\n' "$line"; done; }
have()    { command -v "$1" >/dev/null 2>&1; }

# Reads one setting from .env without running the file as a script.
env_setting() {
  [ -f .env ] || return 0
  sed -n "s/^[[:space:]]*$1=//p" .env | tail -n 1 | tr -d "\"'\r"
}

os="$(uname -s)"
arch="$(uname -m)"
printf '%sReading list setup check%s (%s, %s)\n\n' "$BOLD" "$OFF" "$os" "$arch"

# --- Git -------------------------------------------------------------------
# On a Mac without Apple's tools, /usr/bin/git exists but only opens an
# installer window, so ask xcode-select before running it.
git_ready=no
if have git; then
  git_ready=yes
  if [ "$os" = Darwin ] && [ "$(command -v git)" = /usr/bin/git ] && ! xcode-select -p >/dev/null 2>&1; then
    git_ready=no
  fi
fi
if [ "$git_ready" = yes ]; then
  ok "$(git --version)"
  if [ -n "$(git config user.name 2>/dev/null)" ] && [ -n "$(git config user.email 2>/dev/null)" ]; then
    ok "Git knows your name and email"
  else
    missing "Git doesn't know your name and email, so it can't save changes" \
      "Run: git config --global user.name \"Your Name\"" \
      "Run: git config --global user.email \"you@example.com\"" \
      "GitHub can give you a private address: https://github.com/settings/emails"
  fi
elif [ "$os" = Darwin ]; then
  missing "Git is not installed" \
    "Best option: Apple's command line tools, which include Git." \
    "Run: xcode-select --install"
else
  missing "Git is not installed" "Best option: your system's package manager, such as: sudo apt install git"
fi

# --- Docker ----------------------------------------------------------------
docker_running=no
if have docker; then
  ok "$(docker --version)"
  if docker info >/dev/null 2>&1; then
    docker_running=yes
    ok "Docker is running"
  else
    missing "Docker is installed but not running" \
      "Open Docker Desktop from Applications and wait until it says it is running."
  fi
  if docker compose version >/dev/null 2>&1; then
    ok "$(docker compose version)"
  else
    missing "Docker Compose is not available" \
      "Best option: update Docker Desktop, which includes it." \
      "In Docker Desktop, open Settings, then Software updates."
  fi
elif [ "$os" = Darwin ] && [ -d /Applications/Docker.app ]; then
  missing "Docker Desktop is installed but hasn't finished setting up" \
    "Open Docker Desktop from Applications and follow its first-run steps."
elif [ "$os" = Darwin ]; then
  if [ "$arch" = arm64 ]; then
    chip="Mac with Apple silicon"
  else
    chip="Mac with Intel chip"
  fi
  if have brew; then
    missing "Docker Desktop is not installed" \
      "Best option, because you have Homebrew. Run: brew install --cask docker-desktop" \
      "Or download it from https://docs.docker.com/desktop/setup/install/mac-install/" \
      "and choose \"$chip\". Then open it once to finish the setup."
  else
    missing "Docker Desktop is not installed" \
      "Best option: https://docs.docker.com/desktop/setup/install/mac-install/" \
      "Choose \"$chip\". Then open it once to finish the setup."
  fi
else
  missing "Docker is not installed" "Best option: https://docs.docker.com/engine/install/"
fi

# --- GitHub ----------------------------------------------------------------
if have gh; then
  if gh auth status --hostname github.com >/dev/null 2>&1; then
    ok "Signed in to GitHub"
  else
    missing "GitHub's command line tool is installed but not signed in" "Run: gh auth login"
  fi
elif have brew; then
  missing "GitHub's command line tool is not installed, so sending code to GitHub may fail" \
    "Run: brew install gh" "Then run: gh auth login"
else
  missing "GitHub's command line tool is not installed, so sending code to GitHub may fail" \
    "Best option: download it from https://cli.github.com" "Then run: gh auth login"
fi

# --- Port ------------------------------------------------------------------
port="$(env_setting WEB_PORT)"
port="${port:-8080}"
app_running=no
if [ "$docker_running" = yes ] && [ -n "$(docker compose ps -q web 2>/dev/null)" ]; then
  app_running=yes
fi
if [ "$app_running" = yes ]; then
  ok "The app is already running, on port $port"
elif have lsof; then
  user_of_port="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN 2>/dev/null | awk 'NR==2 {print $1 " (process " $2 ")"}')"
  if [ -z "$user_of_port" ]; then
    ok "Port $port is free"
  else
    missing "Port $port is already used by $user_of_port" \
      "Best option: give the app another port. In the .env file, set WEB_PORT=8090" \
      "If there is no .env file yet, run: cp .env.example .env"
  fi
fi

# --- Disk space ------------------------------------------------------------
free_gb="$(df -Pk . | awk 'NR==2 {print int($4 / 1048576)}')"
if [ "$free_gb" -ge "$MIN_DISK_GB" ]; then
  ok "$free_gb GB of disk space is free"
else
  missing "Only $free_gb GB of disk space is free, and the app needs about $MIN_DISK_GB GB to build" \
    "Free up space in System Settings, under General, then Storage." \
    "If you have used Docker before, this removes its unused build files: docker builder prune"
fi

# --- Optional settings -----------------------------------------------------
if [ -n "$(env_setting GOOGLE_BOOKS_API_KEY)" ]; then
  ok "A Google Books key is set"
else
  advise "No Google Books key yet. The app works without it, with more gaps in book details." \
    "Steps: docs/user-guide.md, under \"Add a Google Books key\""
fi

echo
if [ "$problems" -eq 0 ]; then
  printf '%sEverything required is ready.%s Start the app with: ./scripts/start.sh\n' "$BOLD" "$OFF"
  exit 0
fi
if [ "$problems" -eq 1 ]; then count="1 thing needs"; else count="$problems things need"; fi
printf '%s%s attention.%s Fix the items marked [missing], then run this check again.\n' "$BOLD" "$count" "$OFF"
exit 1
